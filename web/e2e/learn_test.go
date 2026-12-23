package e2e

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-rod/rod"
)

// learnSQL: the Learn SQL pane, as a learner goes through it.
//
//  1. ✎ Learn opens the pane on the first lesson; the course's connection,
//     learn-sql, joins the sidebar.
//  2. ✎ Open in editor makes (and connects) the Learn SQL tab, the exercise
//     as a comment in its editor.
//  3. ▶ Try runs a lesson's example into the grid and leaves the editor as
//     it was.
//  4. ✓ Check grades the editor: a wrong answer says what's wrong, a right
//     one passes and counts in the progress.
//  5. Opening another lesson's exercise keeps the first one's answer, and
//     reopening the first brings it back.
//  6. ⟲ Reset the shop puts back a table dropped while experimenting.
//  7. ☰ lists the course with the solved exercise ticked; ✕ closes the pane.
//
// It stands on boot alone (DBC_E2E_STEPS=learn) and ends on the tab it
// started from, the pane closed.
func learnSQL(t *testing.T, _ *env, p *rod.Page) {
	startTab := evalStr(t, p, `() => dbc.state.tab.key`)

	// 1. the pane, on the welcome lesson
	p.MustElement("#learn-btn").MustClick()
	waitFor(t, p, "the pane on the first lesson", `() => {
	  const pane = document.getElementById("learn");
	  return !pane.hidden && document.querySelector(".app").classList.contains("learn-on") &&
	    /Welcome/.test((document.querySelector("#learn-body h2") || {}).textContent || "") &&
	    /^0 \/ \d+ ✓$/.test(document.getElementById("learn-prog").textContent);
	}`)
	waitFor(t, p, "learn-sql in the sidebar", `() => !!document.querySelector('#conns .conn-item[data-conn="learn-sql"]')`)
	shot(t, p, "learn-1-welcome")

	// 2. ✎ Open: the Learn SQL tab, connected, the exercise in its editor
	p.MustElementR("#learn-body .lex button", "Open in editor").MustClick()
	waitConnected(t, p, "learn-sql")
	waitFor(t, p, "the exercise in the Learn SQL tab", `() =>
	  dbc.state.tab.title === "Learn SQL" && dbc.editor.text().startsWith("-- Exercise 1.1.1") &&
	  !!document.querySelector('.lex.open[data-ex="welcome.1"]')`)
	before := evalStr(t, p, `() => dbc.editor.text()`)

	// 3. ▶ Try: the example's result, the editor untouched
	seq := gridSeq(t, p)
	p.MustElementR("#learn-body .lblock button", "Try").MustClick()
	waitResult(t, p, seq, "id", "name")
	if after := evalStr(t, p, `() => dbc.editor.text()`); after != before {
		t.Fatalf("▶ Try changed the editor:\n%q\nwas\n%q", after, before)
	}

	// 4. ✓ Check: wrong, then right
	eval(t, p, `() => dbc.editor.appendStatement("SELECT name FROM products")`)
	p.MustElementR(`.lex[data-ex="welcome.1"] button`, "Check").MustClick()
	waitFor(t, p, "a failing verdict", `() => {
	  const v = document.querySelector('.lex[data-ex="welcome.1"] .lverdict.fail');
	  return !!v && /column/.test(v.textContent) && !!v.querySelector("details");
	}`)
	shot(t, p, "learn-2-wrong")
	eval(t, p, `(t) => dbc.editor.replaceDoc(dbc.editor.docKey(), t + "SELECT * FROM products;\n")`, before)
	p.MustElementR(`.lex[data-ex="welcome.1"] button`, "Check").MustClick()
	waitFor(t, p, "a passing verdict, counted", `() =>
	  /Correct!/.test((document.querySelector('.lex[data-ex="welcome.1"] .lverdict.pass') || {}).textContent || "") &&
	  /^1 \/ \d+ ✓$/.test(document.getElementById("learn-prog").textContent) &&
	  !!document.querySelector('.lex.passed[data-ex="welcome.1"]')`)
	shot(t, p, "learn-3-right")
	// and it runs as any query does, on the course's shop
	seq = gridSeq(t, p)
	eval(t, p, `() => dbc.cmd.run()`)
	waitResult(t, p, seq, "id", "name", "category_id", "price")

	// 5. the next lesson's first exercise; the answer above is kept
	p.MustElement("#learn-next").MustClick()
	waitFor(t, p, "lesson 1.2", `() => /1\.2/.test((document.querySelector("#learn-body h2") || {}).textContent || "")`)
	p.MustElementR(`.lex[data-ex="select.1"] button`, "Open in editor").MustClick()
	waitFor(t, p, "exercise 1.2.1 in the editor", `() => dbc.editor.text().startsWith("-- Exercise 1.2.1")`)
	p.MustElement("#learn-prev").MustClick()
	waitFor(t, p, "lesson 1.1 again", `() => !!document.querySelector('.lex[data-ex="welcome.1"]')`)
	p.MustElementR(`.lex[data-ex="welcome.1"] button`, "Open in editor").MustClick()
	waitFor(t, p, "the kept answer back", `() => /SELECT \* FROM products;/.test(dbc.editor.text())`)

	// 6. reset: a dropped table comes back
	seq = gridSeq(t, p)
	eval(t, p, `() => dbc.cmd.run()`) // a statement under the caret, as before
	waitResult(t, p, seq, "id", "name")
	eval(t, p, `() => fetch(dbc.wsPath("/run"), { method: "POST", headers: { "Content-Type": "application/json" },
	  body: JSON.stringify({ buffer: "DROP TABLE reviews", caret: 0, selection: "", all: true }) })
	  .then((r) => r.json()).then((env) => fetch(dbc.wsPath("/run"), { method: "POST", headers: { "Content-Type": "application/json" },
	    body: JSON.stringify({ buffer: "DROP TABLE reviews", caret: 0, selection: "", all: true, ok: env.ask.key }) }))`)
	waitFor(t, p, "the drop logged", `() => [...document.querySelectorAll("#log > div")].some((d) => /DROP TABLE|dropped|0 rows|done/i.test(d.textContent))`)
	p.MustElement("#learn-reset").MustClick()
	waitFor(t, p, "the reset logged", `() => [...document.querySelectorAll("#log > div")].some((d) => /the shop is back/.test(d.textContent))`)
	waitFor(t, p, "reviews in the sidebar again", `() => [...document.querySelectorAll("#tables li")].some((li) => /\breviews\b/.test(li.textContent))`)

	// the two verdicts on answers that look right: rows in order only by luck,
	// and a change left in an open transaction. Their words are the course's
	// (learn/check.go); here they are drawn, with why and what to do in sight
	// without opening anything
	for _, c := range []struct{ lesson, id, answer, title, why string }{
		{"Dates", "dates.1", "SELECT strftime('%Y-%m', ordered_at) AS m, COUNT(*) FROM orders GROUP BY m", "in the right order only by luck", "Add an ORDER BY"},
		{"Transactions", "transactions.3", "BEGIN; UPDATE orders SET status = 'shipped', shipped_on = '2026-06-15' WHERE id = 30; SAVEPOINT s; " +
			"UPDATE orders SET status = 'shipped', shipped_on = '2026-06-15' WHERE id = 31; ROLLBACK TO s", "never committed", "COMMIT"},
	} {
		p.MustElement("#learn-toc").MustClick()
		waitFor(t, p, "the contents", `() => document.querySelectorAll("#learn-body .ltoc-ch").length > 5`)
		p.MustElementR("#learn-body .ltoc-l", c.lesson).MustClick()
		box := `.lex[data-ex="` + c.id + `"]`
		waitFor(t, p, "exercise "+c.id, `() => !!document.querySelector('`+box+`')`)
		p.MustElementR(box+" button", "Open in editor").MustClick()
		waitFor(t, p, c.id+" in the editor", `() => !!document.querySelector('`+box+`.open') && dbc.editor.text().startsWith("-- Exercise")`)
		eval(t, p, `(sql) => dbc.editor.appendStatement(sql)`, c.answer)
		p.MustElementR(box+" button", "Check").MustClick()
		waitFor(t, p, "the verdict: "+c.title, `() => { const v = document.querySelector('`+box+` .lverdict.fail'); return !!v && v.innerText.includes(`+strconv.Quote(c.title)+`) && v.innerText.includes(`+strconv.Quote(c.why)+`); }`)
		eval(t, p, `(s) => document.querySelector(s).scrollIntoView({ block: "center" })`, box+" .lverdict")
		shot(t, p, "learn-verdict-"+c.id)
	}

	// 7. the contents, with the solved exercise ticked; close
	p.MustElement("#learn-toc").MustClick()
	waitFor(t, p, "the contents", `() => document.querySelectorAll("#learn-body .ltoc-ch").length > 5`)
	ticks := evalStr(t, p, `() => {
	  const b = [...document.querySelectorAll("#learn-body .ltoc-l")].find((x) => /Welcome/.test(x.textContent));
	  return b ? b.querySelector(".lticks").textContent : "";
	}`)
	if !strings.HasPrefix(ticks, "✓") {
		t.Fatalf("the welcome lesson's ticks = %q, want its exercise solved", ticks)
	}
	shot(t, p, "learn-4-contents")
	if got := evalStr(t, p, `() => document.getElementById("learn-prog").textContent`); !regexp.MustCompile(`^1 / \d+ ✓$`).MatchString(got) {
		t.Fatalf("progress = %q", got)
	}
	p.MustElement("#learn-close").MustClick()
	waitFor(t, p, "the pane closed", `() => document.getElementById("learn").hidden && !document.querySelector(".app").classList.contains("learn-on")`)

	// back where the step started
	eval(t, p, `(k) => { const i = [...document.querySelectorAll("#qtabs .qtab")].findIndex((x) => x.dataset.key === k); if (i >= 0) document.querySelectorAll("#qtabs .qtab")[i].click(); }`, startTab)
}

