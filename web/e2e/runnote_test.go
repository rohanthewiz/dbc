package e2e

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// runNote: the grid keeps the last good result while a run is going and after
// one that failed, and the note over it says so (N-347, N-353) — in view at
// narrow widths too.
func runNote(t *testing.T, _ *env, p *rod.Page) {
	before := gridSeq(t, p)
	eval(t, p, `() => dbc.editor.setText("SELECT 7 AS good")`)
	p.MustElement("#run").MustClick()
	waitResult(t, p, before, "good")
	const quiet = `() => document.getElementById("rnote").hidden && !document.getElementById("results").classList.contains("behind")`
	waitFor(t, p, "no note over a good result", quiet)

	// failed: the error, the rows dimmed under it and still there
	eval(t, p, `() => dbc.editor.setText("SELECT nope AS bad")`)
	p.MustElement("#run").MustClick()
	const failed = `() => {
	  const n = document.getElementById("rnote");
	  return !n.hidden && n.classList.contains("failed") && n.textContent.includes("no such column: nope") &&
	    n.textContent.includes("the previous result is below") && !n.textContent.includes("location[") &&
	    Number(getComputedStyle(document.querySelector("#grid .gb")).opacity) < 0.6 &&
	    document.querySelector("#grid .gc").textContent === "7";
	}`
	waitFor(t, p, "the failure over the dimmed rows", failed)
	if log := evalStr(t, p, `() => document.getElementById("log").textContent`); !strings.Contains(log, "no such column: nope (1) [conn=lite]") || strings.Contains(log, "location[") {
		t.Errorf("the log should have the error in plain words (N-348): %q", log)
	}

	defer p.MustSetViewport(1400, 900, 1, false)
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, `() => {
		  const n = document.getElementById("rnote").getBoundingClientRect(), x = document.querySelector("#rnote .nx").getBoundingClientRect();
		  const g = document.getElementById("grid").getBoundingClientRect();
		  return n.width > 0 && x.right <= innerWidth && n.bottom <= g.top + 1 && g.height > 40 ? "" : JSON.stringify([n, x, g]);
		}`); got != "" {
			t.Errorf("at %d px the note is not whole, or covers the grid: %s", w, got)
		}
		shot(t, p, fmt.Sprintf("runnote-failed-%d", w))
	}
	p.MustSetViewport(1400, 900, 1, false)

	// it stays with its result set: away to another connection and back
	clickAt(t, p, `#conns .conn-item[data-conn="lite2"]`, proto.InputMouseButtonLeft)
	waitConnected(t, p, "lite2")
	waitFor(t, p, "no note on another connection", quiet)
	clickAt(t, p, `#conns .conn-item[data-conn="lite"]`, proto.InputMouseButtonLeft)
	waitConnected(t, p, "lite")
	waitFor(t, p, "the failure back with its rows", failed)

	// Esc in the grid takes it down, on the server too
	p.MustElement("#grid").MustFocus()
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "the note dismissed", quiet)
	if got := evalStr(t, p, `async () => JSON.stringify((await dbc.api("GET", "/api/v1/ws/" + dbc.state.ws)).failure || null)`); got != "null" {
		t.Errorf("the server still has the failure: %s", got)
	}

	// going: Run steps back, Stop is lit, and the note has a Stop that works
	eval(t, p, `() => dbc.editor.setText("WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n) SELECT count(*) FROM n")`)
	p.MustElement("#run").MustClick()
	waitFor(t, p, "the running note", `() => {
	  const n = document.getElementById("rnote");
	  return !n.hidden && n.classList.contains("run") && /^◌query \d/.test(n.textContent) &&
	    document.getElementById("results").classList.contains("behind") &&
	    document.getElementById("run").getAttribute("aria-disabled") === "true" && !document.getElementById("stop").disabled;
	}`)
	shot(t, p, "runnote-running")
	// the same button across ticks, or a press could end on another
	if same, _ := eval(t, p, `async () => {
	  const b = document.querySelector("#rnote .nstop"), was = document.querySelector("#rnote .nt").textContent;
	  for (let i = 0; i < 40 && document.querySelector("#rnote .nt").textContent === was; i++) await new Promise((r) => setTimeout(r, 50));
	  return b === document.querySelector("#rnote .nstop") && document.querySelector("#rnote .nt").textContent !== was;
	}`).(bool); !same {
		t.Error("a tick replaced the note's Stop, or its time stood still")
	}
	p.MustElement("#rnote .nstop").MustClick()
	waitFor(t, p, "stopped, over the previous rows", `() => {
	  const n = document.getElementById("rnote");
	  return !n.hidden && n.classList.contains("stopped") && n.textContent.includes("query stopped after") &&
	    document.getElementById("run").getAttribute("aria-disabled") === "false" && document.getElementById("stop").disabled;
	}`)
	if s := evalStr(t, p, `() => document.getElementById("status").textContent`); !strings.HasPrefix(s, "stopped after") {
		t.Errorf("status = %q", s)
	}
	p.MustElement("#rnote .nx").MustClick()
	waitFor(t, p, "the ✕ dismisses it", quiet)
}
