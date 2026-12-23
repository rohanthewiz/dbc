package e2e

import (
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// panesByKey: F6 goes round the panes, ringed where it lands, and / finds in
// the grid, in rows the page has not fetched (N-362).
func panesByKey(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	waitConnected(t, p, "lite")
	before := gridSeq(t, p)
	eval(t, p, `() => dbc.editor.setText("WITH RECURSIVE n(v) AS (SELECT 1 UNION ALL SELECT v + 1 FROM n WHERE v < 900) SELECT v, CASE WHEN v IN (5, 700) THEN 'Needle ' || v ELSE 'hay' END AS t FROM n")`)
	p.MustElement("#run").MustClick()
	waitResult(t, p, before, "v", "t")

	// ── F6 ──────────────────────────────────────────────────────────────
	at := func(want string) {
		t.Helper()
		waitFor(t, p, "the keyboard in the "+want, `(w) => {
		  const box = { sidebar: "#sidebar", editor: "#editor-wrap", results: "#results", log: "#log" }[w];
		  const b = document.querySelector(box), ring = document.querySelectorAll(".ringed");
		  return b.contains(document.activeElement) && ring.length === 1 && (ring[0] === b || ring[0].contains(b)); }`, want)
	}
	f6 := func(shift bool) {
		if shift {
			p.KeyActions().Press(input.ShiftLeft).Type(input.F6).MustDo()
			return
		}
		p.Keyboard.MustType(input.F6)
	}
	eval(t, p, `() => dbc.editor.focus()`)
	for _, want := range []string{"results", "log", "sidebar", "editor"} { // from inside Monaco too
		f6(false)
		at(want)
		if want == "log" {
			shot(t, p, "panes-log")
		}
	}
	for _, want := range []string{"sidebar", "log", "results"} {
		f6(true)
		at(want)
	}
	p.Keyboard.MustType(input.ArrowDown)
	waitFor(t, p, "the ring gone at the next key", `() => !document.querySelector(".ringed")`)
	// the folded ones are passed over
	eval(t, p, `() => { dbc.cmd.toggleSidebar(); dbc.cmd.toggleLog(); dbc.grid.focus(); }`)
	f6(false)
	at("editor")
	f6(true)
	at("results")
	eval(t, p, `() => { dbc.cmd.toggleSidebar(); dbc.cmd.toggleLog(); dbc.grid.focus(); }`)

	// ── find ────────────────────────────────────────────────────────────
	on := func(want string) {
		t.Helper()
		waitFor(t, p, "the cursor on "+want, `(w) => { const c = document.querySelector("#grid .gc.cur"); return !!c && c.textContent === w; }`, want)
	}
	says := func(want string) {
		t.Helper()
		waitFor(t, p, "the find line saying "+want, `(w) => document.querySelector(".gfnote").textContent === w`, want)
	}
	p.Keyboard.MustType(input.Slash)
	waitFor(t, p, "the find line", `() => document.activeElement === document.querySelector(".gfind input")`)
	p.MustElement(".gfind input").MustInput("needle")
	on("Needle 5")
	p.Keyboard.MustType(input.Enter)
	on("Needle 700")
	shot(t, p, "panes-find")
	p.Keyboard.MustType(input.Enter)
	on("Needle 5")
	says("wrapped to the top")
	p.MustElement(".gfind input").MustSelectAllText().MustInput("r{x") // the pane's own keys are text here
	says("no match")
	on("Needle 5")
	p.MustElement(".gfind input").MustSelectAllText().MustInput("needle")
	says("")
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "the line closed, the keyboard in the grid", `() => document.querySelector(".gfind").hidden && document.activeElement.id === "grid"`)
	p.Keyboard.MustType(input.KeyN)
	on("Needle 700")
	p.KeyActions().Press(input.ShiftLeft).Type(input.KeyN).MustDo()
	on("Needle 5")

	// in a phone's window it is all in reach
	p.MustSetViewport(420, 800, 1, false)
	p.Keyboard.MustType(input.Slash)
	waitFor(t, p, "the find line in 420 px", `() => { const b = [...document.querySelectorAll(".gfind:not(.gfilter) button")]; return b.length === 3 && b.every((x) => { const r = x.getBoundingClientRect(); return r.width >= 24 && r.right <= innerWidth && r.bottom <= innerHeight; }); }`)
	p.Keyboard.MustType(input.Escape)
}
