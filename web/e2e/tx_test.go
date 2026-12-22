package e2e

import (
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// openTx: "transaction open" is in the topbar from a BEGIN to its Commit or
// Rollback and not after a write that committed by itself, and leaving the
// connection asks first only while something would be lost (N-357).
func openTx(t *testing.T, e *env, p *rod.Page) {
	waitConnected(t, p, "lite")
	defer p.MustSetViewport(1400, 900, 1, false)
	e.dbc(t, "lite", "DROP TABLE IF EXISTS tx_me; CREATE TABLE tx_me (a int)")
	t.Cleanup(func() { e.dbc(t, "lite", "DROP TABLE IF EXISTS tx_me") })
	run := func(sql, ends string) {
		t.Helper()
		eval(t, p, `(q) => dbc.editor.setText(q)`, sql)
		p.MustElement("#run").MustClick()
		waitFor(t, p, sql, `(re) => new RegExp(re).test(document.getElementById("log").lastElementChild.textContent) &&
			document.getElementById("busy").hidden`, ends)
	}
	shown := func() string {
		t.Helper()
		return evalStr(t, p, `() => { const x = document.getElementById("tx"); return x.hidden ? "" : x.innerText; }`)
	}
	marks := func() string {
		t.Helper()
		return evalStr(t, p, `() => String(document.querySelectorAll(".qstate").length)`)
	}
	run("INSERT INTO tx_me VALUES (1)", "1 affected")
	if got := shown(); got != "" {
		t.Errorf("after an autocommitted INSERT the topbar says %q", got)
	}
	was := marks()

	for _, end := range []string{"#tx-commit", "#tx-rollback"} {
		run("BEGIN", "affected|ok|done")
		run("INSERT INTO tx_me VALUES (2)", "1 affected")
		if got := shown(); !containsAll(got, "transaction open", "Commit", "Rollback") {
			t.Fatalf("in a transaction the topbar says %q", got)
		}
		for _, w := range []int{1400, 420} {
			p.MustSetViewport(w, 900, 1, false)
			if got := evalStr(t, p, `() => { const r = document.getElementById("tx").getBoundingClientRect();
				return r.left >= 0 && r.right <= innerWidth ? "" : r.left + "…" + r.right + " of " + innerWidth; }`); got != "" {
				t.Errorf("at %d px the transaction's buttons run off the page: %s", w, got)
			}
			// a message has no info line, whose bar was held to its shape
			// apart: its buttons once broke onto two lines each
			if got := evalStr(t, p, `() => [...document.querySelectorAll(".rtabs .rtab, .ractions button")].filter((b) => b.getClientRects().length)
				.filter((b) => { const r = b.getBoundingClientRect(); return r.height > 28 || r.right > innerWidth; }).map((b) => b.textContent).join(", ")`); got != "" {
				t.Errorf("at %d px these buttons of the results bar are squeezed: %s", w, got)
			}
			shot(t, p, "tx"+strings.TrimPrefix(end, "#tx")+map[int]string{1400: "-1400", 420: "-420"}[w])
		}
		p.MustSetViewport(1400, 900, 1, false)

		// leaving asks, with the focus on staying
		eval(t, p, `() => dbc.cmd.disconnect()`)
		waitFor(t, p, "the question", `() => document.activeElement && document.activeElement.textContent === "Stay connected"`)
		if got := evalStr(t, p, `() => document.querySelector(".modal").innerText`); !containsAll(got, "has an open transaction", "rolls it back") {
			t.Errorf("the question reads:\n%s", got)
		}
		shot(t, p, "tx-ask")
		p.Keyboard.MustType(input.Enter)
		waitFor(t, p, "the question gone", `() => !document.querySelector(".modal .confirm")`)

		// so does switching to another connection, which stays put on Esc
		eval(t, p, `() => dbc.cmd.connect("lite2")`)
		waitFor(t, p, "the switch's question", `() => document.activeElement && document.activeElement.textContent === "Stay on lite"`)
		p.Keyboard.MustType(input.Escape)
		waitFor(t, p, "the question gone", `() => !document.querySelector(".modal .confirm")`)
		if got := p.MustElement("#active-conn").MustText(); got != "lite" || shown() == "" {
			t.Errorf("after staying: on %s, the topbar says %q", got, shown())
		}

		p.MustElement(end).MustClick()
		waitFor(t, p, end+" done", `() => document.getElementById("tx").hidden && document.getElementById("busy").hidden`)
		if got := marks(); got != was {
			t.Errorf("after %s %s tabs are marked, were %s", end, got, was)
		}
	}
	// 1 committed by itself, one 2 by the button; the other was rolled back
	seq := gridSeq(t, p)
	eval(t, p, `() => dbc.editor.setText("SELECT count(*) AS tx_n FROM tx_me")`)
	p.MustElement("#run").MustClick()
	waitResult(t, p, seq, "tx_n")
	if got := evalStr(t, p, `() => document.querySelector("#grid .gb .gr .gc").textContent.trim()`); got != "2" {
		t.Errorf("%s rows are in the table, want 2", got)
	}
}
