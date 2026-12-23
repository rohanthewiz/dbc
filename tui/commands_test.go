package tui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/workspace"
)

// palette opens F1, types q, and returns the dialog.
func palette(t *testing.T, m *Model, q string) *helpModal {
	t.Helper()
	key(t, m, "f1")
	typeText(t, m, q)
	h, ok := m.modal.(*helpModal)
	if !ok {
		t.Fatalf("F1 opened %T", m.modal)
	}
	return h
}

// Type a few letters, press Enter, it runs: a pane's command from another
// pane, a table, a connection, a script (N-358).
func TestPaletteRuns(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "nightly_totals.go"), []byte("// Adds up the day.\npackage main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := newTestModelCfg(t, func(c *config.Config) { c.ScriptsDir = dir })

	// before there is a result, it says what is missing and stays
	h := palette(t, m, "transp")
	if h.found[0].id != "transpose" || !strings.Contains(frame(m).Text(), "no result yet") {
		t.Fatalf("transp finds %+v:\n%s", h.found, frame(m).Text())
	}
	key(t, m, "enter")
	if m.modal == nil || !strings.Contains(m.status, "no result yet") {
		t.Errorf("a command that cannot run: modal %T, status %q", m.modal, m.status)
	}
	key(t, m, "esc")
	key(t, m, "esc")

	palette(t, m, "cats") // the table
	key(t, m, "enter")
	if r := m.ws.LastResult(); r == nil || len(r.Rows) == 0 || m.focus != focusGrid {
		t.Fatalf("the table's rows are not on screen: %+v", r)
	}
	m.focus = focusEditor
	palette(t, m, "transp")
	key(t, m, "enter")
	if m.modal != nil || !m.grid.flip {
		t.Errorf("transp, Enter from the editor: modal %T, transposed %v", m.modal, m.grid.flip)
	}

	h = palette(t, m, m.ws.Active())
	if h.found[0].why != "this tab is on it" {
		t.Errorf("the connection the tab is on: %+v", h.found[0])
	}
	key(t, m, "esc")
	key(t, m, "esc")

	palette(t, m, "nightly") // by a word in its name; shown, not run
	key(t, m, "enter")
	if sm, ok := m.modal.(*scriptsModal); !ok {
		t.Errorf("a script opened %T", m.modal)
	} else if it, _ := sm.lst.current(); !strings.Contains(it.label, "nightly_totals") {
		t.Errorf("the browser's cursor is on %q", it.label)
	}
}

// The arrows choose, a click runs, and the rows never run past the frame.
func TestPaletteChoice(t *testing.T) {
	m := newTestModel(t)
	h := palette(t, m, "tab")
	frame(m)
	if len(h.found) < 4 {
		t.Fatalf("tab finds %d things", len(h.found))
	}
	key(t, m, "down")
	key(t, m, "down")
	key(t, m, "up")
	if h.cur != 1 {
		t.Errorf("down, down, up is on row %d", h.cur)
	}
	for range 100 {
		key(t, m, "down")
		frame(m)
	}
	if h.cur != len(h.found)-1 || h.top > len(h.lines) {
		t.Errorf("the end is row %d of %d, top %d of %d", h.cur, len(h.found), h.top, len(h.lines))
	}
	key(t, m, "home")
	x, y := findText(t, frame(m), "New query tab")
	click(t, m, x, y)
	if m.modal != nil || len(m.tabs) != 2 {
		t.Errorf("a click on New query tab: modal %T, %d tabs", m.modal, len(m.tabs))
	}
}

