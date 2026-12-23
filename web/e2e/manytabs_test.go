package e2e

import (
	"fmt"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// manyTabs: with more tabs than fit, the one on screen is always in view, +
// stays in reach at the right, and ▾ lists them all (N-350).
func manyTabs(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	home := evalStr(t, p, `() => dbc.state.tab.key`)
	if got := evalStr(t, p, `() => document.getElementById("qall").hidden ? "" : "shown"`); got != "" {
		t.Error("▾ is there while every tab is in sight")
	}
	mine := evalStr(t, p, `() => {
	  const had = new Set([...document.querySelectorAll("#qtabs .qtab")].map((b) => b.dataset.key));
	  for (let i = 0; i < 14; i++) dbc.cmd.newTab();
	  return JSON.stringify([...document.querySelectorAll("#qtabs .qtab")].map((b) => b.dataset.key).filter((k) => !had.has(k)));
	}`)
	defer func() {
		eval(t, p, `(mine) => { for (const k of JSON.parse(mine)) { const x = document.querySelector('#qtabs .qtab[data-key="' + k + '"] [data-close]'); if (x) x.click(); } }`, mine)
		clickAt(t, p, `#qtabs .qtab[data-key="`+home+`"]`, proto.InputMouseButtonLeft)
	}()
	// inView: the tab on screen is whole within the strip, and + and ▾ are
	// whole within the window, right of it
	const inView = `() => {
	  const r = (s) => document.querySelector(s).getBoundingClientRect();
	  const on = r("#qtabs .qtab.on"), strip = r("#qtabs"), plus = r("#qnew"), all = r("#qall");
	  document.body.dataset.e2eStrip = JSON.stringify({ on: [on.left, on.right], strip: [strip.left, strip.right], plus: [plus.left, plus.right], all: [all.left, all.right], win: innerWidth });
	  return on.width > 20 && on.left >= strip.left - 1 && on.right <= strip.right + 1 && plus.width > 8 && all.width > 8 &&
	    plus.left >= strip.right - 1 && all.right <= innerWidth && document.querySelector("#qtabs").scrollHeight <= document.querySelector("#qtabs").clientHeight;
	}`
	defer func() {
		if t.Failed() {
			t.Logf("the strip, last measured: %s", evalStr(t, p, `() => document.body.dataset.e2eStrip || ""`))
			shot(t, p, "tabs-failed")
		}
	}()
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		waitFor(t, p, fmt.Sprintf("%d px: the newest tab, + and ▾ in view", w), inView)
		// to the first tab by the list, which has them all
		p.MustElement("#qall").MustClick()
		waitFor(t, p, "every tab in the list", `() => document.querySelectorAll(".menu .mitem").length === document.querySelectorAll("#qtabs .qtab").length`)
		shot(t, p, fmt.Sprintf("tabs-%d", w))
		p.MustElement(".menu .mitem").MustClick()
		waitFor(t, p, fmt.Sprintf("%d px: the first tab on screen and in view", w), `() => document.querySelector("#qtabs .qtab").classList.contains("on") && (`+inView+`)()`)
		// and to the last
		eval(t, p, `() => { document.getElementById("qall").click(); [...document.querySelectorAll(".menu .mitem")].pop().click(); }`)
		waitFor(t, p, fmt.Sprintf("%d px: the last tab in view", w), inView)
		// nothing lies over the strip's lower half: an overlay scrollbar once
		// took the clicks meant for the tabs there (N-213)
		if got := evalStr(t, p, `() => [...document.querySelectorAll("#qtabs .qtab")].filter((b) => {
		  const r = b.getBoundingClientRect(), strip = document.getElementById("qtabs").getBoundingClientRect(), x = r.left + r.width / 2;
		  return x > strip.left && x < strip.right && [r.top + r.height / 2, r.bottom - 3].some((y) => !b.contains(document.elementFromPoint(x, y)));
		}).map((b) => b.textContent).join(", ")`); got != "" {
			t.Errorf("%d px: something lies over the lower half of the tabs %s", w, got)
		}
	}

	// a wheel over the strip scrolls it sideways
	if got := evalStr(t, p, `() => { const s = document.getElementById("qtabs"); s.scrollLeft = 0;
	  s.dispatchEvent(new WheelEvent("wheel", { deltaY: 60, bubbles: true, cancelable: true })); return String(s.scrollLeft); }`); got != "60" {
		t.Errorf("the wheel moved the strip to %s, want 60", got)
	}

	// a redraw that is not about the tab on screen leaves the strip where
	// the user scrolled it (a rename started and given up redraws it)
	if got := evalStr(t, p, `() => {
	  const s = document.getElementById("qtabs"), first = s.querySelector(".qtab");
	  s.scrollLeft = 0;
	  first.querySelector(".qt").dispatchEvent(new MouseEvent("dblclick", { bubbles: true }));
	  first.querySelector("input").dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
	  return (first.isConnected ? "not redrawn " : "") + s.scrollLeft;
	}`); got != "0" {
		t.Errorf("a redraw pulled the strip back: %s", got)
	}
}
