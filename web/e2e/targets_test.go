package e2e

import (
	"fmt"
	"testing"

	"github.com/go-rod/rod"
)

// targets: whatever can be clicked in the bars around the editor, the results
// and the log takes a click 24 px wide and 24 px tall (N-376). Asked of the
// page by its points and not by the boxes of the elements, since a target may
// reach over its bar's padding, and another may lie over it.
func targets(t *testing.T, e *env, p *rod.Page) {
	waitConnected(t, p, "lite")
	defer p.MustSetViewport(1400, 900, 1, false)
	eval(t, p, `() => dbc.cmd.newTab()`)
	waitFor(t, p, "a second tab", `() => document.querySelectorAll(".qtab").length > 1 && dbc.state.active === "lite"`)
	eval(t, p, `() => dbc.editor.setText("SELECT 1 AS a; SELECT 2 AS b; SELECT * FROM cats")`)
	runAll(t, p)
	waitFor(t, p, "three results", `() => document.querySelectorAll("#rstrip .rt").length === 3 && dbc.grid.hasResult()`)
	eval(t, p, `() => { dbc.editor.setText("SELECT nope"); dbc.cmd.run(false); }`)
	waitFor(t, p, "the note", `() => dbc.cmd.hasSpot()`)
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		p.MustWaitStable()
		for _, drawer := range []bool{false, true} {
			if drawer {
				if w > 700 {
					continue
				}
				eval(t, p, `() => dbc.cmd.showSidebar()`)
				p.MustWaitStable()
			}
			got := evalStr(t, p, `(drawer) => {
				const out = [], seen = [];
				for (const b of document.querySelectorAll("button, .rr, .x, label:has(input), [role=button]")) {
					if (b.closest(".monaco-editor, .modal") || (drawer && !b.closest(".sidebar"))) continue;
					const r = b.getBoundingClientRect(), x = r.x + r.width / 2, y = r.y + r.height / 2;
					if (!r.width || !r.height || r.right > innerWidth || getComputedStyle(b).visibility === "hidden") continue;
					const at = (dx, dy) => document.elementFromPoint(x + dx, y + dy);
					const mine = (dx, dy) => b.contains(at(dx, dy));
					// not in sight at all: scrolled out of its strip, or under the drawer
					if (!mine(0, 0)) continue;
					seen.push(b);
					// 11 and not 12: a point is rounded to a pixel, and boxes begin between two
					for (const [edge, dx, dy] of [["left", -11, 0], ["right", 11, 0], ["top", 0, -11], ["bottom", 0, 11]]) {
						if (mine(dx, dy)) continue;
						const o = at(dx, dy);
						out.push((b.id || b.className) + " " + b.textContent.trim().slice(0, 12) + " " + r.width.toFixed(1) + "x" + r.height.toFixed(1) +
							", whose " + edge + " is " + (o ? o.id || o.className || o.tagName : "nothing") + "'s");
					}
				}
				return (seen.length < 5 ? "only " + seen.length + " targets were found; " : "") + out.join("; ");
			}`, drawer)
			if got != "" {
				t.Errorf("at %d px (drawer %v) these are under 24×24: %s", w, drawer, got)
			}
		}
		shot(t, p, fmt.Sprintf("targets-%d", w))
		if w < 700 {
			eval(t, p, `() => dbc.editor.focus()`)
		}
	}
	p.MustSetViewport(1400, 900, 1, false)

	// the grid's rows: taller by the menu's row and the palette's command, the
	// row at the top still there, and so in the next page
	eval(t, p, `() => { dbc.editor.setText("WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 500) SELECT i AS tall FROM n"); }`)
	seq := gridSeq(t, p)
	p.MustElement("#run").MustClick()
	waitResult(t, p, seq, "tall")
	eval(t, p, `() => { document.getElementById("grid").scrollTop = 100 * 22; }`)
	waitFor(t, p, "row 101 at the top", `() => !!document.querySelector('#grid .gr[aria-rowindex="102"]')`)
	const top = `(() => { const g = document.getElementById("grid"), h = document.querySelector("#grid .gb .gr").offsetHeight; return h + " " + Math.round(g.scrollTop / h) + " " + document.querySelector("#grid .gb").offsetHeight / h; })()`
	rightClick(t, p, `#grid`)
	menuPick(t, p, "Comfortable rows")
	waitFor(t, p, "taller rows, the same at the top", `() => `+top+` === "28 100 500"`)
	waitFor(t, p, "those rows drawn", `() => !!document.querySelector('#grid .gr[aria-rowindex="106"]')`)
	// a click lands on the row that is drawn there
	if got := evalStr(t, p, `() => {
		const row = [...document.querySelectorAll("#grid .gb .gr")].find((r) => r.getAttribute("aria-rowindex") === "106"), r = row.querySelector(".gc").getBoundingClientRect();
		const at = { bubbles: true, clientX: r.x + 5, clientY: r.y + 25, button: 0 };
		row.querySelector(".gc").dispatchEvent(new PointerEvent("pointerdown", at)); document.dispatchEvent(new PointerEvent("pointerup", at));
		row.querySelector(".gc").dispatchEvent(new MouseEvent("mousedown", at)); document.dispatchEvent(new MouseEvent("mouseup", at));
		return String(dbc.grid.view().cur.row); }`); got != "104" {
		t.Errorf("a click low in row 105 went to row index %s", got)
	}
	shot(t, p, "rows-comfortable")
	p.MustReload()
	waitConnected(t, p, "lite")
	waitFor(t, p, "still so after a reload", `() => dbc.grid.comfortable()`)
	eval(t, p, `() => dbc.cmd.toggleRows()`)
	waitFor(t, p, "compact again", `() => !dbc.grid.comfortable()`)
	eval(t, p, `() => { dbc.cmd.closeTab(); dbc.clearLog(); }`)
}