// Every command of the table's does something here: one nobody carries out,
// or whose key its pane does not answer, leaves the screen as it was.
func TestEveryCommandWorks(t *testing.T) {
	// what cannot show in one step on the demo, and why
	quiet := map[string]string{
		"agents": "only inside Cats", "quit": "ends the program", "run-all": "as run",
		"connections": "only moves the focus", "keys": "is the palette",
		"prev-set": "needs a script's results", "next-set": "needs a script's results",
		"database": "needs a server with several", "schema": "needs a server with several",
		"sec-routines": "SQLite has none", "ddl": "needs the cursor on a view",
		"fit-col": "the column fits already", "prev-result": "needs two result tabs", "next-result": "needs two result tabs",
		"plan-metric": "SQLite's plans have one",
		"erd-all":     "opens the picture in a viewer", "erd": "opens the picture in a viewer", "plan-browser": "opens the browser",
	}
	for _, c := range commands.Of(commands.TUI) {
		if quiet[c.ID] != "" {
			continue
		}
		t.Run(c.ID, func(t *testing.T) {
			m := newTestModelCfg(t, func(cfg *config.Config) {
				if slices.Contains(c.Needs, commands.NeedCut) {
					cfg.MaxRows = 2
				}
			})
			m.focus = focusEditor
			m.editor.SetText("SELECT id, name AS n FROM cats c WHERE c.age > 1")
			key(t, m, "ctrl+r")
			if slices.Contains(c.Needs, commands.NeedPlan) {
				key(t, m, "ctrl+x")
			}
			switch c.ID {
			case "commit", "rollback", "tx":
				openTx(t, m)
			case "close-tab":
				key(t, m, "alt+t")
			case "show-cols":
				m.hideColumns()
			case "go-ref":
				petsWithOwners(t, m)
				key(t, m, "right")
			case "error":
				m.editor.SetText("SELECT nope FROM cats")
				key(t, m, "ctrl+r")
				m.editor.cur = pos{}
			case "unfilter":
				m.grid.setFilter(workspace.Filter{Text: "leo"})
			case "show-plan":
				m.resTab = tabResults
			case "plan-tree":
				m.planv.mode = planFlame
			case "definition", "usages", "rename":
				m.editor.SetText("SELECT c.id FROM cats c")
				m.editor.cur = pos{0, 7} // on c
			case "undo", "redo":
				m.editor.SetText("")
				typeText(t, m, "SELECT")
				if c.ID == "redo" {
					key(t, m, "ctrl+z")
				}
			}
			if c.In == commands.Tables {
				m.focus = focusTables
				m.cursorToFirstName()
			}
			before, log := frame(m).Text(), len(logText(m))
			if c.ID != "stop" { // which needs a run going, and says so without one
				if why := m.lacks(c); why != "" {
					t.Fatalf("cannot run: %s", why)
				}
			}
			drive(t, m, nil, m.perform(c))
			if frame(m).Text() == before && len(logText(m)) == log {
				t.Errorf("%s (%s) changed nothing:\n%s", c.Name, commands.Keys(commands.TUI, c.ID), before)
			}
		})
	}
}

// And the other way: every key the panes' switches answer is a command of
// the table's, or moves about in the pane. A new key that is neither would
// be in no list, and nobody would find it.
func TestEveryKeyIsInTheTable(t *testing.T) {
	moves := strings.Fields(`up down left right home end pgup pgdown enter esc tab shift+tab space backspace
		k j h l g G J K * n N ctrl+home ctrl+end shift+up shift+down menu ctrl+c ctrl+n ctrl+p
		alt+1 alt+2 alt+3 alt+4 alt+5 alt+6 alt+7 alt+8 alt+9`)
	known := map[string]bool{}
	for _, c := range commands.Of(commands.TUI) {
		for _, ch := range c.Chords(commands.TUI) {
			known[ch] = true
		}
	}
	panes := []string{"key", "gridKey", "planKey", "resultTabKey", "logKeyPress", "findPaneKey", "connKey", "symbolKey"}
	seen := map[string]bool{}
	files, _ := filepath.Glob("*.go")
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || !slices.Contains(panes, fn.Name.Name) || !onModelOrPlan(fn) {
				continue
			}
			seen[fn.Name.Name] = true
			ast.Inspect(fn, func(n ast.Node) bool {
				cc, ok := n.(*ast.CaseClause)
				if !ok {
					return true
				}
				for _, e := range cc.List {
					if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if ch, _ := strconv.Unquote(lit.Value); !known[ch] && !slices.Contains(moves, ch) {
							t.Errorf("%s: %s answers %q, which is no command's key (package commands)", name, fn.Name.Name, ch)
						}
					}
				}
				return true
			})
		}
	}
	for _, p := range panes {
		if !seen[p] {
			t.Errorf("no func %s any more: this test looks at nothing in its place", p)
		}
	}
}

// A menu row's key is a command's: an id the table does not have would show
// no key, and nothing would say so.
func TestMenuKeysAreCommands(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	n := 0
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(x ast.Node) bool {
			call, ok := x.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			fn, _ := call.Fun.(*ast.Ident)
			lit, _ := call.Args[0].(*ast.BasicLit)
			if fn != nil && lit != nil && fn.Name == "menuKeyOf" {
				n++
				if id, _ := strconv.Unquote(lit.Value); menuKeyOf(id) == "" {
					t.Errorf("%s: %q is no command with a key", name, id)
				}
			}
			return true
		})
	}
	if n < 50 {
		t.Errorf("only %d menu rows take their key from the table", n)
	}
}

// onModelOrPlan reports whether fn is a method of the model or the plan
// view: the modals' own key methods answer keys the list gives by hand.
func onModelOrPlan(fn *ast.FuncDecl) bool {
	star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	id, ok := star.X.(*ast.Ident)
	return ok && (id.Name == "Model" || id.Name == "planView")
}

// Every key fits its column, beside which the descriptions line up.
func TestKeysFitTheirColumn(t *testing.T) {
	for _, s := range commands.KeyList(commands.TUI) {
		for _, r := range s.Rows {
			if width(r.Keys) > keyColW-1 {
				t.Errorf("%q is %d wide, over the column's %d", r.Keys, width(r.Keys), keyColW-1)
			}
		}
	}
}
