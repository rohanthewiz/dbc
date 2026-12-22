package e2e

import (
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// logFolds: the log folds to its header with the newest message in it: by
// its title, Alt+M or a click on the line, by itself in a short window, and
// an error opens it until a run succeeds (N-373).
func logFolds(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	waitConnected(t, p, "lite")
	size := func(w, h int) {
		t.Helper()
		p.MustSetViewport(w, h, 1, false)
		waitFor(t, p, "the page laid out", `(w, h) => innerWidth === w && innerHeight === h`, w, h)
	}
	is := func(what string, folded bool) {
		t.Helper()
		waitFor(t, p, what, `(folded) => {
		  const h = document.getElementById("logbox").getBoundingClientRect().height;
		  return (folded ? h < 30 : h > 60) && document.getElementById("log-fold").getAttribute("aria-expanded") === String(!folded); }`, folded)
	}
	run := func(sql, status string) {
		t.Helper()
		eval(t, p, `(sql) => { dbc.editor.setText(sql); dbc.cmd.run(false); }`, sql)
		waitFor(t, p, "the log's "+status, `(re) => new RegExp(re).test(dbc.logLast().text)`, status)
	}
	run("SELECT 1 AS one", "completed .* 1 row")
	is("open at first", false)
	clickSel(t, p, "#log-fold", proto.InputMouseButtonLeft)
	is("folded by its title", true)
	waitFor(t, p, "the newest message on the line", `() => /^\d\d:\d\d:\d\d.*completed on lite.*1 row$/.test(document.getElementById("log-last").textContent)`)
	run("SELECT 2 AS two UNION ALL SELECT 3", "2 rows")
	waitFor(t, p, "the next message on the line", `() => / 2 rows$/.test(document.getElementById("log-last").textContent)`)
	is("still folded", true)
	shot(t, p, "logfold-1400")
	waitFor(t, p, "the fold saved", `async () => ((await (await fetch("/api/v1/layout")).json()).data || {}).logFolded === "1"`)

	run("SELECT nope FROM cats", "no such column")
	is("opened by an error", false)
	run("SELECT nope2 FROM cats", "no such column: nope2")
	is("still open", false)
	run("SELECT 4 AS four", "completed .* 1 row")
	is("folded again by a run that succeeds", true)

	clickSel(t, p, "#log-last", proto.InputMouseButtonLeft)
	is("opened by a click on the line", false)
	if bad := evalStr(t, p, `() => { const l = document.getElementById("log"); return l.scrollHeight - l.scrollTop - l.clientHeight > 2 ? "not at its newest line" : ""; }`); bad != "" {
		t.Errorf("the log opened %s", bad)
	}

	// a short window starts folded, and keeps a choice of its own
	size(1400, 560)
	is("folded in a short window", true)
	size(420, 560)
	is("folded on a phone held sideways", true)
	shot(t, p, "logfold-420")
	if off := evalStr(t, p, `() => { const r = document.getElementById("log-last").getBoundingClientRect(); return r.right > innerWidth || r.width < 150 ? JSON.stringify(r) : ""; }`); off != "" {
		t.Errorf("the line at 420 px: %s", off)
	}
	chord(t, p, modAlt, "m", "KeyM", 77)
	is("opened by Alt+M", false)
	size(1400, 900)
	is("open in the tall one, as it was left", false)
	size(1400, 560)
	is("and in the short one", false)
	chord(t, p, modAlt, "m", "KeyM", 77)
	is("folded by Alt+M", true)
	size(1400, 900)
	is("open again", false)
}
