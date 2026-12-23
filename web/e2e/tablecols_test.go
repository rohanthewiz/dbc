package e2e

import (
	"strconv"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// sidebarColumns: a table of the sidebar opens to its columns, and a column's
// name goes to the editor (N-369).
func sidebarColumns(t *testing.T, e *env, p *rod.Page) {
	e.dbc(t, "lite", `CREATE TABLE side_owners (id INTEGER PRIMARY KEY, nick VARCHAR(20));
		CREATE TABLE side_pets (id INTEGER PRIMARY KEY, "group" INTEGER REFERENCES side_owners (id), a_name_too_long_for_the_sidebar_by_far TEXT)`)
	defer func() {
		eval(t, p, `() => { dbc.editor.setText(""); dbc.clearLog(); }`)
		e.dbc(t, "lite", "DROP TABLE side_pets; DROP TABLE side_owners")
		eval(t, p, `() => dbc.cmd.refresh()`)
		waitFor(t, p, "the tables gone", `() => !document.querySelector('#tables li[data-name="side_pets"]')`)
	}()
	eval(t, p, `() => dbc.cmd.refresh()`)
	waitFor(t, p, "the new tables", `() => !!document.querySelector('#tables li[data-name="side_pets"]')`)

	mark := `#tables li[data-name="side_pets"] .tw`
	// rows is what is under side_pets: "id PK integer|…"
	const rows = `() => [...document.querySelectorAll('#tables li.col[data-of="side_pets"]')].map((l) => [...l.children].map((c) => c.textContent).join(" ")).join("|")`
	const all = "id PK integer|group ↗ integer|a_name_too_long_for_the_sidebar_by_far text"
	is := func(what, want string) {
		t.Helper()
		waitFor(t, p, what, `(w) => (`+rows+`)() === w`, want)
	}
	clickAt(t, p, mark, proto.InputMouseButtonLeft)
	is("the columns", all)
	if s := evalStr(t, p, `() => document.querySelector('#tables li[data-name="side_pets"]').textContent`); s != "side_pets" {
		t.Errorf("the table's row reads %q", s)
	}
	clickAt(t, p, mark, proto.InputMouseButtonLeft)
	is("folded by its ▾", "")

	// by the keys, up and down the tree
	focused := func(what, want string) {
		t.Helper()
		waitFor(t, p, what, `(w) => { const a = document.activeElement; return [a.dataset.section, a.dataset.name, a.dataset.of && a.firstChild.textContent].find(Boolean) === w; }`, want)
	}
	for i, s := range []struct {
		key  input.Key
		want string
	}{{input.ArrowRight, "side_pets"}, {input.ArrowRight, "id"}, {input.ArrowDown, "group"}, {input.ArrowLeft, "side_pets"}, {input.ArrowLeft, "side_pets"},
		{input.ArrowLeft, "tables"}} {
		p.Keyboard.MustType(s.key)
		if i == 0 {
			is("open by →", all) // until then a second → has nowhere to go
		}
		focused("the arrows, at "+s.want, s.want)
	}
	is("folded by ←", "")

	// names, one after another
	clickAt(t, p, mark, proto.InputMouseButtonLeft)
	is("the columns again", all)
	eval(t, p, `() => dbc.editor.setText("SELECT ")`)
	eval(t, p, `() => { dbc.editor.focus(); dbc.editor.trigger("cursorBottom"); }`)
	p.Keyboard.MustType(input.End)
	col := func(n int) string {
		return `#tables li.col[data-of="side_pets"][data-i="` + strconv.Itoa(n) + `"]`
	}
	text := func(what, want string) {
		t.Helper()
		waitFor(t, p, what, `(w) => dbc.editor.text() === w`, want)
	}
	clickAt(t, p, col(0), proto.InputMouseButtonLeft)
	text("a click", "SELECT id")
	clickAt(t, p, col(1), proto.InputMouseButtonLeft)
	text("a second, quoted", `SELECT id, "group"`)
	if evalStr(t, p, `() => String(dbc.editor.hasFocus())`) != "true" {
		t.Error("after a click the keyboard is not in the editor")
	}
	p.MustInsertText(" FROM x ORDER BY ")
	eval(t, p, `(s) => document.querySelector(s).focus()`, col(0))
	p.Keyboard.MustType(input.Enter)
	text("Enter, after typing", `SELECT id, "group" FROM x ORDER BY id`)
	focused("the keyboard still in the list", "id")

	// the column's menu, and a find
	rightClick(t, p, col(1))
	menuPick(t, p, "Copy name")
	waitFor(t, p, "the name copied", `() => navigator.clipboard.readText().then((s) => s === '"group"')`)
	eval(t, p, `() => { const f = document.getElementById("table-find"); f.focus(); f.value = "side_p"; f.dispatchEvent(new Event("input")); }`)
	is("a find brings an open table's columns", all)
	eval(t, p, `() => { const f = document.getElementById("table-find"); f.value = "group"; f.dispatchEvent(new Event("input")); }`)
	waitFor(t, p, "and is of names of tables", `() => document.querySelector("#tables li.none").textContent.startsWith("no name matches")`)
	eval(t, p, `() => { const f = document.getElementById("table-find"); f.value = ""; f.dispatchEvent(new Event("input")); }`)
	is("the find cleared", all)

	// the looks: the name keeps its room before the type, in the drawer too
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if w == 420 {
			p.MustElement("#side-btn").MustClick()
			waitFor(t, p, "the drawer", `() => document.querySelector(".app").classList.contains("side-open")`)
		}
		if got := evalStr(t, p, `() => { const l = document.querySelector("#tables"), b = l.getBoundingClientRect();
		  const bad = [...l.querySelectorAll("li.col")].filter((c) => { const n = c.firstChild, r = c.getBoundingClientRect();
		    return r.right > b.right + 1 || c.dataset.i !== "2" && (n.scrollWidth > n.clientWidth || c.lastChild.scrollWidth > c.lastChild.clientWidth); });
		  return bad.map((c) => c.textContent).join(); }`); got != "" {
			t.Errorf("at %d px, cut or past the edge: %s", w, got)
		}
		shot(t, p, "side-columns-"+strconv.Itoa(w))
	}
	eval(t, p, `() => dbc.editor.setText("")`)
	clickAt(t, p, col(0), proto.InputMouseButtonLeft)
	clickAt(t, p, col(1), proto.InputMouseButtonLeft)
	text("two from the drawer, which stays", `id, "group"`)
	if evalStr(t, p, `() => String(document.querySelector(".app").classList.contains("side-open"))`) != "true" {
		t.Error("the drawer closed at the first column")
	}
	p.Keyboard.MustType(input.Escape)
	p.MustSetViewport(1400, 900, 1, false)

	// a run that changes the table, and a reload
	eval(t, p, `() => { dbc.editor.setText("ALTER TABLE side_pets ADD COLUMN shoe TEXT"); dbc.cmd.run(); }`)
	is("the new column", all+"|shoe text")
	p.MustReload()
	p.MustWaitLoad()
	waitConnected(t, p, "lite")
	is("after a reload", all+"|shoe text")
	clickAt(t, p, mark, proto.InputMouseButtonLeft)
	is("folded", "")
}
