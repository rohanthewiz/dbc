package e2e

import (
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// rangeTotals is N-365: the results bar says what a range's numbers come to, of
// rows the page has not loaded as well, and says it where a phone's window has
// room for it.
func rangeTotals(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	before := gridSeq(t, p)
	eval(t, p, `(s) => dbc.editor.setText(s)`,
		"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 900) SELECT 'cat ' || i AS cat, printf('%.2f', i / 10.0) AS price FROM n")
	p.MustElement("#run").MustClick()
	waitResult(t, p, before, "cat", "price")
	info := func(want string) {
		t.Helper()
		waitFor(t, p, "the bar saying "+want, `(w) => document.getElementById("grid-info").textContent === w`, want)
	}

	clickSel(t, p, "#grid .gb .gr:nth-child(1) .gc:nth-child(3)", proto.InputMouseButtonLeft)
	p.KeyActions().Press(input.ShiftLeft).Type(input.ArrowDown, input.ArrowDown).MustDo()
	info("3 cells · sum 0.60 · avg 0.20 · min 0.10 · max 0.30 · 900 rows")
	p.KeyActions().Press(input.ShiftLeft).Type(input.ArrowLeft).MustDo()
	info("6 cells · 3 numbers · sum 0.60 · avg 0.20 · min 0.10 · max 0.30 · 900 rows")
	shot(t, p, "totals")

	// the whole column, most of which was never loaded
	// (by key: a second click on the first cell this soon would inspect it)
	p.KeyActions().Press(input.ControlLeft).Type(input.Home).MustDo()
	p.Keyboard.MustType(input.ArrowRight)
	reqs(t, p)
	eval(t, p, `() => { for (let i = 0; i < 20; i++) document.getElementById("grid").dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowDown", shiftKey: true, bubbles: true })); }`)
	p.KeyActions().Press(input.ShiftLeft, input.ControlLeft).Type(input.End).MustDo()
	info("900 cells · sum 40,545.00 · avg 45.05 · min 0.10 · max 90.00 · 900 rows")
	asked := 0
	for _, r := range reqs(t, p) {
		if strings.Contains(r, "/totals") {
			asked++
		}
	}
	if asked == 0 || asked > 4 { // the first cell's row, perhaps one on the way, the last
		t.Errorf("21 steps of a range asked for its totals %d times", asked)
	}
	p.MustSetViewport(420, 900, 1, false)
	if got := evalStr(t, p, `() => { // where the text for the sum ends, against the line's end
	  const line = document.getElementById("grid-info"), r = document.createRange(), n = line.lastChild, at = n.textContent.indexOf(" · avg");
	  r.setStart(n, 0); r.setEnd(n, at);
	  return r.getBoundingClientRect().right <= line.getBoundingClientRect().right ? "" : "the sum is cut off: " + line.textContent;
	}`); got != "" {
		t.Error(got)
	}
	shot(t, p, "totals-420")
	p.MustSetViewport(1400, 900, 1, false)

	// names have none, and one cell says nothing
	p.KeyActions().Press(input.ControlLeft).Type(input.Home).MustDo()
	waitFor(t, p, "the top", `() => document.getElementById("grid").scrollTop === 0 && document.querySelector("#grid .gc.cur").textContent === "0.10"`)
	clickSel(t, p, "#grid .gb .gr:nth-child(2) .gc:nth-child(2)", proto.InputMouseButtonLeft)
	p.KeyActions().Press(input.ShiftLeft).Type(input.ArrowUp).MustDo()
	info("900 rows · 2×1 selected")
	p.Keyboard.MustType(input.Escape)
	info("900 rows")
}
