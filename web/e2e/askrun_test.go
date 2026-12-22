package e2e

import (
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// askRun: a DELETE with no WHERE is put as a question, with Cancel focused,
// and runs only on the button that says so (N-356). It is run on a table of
// its own, inside the width of a phone and of a desk.
func askRun(t *testing.T, e *env, p *rod.Page) {
	waitConnected(t, p, "lite")
	defer p.MustSetViewport(1400, 900, 1, false)
	e.dbc(t, "lite", "DROP TABLE IF EXISTS ask_me; CREATE TABLE ask_me (a int); INSERT INTO ask_me VALUES (1), (2)")
	t.Cleanup(func() { e.dbc(t, "lite", "DROP TABLE IF EXISTS ask_me") })
	left := func(want string) {
		t.Helper()
		seq := gridSeq(t, p)
		eval(t, p, `() => dbc.editor.setText("SELECT count(*) AS left_n FROM ask_me")`)
		p.MustElement("#run").MustClick()
		waitResult(t, p, seq, "left_n")
		if got := evalStr(t, p, `() => document.querySelector("#grid .gb .gr .gc").textContent.trim()`); got != want {
			t.Fatalf("%s rows are left, want %s", got, want)
		}
	}
	ask := func() {
		t.Helper()
		eval(t, p, `() => dbc.editor.setText("DELETE FROM ask_me")`)
		p.MustElement("#run").MustClick()
		waitFor(t, p, "the question", `() => document.activeElement && document.activeElement.id === "ask-cancel"`)
	}
	for _, w := range []int{1400, 420} {
		p.MustSetViewport(w, 900, 1, false)
		ask()
		if got := evalStr(t, p, `() => document.querySelector(".modal").innerText`); !containsAll(got,
			"Run this on lite?", "DELETE with no WHERE", "DELETE FROM ask_me", "Run it", `confirm_writes is "risky"`) {
			t.Errorf("at %d px the question reads:\n%s", w, got)
		}
		shot(t, p, map[int]string{1400: "ask-1400", 420: "ask-420"}[w])
		p.Keyboard.MustType(input.Enter) // on Cancel
		waitFor(t, p, "the question gone", `() => !document.getElementById("ask-cancel")`)
	}
	p.MustSetViewport(1400, 900, 1, false)
	left("2")
	ask()
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "the question gone", `() => !document.getElementById("ask-cancel")`)
	left("2")
	ask()
	p.MustElement("#ask-run").MustClick()
	waitFor(t, p, "the delete done", `() => /— 2 affected/.test(document.getElementById("log").textContent)`)
	left("0")
}
