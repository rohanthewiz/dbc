package e2e

import (
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// quietNote: a copy or a download is said in one line at the right of the
// status bar (dbc.tell), the log folded or not; good news goes by itself, an
// error stays until it is dismissed (N-360).
func quietNote(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	waitConnected(t, p, "lite")
	before := gridSeq(t, p)
	eval(t, p, `() => dbc.editor.setText("SELECT id, name FROM cats ORDER BY id")`)
	p.MustElement("#run").MustClick()
	waitResult(t, p, before, "id", "name")

	// says waits for the line, and checks it is all on screen, in the bar
	says := func(level, want string) {
		t.Helper()
		waitFor(t, p, "the line "+want, `(l, w) => { const n = document.getElementById("note"); return !n.hidden && n.className === l && n.innerText.includes(w); }`, level, want)
		if got := evalStr(t, p, `() => { const n = document.getElementById("note").getBoundingClientRect(), b = document.querySelector(".statusbar").getBoundingClientRect();
		  const hints = document.querySelector(".statusbar .keys").getClientRects().length;
		  return [n.left >= b.left, n.right <= innerWidth, n.top >= b.top - 1, n.bottom <= b.bottom + 1, document.getElementById("help-btn").getBoundingClientRect().left - n.right < 20, hints === 0].join(); }`); got != "true,true,true,true,true,true" {
			t.Errorf("%q: left, right, top, bottom in the bar, at its right end, hints away = %s", want, got)
		}
	}
	gone := func() {
		t.Helper()
		waitFor(t, p, "the line gone", `() => document.getElementById("note").hidden`)
	}

	p.MustElement("#copy-btn").MustClick()
	menuPick(t, p, "Markdown table")
	says("ok", "copied the result")
	shot(t, p, "note-1400")
	if got := evalStr(t, p, `() => document.getElementById("announce").textContent`); !strings.HasPrefix(got, "copied the result") {
		t.Errorf("a screen reader hears %q", got)
	}
	clickSel(t, p, "#note button", proto.InputMouseButtonLeft)
	gone()
	if evalNum(t, p, `() => document.querySelector(".statusbar .keys").getClientRects().length`) == 0 {
		t.Error("the key hints did not come back")
	}

	p.MustElement("#export-btn").MustClick()
	menuPick(t, p, "CSV")
	says("ok", "downloaded ")

	// good news' five seconds, in a fraction of one from here on
	eval(t, p, `() => { const st = window.e2eTimeout = window.setTimeout; window.setTimeout = (f, ms, ...a) => st(f, ms === 5000 ? 300 : ms, ...a); }`)
	defer eval(t, p, `() => { window.setTimeout = window.e2eTimeout; }`)

	// a failure: a clipboard that refuses, over a dialog, in a phone's width
	p.MustSetViewport(420, 800, 1, false)
	eval(t, p, `() => { window.e2eCopy = dbc.clip.copy; window.e2eClip = [navigator.clipboard.write, navigator.clipboard.writeText, document.execCommand];
	  const no = () => Promise.reject(new Error("refused")); navigator.clipboard.write = no; navigator.clipboard.writeText = no; document.execCommand = () => false; }`)
	eval(t, p, `() => { dbc.modal.open({ title: "Over it", body: dbc.el("p", "", "text") }); dbc.clip.copyText("x", "the value"); }`)
	says("err", "copy failed")
	if got := evalStr(t, p, `() => { const x = document.querySelector("#note button").getBoundingClientRect(); return document.elementFromPoint(x.left + x.width / 2, x.top + x.height / 2).parentElement.id; }`); got != "note" {
		t.Errorf("under a dialog's shade: a press on the ✕ meets %q", got)
	}
	shot(t, p, "note-420")
	eval(t, p, `() => { const n = navigator.clipboard; [n.write, n.writeText, document.execCommand] = window.e2eClip; }`)
	// longer than good news stays
	eval(t, p, `() => new Promise((r) => setTimeout(r, 700))`)
	says("err", "copy failed")
	clickSel(t, p, "#note button", proto.InputMouseButtonLeft)
	gone()
	if evalNum(t, p, `() => document.querySelectorAll(".modal, .shade").length`) == 0 {
		t.Error("the ✕ closed the dialog under it")
	}
	p.Keyboard.MustType(input.Escape)

	// good news goes by itself
	eval(t, p, `() => dbc.clip.copyText("x", "the value")`)
	says("ok", "copied the value")
	gone()
	// later steps wait for copies and downloads of their own in this log
	eval(t, p, `() => dbc.clearLog()`)
}
