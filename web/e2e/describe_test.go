package e2e

import (
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// columnsExplained is N-367: a type and the marks of its keys under each
// column's name, and the way from a foreign key's value to its row, in a result
// tab of its own.
func columnsExplained(t *testing.T, e *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	run := func(sql string, cols ...string) {
		t.Helper()
		before := gridSeq(t, p)
		eval(t, p, `(s) => dbc.editor.setText(s)`, sql)
		p.MustElement("#run").MustClick()
		waitResult(t, p, before, cols...)
	}
	e.dbc(t, "lite", `CREATE TABLE owners (id INTEGER PRIMARY KEY, nick TEXT); INSERT INTO owners VALUES (7, 'O''Hara');
	  CREATE TABLE pets (id INTEGER PRIMARY KEY, owner_id INTEGER REFERENCES owners (id), name VARCHAR(20)); INSERT INTO pets VALUES (1, 7, 'Tom'), (2, NULL, 'Kit')`)
	defer func() {
		eval(t, p, `() => dbc.clearLog()`)
		e.dbc(t, "lite", "PRAGMA busy_timeout = 3000; DROP TABLE pets; DROP TABLE owners")
		eval(t, p, `() => dbc.cmd.refresh()`)
	}()
	eval(t, p, `() => dbc.cmd.refresh()`) // the tables are new to this page
	waitFor(t, p, "the new tables", `() => !!document.querySelector('#tables li[data-name="pets"]')`)

	run("SELECT p.*, id + 1 AS nxt FROM pets p", "id", "owner_id", "name", "nxt")
	waitFor(t, p, "the types and the keys", `() => [...document.querySelectorAll("#grid .hc")].map((h) => (h.querySelector(".ht") || {}).textContent || "-").join() ===
	  "PK integer,↗ integer,varchar(20),-"`)
	if got := evalStr(t, p, `() => { // the rows start under the taller header, and none is lost at the end
	  const g = document.getElementById("grid"), h = g.querySelector(".gh"), first = g.querySelector(".gr");
	  const title = g.querySelectorAll(".hc")[1].title;
	  if (!title.startsWith("owner_id: integer, → owners.id")) return "the title: " + title;
	  const gap = first.getBoundingClientRect().top - h.getBoundingClientRect().bottom;
	  const cut = [...g.querySelectorAll(".ht")].filter((s) => s.scrollWidth > s.clientWidth).map((s) => s.textContent);
	  if (cut.length) return "cut off: " + cut;
	  return Math.abs(gap) < 1.5 ? "" : "the first row is " + gap + " px from the header";
	}`); got != "" {
		t.Error(got)
	}
	shot(t, p, "columns")

	// its rows and a column as SQL (N-366)
	copied := func(label, want string) {
		t.Helper()
		rightClick(t, p, "#grid .gb .gr:nth-child(1) .gc:nth-child(3)")
		waitFor(t, p, "the grid's menu", `() => !!document.querySelector(".menu")`)
		menuPick(t, p, label)
		waitFor(t, p, label+" on the clipboard", `(w) => navigator.clipboard.readText().then((s) => s === w)`, want)
	}
	copied("SQL IN (…) of owner_id", "IN (7)")
	waitFor(t, p, "what was copied, said", `() => document.body.textContent.includes("copied owner_id of the result (2 rows) as IN (…), 1 value, NULLs left out")`)
	copied("SQL INSERTs", "INSERT INTO pets (id, owner_id, name, nxt) VALUES (1, 7, 'Tom', 2);\nINSERT INTO pets (id, owner_id, name, nxt) VALUES (2, NULL, 'Kit', 3);\n")

	// by its key, and back
	at := gridSeq(t, p)
	clickSel(t, p, "#grid .gb .gr:nth-child(1) .gc:nth-child(3)", proto.InputMouseButtonLeft)
	p.Keyboard.MustType(input.KeyD)
	waitResult(t, p, at, "id", "nick")
	if got := evalStr(t, p, `() => document.querySelector("#grid .gc:nth-child(3)").textContent`); got != "O'Hara" {
		t.Errorf("followed to %q", got)
	}
	waitFor(t, p, "a tab named for the row", `() => [...document.querySelectorAll('[role="tab"][aria-selected="true"]')].some((b) => b.textContent.includes("owners 7"))`)
	p.Keyboard.MustType(input.Key('{'))
	waitFor(t, p, "the pets back", `(s) => dbc.grid.view().seq === s`, at)

	// the menu, on a phone's window: the row's name, and why there is none
	p.MustSetViewport(420, 900, 1, false)
	rightClick(t, p, "#grid .gb .gr:nth-child(1) .gc:nth-child(3)")
	waitFor(t, p, "the way to the owner", `() => [...document.querySelectorAll(".menu .mitem .ml")].some((b) => b.textContent === "Go to owners 7")`)
	shot(t, p, "columns-420")
	p.Keyboard.MustType(input.Escape)
	p.MustSetViewport(1400, 900, 1, false)
	eval(t, p, `() => dbc.grid.focus()`)
	p.Keyboard.MustType(input.ArrowDown, input.KeyD)
	waitFor(t, p, "why a NULL leads nowhere", `() => document.body.textContent.includes("owner_id is NULL here, so it points to no row")`)

	// turned on its side, each name has it beside it
	p.Keyboard.MustType(input.KeyT)
	waitFor(t, p, "the types in the gutter", `() => [...document.querySelectorAll("#grid .rn.fn[data-fn]")].map((h) => h.textContent).join() === "idPK integer,owner_id↗ integer,namevarchar(20),nxt"`)
	shot(t, p, "columns-flip")
	p.Keyboard.MustType(input.KeyT)

	// nothing typed: a header of one line, as it was
	run("SELECT 1 + 1 AS two", "two")
	if h := evalNum(t, p, `() => document.querySelector("#grid .gh").offsetHeight`); h > 24 {
		t.Errorf("a header with no types is %v px high", h)
	}
}
