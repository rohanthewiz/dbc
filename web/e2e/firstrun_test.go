package e2e

import (
	"strconv"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// firstRun: with nothing ever run, the empty results pane offers ways to
// start, and the empty editor says what to do in it (N-361). The history of
// the suite's server has entries by now in a full run, so the ways are handed
// to the page as the server would; workspace/firstrun_test.go has when it does.
func firstRun(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	waitConnected(t, p, "lite")
	chord(t, p, modAlt, "t", "KeyT", 84) // a tab with no result
	waitFor(t, p, "a tab with no result", `() => document.getElementById("grid").hidden && !document.getElementById("grid-msg").hidden && dbc.state.active === "lite"`)
	// its console may hold what an earlier step left, and comes when it comes
	empty := func() {
		t.Helper()
		waitFor(t, p, "an empty editor that stays so", `() => { if (dbc.editor.text()) { dbc.editor.setText(""); window.e2eEmpty = 0; return false; } return (window.e2eEmpty = (window.e2eEmpty || 0) + 1) > 4; }`)
	}
	empty()
	waitFor(t, p, "the editor's prompt", `() => { const e = document.querySelector(".monaco-editor .editorPlaceholder"); return !!e && e.getClientRects().length > 0 && e.textContent.startsWith("Type SQL here"); }`)

	offer := func() {
		t.Helper()
		eval(t, p, `() => { const real = dbc.starters; if (!window.e2eStarters) window.e2eStarters = real;
		  const ways = [{ id: "sample", label: "Run a sample query", note: "on the demo's cats table", sql: "SELECT id, name FROM cats ORDER BY id" },
		    { id: "add-conn", label: "Add a connection…", note: "PostgreSQL, MySQL, SQLite or bytdb" },
		    { id: "docker", label: "Postgres in Docker…", note: "a database of your own, started for you" },
		    { id: "learn", label: "Learn SQL", note: "a course, with a shop to query" }];
		  dbc.starters = () => ways; dbc.grid.clear(); }`)
	}
	defer eval(t, p, `() => { dbc.starters = window.e2eStarters; dbc.grid.hint(); }`)
	offer()
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		waitFor(t, p, "the page laid out", `(w) => innerWidth === w`, w)
		if got := evalNum(t, p, `() => { const b = [...document.querySelectorAll(".starters button")], pane = document.querySelector(".results").getBoundingClientRect();
		  return b.filter((x) => { const r = x.getBoundingClientRect(); return r.width > 0 && r.right <= innerWidth && r.bottom <= pane.bottom; }).length; }`); got != 4 {
			t.Errorf("at %d px %v of the 4 ways to start are in sight", w, got)
		}
		shot(t, p, "firstrun-"+strconv.Itoa(w))
	}
	p.MustSetViewport(1400, 900, 1, false)

	clickSel(t, p, `.starters [data-start="add-conn"]`, proto.InputMouseButtonLeft)
	waitFor(t, p, "the connection form", `() => !!document.querySelector(".modal") && document.querySelector(".modal").innerText.includes("connection")`)
	eval(t, p, `() => dbc.modal.close()`)
	waitFor(t, p, "the form closed", `() => !document.querySelector(".modal")`)
	offer()
	empty()
	before := gridSeq(t, p)
	clickSel(t, p, `.starters [data-start="sample"]`, proto.InputMouseButtonLeft)
	waitResult(t, p, before, "id", "name")
	if got := evalStr(t, p, `() => dbc.editor.text()`); got != "SELECT id, name FROM cats ORDER BY id" {
		t.Errorf("the sample left %q in the editor", got)
	}
	chord(t, p, modAlt, "w", "KeyW", 87)
}
