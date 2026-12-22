package e2e

import (
	"strconv"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// planHead: the Plan tab starts at the plan. Its header is one row, with the
// facts and the statement a press away, and the graph has most of the pane.
// The header once took 222 of its 336 px at 1440×900, and left the graph 68
// (N-375).
func planHead(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	waitConnected(t, p, "lite")
	const sql = "SELECT c.name, d.breed, count(*) AS n\nFROM cats c JOIN cats d ON c.breed = d.breed\nWHERE c.id > 0\nGROUP BY c.name, d.breed\nORDER BY n DESC"
	explain := func() {
		t.Helper()
		seq := evalStr(t, p, `() => { window.e2ePlan = document.querySelector("#plan header"); return ""; }`)
		eval(t, p, `(sql) => { dbc.editor.setText(sql); dbc.cmd.explain(false); }`, sql)
		waitFor(t, p, "the plan"+seq, `() => dbc.cmd.planOpen() && document.querySelector("#plan header") !== window.e2ePlan`)
	}
	explain()
	for w, most := range map[int]float64{1440: 36, 900: 36, 420: 66} {
		p.MustSetViewport(w, 900, 1, false)
		waitFor(t, p, "the page laid out", `(w) => innerWidth === w`, w)
		m := eval(t, p, `() => { const h = (s) => document.querySelector("#plan " + s).getBoundingClientRect();
		  const pane = document.getElementById("plan").getBoundingClientRect(), g = h('[data-p="graph"]');
		  const off = [...document.querySelectorAll("#plan header button")].filter((b) => b.getClientRects().length && b.getBoundingClientRect().right > innerWidth).length;
		  return [h("header").height, (Math.min(g.bottom, pane.bottom) - g.top) / pane.height, off]; }`).([]any)
		if head, share, off := m[0].(float64), m[1].(float64), m[2].(float64); head > most || share < 0.55 || off > 0 {
			t.Errorf("at %d px the header is %v px high (want at most %v), the graph has %.0f%% of the pane, %v buttons are off the edge", w, head, most, share*100, off)
		}
		shot(t, p, "planhead-"+strconv.Itoa(w))
	}
	p.MustSetViewport(1440, 900, 1, false)

	// the rest, a press away, and as it was left for the next plan
	shown := `() => { const f = (s) => document.querySelector("#plan " + s).getClientRects().length > 0;
	  return [f('[data-p="facts"]'), f('[data-p="stmt"]'), document.querySelector('#plan [data-p="factsBtn"]').getAttribute("aria-expanded")].join("|"); }`
	if got := evalStr(t, p, shown); got != "false|false|false" {
		t.Errorf("at first the facts, the statement and the button are %s", got)
	}
	clickSel(t, p, `#plan [data-p="factsBtn"]`, proto.InputMouseButtonLeft)
	if got := evalStr(t, p, shown); got != "true|true|true" {
		t.Errorf("after a press they are %s", got)
	}
	if got := evalStr(t, p, `() => document.querySelector("#plan header").innerText`); !containsAll(got, "engine sqlite", "connection lite", "EXPLAIN QUERY PLAN", "ORDER BY n DESC") {
		t.Errorf("the open header says:\n%s", got)
	}
	explain()
	if got := evalStr(t, p, shown); got != "true|true|true" {
		t.Errorf("in the next plan they are %s", got)
	}
	clickSel(t, p, `#plan [data-p="factsBtn"]`, proto.InputMouseButtonLeft)

	// the copies and the page, once buttons of their own
	clickSel(t, p, `#plan [data-act="save"]`, proto.InputMouseButtonLeft)
	waitFor(t, p, "the menu", `() => !!document.querySelector(".menu")`)
	if got := evalStr(t, p, `() => document.querySelector(".menu").innerText`); !containsAll(got, "Copy as text", "engine's own output", "Open as a page", "PDF", "Mermaid chart") {
		t.Errorf("the menu has:\n%s", got)
	}
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "the menu closed", `() => !document.querySelector(".menu")`)
	eval(t, p, `() => dbc.cmd.showResults()`)
}
