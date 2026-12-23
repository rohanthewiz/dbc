package e2e

import (
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// filterRows is N-364: f narrows the rows as it is typed in, the menu keeps or
// drops a cell's value, and the line under the grid says so for as long as it
// lasts, in a phone's window too. Copies follow, a rerun keeps it, and Esc
// brings the others back around the cursor's row.
func filterRows(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	defer eval(t, p, `() => dbc.clearLog()`)
	const sql = "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 900) " +
		"SELECT i AS nr, CASE i % 3 WHEN 0 THEN 'Tabby' WHEN 1 THEN 'Siamese' ELSE NULL END AS breed, 'cat ' || i AS cat FROM n"
	run := func() {
		before := gridSeq(t, p)
		eval(t, p, `(s) => dbc.editor.setText(s)`, sql)
		p.MustElement("#run").MustClick()
		waitResult(t, p, before, "nr", "breed", "cat")
	}
	info := func(want string) {
		t.Helper()
		waitFor(t, p, "the bar saying "+want, `(w) => document.getElementById("grid-info").textContent.startsWith(w)`, want)
	}
	col := func(c int) string { // of the rows drawn
		return evalStr(t, p, `(c) => [...document.querySelectorAll("#grid .gb .gr")].map((r) => r.children[c + 1].textContent).join(" ")`, c)
	}
	run()
	eval(t, p, `() => dbc.grid.focus()`)

	// typed, one key at a time
	p.Keyboard.MustType(input.KeyF)
	for _, k := range "CAT 77" {
		p.Keyboard.MustType(input.Key(k))
	}
	info("11 of 900 rows") // 77, 770…779
	if got := evalStr(t, p, `() => document.activeElement.value`); got != "CAT 77" {
		t.Errorf("the line holds %q", got)
	}
	if got := col(0); got != "77 770 771 772 773 774 775 776 777 778 779" {
		t.Errorf("rows kept: %s", got)
	}
	shot(t, p, "filter-typed")

	// Enter keeps it, the keys are the rows' again, and a copy has only them
	p.Keyboard.MustType(input.Enter)
	eval(t, p, `() => dbc.clearLog()`)
	p.Keyboard.MustType(input.ArrowDown, input.ArrowDown)
	p.MustElement("#copy-btn").MustClick()
	menuPick(t, p, "CSV")
	waitFor(t, p, "the copy's line", `() => /copied the result \(11 of 900 rows, filtered\) as CSV/i.test(document.getElementById("log").textContent)`)

	// a cell's value, by the menu: with what was typed, then without it
	breed := `#grid .gb .gr:nth-child(3) .gc:nth-child(3)`
	if got := evalStr(t, p, `(s) => document.querySelector(s).textContent`, breed); got != "Tabby" { // 771
		t.Fatalf("the third row's breed is %q", got)
	}
	rightClick(t, p, breed)
	shot(t, p, "filter-menu")
	menuPick(t, p, "Only this value")
	info("3 of 900 rows") // 771, 774, 777
	run()
	info("900 rows") // another run of the editor's is another question
	if got := evalStr(t, p, `() => document.querySelector(".gfilter").hidden ? "" : "shown"`); got != "" {
		t.Error("the filter's line outlived its result")
	}

	// NULLs, and the opposite of a test in its place
	null := `#grid .gb .gr:nth-child(2) .gc:nth-child(3)`
	rightClick(t, p, null)
	menuPick(t, p, "Only this value")
	info("300 of 900 rows")
	if got := col(0); !strings.HasPrefix(got, "2 5 8 11 ") {
		t.Errorf("the NULLs: %.40s", got)
	}
	rightClick(t, p, null)
	menuPick(t, p, "Not this value")
	waitFor(t, p, "its opposite", `() => dbc.grid.view().filter.tests.length === 1 && document.querySelector(".gftests").textContent === "breed is not NULL"`)
	info("600 of 900 rows")

	// a sort, and a rerun, which keeps both
	clickSel(t, p, "#grid .gh .hc", proto.InputMouseButtonLeft)
	info("600 of 900 rows · sorted by nr asc")
	clickSel(t, p, "#grid .gh .hc", proto.InputMouseButtonLeft)
	info("600 of 900 rows · sorted by nr desc")
	before := gridSeq(t, p)
	eval(t, p, `() => dbc.grid.focus()`)
	p.Keyboard.MustType(input.KeyR)
	waitResult(t, p, before, "nr")
	info("600 of 900 rows · sorted by nr desc")
	if got := col(0); !strings.HasPrefix(got, "900 898 897 895 ") {
		t.Errorf("after the rerun: %.40s", got)
	}

	// hiding the column a text is found in looks again, and says there is none
	eval(t, p, `() => dbc.grid.focus()`)
	p.Keyboard.MustType(input.KeyF)
	p.Keyboard.MustType(input.KeyT, input.KeyA, input.KeyB, input.KeyB)
	info("300 of 900 rows")
	p.Keyboard.MustType(input.Enter)
	clickSel(t, p, `#grid .gb .gr:nth-child(4) .gc:nth-child(3)`, proto.InputMouseButtonLeft)
	p.Keyboard.MustType(input.Minus)
	info("0 of 900 rows")
	waitFor(t, p, "the empty grid saying why", `() => !!document.querySelector("#grid .gnone") && !!document.querySelector(".gfilter.miss")`)
	shot(t, p, "filter-none")
	eval(t, p, `() => document.getElementById("grid").dispatchEvent(new KeyboardEvent("keydown", { key: "+", bubbles: true }))`)
	info("300 of 900 rows")

	// the line and its ✕ in every window, whatever is on it
	for _, w := range []int{1400, 900, 600, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, `() => {
		  const bar = document.querySelector(".gfilter"), out = [];
		  for (const x of [bar.querySelector("input"), bar.querySelector("button")]) {
		    const r = x.getBoundingClientRect();
		    if (r.left < 0 || r.right > innerWidth + 0.5 || r.width < 24 || document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2) !== x) out.push(x.tagName + JSON.stringify(r));
		  }
		  return out.join(" ");
		}`); got != "" {
			t.Errorf("at %d px, out of reach: %s", w, got)
		}
		if w == 900 || w == 420 {
			shot(t, p, map[int]string{900: "filter-900", 420: "filter-420"}[w])
		}
	}
	p.MustSetViewport(1400, 900, 1, false)

	// Esc: every row, the cursor on the one it was on
	clickSel(t, p, `#grid .gb .gr:nth-child(4) .gc:nth-child(2)`, proto.InputMouseButtonLeft)
	onRow := func(nr string) {
		t.Helper()
		waitFor(t, p, "the cursor on row "+nr, `(nr) => { const c = document.querySelector("#grid .gc.cur"); return !!c && c.parentNode.children[1].textContent === nr; }`, nr)
	}
	onRow("891") // 900, 897, 894, …
	p.Keyboard.MustType(input.Escape)
	info("900 rows · sorted by nr desc")
	onRow("891")
	if got := evalStr(t, p, `() => document.querySelector(".gfilter").hidden ? "" : "shown"`); got != "" {
		t.Error("Esc left the filter's line")
	}
}
