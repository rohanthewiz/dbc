package e2e

import (
	"fmt"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// askValues: a statement with parameters puts a form with a box for each, runs
// with what is typed in it, and has that filled in the next time (N-371).
func askValues(t *testing.T, e *env, p *rod.Page) {
	waitConnected(t, p, "lite")
	defer p.MustSetViewport(1400, 900, 1, false)
	eval(t, p, `() => dbc.clearLog()`)
	const boxes = `[...document.querySelectorAll(".askvalues input")]`
	open := func(do func()) {
		t.Helper()
		do()
		waitFor(t, p, "the form", `() => `+boxes+`.includes(document.activeElement)`)
	}
	run := func() { p.MustElement("#run").MustClick() }
	cell := func() string {
		return evalStr(t, p, `() => [...document.querySelectorAll("#grid .gb .gr .gc")].map((c) => c.textContent.trim()).join("|")`)
	}
	for i, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		// names of its own at each width, or the last one's values are there
		eval(t, p, fmt.Sprintf(`() => dbc.editor.setText("SELECT :word%[1]d AS w, :n%[1]d + 1 AS n, :word%[1]d AS again")`, i))
		open(run)
		if got := evalStr(t, p, `() => document.querySelector(".modal").innerText`); !containsAll(got,
			"Values for the statement", fmt.Sprintf(":word%d", i), fmt.Sprintf(":n%d", i), "NULL is null", "Run", "Cancel") {
			t.Errorf("at %d px the form reads:\n%s", w, got)
		}
		if n := evalNum(t, p, `() => `+boxes+`.length`); n != 2 {
			t.Errorf("%v boxes for two names", n)
		}
		// every control in the window
		if !p.MustEval(`() => [...document.querySelectorAll(".modal input, .modal button")].every((b) => {
			const r = b.getBoundingClientRect();
			return r.width > 0 && r.left >= 0 && r.right <= innerWidth && r.bottom <= innerHeight; })`).Bool() {
			t.Errorf("at %d px a control of the form is outside the window", w)
		}
		// Enter with one blank goes there, says so, and runs nothing
		p.MustInsertText("O'Brien")
		p.Keyboard.MustType(input.Enter)
		waitFor(t, p, "the blank one", `() => document.activeElement === `+boxes+`[1] && /needs a value/.test(document.getElementById("values-note").textContent)`)
		shot(t, p, fmt.Sprintf("values-%d", w))
		p.MustInsertText("41")
		seq := gridSeq(t, p)
		p.Keyboard.MustType(input.Enter)
		waitResult(t, p, seq, "again")
		if got := cell(); got != "O'Brien|42|O'Brien" {
			t.Errorf("at %d px the row is %q", w, got)
		}
	}
	p.MustSetViewport(1400, 900, 1, false)

	// again: they are there, the first selected, so that typing replaces it
	open(run)
	p.MustInsertText("Ann")
	seq := gridSeq(t, p)
	p.Keyboard.MustType(input.Enter)
	waitResult(t, p, seq, "again")
	if got := cell(); got != "Ann|42|Ann" {
		t.Errorf("with one changed: %q", got)
	}
	// a rerun of the tab is with the same, and asks nothing
	eval(t, p, `() => dbc.grid.focus()`)
	seq = gridSeq(t, p)
	p.Keyboard.MustType('r')
	waitResult(t, p, seq, "again")
	if got := cell(); got != "Ann|42|Ann" {
		t.Errorf("rerun: %q", got)
	}
	if got := evalStr(t, p, `() => document.getElementById("log").textContent`); !containsAll(got, ":word2 = Ann") {
		t.Errorf("the log has no values:\n%s", got)
	}

	// Esc runs nothing, and an explain asks as a run does
	open(run)
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "the form gone", `() => !document.querySelector(".askvalues") && document.getElementById("status").textContent.includes("not run")`)
	open(func() { eval(t, p, `() => { dbc.editor.focus(); dbc.cmd.explain(false); }`) })
	if got := evalStr(t, p, `() => document.getElementById("values-go").textContent`); got != "Explain" {
		t.Errorf("the explain's button is %q", got)
	}
	p.MustElement("#values-go").MustClick()
	waitFor(t, p, "the plan", `() => !document.getElementById("planpane") || !document.querySelector(".askvalues")`)
	waitFor(t, p, "the explain done", `() => /explain/.test(document.getElementById("log").textContent)`)

	// the next step's run is of a statement without any
	eval(t, p, `() => { dbc.editor.setText("SELECT 1 AS one"); dbc.clearLog(); }`)
}
