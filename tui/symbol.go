package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/sqlcomplete"
)

// Go to definition, usages and rename in the editor — dbc web's F12,
// Shift+F12 and F2 (web/symbol.go, editor.js), answered by the same
// resolver (sqlcomplete.Resolve and Rename) over the editor's text.
//
//	F12 / Ctrl+click ──► Resolve(text, caret) ──► select the declaration
//	Shift+F12 ─────────► Resolve ──► mark every use (editor.marks)
//	                              └─► references list (usesModal, usages.go)
//	   again, on the same symbol ──► the list, on the next use (wraps)
//	F2 ────────────────► Resolve: refusal? ─► the log says why
//	                        └─► rename prompt (promptModal), name filled in
//	                              Enter ─► ws.Rename ─► one undoable edit
//
// The resolver reads only the statement: no schema, no connection round
// trip, so all three answer synchronously inside Update, unlike completion.
// It works in byte offsets into Text(), which is what editor.offset and
// posAt convert to and from — the same currency the completion popup and
// the statement marker already use, so nothing here deals in UTF-16 the
// way the browser side must.
//
// MARKS, NOT SELECTIONS. The uses are shown as highlights the editor draws
// over the syntax colours (editor.marks), not as a selection: the editor
// has one selection, and a typed key would replace it. A mark set belongs
// to the edit version it was made at (marksVer), so any edit — typing, an
// undo, a paste, a console swap — makes it stale and it simply stops being
// drawn; no edit path has to remember to clear it. Esc clears it outright.
//
// Stepping through the uses needs no extra state either: the marks are the
// uses in buffer order, so "next" is the first one starting after the
// caret, wrapping to the first. The references list is built from the
// marks too, so it and the underlines always agree.

// editorMark is a highlighted byte span of the editor's text: a use of the
// symbol whose usages are shown, def marking its declaration.
type editorMark struct {
	from, to int
	def      bool
}

// setMarks shows marks as of the current edit version.
func (e *editor) setMarks(marks []editorMark) {
	e.marks, e.marksVer = marks, e.version
}

// liveMarks is the mark set while it still describes the text: nil once
// any edit has happened since it was set.
func (e *editor) liveMarks() []editorMark {
	if e.marksVer != e.version {
		return nil
	}
	return e.marks
}

// clearMarks drops the marks, and reports whether any were showing — Esc
// is spent on them only then.
func (e *editor) clearMarks() bool {
	had := len(e.liveMarks()) > 0
	e.marks = nil
	return had
}

// selectSpan selects the byte range [from, to), caret at its end, and asks
// the next draw to scroll it into view.
func (e *editor) selectSpan(from, to int) {
	e.anc, e.cur = e.posAt(from), e.posAt(to)
	e.sel = from < to
	e.goal = e.dispCol(e.cur)
}

// ApplyEdits replaces the edits' byte ranges with their text as ONE undo
// step — a rename's edits are one change to the user, and undoing it a use
// at a time would leave a query that names a table both ways. The edits
// must not overlap; they may come in any order. The caret keeps its place
// in the text around it: shifted by the edits before it, and at the start
// of an edit it sat inside.
func (e *editor) ApplyEdits(edits []sqlcomplete.Edit) {
	if len(edits) == 0 {
		return
	}
	edits = slices.Clone(edits)
	slices.SortFunc(edits, func(a, b sqlcomplete.Edit) int { return a.From - b.From })

	text, caret := e.Text(), e.Caret()
	var b strings.Builder
	at, newCaret := 0, caret
	for _, ed := range edits {
		b.WriteString(text[at:ed.From])
		b.WriteString(ed.Text)
		switch {
		case caret >= ed.To:
			newCaret += len(ed.Text) - (ed.To - ed.From)
		case caret > ed.From:
			// inside the renamed name: keep the offset into it, up to the
			// new name's length, so a caret mid-word stays mid-word
			newCaret = b.Len() - len(ed.Text) + min(caret-ed.From, len(ed.Text))
		}
		at = ed.To
	}
	b.WriteString(text[at:])

	e.lastKind = editOther // its own step, never merged into typing
	e.checkpoint(editOther)
	e.lastKind = editOther
	e.lines = splitLines(normalize(b.String(), e.single))
	e.cur, e.sel = e.posAt(newCaret), false
	e.goal = e.dispCol(e.cur)
}

