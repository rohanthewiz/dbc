package e2e

import (
	"strconv"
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
		    (document.querySelector(".topbar").clientHeight > 45 ? " THE BAR IS " + document.querySelector(".topbar").clientHeight + " HIGH" : "") +
		    (bs.some(([, r]) => r.right > innerWidth + 0.5 || r.left < 0) ? " OFF THE EDGE" : "");
		}`)
	}
	const wide, narrow = "▶ Run|▾|■ Stop|+ New ▾|⟲ History|◷ Runs|✦ Assistant|✎ Learn|◐", "▶ Run|▾|■ Stop|+ New ▾|⋯"
	const phone = "☰|" + narrow // the sidebar is a drawer there (N-374)
	for w, want := range map[int]string{1400: wide, 1101: wide, 1100: narrow, 900: narrow, 760: narrow, 700: phone, 561: phone, 420: phone} {
		if got := shown(w); got != want {
			t.Errorf("at %d px the bar is %q, want %q", w, got, want)
		}
		shot(t, p, "topbar-"+strconv.Itoa(w))
	}

	// a script tab has two buttons more, and keeps to the line too
	eval(t, p, `() => document.querySelector(".app").classList.add("script-mode")`)
	if got, want := shown(420), "☰|▶ Run|✓ Check|⤓ Save|■ Stop|+ New ▾|⋯"; got != want {
		t.Errorf("a script tab's bar at 420 px is %q, want %q", got, want)
	}
	shot(t, p, "topbar-420-script")
	eval(t, p, `() => document.querySelector(".app").classList.remove("script-mode")`)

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

// drawer: below 700 px the work column has the window, and the sidebar is a
// drawer over it: closed until asked for, and closed again by what shows that
// the user is done with it (N-374).
func drawer(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	waitConnected(t, p, "lite")
	size := func(w int) {
		t.Helper()
		p.MustSetViewport(w, 900, 1, false)
		waitFor(t, p, "the page laid out", `(w) => innerWidth === w`, w)
	}
	is := func(what string, open bool) {
		t.Helper()
		waitFor(t, p, what, `(open) => { const s = document.getElementById("sidebar").getClientRects().length > 0;
		  return s === open && document.getElementById("side-btn").getAttribute("aria-expanded") === String(open); }`, open)
	}
	size(420)
	is("closed at first", false)
	if h := eval(t, p, `() => document.querySelector(".editor-wrap").getBoundingClientRect().width`).(float64); h != 420 {
		t.Errorf("the editor is %v px wide of 420", h)
	}
	open := func() {
		t.Helper()
		clickSel(t, p, "#side-btn", proto.InputMouseButtonLeft)
		is("opened by ☰", true)
	}
	open()
	shot(t, p, "drawer-420")
	if bad := evalStr(t, p, `() => {
	  const r = document.getElementById("sidebar").getBoundingClientRect(), bad = [];
	  const top = document.querySelector(".topbar").getBoundingClientRect().bottom, foot = document.querySelector(".statusbar").getBoundingClientRect().top;
	  if (Math.abs(r.top - top) > 1 || Math.abs(r.bottom - foot) > 1 || r.left !== 0 || r.right > innerWidth - 40) bad.push(JSON.stringify(r));
	  if (!document.activeElement.matches("#sidebar .conn-item.active")) bad.push("the keyboard is on " + document.activeElement.outerHTML.slice(0, 80));
	  return bad.join("; ");
	}`); bad != "" {
		t.Errorf("the open drawer: %s", bad)
	}

	// every way to close it
	p.Keyboard.MustType(input.Escape)
	is("closed by Esc", false)
	if got := evalStr(t, p, `() => document.activeElement.id`); got != "side-btn" {
		t.Errorf("Esc left the keyboard on %q, want the ☰ that opened it", got)
	}
	open()
	p.Mouse.MustMoveTo(400, 500)
	p.Mouse.MustClick(proto.InputMouseButtonLeft)
	is("closed by a press beside it", false)
	open()
	clickSel(t, p, "#side-fold", proto.InputMouseButtonLeft)
	is("closed by its ‹", false)
	chord(t, p, modCtrl, "b", "KeyB", 66)
	is("opened by Ctrl+B", true)
	chord(t, p, modCtrl, "b", "KeyB", 66)
	is("closed by Ctrl+B", false)
	open()
	before := gridSeq(t, p)
	eval(t, p, `() => document.querySelector('#tables li[data-name="cats"]').dispatchEvent(new MouseEvent("dblclick", { bubbles: true }))`)
	waitResult(t, p, before, "id", "name")
	is("closed by a table's preview", false)
	open()
	eval(t, p, `() => dbc.editor.focus()`)
	is("closed by the keyboard going to the editor", false)

	// a menu and a dialog of a row leave it open under them
	open()
	rightClick(t, p, `#conns .conn-item[data-conn="lite"]`)
	waitFor(t, p, "the row's menu", `() => !!document.querySelector(".menu")`)
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "the menu closed", `() => !document.querySelector(".menu")`)
	is("still open under a menu", true)

	// none of it is the wide window's fold, which is saved
	size(1400)
	// the page hears of the width with its next frame, which a loaded machine
	// may draw after this looks
	waitFor(t, p, "the drawer gone with the width", `() => !document.querySelector(".app").classList.contains("side-open")`)
	is2 := evalStr(t, p, `async () => { const l = (await (await fetch("/api/v1/layout")).json()).data || {};
	  const r = document.getElementById("sidebar").getBoundingClientRect();
	  return (l.sideHidden || "") + "|" + (r.width > 100) + "|" + document.querySelector(".app").className; }`)
	if is2 != "|true|app" {
		t.Errorf("back at 1400 px: %s", is2)
	}
	eval(t, p, `() => dbc.cmd.toggleSidebar()`)
	size(420)
	is("folded at 1400, still closed at 420", false)
	open()
	eval(t, p, `() => dbc.cmd.toggleSidebar()`)
	size(1400)
	eval(t, p, `() => dbc.cmd.toggleSidebar()`)
	waitFor(t, p, "the sidebar back", `() => document.getElementById("sidebar").getClientRects().length > 0`)
}
