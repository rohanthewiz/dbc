package e2e

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// keysDialog: F1's list scrolls down and never to the side, and filters as
// you type (N-349).
func keysDialog(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	eval(t, p, `() => { if (document.activeElement) document.activeElement.blur(); }`)
	p.Keyboard.MustType(input.F1)
	waitFor(t, p, "the keys dialog, the filter ready", `() => document.activeElement === document.querySelector(".keysbox .hfilter")`)
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, `() => {
		  const l = document.querySelector(".keyhelp"), m = document.querySelector(".modal").getBoundingClientRect();
		  const over = [...l.querySelectorAll("dt, dd")].filter((x) => x.scrollWidth > x.clientWidth + 1).map((x) => x.textContent);
		  return l.scrollWidth <= l.clientWidth && l.scrollHeight > l.clientHeight * 2 && m.left >= 0 && m.right <= innerWidth && !over.length ? "" :
		    JSON.stringify([l.scrollWidth, l.clientWidth, l.scrollHeight, l.clientHeight, m.left, m.right, over]);
		}`); got != "" {
			t.Errorf("at %d px the list runs to the side, or does not scroll down: %s", w, got)
		}
		shot(t, p, fmt.Sprintf("keys-%d", w))
	}
	p.MustSetViewport(1400, 900, 1, false)

	p.Keyboard.MustType(input.PageDown)
	waitFor(t, p, "Page Down scrolls the list from the filter", `() => document.querySelector(".keyhelp").scrollTop > 100`)
	p.MustElement(".keysbox .hfilter").MustInput("TRANSPOSE")
	waitFor(t, p, "the rows that say transpose, under their headings", `() => {
	  const l = document.querySelector(".keyhelp"), dd = [...l.querySelectorAll("dl")].map((d) => d.textContent.toLowerCase());
	  return l.scrollTop === 0 && dd.length > 0 && l.querySelectorAll("dt").length < 6 && dd.every((x) => x.includes("transpose")) &&
	    [...l.querySelectorAll("h3")].some((h) => h.textContent === "Results grid");
	}`)
	p.MustElement(".keysbox .hfilter").MustInput("zzz")
	waitFor(t, p, "nothing matches, and it says so", `() => !document.querySelector(".keyhelp dt") && document.querySelector(".keysbox > .hint").textContent.includes("no key matches")`)
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "Esc clears the filter first", `() => document.querySelectorAll(".keyhelp dt").length > 80 && document.querySelector(".keysbox .hfilter").value === ""`)
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "Esc closes second", `() => !document.querySelector(".modal")`)
}

// sqlColours: the editor's SQL wears the page's palette in every dialect and
// both themes (N-351); and the small wordings of N-352.
func sqlColours(t *testing.T, _ *env, p *rod.Page) {
	defer eval(t, p, `() => { dbc.editor.setDriver("sqlite"); dbc.editor.setText(""); }`)
	eval(t, p, `() => dbc.editor.setText("SELECT count(*) FROM a JOIN b ON a.x = b.x WHERE a.n LIKE 'q' AND b.n IS NULL")`)
	theme := evalStr(t, p, `() => document.documentElement.dataset.theme || ""`)
	defer eval(t, p, `(th) => { document.documentElement.dataset.theme = th; dbc.editor.retheme(); }`, theme)
	for _, th := range []string{"light", "dark"} {
		eval(t, p, `(th) => { document.documentElement.dataset.theme = th; dbc.editor.retheme(); }`, th)
		for _, driver := range []string{"sqlite", "postgres", "mysql"} {
			eval(t, p, `(d) => dbc.editor.setDriver(d)`, driver)
			waitFor(t, p, th+" "+driver+": the page's colours", `() => {
			  const probe = document.createElement("i"); document.body.append(probe);
			  const v = (n) => { probe.style.color = "var(--" + n + ")"; return getComputedStyle(probe).color; };
			  const want = { SELECT: "accent", FROM: "accent", JOIN: "accent", LIKE: "accent", AND: "accent", IS: "accent", NULL: "accent",
			    count: "fg", "'q'": "warn", "=": "accent" };
			  const spans = [...document.querySelectorAll(".view-lines .view-line span span")];
			  const bold = (w) => { const s = spans.find((x) => x.textContent.trim() === w); return s && Number(getComputedStyle(s).fontWeight) >= 600; };
			  const bad = Object.entries(want).filter(([w, c]) => {
			    const s = spans.find((x) => x.textContent.trim() === w);
			    return !s || getComputedStyle(s).color !== v(c);
			  });
			  window.e2eBad = JSON.stringify(bad.map(([w]) => { const s = spans.find((x) => x.textContent.trim() === w); return [w, s && getComputedStyle(s).color]; }));
			  probe.remove();
			  return !bad.length && bold("JOIN") && bold("LIKE") && !bold("=");
			}`)
		}
	}
	shot(t, p, "sql-colours")

	// one row is a row, and a new tab says one thing in the log, not two
	eval(t, p, `() => { dbc.editor.setDriver("sqlite"); dbc.editor.setText("SELECT 1 AS solo"); }`)
	before := gridSeq(t, p)
	p.MustElement("#run").MustClick()
	waitResult(t, p, before, "solo")
	waitFor(t, p, "1 row", `() => /— 1 row$/.test(document.querySelector("#log").lastElementChild.textContent) && /^1 row in /.test(document.getElementById("status").textContent)`)
	logged := func() string { return evalStr(t, p, `() => document.querySelector("#log").innerText`) }
	had := strings.Count(logged(), "console:")
	eval(t, p, `() => dbc.cmd.newTab()`)
	waitConsole(t, p, "lite")
	if log := logged(); strings.Count(log, "console:") != had {
		t.Errorf("a new tab logged its console: %q", log)
	}
	eval(t, p, `() => dbc.cmd.closeTab()`)
}