// learnPane: the Learn SQL pane as a piece of the page, rather than as a
// course (learnSQL above).
//
//  1. ✎ Learn puts the pane away when it is open, and Alt+L doesn't: from
//     inside the pane it goes back to the editor.
//  2. Under 1000px, where the pane floats, it fills the row between the
//     topbar and the status bar, however many lines the topbar wraps to, and
//     leaves every topbar button in reach. The assistant's pane has the same
//     rules, so it is measured too.
//  3. Every text in a lesson and in the contents has 4.5:1 contrast, in both
//     themes, a failing verdict and a hint included.
//
// It stands on boot alone (DBC_E2E_STEPS=button) and ends with the pane
// closed, the theme and the window as they were, on the tab it started from.
func learnPane(t *testing.T, _ *env, p *rod.Page) {
	startTab := evalStr(t, p, `() => dbc.state.tab.key`)
	// a lesson or the contents, whichever the pane was left on
	const isOpen = `() => !document.getElementById("learn").hidden && !!document.querySelector("#learn-body h2, #learn-body .ltoc-ch")`
	const isShut = `() => document.getElementById("learn").hidden && !document.querySelector(".app").classList.contains("learn-on")`

	// 1. the button opens and closes; Alt+L from inside only leaves
	p.MustElement("#learn-btn").MustClick()
	waitFor(t, p, "the pane open", isOpen)
	p.MustElement("#learn-btn").MustClick()
	waitFor(t, p, "the pane closed by its button", isShut)
	p.MustElement("#learn-btn").MustClick()
	waitFor(t, p, "the pane open again", isOpen)
	eval(t, p, `() => { document.getElementById("learn-body").focus(); dbc.learn.toggle(); }`)
	waitFor(t, p, "Alt+L leaving the pane open, the keyboard out of it", `() =>
	  !document.getElementById("learn").hidden && !document.getElementById("learn").contains(document.activeElement)`)

	// 2. narrow windows
	defer p.MustSetViewport(1400, 900, 1, false)
	// placed says what is wrong with where pane id sits, "" when nothing is
	const placed = `(id) => {
	  const r = document.getElementById(id).getBoundingClientRect(), bad = [];
	  const top = document.querySelector(".topbar").getBoundingClientRect().bottom;
	  const foot = document.querySelector(".statusbar").getBoundingClientRect().top;
	  if (Math.abs(r.top - top) > 1) bad.push("starts at " + r.top + ", the topbar ends at " + top);
	  if (Math.abs(r.bottom - foot) > 1) bad.push("ends at " + r.bottom + ", the status bar starts at " + foot);
	  if (Math.abs(r.right - innerWidth) > 1) bad.push("its right edge is at " + r.right + " of " + innerWidth);
	  for (const b of document.querySelectorAll(".topbar button")) {
	    const q = b.getBoundingClientRect();
	    if (q.width && !b.contains(document.elementFromPoint(q.left + q.width / 2, q.top + q.height / 2)))
	      bad.push("covers " + b.textContent.trim());
	  }
	  return bad.join("; ");
	}`
	for _, w := range []int{980, 760} {
		p.MustSetViewport(w, 900, 1, false)
		waitFor(t, p, "the page laid out narrower", `(w) => window.innerWidth === w`, w)
		if bad := evalStr(t, p, placed, "learn"); bad != "" {
			t.Errorf("at %dpx the Learn pane %s", w, bad)
		}
		shot(t, p, "learn-5-narrow")
		// the assistant's pane by its classes alone: opening it for real
		// would start an agent
		eval(t, p, `() => { const a = document.querySelector(".app"); a.classList.replace("learn-on", "chat-on");
		  document.getElementById("learn").hidden = true; document.getElementById("chat").hidden = false; }`)
		bad := evalStr(t, p, placed, "chat")
		eval(t, p, `() => { const a = document.querySelector(".app"); a.classList.replace("chat-on", "learn-on");
		  document.getElementById("chat").hidden = true; document.getElementById("learn").hidden = false; }`)
		if bad != "" {
			t.Errorf("at %dpx the assistant's pane %s", w, bad)
		}
	}
	// a phone's width: the pane is the whole window, its ✕ in reach
	p.MustSetViewport(600, 900, 1, false)
	waitFor(t, p, "the pane over the whole window", `() => {
	  const r = document.getElementById("learn").getBoundingClientRect();
	  return innerWidth === 600 && r.left === 0 && r.top === 0 && r.width === innerWidth && r.height === innerHeight;
	}`)
	p.MustSetViewport(1400, 900, 1, false)

	// 3. a lesson with a failing verdict and a hint, then the contents, in
	// both themes
	contents := func() {
		// ☰ toggles, so not when the contents are already up
		eval(t, p, `() => { const b = document.getElementById("learn-toc"); if (b.getAttribute("aria-pressed") !== "true") b.click(); }`)
		waitFor(t, p, "the contents", `() => document.querySelectorAll("#learn-body .ltoc-ch").length > 5`)
	}
	contents()
	p.MustElementR("#learn-body .ltoc-l", "Triggers").MustClick()
	waitFor(t, p, "the triggers lesson", `() => !!document.querySelector('.lex[data-ex="triggers.2"]')`)
	p.MustElementR(`.lex[data-ex="triggers.2"] button`, "Hint").MustClick()
	p.MustElementR(`.lex[data-ex="triggers.2"] button`, "Check").MustClick()
	waitFor(t, p, "a failing verdict", `() => !!document.querySelector('.lex[data-ex="triggers.2"] .lverdict.fail')`)
	// faint lists the pane's texts under 4.5:1. The backgrounds are all
	// opaque, so the nearest ancestor with one is what a text sits on.
	const faint = `() => {
	  const rgb = (c) => (c.match(/[\d.]+/g) || []).map(Number);
	  const lum = (c) => { const [r, g, b] = c.map((v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; });
	    return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
	  const out = new Set(), walk = document.createTreeWalker(document.getElementById("learn"), NodeFilter.SHOW_TEXT);
	  for (let n; (n = walk.nextNode());) {
	    const e = n.parentElement;
	    if (!n.data.trim() || !e.getClientRects().length || e.closest(":disabled")) continue;
	    let b = e, bg;
	    while (b && (bg = rgb(getComputedStyle(b).backgroundColor))[3] === 0) b = b.parentElement;
	    if (!b) continue;
	    const x = lum(rgb(getComputedStyle(e).color).slice(0, 3)), y = lum(bg.slice(0, 3));
	    const r = (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
	    if (r < 4.5) out.add(e.tagName + "." + e.className + " " + r.toFixed(2) + ' "' + n.data.trim().slice(0, 24) + '"');
	  }
	  return [...out].slice(0, 12).join("\n");
	}`
	for _, theme := range []string{"as it was", "switched"} {
		if theme == "switched" {
			p.MustElement("#theme-btn").MustClick()
			// and back at the end, also when a check in between fails
			defer eval(t, p, `() => document.getElementById("theme-btn").click()`)
		}
		if bad := evalStr(t, p, faint); bad != "" {
			t.Errorf("theme %s, the lesson's texts under 4.5:1:\n%s", theme, bad)
		}
		shot(t, p, "learn-6-lesson-"+strings.ReplaceAll(theme, " ", "-"))
		contents()
		if bad := evalStr(t, p, faint); bad != "" {
			t.Errorf("theme %s, the contents' texts under 4.5:1:\n%s", theme, bad)
		}
		shot(t, p, "learn-7-contents-"+strings.ReplaceAll(theme, " ", "-"))
		p.MustElement("#learn-toc").MustClick() // back to the lesson
		waitFor(t, p, "the lesson back", `() => !!document.querySelector('.lex[data-ex="triggers.2"] .lverdict.fail')`)
	}

	p.MustElement("#learn-btn").MustClick()
	waitFor(t, p, "the pane closed", isShut)
	eval(t, p, `(k) => { const i = [...document.querySelectorAll("#qtabs .qtab")].findIndex((x) => x.dataset.key === k); if (i >= 0) document.querySelectorAll("#qtabs .qtab")[i].click(); }`, startTab)
}
