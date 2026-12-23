package e2e

import (
	"strconv"
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// zoomedResults: z, or a double-click on the results bar, gives the results the
// whole column and gives it back (N-368). What a drag or the log's fold had set
// is as it was afterwards, and the statement and the cell being looked at stay
// in sight.
func zoomedResults(t *testing.T, _ *env, p *rod.Page) {
	defer eval(t, p, `() => { dbc.cmd.zoomResults(false); dbc.editor.setText(""); dbc.clearLog(); }`)
	before := gridSeq(t, p)
	// the caret goes to the end of the statement, 40 lines down
	eval(t, p, `(lines, s) => { dbc.editor.setText(lines); dbc.editor.appendStatement(s); }`, strings.Repeat("-- a line\n", 40),
		"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 300) SELECT i FROM n")
	eval(t, p, `() => dbc.cmd.run()`)
	waitResult(t, p, before, "i")
	eval(t, p, `() => dbc.grid.focus()`)

	// heights: editor, results, log ("0" when it is out of sight)
	const heights = `() => { const h = (id) => Math.round(document.getElementById(id).getBoundingClientRect().height);
	  return [h("editor-wrap"), h("results"), h("logbox") > 1 ? h("logbox") : 0].join(" "); }`
	was := evalStr(t, p, heights)
	is := func(what string, on bool) {
		t.Helper()
		waitFor(t, p, what, `(on) => document.querySelector(".app").classList.contains("zoomed") === on`, on)
		h := strings.Fields(evalStr(t, p, heights))
		if on && (h[0] != "60" || h[2] != "0") {
			t.Errorf("%s: editor, results, log are %v", what, h)
		}
		if got := strings.Join(h, " "); !on && got != was {
			t.Errorf("%s: %s, and it was %s", what, got, was)
		}
	}
	// the cursor's cell is whole in the pane, and the caret's line in the editor
	inSight := func(what string) {
		t.Helper()
		waitFor(t, p, what+": the cell and the caret in sight", `() => { const inside = (a, b) => a && b && a.top >= b.top - 1 && a.bottom <= b.bottom + 1;
		  const box = (s) => { const e = document.querySelector(s); return e && e.getBoundingClientRect(); };
		  return inside(box("#grid .gc.cur"), box("#grid")) && inside(box("#monaco .cursor"), box("#editor-wrap")); }`)
	}

	for range 3 {
		p.Keyboard.MustType(input.PageDown)
	}
	p.Keyboard.MustType('z')
	is("z", true)
	inSight("z")
	waitFor(t, p, "the way back, said", `() => document.body.innerText.includes("z, or a double-click on their bar, goes back")`)
	shot(t, p, "zoom")
	p.Keyboard.MustType(input.PageDown) // the bottom of a tall pane, which the short one does not show
	p.Keyboard.MustType('z')
	is("z again", false)
	inSight("z again")

	// the bar, at each width; its tabs and buttons keep their own double-click
	bar := func(sel string) {
		t.Helper()
		box := p.MustElement(sel).MustShape().Box()
		p.Mouse.MustMoveTo(box.X+box.Width/2, box.Y+box.Height/2)
		if err := p.Mouse.Click(proto.InputMouseButtonLeft, 2); err != nil {
			t.Fatal(err)
		}
	}
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		was = evalStr(t, p, heights)
		at := " at " + strconv.Itoa(w) + " px"
		bar("#grid-info")
		is("a double-click on the bar"+at, true)
		if s := evalStr(t, p, `() => String(getSelection())`); s != "" {
			t.Errorf("the double-click selected %q%s", s, at)
		}
		shot(t, p, "zoom-"+strconv.Itoa(w))
		bar("#grid-info")
		is("and again"+at, false)
	}
	p.MustSetViewport(1400, 900, 1, false)
	was = evalStr(t, p, heights)
	bar(`[role="tab"][aria-selected="true"].rt`)
	waitFor(t, p, "the tab's own double-click, its rename", `() => !!document.querySelector("dialog[open] input, #rstrip input")`)
	p.Keyboard.MustType(input.Escape)
	is("a double-click on a tab", false)

	// F6 passes the log over; asked for, the log is back
	eval(t, p, `() => { dbc.grid.focus(); }`)
	p.Keyboard.MustType('z')
	is("z before F6", true)
	p.Keyboard.MustType(input.F6)
	if in := evalStr(t, p, `() => String(document.getElementById("logbox").contains(document.activeElement))`); in != "false" {
		t.Error("F6 went to the log, which is out of sight")
	}
	eval(t, p, `() => dbc.cmd.toggleLog()`)
	is("the log asked for", false)

	// a click on the bar under the editor saves no height, and a drag ends it
	eval(t, p, `() => { window.e2eSaved = []; window.e2ePut = dbc.putLayout; dbc.putLayout = (l) => { e2eSaved.push(l); return Promise.resolve(); }; dbc.cmd.zoomResults(true); }`)
	defer eval(t, p, `() => { if (window.e2ePut) dbc.putLayout = e2ePut; document.getElementById("splitter").dispatchEvent(new MouseEvent("dblclick")); }`)
	sp := p.MustElement("#splitter").MustShape().Box()
	p.Mouse.MustMoveTo(sp.X+200, sp.Y+sp.Height/2)
	p.Mouse.MustDown("left")
	p.Mouse.MustUp("left")
	is("a click on the bar under the editor", true)
	if n := evalNum(t, p, `() => e2eSaved.length`); n != 0 {
		t.Errorf("the click saved a height: %s", evalStr(t, p, `() => JSON.stringify(e2eSaved)`))
	}
	p.Mouse.MustDown("left")
	p.Mouse.MustMoveTo(sp.X+200, sp.Y+140)
	p.Mouse.MustUp("left")
	waitFor(t, p, "a drag ends it, with the bar under the pointer", `(y) => !document.querySelector(".app").classList.contains("zoomed") &&
	  Math.abs(document.getElementById("splitter").getBoundingClientRect().top - y) < 6 && e2eSaved.length === 1`, sp.Y+140)
}
