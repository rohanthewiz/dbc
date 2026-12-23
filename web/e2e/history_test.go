package e2e

import (
	"fmt"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// historyDialog: the statement under the cursor is there in full with how it
// ended, a failure is marked, a star keeps one and lists it, and Run again puts
// it in a result tab of its own (N-372).
func historyDialog(t *testing.T, e *env, p *rod.Page) {
	waitConnected(t, p, "lite")
	defer p.MustSetViewport(1400, 900, 1, false)
	eval(t, p, `() => dbc.clearLog()`)
	seq := gridSeq(t, p)
	eval(t, p, `() => dbc.editor.setText("SELECT name AS hist_one\n  FROM cats\n  WHERE name <> 'a literal long enough that the list has to cut the statement short somewhere'")`)
	p.MustElement("#run").MustClick()
	waitResult(t, p, seq, "hist_one")
	eval(t, p, `() => dbc.editor.setText("SELECT nope_hist FROM cats")`)
	p.MustElement("#run").MustClick()
	waitFor(t, p, "the failure", `() => /no such column: nope_hist/.test(document.getElementById("log").textContent)`)

	pane := `document.querySelector(".hpane").innerText`
	open := func() {
		t.Helper()
		eval(t, p, `() => dbc.cmd.history()`)
		waitFor(t, p, "the history", `() => !!document.querySelector(".hlist li.cur") && `+pane+` !== ""`)
	}
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		open()
		if got := evalStr(t, p, `() => `+pane); !containsAll(got, "✖ failed after", "no such column: nope_hist", "SELECT nope_hist FROM cats", "lite") {
			t.Errorf("at %d px the failed one reads:\n%s", w, got)
		}
		if got := evalStr(t, p, `() => document.querySelector(".hlist li.cur .hmark").textContent`); got != "✖" {
			t.Errorf("its mark is %q", got)
		}
		p.Keyboard.MustType(input.ArrowDown)
		if got := evalStr(t, p, `() => `+pane); !containsAll(got, "✓ ", " rows in", "short somewhere'") {
			t.Errorf("at %d px the first reads:\n%s", w, got)
		}
		if got := p.MustEval(`() => [...document.querySelectorAll(".modal button, .modal input, .hpane")].filter((b) => {
			const r = b.getBoundingClientRect();
			return !b.hidden && !(r.width > 0 && r.left >= 0 && r.right <= innerWidth && r.bottom <= innerHeight); }).map((b) => b.id || b.className).join()`).Str(); got != "" {
			t.Errorf("at %d px these are outside the window: %s", w, got)
		}
		shot(t, p, fmt.Sprintf("history-%d", w))
		p.Keyboard.MustType(input.Escape)
	}
	p.MustSetViewport(1400, 900, 1, false)

	// a star, by its key; then only the starred ones, and unstarred again
	open()
	p.Keyboard.MustType(input.ArrowDown)
	p.KeyActions().Press(input.ControlLeft).Type('s').MustDo()
	waitFor(t, p, "the star", `() => document.querySelector(".hlist li.cur .hstar").textContent === "★" && document.getElementById("h-star").textContent.includes("Unstar")`)
	p.KeyActions().Press(input.ShiftLeft).Type(input.Tab).MustDo()
	waitFor(t, p, "the starred alone", `() => document.querySelectorAll(".hlist li").length === 1 && /hist_one/.test(document.querySelector(".hlist li").textContent)`)
	p.MustElement("#h-star").MustClick()
	waitFor(t, p, "unstarred, and still there", `() => document.querySelector(".hlist li .hstar").textContent === ""`)
	p.MustElement("#h-stars").MustClick()
	waitFor(t, p, "all of them", `() => document.querySelectorAll(".hlist li").length > 1`)

	// found by how it ended
	p.MustElement(".hfilter").MustInput("nope_hist failed")
	waitFor(t, p, "the failed one", `() => document.querySelectorAll(".hlist li").length === 1 && /1 statement/.test(document.querySelector(".mfoot .hint").textContent)`)
	p.Keyboard.MustType(input.Escape)

	// again, beside what is there
	tabs := evalNum(t, p, `() => document.querySelectorAll("#rstrip button[data-rt]").length`)
	open()
	p.Keyboard.MustType(input.ArrowDown)
	seq = gridSeq(t, p)
	p.KeyActions().Press(input.ControlLeft).Type(input.Enter).MustDo()
	waitResult(t, p, seq, "hist_one")
	waitFor(t, p, "the dialog gone", `() => !document.querySelector(".hlist")`)
	if now := evalNum(t, p, `() => document.querySelectorAll("#rstrip button[data-rt]").length`); now != tabs+1 {
		t.Errorf("run again: %v tabs, were %v", now, tabs)
	}

	// one of another database: refused in the dialog, which stays
	clickAt(t, p, `#conns .conn-item[data-conn="lite2"]`, proto.InputMouseButtonLeft)
	waitConnected(t, p, "lite2")
	eval(t, p, `() => dbc.cmd.history()`)
	waitFor(t, p, "the history", `() => !!document.querySelector(".hlist li.cur")`)
	if evalStr(t, p, `() => document.getElementById("h-scope").textContent`)[:len("●")] == "●" {
		p.MustElement("#h-scope").MustClick()
	}
	p.MustElement(".hfilter").MustInput("hist_one")
	waitFor(t, p, "lite's statement alone", `() => { const r = [...document.querySelectorAll(".hlist li")]; return r.length > 0 && r.every((l) => /hist_one/.test(l.textContent)); }`)
	p.MustElement("#h-again").MustClick()
	waitFor(t, p, "why not", `() => /it ran on lite and this is lite2/.test(document.querySelector(".mfoot .hint").textContent)`)
	p.Keyboard.MustType(input.Escape)
	clickAt(t, p, `#conns .conn-item[data-conn="lite"]`, proto.InputMouseButtonLeft)
	waitConnected(t, p, "lite")
	eval(t, p, `() => { dbc.editor.setText("SELECT 1 AS one"); dbc.clearLog(); }`)
}