// symbolKey handles the editor's symbol keys, reporting whether k was one.
// Shift+F12 also arrives as F24 from terminals that encode shifted
// function keys xterm's old way (F13–F24).
func (m *Model) symbolKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	switch k.String() {
	case "f12":
		return m.gotoDefinition(), true
	case "shift+f12", "f24":
		return m.showUsages(), true
	case "f2":
		return m.startRename(), true
	case "esc":
		return nil, m.editor.clearMarks()
	}
	return nil, false
}

// symbolAtCaret resolves the name under the editor's caret.
func (m *Model) symbolAtCaret() sqlcomplete.Symbol {
	return sqlcomplete.Resolve(m.editor.Text(), m.editor.Caret(), m.ws.Dialect())
}

// symbolWhat names a symbol for the log: "alias o", "CTE totals".
func symbolWhat(s sqlcomplete.Symbol) string {
	switch s.Kind {
	case sqlcomplete.SymCTE:
		return "CTE " + s.Name
	case sqlcomplete.SymTable:
		return "table " + s.Name
	case sqlcomplete.SymColumn:
		return "column " + s.Name
	}
	return "alias " + s.Name
}

// notOnSymbol is the one sentence for a caret on nothing resolvable — the
// resolver's own words, which dbc web's rename box uses too.
const notOnSymbol = sqlcomplete.NotOnSymbol

// gotoDefinition (F12, Ctrl+click) selects where the name under the caret
// is declared. Selecting it, rather than only moving the caret there, is
// what makes the jump visible in a terminal, where the caret is one cell;
// the next arrow key drops the selection as usual.
func (m *Model) gotoDefinition() tea.Cmd {
	sym := m.symbolAtCaret()
	if sym.Kind == "" {
		m.log(logWarn, "no definition here — F12 "+notOnSymbol)
		return nil
	}
	m.editor.selectSpan(sym.Def.From, sym.Def.To)
	m.drag.follow = true
	m.compl = nil
	if sym.Def == sym.At {
		m.logf(logInfo, "%s is declared here", symbolWhat(sym))
	} else {
		m.logf(logInfo, "%s is declared on line %d", symbolWhat(sym), m.editor.cur.row+1)
	}
	return nil
}

// showUsages (Shift+F12) marks every use of the name under the caret and
// opens the references list over them (usages.go), its cursor on the use
// the caret is in. Asked again on the same symbol while its marks still
// show — the list closed with Enter or Esc — it reopens the list one use
// further on, so pressing Shift+F12 repeatedly still steps through the uses
// as it did before there was a list. A name used only where it is declared
// gets the marks and the log line but no list: one row is nothing to pick.
func (m *Model) showUsages() tea.Cmd {
	sym := m.symbolAtCaret()
	if sym.Kind == "" {
		m.log(logWarn, "no uses to show here — Shift+F12 "+notOnSymbol)
		return nil
	}
	marks := make([]editorMark, len(sym.Uses))
	for i, u := range sym.Uses {
		marks[i] = editorMark{from: u.From, to: u.To, def: u == sym.Def}
	}
	if live := m.editor.liveMarks(); slices.Equal(live, marks) && len(marks) > 1 {
		m.openUses(symbolWhat(sym), marks, nextUse(marks, m.editor.Caret()))
		return nil
	}
	m.editor.setMarks(marks)
	lines := make([]string, 0, len(marks))
	for _, mk := range marks {
		n := itoa(m.editor.posAt(mk.from).row + 1)
		if len(lines) == 0 || lines[len(lines)-1] != n {
			lines = append(lines, n)
		}
	}
	if len(marks) < 2 {
		m.logf(logInfo, "%s: %s in this statement (line %s) — Esc clears the mark",
			symbolWhat(sym), plural(len(marks), "use"), strings.Join(lines, ", "))
		return nil
	}
	m.logf(logInfo, "%s: %s in this statement (line %s) — the list steps through them, Esc in the editor clears the marks",
		symbolWhat(sym), plural(len(marks), "use"), strings.Join(lines, ", "))
	m.openUses(symbolWhat(sym), marks, useAt(marks, m.editor.Caret()))
	return nil
}

