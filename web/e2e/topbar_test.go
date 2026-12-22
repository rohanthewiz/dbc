package e2e

import (
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// topPick opens one of the top bar's menus and picks a row of it.
func topPick(t *testing.T, p *rod.Page, button, label string) {
	t.Helper()
	clickSel(t, p, button, proto.InputMouseButtonLeft)
	waitFor(t, p, button+"'s menu", `() => !!document.querySelector(".menu")`)
	menuPick(t, p, label)
}

func runAll(t *testing.T, p *rod.Page) {
	t.Helper()
	topPick(t, p, "#run-menu", "▶▶ Run every statement")
}

func openScripts(t *testing.T, p *rod.Page) {
	t.Helper()
	topPick(t, p, "#new-btn", "Scripts, pipelines and jobs…")
}

// topBar: Run and its menu, New, the past, the panes; below 1100 px the last
// two groups are rows of ⋯, and the bar stays on its line (N-359).
func topBar(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	shown := func(w int) string {
		t.Helper()
		p.MustSetViewport(w, 900, 1, false)
		waitFor(t, p, "the page laid out", `(w) => innerWidth === w`, w)
		return evalStr(t, p, `() => {
		  const bs = [...document.querySelectorAll(".topbar button")].filter((b) => b.getClientRects().length).map((b) => [b, b.getBoundingClientRect()]);
		  const lines = new Set(bs.map(([, r]) => Math.round(r.top + r.height / 2)));
		  return bs.map(([b]) => b.textContent).join("|") + (lines.size > 1 ? " ON " + lines.size + " LINES" : "") +
		    (bs.some(([, r]) => r.right > innerWidth + 0.5 || r.left < 0) ? " OFF THE EDGE" : "");
		}`)
	}
	const wide, narrow = "▶ Run|▾|■ Stop|+ New ▾|⟲ History|◷ Runs|✦ Assistant|✎ Learn|◐", "▶ Run|▾|■ Stop|+ New ▾|⋯"
	for w, want := range map[int]string{1400: wide, 1101: wide, 1100: narrow, 900: narrow, 760: narrow, 420: narrow} {
		if got := shown(w); got != want {
			t.Errorf("at %d px the bar is %q, want %q", w, got, want)
		}
		shot(t, p, "topbar-"+map[int]string{1400: "1400", 1101: "1101", 1100: "1100", 900: "900", 760: "760", 420: "420"}[w])
	}

	// the menus: rows by name, with their keys, and why not
	menu := func(button string) string {
		t.Helper()
		clickSel(t, p, button, proto.InputMouseButtonLeft)
		waitFor(t, p, button+"'s menu", `() => !!document.querySelector(".menu")`)
		shot(t, p, "topbar-menu"+strings.TrimPrefix(button, "#"))
		got := evalStr(t, p, `() => { const r = document.querySelector(".menu").getBoundingClientRect();
		  return [...document.querySelectorAll(".menu .mitem")].map((b) => b.innerText.replace(/\s+/g, " ")).join("|") + (r.right > innerWidth || r.left < 0 ? " OFF THE EDGE" : ""); }`)
		p.Keyboard.MustType(input.Escape)
		waitFor(t, p, "the menu closed", `() => !document.querySelector(".menu")`)
		return got
	}
	shown(900)
	for button, want := range map[string]string{
		"#run-menu": "▶ Run the statement Ctrl+Enter|▶▶ Run every statement Ctrl+Shift+Enter|◈ Explain Ctrl+X|◈ Explain analyze (runs it, timed) Ctrl+Shift+X",
		"#new-btn": "Query tab Alt+T|◇ Query design, on a canvas Alt+D|▷ Go script…|⧉ Pipeline…|⛁ Job of pipelines…|" +
			"Scripts, pipelines and jobs… Ctrl+O|Saved designs… Alt+Shift+D",
		"#more-btn": "⟲ History… Ctrl+P|◷ Runs of pipelines and jobs… Alt+R|✦ Assistant Ctrl+I|✎ Learn SQL Alt+L|◐ Switch light / dark|Every command and key… F1",
	} {
		if got := menu(button); got != want {
			t.Errorf("%s has %q, want %q", button, got, want)
		}
	}

	// and they do it, from the narrow bar too: explain, every statement, a
	// script's templates
	waitConnected(t, p, "lite")
	eval(t, p, `() => dbc.editor.setText("SELECT 1 AS a; SELECT 2 AS b")`)
	before := gridSeq(t, p)
	runAll(t, p)
	waitResult(t, p, before, "b")
	topPick(t, p, "#run-menu", "◈ Explain")
	waitFor(t, p, "the plan", `() => dbc.cmd.planOpen()`)
	eval(t, p, `() => dbc.cmd.showResults()`)
	topPick(t, p, "#new-btn", "▷ Go script…")
	waitFor(t, p, "the script templates", `() => { const h = document.querySelector(".menu .mhead"); return h && h.textContent === "new script from"; }`)
	p.Keyboard.MustType(input.Escape)
	was := evalStr(t, p, `() => document.documentElement.dataset.theme || "dark"`)
	topPick(t, p, "#more-btn", "◐ Switch light / dark")
	waitFor(t, p, "the other theme", `(was) => document.documentElement.dataset.theme !== was`, was)
	shot(t, p, "topbar-light")
	topPick(t, p, "#more-btn", "◐ Switch light / dark")
	waitFor(t, p, "the theme back", `(was) => document.documentElement.dataset.theme === was`, was)
}
