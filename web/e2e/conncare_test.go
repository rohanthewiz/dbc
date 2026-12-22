package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// connCare: a connection given a label and a colour in the form wears them
// on its row, its tab, its name in the header and a line over the editor,
// with the label in words in each (N-354). An edit takes them off again
// while the tab is on the connection, and a tab on another connection has
// none of it.
//
// The connection is lite2's file under another name, removed at the end.
func connCare(t *testing.T, e *env, p *rod.Page) {
	waitConnected(t, p, "lite")
	defer p.MustSetViewport(1400, 900, 1, false)
	p.MustElement("#conn-add").MustClick()
	waitFor(t, p, "the + menu", `() => !!document.querySelector(".menu")`)
	menuPick(t, p, "Add a connection…")
	waitFor(t, p, "the form", `() => !!document.getElementById("cf-label")`)
	p.MustElement("#cf-driver").MustSelect("sqlite")
	p.MustElement("#cf-mode-f").MustClick()
	p.MustElement("#cf-name").MustInput("liteprod")
	p.MustElement("#cf-file").MustInput(filepath.Join(e.home, "lite2.db"))
	p.MustElement("#cf-label").MustInput("prod")
	p.MustElement(`.swatch[value="red"]`).MustClick()
	p.MustElement("#cf-readonly").MustClick()
	if got := evalStr(t, p, `() => document.querySelector(".carerow .hint").textContent`); got != "red" {
		t.Errorf("the picked colour is named %q", got)
	}
	shot(t, p, "care-form")
	p.MustElementR(".modal button", "^Save$").MustClick()
	waitConnected(t, p, "liteprod")

	// marks is what the page shows of the mark, one word per place: the
	// colours are compared with the theme's red, resolved by the browser
	const marks = `() => {
	  const probe = document.createElement("i");
	  probe.style.color = "var(--g3)";
	  document.body.append(probe);
	  const red = getComputedStyle(probe).color;
	  probe.remove();
	  const css = (s, k) => { const e = document.querySelector(s); return e ? getComputedStyle(e)[k] : ""; };
	  const out = [];
	  const row = '#conns .conn-item[data-conn="liteprod"]';
	  if (css(row + " .name", "color") === red) out.push("row");
	  if ((document.querySelector(row + " .clabel") || {}).textContent === "prod") out.push("row-label");
	  if (css("#active-conn", "color") === red) out.push("header");
	  const l = document.getElementById("conn-label");
	  if (l.getClientRects().length && l.textContent === "prod") out.push("header-label");
	  if (css("#editor-wrap", "borderTopColor") === red && css("#editor-wrap", "borderTopWidth") === "3px") out.push("line");
	  const tab = document.querySelector("#qtabs .qtab.on");
	  if (getComputedStyle(tab).boxShadow.includes(red)) out.push("tab");
	  const chip = document.querySelector("#qtabs .qchip"); // its connection's group says it for the tabs in it
	  if (tab.querySelector(".clabel") || (chip && chip.textContent.includes("(prod)"))) out.push("tab-label");
	  if (tab.title.includes("on liteprod (prod) — read-only")) out.push("tab-title");
	  if (document.getElementById("conn-ro").getClientRects().length) out.push("ro");
	  return out.join(" ");
	}`
	const all = "row row-label header header-label line tab tab-label tab-title ro"
	for _, w := range []int{1400, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, marks); got != all {
			t.Errorf("at %d px the page shows %q, want %q", w, got, all)
		}
		shot(t, p, map[int]string{1400: "care-1400", 420: "care-420"}[w])
	}
	p.MustSetViewport(1400, 900, 1, false)
	if b, err := os.ReadFile(filepath.Join(e.home, ".config", "dbc", "connections.toml")); err != nil ||
		!strings.Contains(string(b), `label = "prod"`) || !strings.Contains(string(b), `color = "red"`) ||
		!strings.Contains(string(b), "read_only = true") {
		t.Errorf("connections.toml (%v):\n%s", err, b)
	}

	// read-only (N-355): a write is refused in dbc's words, a read runs
	eval(t, p, `() => dbc.editor.setText("CREATE TABLE no_ro (a int)")`)
	p.MustElement("#run").MustClick()
	waitFor(t, p, "the refusal", `() => document.body.innerText.includes("liteprod is read-only (read_only = true), so dbc did not run CREATE")`)
	shot(t, p, "readonly-refused")
	before := gridSeq(t, p)
	eval(t, p, `() => dbc.editor.setText("SELECT 1 AS still_reads")`)
	p.MustElement("#run").MustClick()
	waitResult(t, p, before, "still_reads")

	// on another connection the page is plain, but for the row
	clickAt(t, p, `#conns .conn-item[data-conn="lite"]`, proto.InputMouseButtonLeft)
	waitConnected(t, p, "lite")
	// waited for: the header is drawn as the connect lands, the tab strip once
	// the connection's console has been fetched (app.js followConsole)
	waitFor(t, p, "only the row marked, on lite", `() => (`+marks+`)() === "row row-label"`)

	// back on it, the edit form has both, and takes them off a tab in use
	clickAt(t, p, `#conns .conn-item[data-conn="liteprod"]`, proto.InputMouseButtonLeft)
	waitConnected(t, p, "liteprod")
	rightClick(t, p, `#conns .conn-item[data-conn="liteprod"]`)
	menuPick(t, p, "Edit…")
	waitFor(t, p, "the edit form, filled", `() => !!document.getElementById("cf-label") &&
	  document.getElementById("cf-label").value === "prod" && document.querySelector('.swatch[value="red"]').checked &&
	  document.getElementById("cf-mode-f").checked && document.getElementById("cf-readonly").checked`)
	eval(t, p, `() => { document.getElementById("cf-label").value = ""; }`)
	p.MustElement(`.swatch[value=""]`).MustClick()
	// read-only is how its session was opened: not while a tab is on it
	p.MustElement("#cf-readonly").MustClick()
	p.MustElementR(".modal button", "^Save$").MustClick()
	waitFor(t, p, "the edit refused", `() => document.querySelector(".modal").innerText.includes("switch it to another connection first")`)
	p.MustElement("#cf-readonly").MustClick()
	p.MustElementR(".modal button", "^Save$").MustClick()
	waitFor(t, p, "the marks gone, but for read-only", `() => (`+marks+`)() === "ro"`)

	clickAt(t, p, `#conns .conn-item[data-conn="lite"]`, proto.InputMouseButtonLeft)
	waitConnected(t, p, "lite")
	eval(t, p, `() => dbc.api("DELETE", "/api/v1/conns/liteprod")`)
	waitFor(t, p, "liteprod removed", `() => !document.querySelector('#conns .conn-item[data-conn="liteprod"]')`)
}