// useAt is the index of the mark the caret is in or touching — the one
// Shift+F12 was pressed on — else the first.
func useAt(marks []editorMark, caret int) int {
	for i, mk := range marks {
		if caret >= mk.from && caret <= mk.to {
			return i
		}
	}
	return 0
}

// nextUse is the index of the first mark that starts after the caret,
// wrapping round to the first.
func nextUse(marks []editorMark, caret int) int {
	for i, mk := range marks {
		if mk.from > caret {
			return i
		}
	}
	return 0
}

// startRename (F2) opens the rename prompt on the name under the caret, or
// says why there is none: nothing resolvable, or a table, whose name is the
// database's and not the query's to change.
func (m *Model) startRename() tea.Cmd {
	sym := m.symbolAtCaret()
	switch {
	case sym.Kind == "":
		m.log(logWarn, "nothing to rename here — rename "+notOnSymbol)
		return nil
	case sym.Fixed != "":
		m.log(logWarn, sym.Fixed)
		return nil
	}
	// The edits are worked out on Enter, from the editor's text then —
	// the text the prompt opened on, since a modal holds the keyboard and
	// paste. A refusal (the name is taken in the query, it is empty) keeps
	// the prompt open with the reason under the field (promptModal), so the
	// name can be fixed rather than retyped.
	caret := m.editor.Caret()
	m.compl = nil
	m.openPrompt("Rename "+symbolWhat(sym),
		"every use in the statement is renamed; quoted if the name needs it",
		"Rename", sym.Name, func(m *Model, text string) error {
			return m.applyRename(sym, caret, text)
		})
	return nil
}

// applyRename renames sym (found at caret) to name: one undoable edit of
// every use. The quoting is the resolver's, by the active connection's
// driver (workspace.Rename), as in dbc web: "Ord" on Postgres, `order` on
// MySQL. An error keeps the prompt open with it shown.
func (m *Model) applyRename(sym sqlcomplete.Symbol, caret int, name string) error {
	name = strings.TrimSpace(name)
	if name == sym.Name {
		return nil // nothing to change: closing is the answer
	}
	edits, err := m.ws.Rename(m.editor.Text(), caret, name)
	if err != nil {
		m.logf(logWarn, "rename: %s", err.Error())
		return err
	}
	m.editor.ApplyEdits(edits)
	m.focus = focusEditor
	m.drag.follow = true
	m.logf(logOk, "renamed %s to %s — %s · ^Z undoes it", symbolWhat(sym), edits[0].Text, plural(len(edits), "place"))
	return nil
}

// symbolMenuItems are the editor menu's rows for the name under the caret
// (the right-click has already put the caret where it was clicked). Each is
// offered with the reason it would do nothing, as the rest of that menu is.
func (m *Model) symbolMenuItems() []menuItem {
	sym := m.symbolAtCaret()
	why, renameWhy := "", ""
	if sym.Kind == "" {
		why = "not on a table alias, a CTE name, or a column the query names itself"
		renameWhy = why
	} else if sym.Fixed != "" {
		// the short form of sym.Fixed, which is a sentence too long for a
		// menu row
		what := "a table"
		if sym.Kind == sqlcomplete.SymColumn {
			what = "a table's column"
		}
		renameWhy = fmt.Sprintf("%s is %s — give it an alias and rename that", sym.Name, what)
	}
	return []menuItem{
		heading(""),
		{label: "Go to definition", key: menuKeyOf("definition"), why: why, act: func(m *Model) tea.Cmd { return m.gotoDefinition() }},
		{label: "Show usages", key: menuKeyOf("usages"), why: why, act: func(m *Model) tea.Cmd { return m.showUsages() }},
		{label: "Rename…", key: menuKeyOf("rename"), why: renameWhy, act: func(m *Model) tea.Cmd { return m.startRename() }},
	}
}
