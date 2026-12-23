package e2e

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// errorInEditor: a failed statement is marked where it went wrong, and the note
// and F8 lead there (N-370).
func errorInEditor(t *testing.T, _ *env, p *rod.Page) {
	defer func() {
		p.MustSetViewport(1400, 900, 1, false)
		before := gridSeq(t, p)
		eval(t, p, `() => { dbc.editor.setText("SELECT 1 AS mended"); dbc.cmd.run(false); }`)
		waitResult(t, p, before, "mended")
		if got := evalStr(t, p, `() => String(monaco.editor.getModelMarkers({ owner: "dbc" }).length) + dbc.cmd.hasSpot()`); got != "0false" {
			t.Errorf("after a good run the mark is left: %s", got)
		}
		eval(t, p, `() => { dbc.editor.setText(""); dbc.clearLog(); }`)
	}()
	// what is marked, as "text@line:column", and what the note says
	const marks = `() => monaco.editor.getModelMarkers({ owner: "dbc" }).map((m) =>
	  monaco.editor.getEditors()[0].getModel().getValueInRange(m) + "@" + m.startLineNumber + ":" + m.startColumn).join()`
	is := func(what, mark, link string) {
		t.Helper()
		waitFor(t, p, what, `(m, l) => { const go = document.querySelector("#rnote .ngo"); return (`+marks+`)() === m && !!go && (go.hidden ? "" : go.textContent) === l; }`, mark, link)
	}
	const text = "SELECT 'é nope 🙂';\nSELECT 'é nope 🙂',\n  nope FROM cats;\nSELECT 2;"
	eval(t, p, `(s) => { dbc.editor.setText(s); dbc.cmd.run(true); }`, text)
	is("the word marked, past an é and an emoji", "nope@3:3", "→ line 3")
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, `() => { const b = document.querySelector("#rnote .ngo").getBoundingClientRect(), x = document.querySelector("#rnote .nx").getBoundingClientRect();
		  return b.width > 0 && b.right <= x.left && x.right <= innerWidth ? "" : JSON.stringify([b, x]); }`); got != "" {
			t.Errorf("at %d px the note's controls are not whole: %s", w, got)
		}
		shot(t, p, fmt.Sprintf("errspot-%d", w))
	}
	p.MustSetViewport(1400, 900, 1, false)

	// the note's button, and F8 from the grid
	at := func(what string) {
		t.Helper()
		waitFor(t, p, what, `(n) => dbc.editor.hasFocus() && dbc.editor.caret() === n && document.getElementById("status").textContent.startsWith("line ")`,
			evalNum(t, p, `() => dbc.editor.text().lastIndexOf("nope FROM")`))
	}
	clickAt(t, p, "#rnote .ngo", proto.InputMouseButtonLeft)
	at("the caret at the error")
	for _, from := range []string{"grid", "editor"} {
		eval(t, p, `(f) => { dbc.editor.goTo(0); if (f === "grid") dbc.grid.focus(); }`, from)
		p.Keyboard.MustType(input.F8)
		at("F8 from the " + from)
	}

	// a line put in above takes the mark along; an edit in the statement ends
	// it, and an undo brings it back
	eval(t, p, `() => dbc.editor.goTo(0)`)
	p.MustInsertText("-- é\n")
	is("a line put in above", "nope@4:3", "→ line 4")
	p.Keyboard.MustType(input.F8)
	at("F8 there")
	eval(t, p, `() => monaco.editor.getEditors()[0].pushUndoStop()`) // or the undo takes both back
	p.MustInsertText("x")
	is("the statement edited", "", "")
	p.Keyboard.MustType(input.F8)
	waitFor(t, p, "F8 says why not", `() => document.getElementById("status").textContent.includes("not in the editor as it was run")`)
	eval(t, p, `() => dbc.editor.trigger("undo")`)
	is("undone", "nope@4:3", "→ line 4")

	// a reload has it still, from the server
	p.MustReload()
	p.MustWaitLoad()
	waitConnected(t, p, "lite")
	waitFor(t, p, "the editor", `() => !!window.monaco && monaco.editor.getEditors().length > 0`)
	is("after a reload", "nope@4:3", "→ line 4")

	// dismissed, it is gone from the editor too
	p.MustElement("#rnote .nx").MustClick()
	waitFor(t, p, "the note and the mark gone", `() => document.getElementById("rnote").hidden && monaco.editor.getModelMarkers({ owner: "dbc" }).length === 0`)

	// no one place: the statement's lines have the bar, and no word a box
	eval(t, p, `() => { dbc.editor.setText("SELECT 1;\nSELECT nope,\nnope FROM cats"); dbc.editor.goTo(12); dbc.cmd.run(false); }`)
	is("the statement as a whole", "", "→ line 2")
	waitFor(t, p, "its bar, on two lines", `() => document.querySelectorAll(".monaco-editor .diag-bar").length === 2 && !document.querySelector(".monaco-editor .diag-at")`)
	shot(t, p, "errspot-whole")

	// a selected part of a longer statement
	eval(t, p, `() => { dbc.editor.setText("SELECT nope FROM cats");
	  const ed = monaco.editor.getEditors()[0]; ed.setSelection(new monaco.Range(1, 1, 1, 12)); dbc.cmd.run(false); }`)
	is("a selected part", "nope@1:8", "→ line 1")
	if s := evalStr(t, p, `() => document.getElementById("log").textContent`); !strings.Contains(s, "nope") {
		t.Errorf("the log: %s", s)
	}
}
