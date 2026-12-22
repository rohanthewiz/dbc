package e2e

import (
	"strconv"
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// cutResult: a result cut at max_rows (1,000 by default) says so in the
// page, not only in the log and the status bar (N-346): in the results bar,
// in the warning colour and in view at narrow widths too; in the Export menu
// before a file is made; and in the log lines of the export and of a whole
// copy. A whole result, run after it, has none of it.
func cutResult(t *testing.T, _ *env, p *rod.Page) {
	run := func(limit string) string {
		t.Helper()
		before := gridSeq(t, p)
		eval(t, p, `(s) => dbc.editor.setText(s)`,
			"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < "+limit+") SELECT i AS big FROM n")
		p.MustElement("#run").MustClick()
		return waitResult(t, p, before, "big")
	}
	const notice = "first 1,000 rows · more on the server"
	if info := run("1500"); info != notice {
		t.Fatalf("results bar = %q, want %q", info, notice)
	}

	// a second, pinned tab beside it: the plain info line was left no room
	// at 900 px by two tabs, and at 420 by one
	p.MustElement("#grid").MustFocus()
	eval(t, p, `() => { window.__tabs = document.querySelectorAll("#rstrip .rt").length; }`)
	p.Keyboard.MustType(input.Key('P'))
	waitFor(t, p, "the tab pinned", `() => !!document.querySelector("#rstrip .rt.on .pin")`)
	if info := run("1600"); info != notice {
		t.Fatalf("results bar = %q, want %q", info, notice)
	}
	waitFor(t, p, "a tab more", `() => document.querySelectorAll("#rstrip .rt").length === window.__tabs + 1`)

	// drawn, and in the warning colour, whatever the window's width: the
	// notice must keep some room, where the ellipsis would leave nothing
	defer p.MustSetViewport(1400, 900, 1, false)
	for _, w := range []int{1400, 900, 600, 420} {
		p.MustSetViewport(w, 900, 1, false)
		got := evalStr(t, p, `() => {
		  const cut = document.querySelector("#grid-info .cut"), box = document.getElementById("grid-info").getBoundingClientRect();
		  const probe = document.createElement("span");
		  probe.style.color = "var(--warn)";
		  document.body.append(probe);
		  const same = getComputedStyle(cut).color === getComputedStyle(probe).color;
		  probe.remove();
		  if (!same) return "not in the warning colour";
		  // enough for "first 1,000 rows", inside the window
		  const need = cut.getBoundingClientRect().width * 16 / cut.textContent.length;
		  if (box.width < need || box.left < 0 || box.left + need > innerWidth) return "box " + JSON.stringify(box) + ", needs " + need;
		  return "";
		}`)
		if got != "" {
			t.Errorf("at %d px: %s", w, got)
		}
	}
	p.MustSetViewport(1400, 900, 1, false)

	// the line is a live region: a redraw that changes nothing must not
	// replace its nodes, or it is read out again
	if same, _ := eval(t, p, `async () => {
	  const n = document.querySelector("#grid-info .cut"), g = document.getElementById("grid");
	  g.scrollTop = 500;
	  await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
	  const same = n === document.querySelector("#grid-info .cut");
	  g.scrollTop = 0;
	  return same;
	}`).(bool); !same {
		t.Error("a scroll replaced the results bar's nodes")
	}

	lastLog := func(what, re string) string {
		t.Helper()
		waitFor(t, p, what, `(re) => [...document.querySelectorAll("#log > div")].some((d) => new RegExp(re).test(d.textContent))`, re)
		return evalStr(t, p, `(re) => [...document.querySelectorAll("#log > div")].filter((d) => new RegExp(re).test(d.textContent)).pop().textContent`, re)
	}

	// the export: said in the menu first, then of the file
	p.MustElement("#export-btn").MustClick()
	if head := p.MustElement(".menu .mhead.warn").MustText(); head != "▲ incomplete: the first 1,000 rows — more on the server" {
		t.Errorf("the export menu says %q", head)
	}
	menuPick(t, p, "CSV")
	if l := lastLog("the export's log line", "downloaded .*[.]csv"); !strings.Contains(l, "the result (incomplete: the first 1,000 rows) as CSV") {
		t.Errorf("the export logged %q", l)
	}

	// a whole copy
	p.MustElement("#copy-btn").MustClick()
	menuPick(t, p, "Markdown table")
	if l := lastLog("the copy's log line", "copied the result .* as Markdown"); !strings.Contains(l, "copied the result (incomplete: the first 1,000 rows) as Markdown") {
		t.Errorf("the copy logged %q", l)
	}

	// one row reads as one (export/cut.go's words, mirrored in core.js)
	if n := evalStr(t, p, `() => dbc.firstRows(1) + "|" + dbc.cutNote(1)`); n != "first row|incomplete: the first row" {
		t.Errorf("the page's words = %q", n)
	}

	// a whole result's line keeps its room too, and the bar its height while
	// cells are selected: the grid must not move under a drag (N-377)
	if info := run("900"); info != "900 rows" {
		t.Errorf("a whole result's bar = %q", info)
	}
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, `async () => {
		  const frame = () => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
		  const info = document.getElementById("grid-info"), bar = document.querySelector(".rbar"), g = document.getElementById("grid");
		  const key = (k, shiftKey) => g.dispatchEvent(new KeyboardEvent("keydown", { key: k, shiftKey: !!shiftKey, bubbles: true, cancelable: true }));
		  await frame();
		  const box = info.getBoundingClientRect(), h = bar.offsetHeight;
		  if (box.width < 100 || box.left < 0 || box.right > innerWidth) return "the line's box is " + JSON.stringify(box);
		  key("ArrowDown", true); key("ArrowDown", true);
		  await frame();
		  const sel = info.textContent, h2 = bar.offsetHeight;
		  key("Escape");
		  await frame();
		  return !/^900 rows · \d+×1 selected$/.test(sel) ? "a selection reads " + sel : h2 !== h ? "the bar went from " + h + " to " + h2 : "";
		}`); got != "" {
			t.Errorf("whole result at %d px: %s", w, got)
		}
		shot(t, p, "info-"+strconv.Itoa(w))
	}
	p.MustSetViewport(1400, 900, 1, false)

	// back to the one tab, unpinned, for the steps after this one
	p.MustElement("#grid").MustFocus()
	p.Keyboard.MustType(input.KeyX)
	waitFor(t, p, "the second tab closed", `() => document.querySelectorAll("#rstrip .rt").length === window.__tabs`)
	waitFor(t, p, "the pinned tab on screen", `() => !!document.querySelector("#rstrip .rt.on .pin") && !document.getElementById("grid").hidden`)
	p.MustElement("#grid").MustFocus()
	p.Keyboard.MustType(input.Key('P'))
	waitFor(t, p, "the tab unpinned", `() => !document.querySelector("#rstrip .rt.on .pin")`)

	// a whole result: a plain count, and a menu with no warning
	if info := run("1000"); info != "1000 rows" {
		t.Errorf("a whole result's bar = %q", info)
	}
	p.MustElement("#export-btn").MustClick()
	waitFor(t, p, "the export menu, without a warning",
		`() => !!document.querySelector(".menu") && !document.querySelector(".menu .mhead.warn") && !document.querySelector("#grid-info .cut")`)
	p.Keyboard.MustType(input.Escape)
}
