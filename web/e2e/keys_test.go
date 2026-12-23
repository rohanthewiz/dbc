package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// keysDialog: F1's list scrolls down and never to the side, and filters as
// you type (N-349).
func keysDialog(t *testing.T, _ *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	eval(t, p, `() => { if (document.activeElement) document.activeElement.blur(); }`)
	p.Keyboard.MustType(input.F1)
	waitFor(t, p, "the keys dialog, the filter ready", `() => document.activeElement === document.querySelector(".keysbox .hfilter")`)
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, `() => {
		  const l = document.querySelector(".keyhelp"), m = document.querySelector(".modal").getBoundingClientRect();
		  const over = [...l.querySelectorAll("dt, dd")].filter((x) => x.scrollWidth > x.clientWidth + 1).map((x) => x.textContent);
		  return l.scrollWidth <= l.clientWidth && l.scrollHeight > l.clientHeight * 2 && m.left >= 0 && m.right <= innerWidth && !over.length ? "" :
		    JSON.stringify([l.scrollWidth, l.clientWidth, l.scrollHeight, l.clientHeight, m.left, m.right, over]);
		}`); got != "" {
			t.Errorf("at %d px the list runs to the side, or does not scroll down: %s", w, got)
		}
		shot(t, p, fmt.Sprintf("keys-%d", w))
	}
	p.MustSetViewport(1400, 900, 1, false)

	p.Keyboard.MustType(input.PageDown)
	waitFor(t, p, "Page Down scrolls the list from the filter", `() => document.querySelector(".keyhelp").scrollTop > 100`)
	p.MustElement(".keysbox .hfilter").MustInput("COPY")
	waitFor(t, p, "what copies, then the other keys that say copy, under their headings", `() => {
	  const l = document.querySelector(".keyhelp"), rows = [...l.querySelectorAll("dl")].map((d) => d.textContent.toLowerCase());
	  const names = [...l.querySelectorAll(".pfound .pfname")].map((x) => x.textContent);
	  return l.scrollTop === 0 && names.includes("Copy the row") && rows.length > 0 && l.querySelectorAll("dt").length < 25 &&
	    rows.every((x) => x.includes("cop")) && [...l.querySelectorAll("h3")].some((h) => h.textContent === "Job tabs");
	}`)
	p.MustElement(".keysbox .hfilter").MustInput("zzz")
	waitFor(t, p, "nothing matches, and it says so", `() => !document.querySelector(".keyhelp dt") && document.querySelector(".keysbox > .hint").textContent.includes("nothing matches")`)
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "Esc clears the filter first", `() => document.querySelectorAll(".keyhelp dt").length > 80 && !document.querySelector(".pfound li") && document.querySelector(".keysbox .hfilter").value === ""`)
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "Esc closes second", `() => !document.querySelector(".modal")`)
}

