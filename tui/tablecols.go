package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/workspace"
)

// A table of the Tables pane opens to its columns (N-369): workspace.OpenTables'
// answer as rows of the pane's list.
//
//	▾ Tables          34      the section's fold
//	 ▸ customers    1.2k      a table's: → opens it, ← folds it, a click on ▸ does
//	 ▾ orders        88k      either
//	    id     PK integer
//	    placed  timestam…     the type gives way to the name
//	 ▸ payments       9k
//
// Enter or a click on a column puts its name in the editor. The rows are the
// list's, a column's holding a columnRow where a table's hold its name, so the
// cursor, the mouse and the wheel need nothing of their own; c, e and D on a
// column are its table's.

// columnRow is the data of a column's row.
type columnRow struct {
	table string // as the pane lists it
	workspace.TableCol
}

const (
	tableIndent  = 1 // a table's ▸, set in from its section's
	columnIndent = 2
)

// openedItems are the rows under an open table: its columns, or the note that
// says why there are none.
func openedItems(table string, cols workspace.TableCols) []listItem {
	var items []listItem
	for _, c := range cols.Cols {
		items = append(items, listItem{label: c.Name, sub: c.Beside, subCut: true, indent: columnIndent, data: columnRow{table, c}})
	}
	if len(items) == 0 && cols.Note != "" {
		items = append(items, listItem{label: "   " + cols.Note, head: true, data: columnRow{table: table}})
	}
	return items
}

// ofTable reports whether a row belongs to the table above it.
func ofTable(it listItem) bool {
	_, ok := it.data.(columnRow)
	return ok
}

// currentColumn is the column under the Tables pane's cursor.
func (m *Model) currentColumn() (columnRow, bool) {
	it, ok := m.tables.current()
	if !ok {
		return columnRow{}, false
	}
	c, ok := it.data.(columnRow)
	return c, ok
}

// tableOpen reports whether the table under the cursor, or of the column
// there, is open.
func (m *Model) tableOpen() bool {
	it, ok := m.tables.current()
	return ok && (ofTable(it) || it.mark == "▾")
}

// onTableMark reports whether x of the pane is on a table's ▸, or beside it: one
// cell is a small thing to hit, and the row's name begins after both.
func (m *Model) onTableMark(x int) bool {
	it, ok := m.tables.current()
	_, isTable := it.data.(string)
	return ok && isTable && x < m.tables.view.X+tableIndent+2
}

// openTable opens or folds a table, with the cursor on its row.
func (m *Model) openTable(name string, open bool) tea.Cmd {
	m.ws.OpenTable(name, open)
	m.fillTables()
	m.cursorToKey(name)
	return nil // what is to be read, openCols reads
}

// openRow is →: a folded table or section opens, and in one that is open the
// cursor goes on to the first row under it.
func (m *Model) openRow() tea.Cmd {
	if s, ok := m.currentSection(); ok {
		if !m.ws.SectionOpen(s) {
			return m.toggleSection(s)
		}
		m.stepInto(func(it listItem) bool { return !isSectionHeader(it) })
		return nil
	}
	if _, ok := m.currentColumn(); ok {
		return nil
	}
	name, ok := m.currentTable()
	switch {
	case !ok: // a routine: nothing is under it
	case m.tableOpen():
		m.stepInto(ofTable)
	default:
		return m.openTable(name, true)
	}
	return nil
}

// stepInto moves the cursor to the next row if it is one under the cursor's,
// which there is none of while a table's columns are read.
func (m *Model) stepInto(under func(listItem) bool) {
	if i := m.tables.cur + 1; i < len(m.tables.items) && !m.tables.items[i].head && under(m.tables.items[i]) {
		m.tables.move(1)
	}
}

// foldRow is ←: from a column to its table, then the table folds, then the
// cursor goes to the section's header, and that folds.
func (m *Model) foldRow() tea.Cmd {
	if s, ok := m.currentSection(); ok {
		if m.ws.SectionOpen(s) {
			return m.toggleSection(s)
		}
		return nil
	}
	if c, ok := m.currentColumn(); ok {
		m.cursorToKey(c.table)
		return nil
	}
	if name, ok := m.currentTable(); ok && m.tableOpen() {
		return m.openTable(name, false)
	}
	for i := m.tables.cur; i >= 0; i-- {
		if i < len(m.tables.items) && isSectionHeader(m.tables.items[i]) {
			m.tables.cur = i
			m.tables.ensureVisible()
			break
		}
	}
	return nil
}

// openCols reads the columns of the open tables where the list does not have
// them yet, or has them from before the schema changed, and draws the list once
// they are here. Like describe, whose read it shares, it is called after every
// message, and a read that failed is not repeated: the list then has a note.
func (m *Model) openCols() tea.Cmd {
	if !m.tables.colsLater {
		return nil
	}
	if _, ready := m.ws.OpenTables(); ready {
		m.relistTables()
		return nil
	}
	if m.describing {
		return nil
	}
	m.describing = true
	ws := m.ws
	return func() tea.Msg {
		_ = ws.LoadCompletions(context.Background())
		return describedMsg{}
	}
}

// colInsert is where a column's name was put last: the editor, its text's
// version and the caret after it.
type colInsert struct {
	ed  *editor
	ver int
	at  pos
}

// insertColumn puts a column's name at the editor's caret, quoted where SQL
// needs it. One right after another, with nothing typed or moved in between,
// makes a list: "id, name, placed". After a click the keyboard goes to the
// editor, where one goes on typing; Enter leaves it in the pane, for the next.
func (m *Model) insertColumn(c columnRow, clicked bool) tea.Cmd {
	ed, text := m.editor, c.Insert
	if !ed.sel && m.colIns == (colInsert{ed, ed.version, ed.cur}) {
		text = ", " + text
	}
	ed.Insert(text)
	m.colIns = colInsert{ed, ed.version, ed.cur}
	if clicked {
		m.focus = focusEditor
	}
	m.setStatus("inserted " + c.Insert + " — " + c.table + "." + c.Name + ": " + c.Words)
	return nil
}

// openTableItem is the table menu's row for its columns' fold.
func (m *Model) openTableItem(name, why string) menuItem {
	open := why == "" && m.tableOpen()
	it := menuItem{label: "Open its columns", key: "→", why: why, act: func(m *Model) tea.Cmd { return m.openTable(name, !open) }}
	if open {
		it.label, it.key = "Fold its columns", "←"
	}
	return it
}

// openColumnMenu is the right-click menu of a column's row.
func (m *Model) openColumnMenu(x, y int, c columnRow) {
	items := []menuItem{
		heading(c.table + "." + c.Name),
		{label: "Insert name at the caret", key: "Enter", act: func(m *Model) tea.Cmd { return m.insertColumn(c, true) }},
		{label: "Copy name", act: func(m *Model) tea.Cmd { return m.copyString(c.Insert, "the column name") }},
		heading(c.table),
		{label: "Preview rows", act: func(m *Model) tea.Cmd { m.cursorToKey(c.table); return m.tablePicked() }},
		{label: "Show columns", key: menuKeyOf("columns"), act: func(m *Model) tea.Cmd { return m.tableColumns() }},
		{label: "Diagram around it (ERD)", key: menuKeyOf("erd"), act: func(m *Model) tea.Cmd { return m.tableDiagram() }},
		{label: "Fold its columns", act: func(m *Model) tea.Cmd { return m.openTable(c.table, false) }},
	}
	m.openMenu(x, y, items)
}
