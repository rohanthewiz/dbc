package e2e

import (
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// restOfCut is N-363: "Get more" beside a cut result's notice. It fetches into
// the tab on screen, keeping the grid's sort, and downloads every row, which
// the browser saves as the server sends it. The control can be reached in a
// phone's window too.
func restOfCut(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	defer eval(t, p, `() => dbc.clearLog()`)
	before := gridSeq(t, p)
	eval(t, p, `(s) => dbc.editor.setText(s)`,
		"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 12000) SELECT i AS nr, 'row ' || i AS word FROM n")
	p.MustElement("#run").MustClick()
	waitResult(t, p, before, "nr")
	tabs := evalNum(t, p, `() => document.querySelectorAll("#rstrip .rt").length`)
	menu := func() string {
		return evalStr(t, p, `() => [...document.querySelectorAll(".menu .mhead, .menu .ml")].map((x) => x.textContent).join(" | ")`)
	}

	for _, w := range []int{1400, 900, 600, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, `() => {
		  const b = document.getElementById("rest-btn"), r = b.getBoundingClientRect();
		  if (b.hidden || !r.width) return "not shown";
		  if (r.left < 0 || r.right > innerWidth + 0.5) return "outside the window: " + JSON.stringify(r);
		  return document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2) === b ? "" : "covered";
		}`); got != "" {
			t.Errorf("Get more at %d px: %s", w, got)
		}
		p.MustElement("#rest-btn").MustClick()
		if got := menu(); !strings.Contains(got, "first 1,000 rows · more on the server | Fetch 10,000 rows | Fetch all rows, up to 500,000 | Export all rows to a file…") {
			t.Errorf("its menu at %d px: %s", w, got)
		}
		if w == 1400 || w == 420 {
			shot(t, p, map[int]string{1400: "rest-menu", 420: "rest-menu-420"}[w])
		}
		p.Keyboard.MustType(input.Escape)
		waitFor(t, p, "the menu closed", `() => !document.querySelector(".menu")`)
	}
	p.MustSetViewport(1400, 900, 1, false)

	// sorted, then fetched: the same tab, the same sort, ten times the rows
	p.MustElement("#grid .gh").MustClick()
	waitFor(t, p, "sorted", `() => /sorted by nr asc/.test(document.getElementById("grid-info").textContent)`)
	before = gridSeq(t, p)
	p.MustElement("#rest-btn").MustClick()
	menuPick(t, p, "Fetch 10,000 rows")
	if info := waitResult(t, p, before, "nr"); !strings.HasPrefix(info, "first 10,000 rows · more on the server · sorted by nr asc") {
		t.Errorf("after fetching more the bar says %q", info)
	}
	if n := evalNum(t, p, `() => document.querySelectorAll("#rstrip .rt").length`); n != tabs {
		t.Errorf("fetching more left %v result tabs, there were %v", n, tabs)
	}

	// every row to a file: past the 10,000, as the browser saves it
	eval(t, p, `() => dbc.clearLog()`)
	saved := p.Browser().MustWaitDownload()
	p.MustElement("#export-btn").MustClick()
	if got := menu(); !strings.Contains(got, "or run it again for every row, in the statement's own order, as | All rows as CSV | All rows as TSV | All rows as JSON") {
		t.Errorf("the export menu: %s", got)
	}
	shot(t, p, "rest-export")
	menuPick(t, p, "All rows as CSV")
	lines := strings.Split(strings.TrimSpace(string(saved())), "\n")
	if len(lines) != 12_001 || lines[0] != "nr,word" || lines[12_000] != "12000,row 12000" {
		t.Errorf("the file has %d lines, the last %q", len(lines), lines[len(lines)-1])
	}
	waitFor(t, p, "the export's line", `() => /exported 12000 rows as csv to \S+\.csv in /.test(document.getElementById("log").textContent)`)
	if seq := gridSeq(t, p); seq == before {
		t.Error("the grid lost its result")
	}

	// the palette's way to all of them, after which there is no more to get
	before = gridSeq(t, p)
	eval(t, p, `() => dbc.commands.perform(dbc.commands.get("fetch-all"))`)
	if info := waitResult(t, p, before, "nr"); !strings.HasPrefix(info, "12000 rows · sorted by nr") {
		t.Errorf("after fetching all the bar says %q", info)
	}
	if got := evalStr(t, p, `() => (document.getElementById("rest-btn").hidden ? "" : "shown ") + dbc.commands.lacks(dbc.commands.get("fetch-all"))`); got != "the result has every row" {
		t.Errorf("a whole result: %q", got)
	}
}