// palette: F1, a few letters and Enter do a pane's command from the editor,
// preview a table, switch connections and open a script; and every command
// the page has does something when it is given from there (N-358).
func palette(t *testing.T, e *env, p *rod.Page) {
	defer p.MustSetViewport(1400, 900, 1, false)
	// the step before may have just closed a tab: until this one is drawn its
	// grid is empty, whatever result it has
	waitFor(t, p, "the tab on screen drawn", `async () => (await dbc.api("GET", dbc.wsPath(""))).hasResult === dbc.grid.hasResult()`)
	first := gridSeq(t, p) // which comes back at the end
	eval(t, p, `() => { window.e2eTab = dbc.state.tab.key; dbc.cmd.newTab(); }`)
	waitFor(t, p, "the new tab", `() => dbc.state.tab.key !== window.e2eTab && !dbc.grid.hasResult()`)
	waitConsole(t, p, "lite")
	eval(t, p, `() => dbc.editor.focus()`)
	find := func(q, first string) {
		t.Helper()
		p.Keyboard.MustType(input.F1)
		waitFor(t, p, "the palette", `() => document.activeElement === document.querySelector(".keysbox .hfilter")`)
		p.MustElement(".keysbox .hfilter").MustInput(q)
		waitFor(t, p, q+" finds "+first, `(x) => { const li = document.querySelector(".pfound li.cur .pfname"); return li && li.textContent === x; }`, first)
	}
	gone := func() { t.Helper(); waitFor(t, p, "the palette gone", `() => !document.querySelector(".keysbox")`) }

	// before there is a result it says what is missing, and stays
	find("transp", "Transpose the result")
	if got := evalStr(t, p, `() => document.querySelector(".pfound li.cur").innerText`); !strings.Contains(got, "no result yet") {
		t.Errorf("with no result the row reads %q", got)
	}
	p.Keyboard.MustType(input.Enter)
	waitFor(t, p, "why not, in the status bar", `() => document.querySelector(".keysbox") && /no result yet/.test(document.getElementById("status").textContent)`)
	p.Keyboard.MustType(input.Escape)
	waitFor(t, p, "Esc clears", `() => document.querySelector(".keysbox .hfilter").value === "" && !document.querySelector(".pfound li")`)
	p.Keyboard.MustType(input.Escape)
	gone()

	before := gridSeq(t, p)
	e.dbc(t, "lite", "DROP TABLE IF EXISTS pal_things; CREATE TABLE pal_things (id int, label text); INSERT INTO pal_things VALUES (1,'a'),(2,'b');"+
		"DROP TABLE IF EXISTS pal_refs; CREATE TABLE pal_refs (id int, at INTEGER PRIMARY KEY REFERENCES pal_refs (at)); INSERT INTO pal_refs VALUES (1, 5)")
	// the wait is for a read of the page's still going (the tab come back to
	// re-reads its tables); a transaction left open outlasts it
	t.Cleanup(func() {
		e.dbc(t, "lite", "PRAGMA busy_timeout = 3000; DROP TABLE IF EXISTS pal_things; DROP TABLE IF EXISTS pal_refs")
	})
	eval(t, p, `() => dbc.cmd.refresh()`)
	waitFor(t, p, "the table in the sidebar", `() => !!document.querySelector('#tables li[data-name="pal_things"]')`)
	find("pal_th", "pal_things")
	for _, w := range []int{1400, 420} {
		p.MustSetViewport(w, 900, 1, false)
		shot(t, p, "palette-table-"+strconv.Itoa(w))
	}
	p.MustSetViewport(1400, 900, 1, false)
	p.Keyboard.MustType(input.Enter)
	gone()
	waitResult(t, p, before, "id", "label")
	eval(t, p, `() => dbc.editor.focus()`)
	find("transp", "Transpose the result")
	p.Keyboard.MustType(input.Enter)
	gone()
	waitFor(t, p, "the grid turned on its side, with the focus", `() => dbc.grid.view().flip && document.activeElement.id === "grid"`)
	p.Keyboard.MustType('t')
	waitFor(t, p, "and back by its key", `() => !dbc.grid.view().flip`)

	// the arrows choose; a wide and a narrow look
	eval(t, p, `() => dbc.editor.focus()`)
	find("co", "Copy the value or range")
	p.Keyboard.MustType(input.ArrowDown)
	p.Keyboard.MustType(input.ArrowDown)
	p.Keyboard.MustType(input.ArrowUp)
	waitFor(t, p, "the second row lit", `() => document.querySelector(".pfound li.cur .pfname").textContent === "Copy the row" &&
	  document.activeElement.getAttribute("aria-activedescendant") === document.querySelector(".pfound li.cur").id`)
	for _, w := range []int{1400, 900, 420} {
		p.MustSetViewport(w, 900, 1, false)
		if got := evalStr(t, p, `() => { const l = document.querySelector(".keyhelp");
		  const cut = [...l.querySelectorAll(".pfound li:not(.off) .pfname")].filter((x) => x.scrollWidth > x.clientWidth + 1).map((x) => x.textContent);
		  return l.scrollWidth <= l.clientWidth && !cut.length ? "" : JSON.stringify([innerWidth, l.scrollWidth, l.clientWidth, cut]); }`); got != "" {
			t.Errorf("at %d px the rows run to the side or are cut: %s", w, got)
		}
		shot(t, p, "palette-"+strconv.Itoa(w))
	}
	p.MustSetViewport(1400, 900, 1, false)
	p.Keyboard.MustType(input.Escape)
	p.Keyboard.MustType(input.Escape)
	gone()

	// another connection, and back
	find("lite2", "lite2")
	p.Keyboard.MustType(input.Enter)
	gone()
	waitConnected(t, p, "lite2")
	find("lite", "lite")
	p.Keyboard.MustType(input.Enter)
	gone()
	waitConnected(t, p, "lite")
	waitConsole(t, p, "lite")

	// the page scores a match as the terminal does
	b, err := os.ReadFile("../../commands/testdata/scores.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := evalStr(t, p, `(js) => JSON.parse(js).filter((c) => dbc.palette.score(c.name, c.also, c.q) !== c.score)
	  .map((c) => c.name + " / " + c.q + " = " + dbc.palette.score(c.name, c.also, c.q) + ", want " + c.score).join("\n")`, string(b)); got != "" {
		t.Errorf("scored unlike the terminal:\n%s", got)
	}

	// Every command does something. prep readies what one needs to have
	// something to do; after puts back what it left. quiet are those that
	// cannot show here in one step, and what covers them instead.
	quiet := map[string]string{
		"stop": "needs a run going", "save": "for a script tab (script tabs)", "check": "for a script tab (script tabs)",
		"plan-browser": "opens a window", "new-tab": "above", "fit-col": "the columns fit already",
		"prev-result": "needs two result tabs (result tabs)", "next-result": "needs two result tabs (result tabs)",
		"plan-save": "a download's menu (transpose, export)", "definition": "needs an alias (go to and rename)",
		"learn": "its first opening is another step's to look at (learn sql)",
		// the assistant's agent unpacks itself into the test's home, and would
		// still be at it when the home is removed
		"chat": "starts the agent (fold the recent conversations)", "plan-ask": "the same (send the plan to the assistant)",
	}
	prep := map[string]string{
		"commit": `await tx()`, "rollback": `await tx()`,
		"redo":         `dbc.editor.appendStatement("SELECT 9"); dbc.editor.trigger("undo")`,
		"undo":         `dbc.editor.appendStatement("SELECT 9")`,
		"next-console": `await dbc.cmd.newConsole()`,
		"show-cols":    `press("-")`,
		"unfold":       `dbc.editor.trigger("editor.fold")`,
		"plan-back":    `dbc.cmd.showPlan()`,
		"fetch-more":   `await done(cut)`, "fetch-all": `await done(cut)`, "export-all": `await done(cut)`,
		"go-ref":   `await done("SELECT * FROM pal_refs"); press("ArrowRight"); await until(() => dbc.grid.hasRef())`,
		"error":    `dbc.editor.setText("SELECT nope FROM pal_things"); dbc.cmd.run(false); await until(() => dbc.cmd.hasSpot()); await idle(); dbc.editor.goTo(0)`,
		"unfilter": `press("Home"); dbc.grid.byCell(false); await until(() => dbc.grid.isFiltered())`,
	}
	after := map[string]string{
		// ended, not only asked for: the next command would find the tab busy.
		// And another result in place of the BEGIN's, which rerun would rerun
		"commit": `await ended()`, "rollback": `await ended()`,
		"zoom": `dbc.cmd.zoomResults(false)`, "row-height": `dbc.cmd.toggleRows()`,
		"counts":  `document.getElementById("row-counts").click(); await idle()`, // or every later run counts too
		"sidebar": `dbc.cmd.showSidebar()`, "theme": `dbc.cmd.toggleTheme()`, "log-fold": `dbc.cmd.toggleLog()`,
		"design": `await until(() => dbc.state.tab.design); dbc.cmd.closeTab(); await until(() => !dbc.state.tab.design)`,
		// the list must be gone before the text under it is replaced: Monaco
		// throws on a row it draws late
		"suggest":    `await until(() => document.querySelector(".suggest-widget.visible .monaco-list-row")); dbc.editor.trigger("hideSuggestWidget"); await sleep(100)`,
		"disconnect": `document.querySelector('#conns .conn-item[data-conn="lite"]').click()`,
		"fetch-more": `await done(rows)`, "fetch-all": `await done(rows)`, "export-all": `await done(rows)`,
		"go-ref": `await done(rows)`, "error": `await done(rows)`,
		"filter": `dbc.editor.focus()`, "only-value": `dbc.grid.unfilter()`, "not-value": `dbc.grid.unfilter()`,
	}
	var ids []string
	if err := json.Unmarshal([]byte(evalStr(t, p, `() => JSON.stringify(dbc.commands.all.map((c) => c.id))`)), &ids); err != nil || len(ids) < 50 {
		t.Fatalf("%d commands: %v", len(ids), err)
	}
	// those that leave the tab or its connection go last
	slices.SortStableFunc(ids, func(a, b string) int {
		late := func(id string) int { return slices.Index([]string{"close-result", "disconnect", "close-tab"}, id) }
		return late(a) - late(b)
	})
	for _, id := range ids {
		if quiet[id] != "" {
			continue
		}
		waitConnected(t, p, "lite")
		if got := evalStr(t, p, strings.NewReplacer("PREP", prep[id], "AFTER", after[id]).Replace(`async (id) => {
		  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
		  const until = async (f, ms = 3000) => { for (const end = Date.now() + ms; Date.now() < end; await sleep(15)) if (f()) return true; return false; };
		  const idle = () => until(() => document.getElementById("busy").hidden && !dbc.state.busy);
		  const press = (key) => { dbc.grid.focus(); document.getElementById("grid").dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true })); };
		  const done = async (sql) => { const n = dbc.grid.view().seq; dbc.editor.setText(sql); dbc.cmd.run(true); await until(() => dbc.grid.view().seq !== n && dbc.grid.hasResult()); await idle(); };
		  const tx = async () => { dbc.editor.setText("BEGIN"); dbc.cmd.run(false); await until(() => dbc.state.tab.held && dbc.state.tab.held.tx); await idle(); };
		  const rows = "SELECT 1 AS n, 2 AS m UNION ALL SELECT 3, 4";
		  const cut = "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 1100) SELECT i, i AS j FROM n";
		  const ended = async () => { await until(() => !dbc.state.tab.held); await done(rows); };
		  const shows = () => [document.documentElement.outerHTML, dbc.editor.text(), JSON.stringify(dbc.grid.view()), dbc.logText(), dbc.editor.selection(),
		    document.activeElement && document.activeElement.id].join("\n");
		  const c = dbc.commands.all.find((x) => x.id === id);
		  dbc.modal.close(); dbc.menu.close();
		  if (!dbc.grid.hasResult()) await done(rows);
		  if (!dbc.cmd.hasPlan()) { dbc.editor.setText("SELECT id FROM pal_things"); dbc.cmd.explain(false); await until(() => dbc.cmd.hasPlan()); await idle(); }
		  dbc.cmd.showResults();
		  dbc.editor.setText("select t.id,\n  t.label\nfrom pal_things t\nwhere t.id > 0");
		  dbc.editor.focus();
		  PREP;
		  await sleep(30);
		  const why = dbc.commands.lacks(c);
		  if (why) return "cannot run: " + why;
		  let was = shows();
		  await until(() => { const now = shows(), same = now === was; was = now; return same; });
		  dbc.commands.perform(c);
		  const did = await until(() => shows() !== was);
		  await sleep(30); await idle();
		  dbc.modal.close(); dbc.menu.close();
		  AFTER;
		  if (dbc.state.tab.held) return "left a transaction open: " + JSON.stringify(dbc.state.tab.held) + dbc.logText().split("\n").slice(-4).join(" | ");
		  return did ? "" : "changed nothing";
		}`), id); got != "" {
			t.Errorf("%s: %s", id, got)
		}
	}
	// the last closed the tab: the first is back, its own result in the grid
	waitFor(t, p, "the first tab back", `(seq) => dbc.state.tab.key === window.e2eTab && dbc.grid.view().seq === seq`, first)
	waitConsole(t, p, "lite")
	// and it is upright: transpose (above) turned the closed tab's grid, and
	// an empty tab used to come up the way the one before it was
	if got := evalStr(t, p, `() => String(dbc.grid.view().flip) + document.getElementById("flip-btn").getAttribute("aria-pressed")`); got != "falsefalse" {
		t.Errorf("the closed tab's transposed grid was left to the next: %s", got)
	}
}

// sqlColours: the editor's SQL wears the page's palette in every dialect and
// both themes (N-351); and the small wordings of N-352.
func sqlColours(t *testing.T, _ *env, p *rod.Page) {
	defer eval(t, p, `() => { dbc.editor.setDriver("sqlite"); dbc.editor.setText(""); }`)
	eval(t, p, `() => dbc.editor.setText("SELECT count(*) FROM a JOIN b ON a.x = b.x WHERE a.n LIKE 'q' AND b.n IS NULL")`)
	// what goes between a buffer and a statement appended to it, by the cases
	// the server's lexer is tested with
	gaps, err := os.ReadFile("../../sqlsplit/testdata/gap.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := evalStr(t, p, `(s) => { const all = JSON.parse(s); return (all.length < 10 ? "only " + all.length + " cases" : "") +
	  all.filter((c) => dbc.sqlGap(c.sql, c.driver || "") !== c.gap).map((c) => JSON.stringify([c, dbc.sqlGap(c.sql, c.driver || "")])).join("; "); }`, string(gaps)); got != "" {
		t.Errorf("dbc.sqlGap differs from sqlsplit's Gap: %s", got)
	}
	theme := evalStr(t, p, `() => document.documentElement.dataset.theme || ""`)
	defer eval(t, p, `(th) => { document.documentElement.dataset.theme = th; dbc.editor.retheme(); }`, theme)
	for _, th := range []string{"light", "dark"} {
		eval(t, p, `(th) => { document.documentElement.dataset.theme = th; dbc.editor.retheme(); }`, th)
		for _, driver := range []string{"sqlite", "postgres", "mysql"} {
			eval(t, p, `(d) => dbc.editor.setDriver(d)`, driver)
			waitFor(t, p, th+" "+driver+": the page's colours", `() => {
			  const probe = document.createElement("i"); document.body.append(probe);
			  const v = (n) => { probe.style.color = "var(--" + n + ")"; return getComputedStyle(probe).color; };
			  const want = { SELECT: "accent", FROM: "accent", JOIN: "accent", LIKE: "accent", AND: "accent", IS: "accent", NULL: "accent",
			    count: "fg", "'q'": "warn", "=": "accent" };
			  const spans = [...document.querySelectorAll(".view-lines .view-line span span")];
			  const bold = (w) => { const s = spans.find((x) => x.textContent.trim() === w); return s && Number(getComputedStyle(s).fontWeight) >= 600; };
			  const bad = Object.entries(want).filter(([w, c]) => {
			    const s = spans.find((x) => x.textContent.trim() === w);
			    return !s || getComputedStyle(s).color !== v(c);
			  });
			  window.e2eBad = JSON.stringify(bad.map(([w]) => { const s = spans.find((x) => x.textContent.trim() === w); return [w, s && getComputedStyle(s).color]; }));
			  probe.remove();
			  return !bad.length && bold("JOIN") && bold("LIKE") && !bold("=");
			}`)
		}
	}
	shot(t, p, "sql-colours")

	// one row is a row, and a new tab says one thing in the log, not two
	eval(t, p, `() => { dbc.editor.setDriver("sqlite"); dbc.editor.setText("SELECT 1 AS solo"); }`)
	before := gridSeq(t, p)
	p.MustElement("#run").MustClick()
	waitResult(t, p, before, "solo")
	waitFor(t, p, "1 row", `() => /— 1 row$/.test(document.querySelector("#log").lastElementChild.textContent) && /^1 row in /.test(document.getElementById("status").textContent)`)
	logged := func() string { return evalStr(t, p, `() => document.querySelector("#log").innerText`) }
	had := strings.Count(logged(), "console:")
	eval(t, p, `() => dbc.cmd.newTab()`)
	waitConsole(t, p, "lite")
	if log := logged(); strings.Count(log, "console:") != had {
		t.Errorf("a new tab logged its console: %q", log)
	}
	eval(t, p, `() => dbc.cmd.closeTab()`)
}
