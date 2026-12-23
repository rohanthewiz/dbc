// dbc web — boot, the event stream, the commands and the keys. Loaded last:
// core.js, ui.js, editor.js and grid.js have set up their pieces of
// window.dbc by now.
//
// The server owns the rules and the rendering; the page owns only what must
// be live. The flow:
//
//   boot ─► the window: reattach (ids kept in sessionStorage, so a reload
//           keeps every tab's pinned session) or open a new one
//        ─► claim the saved query tabs (web.bytdb) no other browser tab of
//           dbc web holds, and show them in their saved order — or, when
//           another holds them all, a fresh tab (see web/claims.go)
//        ─► EventSource on /api/v1/win/<id>/events — ONE per window, for
//           every query tab (see web/hub.go for why)
//        ─► on the first open: activate the saved active tab
//
//   activate(tab) ─► its editor document; its workspace opened on first
//                    use (lazily: a saved tab costs nothing until shown);
//                    its state, result (the grid's view restored) and plan
//
//   Run ─► POST /api/v1/ws/<active ws>/run {buffer, caret, selection, all}
//          409/400 → refused; the server has already logged why
//          200     → notes, ticks and the outcome arrive as events:
//                    "busy" … "tick"* … "run" {hasResult} ─► grid.load()
//
// Every event on the stream is {type, ws, data}, handled by one switch in
// onEvent: the active query tab's are drawn; a background tab's mark its
// tab (busy, done) and prefix their log lines with its title; the
// assistant's (no ws, chat.*) go to chat.js.
(function () {
  "use strict";

  const dbc = window.dbc;
  const { api, log, setStatus, state, el } = dbc;
  const { keyOf } = dbc.commands; // the key shown beside a menu row

  // sessionStorage keys: the window, and each query tab's workspace. Per
  // browser tab, so two browser tabs of dbc web are two windows.
  const WIN_KEY = "dbc.win";
  const wsKey = (key) => "dbc.ws." + key;

  // tabs are the query tabs, in strip order:
  //   {key, title, conn, buffer, ws, busy, done, failed, held, status, level, grid, planOpen, lost,
  //    cdb, console, script}
  // key is the saved tab's id (web.bytdb); ws its workspace, "" until
  // first shown. buffer is kept only while the tab is in the background.
  // cdb and console: the SQL console the tab shows — its database
  // {host, database, label, names} and its name — unset before the tab's
  // connection has said which database it is on (see "consoles" below).
  // planOpen: its results pane was on the plan — saved in the layout's
  // "plans" key (see savePlans), so a reload lands back on it.
  // lost: another browser tab of dbc web took this tab over (the server
  // refused a save, or a reclaim, with "held"), so its copy here is no
  // longer saved — see markLost.
  // script: set, it is a SCRIPT TAB — it edits that Go script (scripts.js)
  // rather than SQL, its title is the script's name, and it never connects:
  // a script names its own connections (see "script tabs" below).
  // pipeline: set, it is a PIPELINE TAB — the canvas (pipelines.js) edits
  // that pipeline file in place of the editor; like a script tab it never
  // connects, and its runs are the server's engine's (see "pipeline tabs").
  // job: set, it is a JOB TAB — a DAG of pipelines (jobs.js) on the same
  // kind of canvas, with its runs a face of the tab (see "job tabs").
  // design: set, it is a DESIGN TAB — a query tab whose editor is the
  // query designer's canvas (designer.js); the editor document holds the
  // SQL the design writes, so it runs and explains as any query tab
  // (see "design tabs").
  let tabs = [];
  const tabOf = (ws) => tabs.find((t) => t.ws && t.ws === ws);

  const $ = (id) => document.getElementById(id);
  const els = {
    conns: $("conns"), tables: $("tables"), tableCount: $("table-count"),
    rowCounts: $("row-counts"), rowCountsBox: $("row-counts-box"),
    tableFilter: $("table-filter"), tableSchema: $("table-schema"), schemaList: $("schema-list"),
    dbFilter: $("db-filter"), tableDb: $("table-db"), dbList: $("db-list"),
    findFilter: $("find-filter"), tableFind: $("table-find"), findLabel: $("find-label"),

    active: $("active-conn"), tx: $("tx"), txWord: $("tx-word"), txCommit: $("tx-commit"), txRollback: $("tx-rollback"), busy: $("busy"),
    run: $("run"), runMenu: $("run-menu"), stop: $("stop"), history: $("history-btn"),
    check: $("check-btn"), save: $("save-btn"), rsets: $("rsets"),
    qtabs: $("qtabs"), theme: $("theme-btn"), help: $("help-btn"),
    splitter: $("splitter"), work: document.querySelector(".work"),
    app: document.querySelector(".app"), sidebar: document.querySelector(".sidebar"),
    sideSplit: $("side-split"), sideFold: $("side-fold"),
    sideConns: $("side-conns"), sideHsplit: $("side-hsplit"),
    // logBox is what the results | log bar sizes: the log's header and its lines
    logSplit: $("log-split"), log: $("log"), logBox: $("logbox"), results: $("results"),
    note: $("rnote"),
  };

  // setBusy: Run steps back while the tab's one run slot is taken, and Stop
  // is lit (N-353). aria-disabled rather than disabled: a disabled button
  // drops the keyboard's focus, and a run of a few milliseconds would throw
  // it away under someone who pressed Enter on Run. Not on a pipeline or job
  // tab, whose runs are the engine's, which can queue one behind another.
  function setBusy(busy) {
    if (busy && !state.busy) setDrawer(false); // a run from the sidebar shows in the results, which it covers
    state.busy = busy;
    els.busy.hidden = !busy;
    els.stop.disabled = !busy && !document.querySelector(".conn-item.connecting");
    const t = state.tab, hold = busy && !(t && (t.pipeline || t.job));
    els.run.setAttribute("aria-disabled", hold ? "true" : "false");
    if (!busy && noteRun) { noteRun = null; drawNote(); }
  }

  // ── the note over the grid ─────────────────────────────────────────────
  // The grid keeps the last good result while a run is going and after one
  // that failed, and on its own reads as the answer to what was just run
  // (N-347, N-353). This line over it says otherwise, and the rows under it
  // are dimmed while they are an earlier run's. The server decides which
  // (workspace/outcome.go), so the TUI says the same.
  //
  //   ◌ query 3.2s                                        ■ Stop
  //   ✖ query failed after 2ms: no such table: cat        ×
  //     the previous result is below
  //
  // noteRun is the run going ({text, behind}, from its ticks — so one over
  // within the first says nothing, and the grid does not jump for it);
  // noteFail the last one's failure (the result set's, with its tabs).
  let noteRun = null, noteFail = null;
  function drawNote() {
    const box = els.note, n = noteRun || noteFail;
    els.results.classList.toggle("behind", !!(n && n.behind));
    const kind = !n ? "" : n === noteRun ? "run" : n.stopped ? "stopped" : "failed";
    box.hidden = !n;
    // a tick changes the time only: the Stop under the pointer must be the
    // same button when the press ends as when it began
    if (kind === "run" && box.dataset.kind === "run") {
      box.querySelector(".nt").textContent = n.text;
      return;
    }
    box.dataset.kind = kind;
    box.className = "rnote " + kind;
    box.replaceChildren();
    if (!n) { drawSpot(); return; }
    const text = el("div", "nbody", el("span", "nt", n.text));
    if (kind === "run") {
      const b = el("button", { type: "button", class: "nstop", title: "Stop the run (Ctrl+K)" }, "■ Stop");
      b.addEventListener("click", stop);
      box.append(el("span", { class: "ng", "aria-hidden": "true" }, "◌"), text, b);
      return;
    }
    if (n.behind) text.append(el("span", "nprev", "the previous result is below"));
    const go = el("button", { type: "button", class: "ngo", title: "Put the caret where the statement went wrong (F8)" });
    go.addEventListener("click", gotoError);
    const x = el("button", { type: "button", class: "nx", "aria-label": "Dismiss", title: "Dismiss: back to the previous result (Esc)" }, "×");
    x.addEventListener("click", dismissNote);
    box.append(el("span", { class: "ng", "aria-hidden": "true" }, kind === "failed" ? "✖" : "■"), text, go, x);
    drawSpot();
  }

  // ── where the error is ───────────────────────────────────────────────
  // A failure's spot is the place in its statement that the engine tripped
  // over (workspace/errspot.go, web/resulttabs.go errSpot). drawSpot finds the
  // statement in the document on screen, marks the place there, and puts
  // "→ line 3" on the note. It is done again at every change of the text, so a
  // statement that was edited since loses its mark, and an undo brings it back.
  let spotDoc = "";   // the document with the mark
  let spotAt = -1;    // where in it the caret goes; -1 without a place
  function drawSpot() {
    const t = state.tab, s = noteFail && noteFail.spot, key = dbc.editor.docKey();
    const at = s && t && !t.script && !t.pipeline && !t.job && !t.design ? findSpot(s, dbc.editor.text()) : -1;
    if (spotDoc && (at < 0 || spotDoc !== key)) { dbc.editor.setMarkers(spotDoc, []); spotDoc = ""; }
    spotAt = at < 0 ? -1 : at + s.caret;
    if (at >= 0) {
      dbc.editor.setMarkers(key, [{ severity: "error", msg: s.msg, span: [at + s.from, at + s.to], whole: !s.exact }]);
      spotDoc = key;
    }
    const go = els.note.querySelector(".ngo");
    if (!go) return;
    go.hidden = at < 0;
    if (at >= 0) go.textContent = "→ line " + lineOf(dbc.editor.text(), spotAt);
  }
  const lineOf = (text, at) => text.slice(0, at).split("\n").length;

  // findSpot is where in text the statement of spot s is now, or -1: workspace
  // Spot.Find, for a page without the splitter. Of the same statements it is
  // the one nearest to where it ran, and the same means between two
  // semicolons, comments aside: one that was added to is another statement.
  // Only a selected part may be inside a longer one.
  const STMT_BEFORE = /(^|;)\s*(--[^\n]*\n\s*|\/\*[^]*?\*\/\s*)*$/, STMT_AFTER = /^\s*(--[^\n]*(\n\s*|$)|\/\*[^]*?\*\/\s*)*(;|$)/;
  function findSpot(s, text) {
    let best = -1, was = -1;
    for (let i = text.indexOf(s.stmt); i >= 0; i = text.indexOf(s.stmt, i + 1)) {
      if (was < 0) was = s.at < 0 ? 0 : unitsAt(text, s.at);
      const end = i + s.stmt.length;
      const whole = STMT_BEFORE.test(text.slice(Math.max(0, i - 400), i)) && STMT_AFTER.test(text.slice(end, end + 400));
      if (!whole && !(s.part && i === was)) continue;
      if (best < 0 || Math.abs(i - was) < Math.abs(best - was)) best = i;
    }
    return best;
  }
  // unitsAt turns a byte offset into text into a string index
  const unitsAt = (text, n) => new TextDecoder().decode(new TextEncoder().encode(text).subarray(0, n)).length;

  // gotoError is F8, and the note's button. A script tab's errors are its
  // check's, which Monaco steps through by the same key.
  function gotoError() {
    if (state.tab && state.tab.script) { dbc.editor.trigger("editor.action.marker.nextInFiles"); return; }
    if (spotAt < 0) {
      setStatus(noteFail && noteFail.spot ? "the statement that failed is not in the editor as it was run" : "no failed statement to go to", "warn");
      return;
    }
    setStatus("line " + lineOf(dbc.editor.text(), spotAt) + ": " + noteFail.spot.msg, "err");
    dbc.editor.goTo(spotAt);
  }

  // dismissNote takes a failure's note down, for good: the server forgets it
  // too, or the next look at the tab would bring it back.
  function dismissNote() {
    if (!noteFail) return false;
    resultTabOp("dismiss", 0);
    dbc.grid.focus();
    return true;
  }

  // connFail is the connections whose last try failed: row name → why. The
  // row wears a ✖ until the next try, from any tab of this window.
  const connFail = new Map();
  function connTried(name, why) {
    const b = connItem(name);
    if (!b) return;
    if (why) connFail.set(b.dataset.conn, why); else connFail.delete(b.dataset.conn);
    markInUse();
  }
  // connLanded reads a "conn" event for it. A connect the user stopped is
  // not a failure, and nor is a re-read's of the connection the tab is on.
  function connLanded(d) {
    if (!d.tried) return;
    if (d.level === "err" && !(d.connected && d.active === d.tried)) connTried(d.tried, d.status);
    else if (!d.failed) connTried(d.tried, "");
  }

  // ── the sidebar ────────────────────────────────────────────────────────
  // connItem is the Connections list's row for name: its own, or, for a
  // connection derived onto another of a Postgres or MySQL server's
  // databases ("ProdDr/analytics"), its base's — the longest row name that,
  // with a "/", starts it — or null. The server resolves derived names the
  // same way (config.ConnByName), and DERIVES is its SupportsDatabases.
  const DERIVES = /^(postgres|postgresql|pg|pgx|mysql|mariadb)$/i;
  function connItem(name) {
    let best = null;
    for (const b of els.conns.querySelectorAll(".conn-item")) {
      const c = b.dataset.conn;
      if (c === name) return b;
      if (DERIVES.test(b.dataset.driver || "") && name.length > c.length + 1 &&
          name.startsWith(c + "/") && (!best || c.length > best.dataset.conn.length)) best = b;
    }
    return best;
  }

  // careOf is the label and colour that mark connection name (config.Care),
  // read from its row, so another database of a server has its server's:
  // {label, color, readOnly}, the first two "" when unset.
  function careOf(name) {
    const b = name ? connItem(name) : null;
    return { label: (b && b.dataset.label) || "", color: (b && b.dataset.color) || "", readOnly: !!(b && b.dataset.readonly) };
  }

  // drawCare marks the page for name, the connection the tab on screen is
  // on ("" for none, as in a script, pipeline or job tab): its name in the
  // header in its colour, its label written out beside it, and a line over
  // the editor.
  //
  //   dbc  ProdDr prod        ▶ Run  …
  //   ─────────────────────────────────
  //    Query 1 prod   Query 2
  //   ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ .editor-wrap[data-color]
  function drawCare(name) {
    const c = careOf(name), chip = $("conn-label");
    for (const e of [els.active, chip, $("editor-wrap")]) {
      if (c.color) e.dataset.color = c.color; else delete e.dataset.color;
    }
    chip.textContent = c.label;
    chip.hidden = !c.label;
    $("conn-ro").hidden = !c.readOnly;
  }
  // onNoConn: a tab whose code names its own connections, so it is on none
  const onNoConn = (t) => !!(t && (t.script || t.pipeline || t.job));

  // markActive marks the active connection's row, and the row of the one
  // being connected to. A connection onto another of a server's databases
  // ("ProdDr/analytics", see config.DatabaseSep) has no row of its own:
  // its base's row is the one marked, and the header names the database.
  function markActive(name, connecting) {
    const base = connItem(name), toward = connecting ? connItem(connecting) : null;
    for (const b of els.conns.querySelectorAll(".conn-item")) {
      b.classList.toggle("active", b === base && !connecting);
      b.classList.toggle("connecting", b === toward);
      if (b === base) {
        state.driver = b.dataset.driver || "";
        dbc.editor.setDriver(state.driver);
      }
    }
    if (!connecting) {
      dbc.editor.warm(name);
      // a disconnected tab (Disconnect in the Connections menu) says so,
      // muted, rather than leaving the header blank
      els.active.textContent = name || "not connected";
      els.active.classList.toggle("none", !name);
      drawCare(name);
    }
    els.stop.disabled = !state.busy && !connecting;
    markInUse();
  }

  // markInUse marks the rows OTHER query tabs are on — in this window or
  // another — from the server's latest "inuse" snapshot (web/inuse.go): a
  // dimmer copy of the active row's bar, and a tooltip naming them. Such a
  // connection is open even when this tab is not on it, and this tab's
  // Disconnect leaves it open (handleDisconnect), so a row without the
  // bright bar is not "not connected" when it has this one.
  //
  // The snapshot lists every tab, the one on screen included: which tab
  // that is changes without a round trip (a click on the strip), so it is
  // left out here, by state.ws, and redrawn on each switch (renderTabs).
  // A tab on another of a server's databases ("ProdDr/analytics") marks
  // its base's row, as markActive does, and the tooltip names the database.
  //
  //   ┃ local-pg     postgres    this tab's connection (.active)
  //   ╎ reports      postgres    another tab's (.inuse): "also open in Query 2"
  //     demo-lite      sqlite    no tab on it
  let inuse = [];
  function markInUse() {
    const on = new Map(); // row → {names: [own tabs' titles], away: other windows' tab count}
    for (const u of inuse) {
      if (u.ws && u.ws === state.ws) continue; // the tab on screen: markActive's bar
      const b = connItem(u.conn);
      if (!b) continue;
      if (!on.has(b)) on.set(b, { names: [], away: 0 });
      const who = on.get(b);
      const db = u.conn !== b.dataset.conn ? " (" + u.conn.slice(b.dataset.conn.length + 1) + ")" : "";
      const t = u.ws ? tabOf(u.ws) : null;
      if (t) who.names.push(t.title + db);
      else who.away++; // another window's tab: its title is that window's to know
    }
    for (const b of els.conns.querySelectorAll(".conn-item")) {
      // the row's own tooltip (conns.js: "added here; …"), kept the first
      // time through so redraws do not stack the in-use line onto it
      if (!("baseTitle" in b.dataset)) b.dataset.baseTitle = b.title || "";
      const who = on.get(b);
      b.classList.toggle("inuse", !!who);
      let line = "";
      if (who) {
        const parts = who.names.slice();
        if (who.away) parts.push(who.away === 1 ? "a tab in another browser window" : who.away + " tabs in other browser windows");
        const n = who.names.length + who.away;
        line = "also open in " + listOf(parts) + " — its connection stays open while " +
          (n > 1 ? "they are" : "that tab is") + " on it";
      }
      const why = connFail.get(b.dataset.conn) || "";
      b.classList.toggle("failed", !!why);
      b.title = [why, line, b.dataset.baseTitle].filter(Boolean).join("\n");
    }
  }

  // listOf joins words as a sentence does: "a", "a and b", "a, b and c".
  function listOf(xs) {
    return xs.length < 2 ? xs.join("") : xs.slice(0, -1).join(", ") + " and " + xs[xs.length - 1];
  }

  // The tables list: a click selects, a double-click (or Enter) previews
  // the first 100 rows — the TUI's gestures — c lists the table's
  // information_schema.columns in the grid, e diagrams it and its
  // neighbours (erdview.js), and the right-click menu offers those and
  // inserts or copies the name. The heading's ERD button diagrams them all.
  //
  // The sidebar below the Connections list is drawn from the server's
  // sideState (web/hub.go): the database and schema pickers, then the
  // tables. It comes in two shapes:
  //
  //   - side.navigable (Postgres): the tables are ONE schema's (side.schema,
  //     "" for every schema, which side.allowAll says the database is small
  //     enough for). Picking a schema asks the server for its tables (POST
  //     /schema); they arrive as a "conn" event, as a connect's do. Picking
  //     a database is a connect to that database's connection.
  //   - otherwise: the tables are the whole catalog, and picking a schema
  //     filters them on the page with no round trip.
  //
  //	┌ Tables · 12 / 340 ───── ERD ┐
  //	│ db     [analytics_______] │  #db-filter: hidden with one database
  //	│ schema [sales___________] │  #table-filter: hidden with one schema
  //	│ table  [ord_____________] │  #find-filter: narrows #tables as you type
  //	│ orders (~1.2M)            │  #tables: the picked schema's tables
  //	└───────────────────────────┘
  let side = { tables: [] };
  let allTables = [];
  // loadingSchema: a schema pick is in flight; the list says so until the
  // "conn" with its tables lands (or the request fails)
  let loadingSchema = false;

  // A CONNECT DRAWS THE SIDEBAR TWICE. Its first "conn" lands on the open
  // connection with side.loading set and nothing listed; a second brings
  // the databases, schemas and tables once they are read (web/hub.go,
  // workspace.CatalogLoaded):
  //
  //	"conn" {loading}  ─► list: "loading tables…"; the pickers left as they were
  //	"conn" {loaded}   ─► pickers and list drawn; a Tab pick's keyboard moves on
  //
  // The pickers are NOT redrawn for the first. It has no databases or
  // schemas to draw them from, so they would be hidden — the box the
  // keyboard is in among them, after a database picked with Tab — only to
  // come back a moment later; and dbPicker.landed would settle the Tab
  // pick against a sidebar that has no boxes yet. For that moment the
  // boxes still show the connection before's, as they did for the whole
  // of the connect when it read the catalog itself; a pick made in them
  // is refused by the server ("still reading … catalog") and says so.
  // starters are the ways to start that the empty results pane offers
  // (grid.js): the server's, and only in a query tab, whose run is theirs.
  dbc.starters = () => {
    const t = state.tab;
    return t && !t.script && !t.pipeline && !t.job && !t.design && side.starters || [];
  };
  // start does one of them. The sample goes into the editor first, where it
  // can be changed and run again; after what is there, if anything is.
  dbc.cmd.start = (w) => {
    if (!w.sql) { dbc.commands.perform(dbc.commands.get(w.id)); return; }
    const text = dbc.editor.text().trim();
    if (!text || text === w.sql) dbc.editor.setText(w.sql);
    else dbc.editor.appendStatement(w.sql);
    dbc.commands.perform(dbc.commands.get("run"));
  };

  function showSide(s) {
    side = s || { tables: [] };
    allTables = side.tables || [];
    loadingSchema = false;
    drawModes();
    drawRowCountsBox();
    if (!side.loading) {
      dbPicker.draw();
      drawSchemaFilter();
    }
    drawFindBox();
    drawTables();
    if (side.openLater) askCols();
    dbc.grid.hint(); // the ways to start are the connection's too
    // last: a database picked with Tab moves the keyboard on to the boxes
    // just drawn for it — once they are (not while its catalog loads)
    if (!side.loading) dbPicker.landed();
  }

  // ── the "rows" box ─────────────────────────────────────────────────────
  // Row counts are off until the box is ticked: each is an exact count(*),
  // a scan of the table (db/rowcount.go). The switch is the tab's on the
  // server (Workspace.ShowRowCounts), so the box follows whichever tab is
  // on screen — side.rowCounts, from its sideState — and a new tab starts
  // unticked.
  //
  // t.counting marks a counting on its way for that tab, so the label can
  // pulse while it runs (a big schema takes seconds):
  //
  //	tick on ─► counting: true ─► POST /rowcounts ─► … ─► "counts" ─► false
  //	"conn" with the box on and tables to count ─► true ─► "counts" ─► false
  //
  // Every counting ends in a "counts" event, failed or not (web/hub.go), so
  // the mark cannot be left on.
  function drawRowCountsBox() {
    els.rowCounts.checked = !!side.rowCounts;
    els.rowCountsBox.classList.toggle("counting", !!(state.tab && state.tab.counting));
  }

  // countsComing reports whether a "conn" event will be followed by a
  // counting: the box is on and something in the list can be counted
  // (views never are).
  const countsComing = (d) => !!(d.rowCounts && !d.failed && (d.tables || []).some((t) => !t.view));

  els.rowCounts.addEventListener("change", () => {
    const t = state.tab, on = els.rowCounts.checked;
    if (!t || !t.ws) return;
    // optimistic: ticking on marks the counting at once, and only ever
    // clears it after — the response (nothing to count) or the "counts"
    // event, whichever comes first. A small schema's "counts" can beat
    // the response, so the response never sets the mark, only clears it.
    side.rowCounts = on;
    t.counting = on;
    drawRowCountsBox();
    api("POST", dbc.wsPath("/rowcounts"), { on }).then((r) => {
      if (!r || !r.counting) t.counting = false;
      if (t === state.tab) drawRowCountsBox();
    }).catch((e) => {
      log("err", e.message);
      side.rowCounts = !on;
      t.counting = false;
      if (t === state.tab) drawRowCountsBox();
    });
  });

  // schemaTotal is how many tables the database has: the server's per-schema
  // counts where it sends them, else the list itself, which is then whole.
  // null when the server could not count them in time and sent the schema
  // names alone (each count -1, db.TablesUnknown): a big database's
  // fallback, where a sum of what is known would claim a total it is not.
  function schemaTotal() {
    if (!side.navigable) return allTables.length;
    const schemas = side.schemas || [];
    if (schemas.some((s) => s.tables < 0)) return null;
    return schemas.reduce((n, s) => n + s.tables, 0);
  }

  // drawTables (re)draws the list: allTables narrowed to the picked
  // schema, then to what the find box holds. The count beside the heading
  // says "· shown / all" while a schema is picked, so a narrowed list is
  // never mistaken for the whole; it counts the schema's tables, not the
  // find's matches — the find box's own accent border marks that
  // narrowing, as the schema box's marks a pick.
  //
  // The list is three headed, foldable sections — Tables, Views, Routines
  // — so all three are in sight at once (the TUI's, tui/sections.go):
  //
  //	▾ Tables · 34        li.shead[data-section]: a click or Enter folds it
  //	  orders             li[data-name]: a table, as before
  //	▸ Views · 3          folded as a tab starts
  //	▸ Routines           folded as a tab starts: nothing is read until it opens
  //
  // Tables and views both come in the "conn" event's list, so their folds
  // read nothing (POST /section remembers them for the tab); Routines'
  // fold is the routines switch, and opening it reads them (routines
  // below). The find box narrows every section; a section's header stays
  // while it has a match.
  //
  // A FIND LOOKS UNDER THE FOLDS. A folded Tables or Views section still
  // has every row on the page, so its fold is only what is drawn — a find
  // that skipped it would answer "no name matches" for a table that is
  // right there. While a find is typed, a folded section with a match
  // lists it under a hollow caret, "peeking":
  //
  //	find "legac", Tables folded:
  //	▿ Tables · 34        li.shead.peek: folded, shown for the find
  //	  legacy_orders
  //	Esc ─► ▸ Tables · 34 (the fold was never changed)
  //
  // The tab's fold (side.tablesOpen / viewsOpen) is left alone, so
  // clearing the find folds the section back, and a click on a peeking
  // header opens it for good (▾), as it would with no find. Routines are
  // the one section a find cannot look under: folded, they are not read
  // (the fold is the routines switch), so the no-match note says they
  // were not searched rather than read them for a keystroke.
  function drawTables() {
    const pick = schemaPick();
    const inPick = side.navigable || pick === null ? allTables : allTables.filter((t) => t.schema === pick);
    const total = schemaTotal();
    els.tables.replaceChildren();
    // uncounted (total null): the shown tables alone, with no "/ all"
    els.tableCount.textContent = total === null ? (inPick.length ? "· " + inPick.length : "")
      : !total ? "" : pick === null ? "· " + total : "· " + inPick.length + " / " + total;
    const find = els.tableFind.value.trim();
    els.findFilter.classList.toggle("on", find !== "");
    if (loadingSchema) {
      els.tables.append(el("li", "none", "loading " + schemaLabel(pick === null ? "all schemas" : pick) + "…"));
      return;
    }
    // connected, the catalog still on its way: a connect's "conn" lands on
    // the open connection, and a second one brings the pickers and tables
    // (sideState.Loading, web/hub.go). Said, so the empty list is not read
    // as an empty database.
    if (side.loading && state.active) {
      els.tables.append(el("li", "none", "loading tables…"));
      return;
    }
    // connected with the catalog left unread on purpose: the connection's
    // introspect is "off" (sideState.Unread, workspace.CatalogUnread), so
    // nothing is read until a refresh. Said, with the refresh one click
    // away, so the empty list is taken neither for an empty database nor
    // for a read that failed. A script tab falls through to its own words
    // below, as it does while loading.
    if (side.unread && state.active && !(state.tab && state.tab.script)) {
      const read = el("button", { type: "button", class: "linkish",
        title: "Read this connection's databases, schemas and tables now (Refresh, in the connection's menu)" }, "refresh");
      read.addEventListener("click", () => dbc.cmd.refresh());
      const why = "This connection's introspect is \"off\": dbc reads nothing of the database until asked.";
      els.tables.append(el("li", { class: "none", title: why }, "not read — ", read, " lists the tables"));
      return;
    }
    if (state.tab && state.tab.script) {
      const why = "a script names its own connections — click one above to put its name in at the caret";
      els.tables.append(el("li", { class: "none", title: why }, why));
      return;
    }
    if (!state.active) return; // no connection: nothing to list, nor headers for it

    const tables = inPick.filter((t) => !t.view), views = inPick.filter((t) => t.view);
    let matched = 0;
    // section draws one section: its header, then — open, or peeking for
    // the find — its rows (or a note), narrowed by the find. With a find,
    // a section without a match is left out, header and all, so a find
    // that matches nothing says so.
    const section = (key, title, count, open, rows, rowOf, empty) => {
      // searched: an open section, or — while a find is typed — a folded
      // one whose rows are on the page (rows is null for folded Routines,
      // which were never read)
      const searched = open || (find !== "" && !!rows);
      const shown = searched ? findTables(rows, find) : [];
      if (find !== "" && !shown.length) return;
      const peek = !open && shown.length > 0;
      const head = el("li", { class: peek ? "shead peek" : "shead", tabindex: "-1", "data-section": key,
        "aria-expanded": String(open || peek),
        title: peek ? title + " are folded — shown for the find's matches; click or Enter keeps them open"
          : (open ? "Fold " : "Show ") + title.toLowerCase() + " — click or Enter" });
      head.append(el("span", "caret", open ? "▾" : peek ? "▿" : "▸"), " " + title);
      if (count !== "") head.append(el("span", "scount", " · " + count));
      els.tables.append(head);
      if (!open && !peek) return;
      if (!rows) { els.tables.append(el("li", "none", "loading " + title.toLowerCase() + "…")); return; }
      if (!rows.length) { els.tables.append(el("li", "none", empty)); return; }
      for (const r of shown) els.tables.append(rowOf(r), ...colRows(r));
      matched += shown.length;
    };
    section("tables", "Tables", String(tables.length), !!side.tablesOpen, tables, (t) => tableRow(t, pick), "no tables");
    section("views", "Views", String(views.length), !!side.viewsOpen, views, (t) => tableRow(t, pick), "no views");
    if (side.hasRoutines) {
      const list = side.routines;
      section("routines", "Routines", list ? String(list.length) : "", routinesOn(), list, routineRow, "no routines");
    }
    if (find !== "" && !matched) {
      // folded Routines were not searched (nothing read to search): say
      // so, or the routine being looked for reads as not existing
      const unread = side.hasRoutines && !routinesOn() ? " · routines are folded, so not searched" : "";
      els.tables.append(el("li", "none", "no name matches “" + find + "” — Esc clears" + unread));
      return;
    }
    // The first name is the list's Tab stop until another is selected. While
    // a find is typed, or the keyboard is in its box (a schema just picked
    // with Tab, its tables landing now), it is also selected: the best
    // match, which Enter in the box previews.
    const first = els.tables.querySelector("li[data-name]") || els.tables.querySelector("li.shead");
    if (!first) return;
    first.tabIndex = 0;
    if (find !== "" || document.activeElement === els.tableFind) selectRow(first, false);
  }

  // tableRow is a table's or a view's row. tabindex -1: focusable by
  // script and click, but not a Tab stop — the list has one, its selected
  // row (selectRow). The schema prefix is muted, and left off altogether
  // while the list is narrowed to one schema: every row would repeat it.
  // data-name keeps the qualified name either way — it is what previews,
  // inserts and copies use.
  function tableRow(t, pick) {
    const li = el("li", { class: t.view ? "view" : "", tabindex: "-1", "data-name": t.qname,
      "aria-expanded": String(colsOpen(t.qname)) }, el("span", { class: "tw", "aria-hidden": "true" }));
    const dot = t.qname.lastIndexOf(".");
    if (dot > 0 && pick === null) li.append(el("span", "schema", t.qname.slice(0, dot + 1)), t.qname.slice(dot + 1));
    else if (dot > 0) li.append(t.qname.slice(dot + 1));
    else li.append(t.qname);
    if (t.view) li.title = t.qname + " — double-click previews its rows, D shows its DDL, right-click for more";
    else setRowCount(li, t);
    return li;
  }

  // ── a table's columns ──────────────────────────────────────────────────
  // A table opens to its columns, under its row (N-369). Which are open, and
  // their columns, are the tab's on the server (workspace/tablecols.go), and
  // come with the sidebar as side.open: {"orders": {cols, note}}.
  //
  //	  ▸ customers
  //	  ▾ orders                   li[data-name][aria-expanded]
  //	      id         PK integer  li.col[data-of][data-i]: a click inserts it
  //	      placed    timestamptz
  //
  // A row's .tw is its ▸, drawn by the stylesheet, so that the row's text is
  // still the table's name.
  const colsOpen = (name) => !!(side.open && Object.hasOwn(side.open, name));

  // colRows are the rows under table t: its columns, or a note while there are
  // none; nothing under a folded one, or under a routine.
  function colRows(t) {
    if (t.kind !== undefined || !colsOpen(t.qname)) return [];
    const { cols, note } = side.open[t.qname];
    if (!cols || !cols.length) return note ? [el("li", { class: "none cnote", title: note }, note)] : [];
    return cols.map((c, i) => el("li", { class: "col", tabindex: "-1", "data-of": t.qname, "data-i": String(i),
      title: c.name + ": " + c.words + "\nEnter or a click puts the name in the editor" },
      el("span", "cname", c.name), el("span", "ctype", c.beside)));
  }

  // colOf is the column that a row stands for, ownerRow the row of its table,
  // and rowNamed the row of the table listed as name.
  const colOf = (li) => side.open[li.dataset.of].cols[Number(li.dataset.i)];
  const rowNamed = (name) => [...els.tables.querySelectorAll("li[data-name]:not([data-ri])")].find((li) => li.dataset.name === name);
  const ownerRow = (li) => rowNamed(li.dataset.of);

  // redrawTables is drawTables for rows that come or go under a table: the
  // selected row stays selected, with the keyboard if it had it, and the list
  // where it was scrolled.
  function redrawTables() {
    const sel = els.tables.querySelector("li.sel"), had = els.tables.contains(document.activeElement), top = els.tables.scrollTop;
    const same = (li) => li.dataset.name === sel.dataset.name && li.dataset.ri === sel.dataset.ri &&
      li.dataset.section === sel.dataset.section && li.dataset.of === sel.dataset.of && li.dataset.i === sel.dataset.i;
    drawTables();
    els.tables.scrollTop = top;
    if (!sel) return;
    const now = [...els.tables.querySelectorAll('li[tabindex]')].find(same) || (sel.dataset.of && ownerRow(sel));
    if (now) selectRow(now, had);
  }

  // openCols opens or folds a table's columns.
  function openCols(name, open) {
    if (colsOpen(name) === open) return;
    if (!open) delete side.open[name];
    else side.open = Object.assign({}, side.open, { [name]: { cols: null, note: "reading the columns…" } });
    redrawTables();
    askCols({ name, open });
  }

  // askCols has the server open or fold a table (body), or, without one, tell
  // again of those that are open. The questions go one at a time: two at once
  // could reach the server in the other order, and the first answer would lack
  // the second's table. An answer for a tab or a list that is gone is dropped,
  // and so is any but the last question's.
  let colsAsk = 0, colsTurn = Promise.resolve();
  function askCols(body) {
    const t = state.tab, of = side, ask = ++colsAsk;
    if (!t || !t.ws) return;
    const path = dbc.wsPath("/opencols"); // this tab's, whichever is on screen when its turn comes
    colsTurn = colsTurn.then(() => answerCols(t, of, ask, path, body));
  }
  async function answerCols(t, of, ask, path, body) {
    try {
      const got = await api(body ? "POST" : "GET", path, body);
      if (t !== state.tab || of !== side || ask !== colsAsk) return;
      side.open = got.open || {};
      redrawTables();
      if (got.later) setTimeout(() => { if (t === state.tab && of === side && ask === colsAsk) askCols(); }, 1000);
    } catch (e) {
      log("err", e.message);
    }
  }

  // insertCol puts a column's name at the editor's caret, quoted where SQL
  // needs it. One right after another, with nothing typed or moved in between,
  // makes a list: "id, name, placed". A click goes on in the editor, where one
  // types on; Enter leaves the keyboard on the row, for the next, and so does a
  // click in the drawer of a narrow window, which covers the editor.
  let lastCol = null; // where the last one went: the document, its text, the caret
  function insertCol(li, clicked) {
    const c = colOf(li), ed = dbc.editor, tab = state.tab;
    if (tab.design || tab.pipeline || tab.job) { // a canvas is over the editor
      setStatus("a column's name goes into a query tab's editor — Copy name, in its menu, works from here", "warn");
      return;
    }
    const here = () => ({ doc: ed.docKey(), at: ed.caret(), text: ed.text() });
    const now = here(), next = lastCol && !ed.selection() && Object.keys(now).every((k) => now[k] === lastCol[k]);
    ed.insert((next ? ", " : "") + c.insert, !clicked || narrow.matches);
    lastCol = here();
    setStatus("inserted " + c.insert + " — " + li.dataset.of + "." + c.name + ": " + c.words);
  }

  // colMenu is a column's right-click menu.
  function colMenu(x, y, li) {
    const c = colOf(li), of = li.dataset.of;
    dbc.menu.open(x, y, [
      { head: of + "." + c.name },
      { label: "Insert the name at the caret", key: "Enter", act: () => insertCol(li, true) },
      { label: "Copy name", act: () => dbc.clip.copyText(c.insert, "the column name") },
      { head: of },
      { label: "Preview rows", act: () => preview(of) },
      { label: "Show columns", key: "c", act: () => columns(of) },
      { label: "Diagram around it (ERD)", key: "e", act: () => dbc.erd.open(of) },
      { label: "Fold its columns", act: () => openCols(of, false) },
    ]);
  }

  // sideways is → and ← in the list, as in a tree. → opens a folded table or
  // section, and in an open one goes on to the first row under it. ← goes from a
  // column to its table, folds the table, goes to the section's header, folds it.
  function sideways(li, right) {
    const sec = li.dataset.section, name = li.dataset.name, table = name !== undefined && li.dataset.ri === undefined;
    const open = sec ? sectionOpen(sec) : table && colsOpen(name);
    if (right) {
      if (sec && !open) setSection(sec, true);
      else if (table && !open) openCols(name, true);
      else if (open) { // a row under it, which there is none of while they are read
        const n = rowStep(li, 1);
        if (n && (sec ? !n.dataset.section : n.dataset.of === name)) pickTable(n);
      }
      return;
    }
    if (sec) { if (open) setSection(sec, false); return; }
    if (li.dataset.of) { pickTable(ownerRow(li)); return; }
    if (open) { openCols(name, false); return; }
    let up = li;
    while (up && !up.dataset.section) up = up.previousElementSibling;
    if (up) pickTable(up);
  }

  // setSection folds or unfolds a section, optimistic as the rows box is:
  // drawn at once, told to the server after. Routines go through
  // setRoutines, whose opening is a read.
  function setSection(key, open) {
    if (key === "routines") { setRoutines(open); return; }
    const t = state.tab;
    if (!t || !t.ws) return;
    const field = key === "tables" ? "tablesOpen" : "viewsOpen";
    if (!!side[field] === open) return;
    side[field] = open;
    drawTables();
    reselectSection(key);
    api("POST", dbc.wsPath("/section"), { section: key, open }).catch((e) => {
      log("err", e.message);
      side[field] = !open;
      if (t === state.tab) drawTables();
    });
  }

  // reselectSection puts the selection back on a section's header after a
  // redraw, so a second Enter folds it back.
  function reselectSection(key) {
    const h = els.tables.querySelector('li.shead[data-section="' + key + '"]');
    if (h) selectRow(h, document.activeElement === els.tables || els.tables.contains(document.activeElement));
  }

  // sectionOpen reports whether a section is unfolded.
  const sectionOpen = (key) => key === "routines" ? routinesOn() : key === "tables" ? !!side.tablesOpen : !!side.viewsOpen;
  const toggleSection = (key) => setSection(key, !sectionOpen(key));

  // ── the routines section ───────────────────────────────────────────────
  // The list's last section: the schema's stored functions and procedures
  // — the TUI's f (tui/routines.go). Its fold is the tab's routines switch
  // on the server (Workspace.ShowRoutines), as the rows box is, so it
  // follows whichever tab is on screen (side.showRoutines). Folded, as a
  // tab starts, nothing is read; while it is open every connect, refresh
  // and schema pick reads the routines again:
  //
  //	open Routines ─► POST /routines {on} ─► … ─► "routines" (the list)
  //	"conn" (a connect, a pick) ─► routines null: "loading…" ─► "routines"
  //	Enter · double-click a routine ─► POST /ddl ─► "ddl" ─► the viewer
  //
  // A routine's row carries its index into side.routines (data-ri) beside
  // the name (data-name), and the handful of table-only keys (c, e) say so
  // on one.
  const routinesOn = () => !!side.showRoutines;

  // drawModes words the find box for the three sections it searches.
  function drawModes() {
    els.findLabel.textContent = "name";
    els.tableFind.placeholder = "type to find a table, view or routine";
    els.tableFind.setAttribute("aria-label", "Find a table, view or routine");
  }

  // setRoutines folds or unfolds the Routines section. Optimistic, as the
  // rows box is: opened, the section says "loading…" at once, and the
  // "routines" event — sent on every outcome, a failed read included
  // (web/routines.go) — fills it in.
  function setRoutines(on) {
    const t = state.tab;
    if (!t || !t.ws || routinesOn() === on) return;
    side.showRoutines = on;
    side.routines = null;
    drawTables();
    reselectSection("routines");
    api("POST", dbc.wsPath("/routines"), { on }).catch((e) => {
      log("err", e.message);
      side.showRoutines = !on;
      if (t === state.tab) drawTables();
    });
  }

  // KIND_SHORT is a routine's kind as its row shows it: short, since the
  // sidebar is narrow — the TUI's words (tui/routines.go routineKind).
  const KIND_SHORT = { function: "fn", procedure: "proc", aggregate: "agg", window: "window", trigger: "trigger" };

  // routineRow is a routine's row. The schema prefix is muted, and left
  // off while one schema is listed, as a table's is; an overload shows its
  // arguments, which tell it from the others of its name.
  function routineRow(r) {
    const li = el("li", { class: "routine", tabindex: "-1", "data-name": r.qname, "data-ri": String(side.routines.indexOf(r)) });
    const one = side.navigable && schemaPick() !== null;
    const dot = r.qname.lastIndexOf(".");
    if (dot > 0 && !one) li.append(el("span", "schema", r.qname.slice(0, dot + 1)), r.qname.slice(dot + 1));
    else if (dot > 0) li.append(r.qname.slice(dot + 1));
    else li.append(r.qname);
    if (r.overloaded) li.append(el("span", "rargs", "(" + r.args + ")"));
    li.append(el("span", "rkind", " " + (KIND_SHORT[r.kind] || r.kind)));
    li.title = signature(r) + "\nEnter or double-click shows its DDL, right-click for more";
    return li;
  }

  // signature is a routine as its tooltip and the viewer's heading show
  // it: "function public.total(o integer) → numeric".
  function signature(r) {
    return r.kind + " " + (r.schema ? r.schema + "." : "") + r.name + "(" + (r.args || "") + ")" +
      (r.result ? " → " + r.result : "");
  }

  // routinesLanded draws a "routines" event's list, keeping the routine
  // selected selected and the list where it was scrolled: a relist after a
  // run's CREATE FUNCTION lands this way, and must not throw the user back
  // to the top. A routine is matched by its signature and id, since
  // overloads share a name and the indexes are the new list's.
  function routinesLanded(d) {
    const key = (r) => r.qname + "(" + r.args + ")" + (r.id || "");
    const sel = els.tables.querySelector("li.sel[data-ri]");
    const was = sel && routineOf(sel) ? key(routineOf(sel)) : null;
    // a header selected — the Routines one, just clicked open — stays so
    const head = els.tables.querySelector("li.sel.shead");
    const changed = routinesOn() !== !!d.on;
    side.showRoutines = !!d.on;
    side.routines = d.routines;
    if (!changed && !routinesOn()) return; // the section is folded, and stays
    const top = els.tables.scrollTop;
    drawTables();
    els.tables.scrollTop = top;
    if (head) reselectSection(head.dataset.section);
    if (!was) return;
    for (const li of els.tables.querySelectorAll("li[data-ri]")) {
      const r = routineOf(li);
      if (r && key(r) === was) { selectRow(li, false); break; }
    }
  }

  // routineOf is the routine a row of the list stands for.
  const routineOf = (li) => (side.routines || [])[Number(li.dataset.ri)];

  // openRow is a row's Enter and double-click: a table's or view's rows
  // previewed, or a routine's DDL read.
  function openRow(li) {
    if (li.dataset.ri === undefined) { preview(li.dataset.name); return; }
    const r = routineOf(li);
    if (r) showDDL(r);
  }

  // viewOf is the view a row of the list stands for; undefined on a
  // table's or routine's row.
  const viewOf = (li) => li.classList.contains("view") ? allTables.find((t) => t.view && t.qname === li.dataset.name) : undefined;

  // showViewDDL asks for a view's definition; it arrives as a "ddl" event
  // carrying view (onDDL), or a failure as a log line.
  async function showViewDDL(v) {
    setStatus("reading the DDL of " + v.qname + "…", "warn");
    try {
      await api("POST", dbc.wsPath("/viewddl"), { schema: v.schema, name: v.name });
    } catch (e) {
      setStatus(e.message, "err");
    }
  }

  // showDDL asks for a routine's definition; it arrives as a "ddl" event
  // (onDDL), or a failure as a log line.
  async function showDDL(r) {
    setStatus("reading the DDL of " + r.qname + "…", "warn");
    try {
      await api("POST", dbc.wsPath("/ddl"), { schema: r.schema, name: r.name, kind: r.kind, args: r.args, id: r.id || "" });
    } catch (e) {
      setStatus(e.message, "err");
    }
  }

  // onDDL shows a routine's definition in a viewer — the grid inspector's
  // box, colored as the assistant's SQL blocks — with the two things one
  // does with it: copy it, or put it in the editor at the caret (the
  // editor's text is the user's, so nothing there is replaced).
  function onDDL(d) {
    setStatus("ready on " + state.active);
    // a view's definition carries view; a routine's, routine
    const r = d.view || d.routine, ddl = d.ddl;
    const heading = d.view ? "view " + d.view.qname : signature(d.routine);
    const pre = el("pre", "ival", dbc.hl("sql", ddl, state.driver));
    const cp = el("button", { type: "button", class: "primary" }, "⧉ Copy");
    const ins = el("button", { type: "button", title: "Put the DDL in the editor at the caret" }, "↳ Insert into editor");
    const doCopy = () => dbc.clip.copyText(ddl, "the DDL of " + r.qname);
    const doInsert = () => {
      dbc.modal.close();
      dbc.editor.insert(ddl);
      dbc.editor.focus();
      log("ok", "inserted the DDL of " + r.qname);
    };
    cp.addEventListener("click", doCopy);
    ins.addEventListener("click", doInsert);
    dbc.modal.open({
      title: "DDL · " + r.qname, cls: "wide", focus: cp,
      body: el("div", "inspect ddl", el("div", "ihead", heading), pre),
      foot: el("div", "mfoot", cp, ins, el("span", "hint", "y copies · i inserts · Esc closes")),
      onKey: (e) => {
        if (e.ctrlKey || e.metaKey || e.altKey) return false;
        if (e.key === "y") { doCopy(); return true; }
        if (e.key === "i") { doInsert(); return true; }
        if (e.key === "q") { dbc.modal.close(); return true; }
        return false;
      },
    });
  }

  // routineMenu is the list's right-click menu on a routine.
  function routineMenu(x, y, li) {
    const r = routineOf(li);
    if (!r) return;
    dbc.menu.open(x, y, [
      { head: r.qname },
      { label: "Show DDL", key: "Enter", act: () => showDDL(r) },
      { label: "Insert the name at the caret", act: () => dbc.editor.insert(r.qname) },
      { label: "Copy name", act: () => dbc.clip.copyText(r.qname, "the routine name") },
      { label: "Fold routines", act: () => setRoutines(false) },
    ]);
  }

  // ── finding a table ────────────────────────────────────────────────────
  // The find box under the pickers is the tables list's own filter: the
  // level below the schema, and where a schema picked with Tab (or a
  // second Enter) leaves the keyboard. Typing narrows the list in place
  // and selects the first match; ↑↓ and PgUp/PgDn move the selection
  // while the keyboard stays in the box, so more typing still narrows;
  // Enter previews the selected table, as Enter on its row does; Esc
  // drops the find, and a second Esc leaves the box. Tab goes on to the
  // selected row, where c and e are its keys.
  //
  //	[schema box] ─Tab/Enter─► [find box] ─type─► list narrowed, 1st selected
  //	                              │ ↑↓ ─► selection moves, keyboard stays
  //	                              │ Enter ─► preview the selected
  //	                              └ Tab ─► the selected row (c, e, Enter)
  //	[a row] ─ a letter, digit, _ $ . - ─► a new find with it
  //	        ─ /                         ─► the box, the find kept

  // findTables narrows list to the tables whose name has text in it,
  // ignoring case. As in the pickers, names that start with it come
  // first, then those that only contain it, so "ord" puts orders above
  // back_orders, and Enter, on the first, takes the likelier. The
  // unquoted name is matched, not qname: a quoted "Orders" would
  // otherwise start with a quote. Text with a dot in it is matched
  // against schema.name instead ("sales.ord"); without one the schema is
  // left out, or "ain" would match every table in SQLite's main.
  function findTables(list, text) {
    const q = text.trim().toLowerCase();
    if (!q) return list;
    const dotted = q.includes(".");
    const starts = [], contains = [];
    for (const t of list) {
      const name = String(t.name || t.qname).toLowerCase();
      const hay = dotted && t.schema ? t.schema.toLowerCase() + "." + name : name;
      if (hay.startsWith(q)) starts.push(t);
      else if (hay.includes(q)) contains.push(t);
    }
    return [...starts, ...contains];
  }

  // drawFindBox shows the box while the tab is on a connection, and
  // empties it for the sidebar being drawn anew (a connect, a schema's
  // tables landing, another tab), whose list the old find was not typed
  // against — unless the keyboard is in it: a schema picked with Tab
  // moves the keyboard here before its tables land, and what is typed
  // meanwhile is the find to apply to them.
  function drawFindBox() {
    const on = !!state.active && !(state.tab && state.tab.script);
    els.findFilter.hidden = !on;
    if (!on || document.activeElement !== els.tableFind) els.tableFind.value = "";
  }

  // focusTables moves the keyboard on to the tables: into the find box,
  // the level below a schema as the schema box is below a database.
  function focusTables() {
    if (!els.findFilter.hidden) els.tableFind.focus();
  }

  // refind redraws the list for the find box's text, from its top.
  function refind() {
    drawTables();
    els.tables.scrollTop = 0;
  }

  els.tableFind.addEventListener("focus", () => {
    els.tableFind.select(); // typing replaces the last find, as in the pickers
    // the row Enter would preview, lit while the keyboard is here
    const li = els.tables.querySelector("li.sel") || els.tables.querySelector("li[data-name]");
    if (li) selectRow(li, false);
  });
  // "input" covers the box's own clear (×) too. Not "search": a search
  // box fires that on Enter as well, and the redraw would put the
  // selection back on the first row as Enter previews another.
  els.tableFind.addEventListener("input", refind);
  els.tableFind.addEventListener("keydown", (e) => {
    const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 10, PageUp: -10 }[e.key];
    if (step) {
      const rows = [...els.tables.querySelectorAll("li[data-name]")];
      if (!rows.length) return;
      e.preventDefault();
      const at = rows.indexOf(els.tables.querySelector("li.sel"));
      // nothing selected yet: either arrow starts on the first row
      const i = at < 0 ? 0 : Math.min(rows.length - 1, Math.max(0, at + step));
      selectRow(rows[i], false);
    } else if (e.key === "Enter") {
      e.preventDefault();
      const li = els.tables.querySelector("li.sel") || els.tables.querySelector("li[data-name]");
      if (li) { selectRow(li, false); openRow(li); }
    } else if (e.key === "Escape") {
      // first press drops the find, a second leaves the box: the pickers' Esc
      e.preventDefault();
      if (els.tableFind.value) { els.tableFind.value = ""; refind(); } else els.tableFind.blur();
    }
  });

  // ── the pickers ────────────────────────────────────────────────────────
  // combo wires one of the sidebar's type-to-filter pickers: a search box
  // whose focus opens a list under it, typing narrows the list, and Enter
  // (or a click) picks the highlighted row.
  //
  // A combobox drawn by the page rather than a <select>: a native select's
  // popup is the browser's (or the Mac app's WKWebView's) to draw, and on
  // a server with hundreds of schemas or databases it neither scrolls well
  // nor lets you type more than a letter or two to jump. The list is laid
  // out in the column's flow rather than floated over it, so the sidebar's
  // overflow can never clip it.
  //
  // o describes the picker. Its rows are { value, label, count, cls }:
  //   items()       every row, in order
  //   lead()        a row to put first while nothing is typed ("all
  //                 schemas"), or null
  //   current()     the value picked now, for the highlight on opening
  //   label()       the text the box shows when not being typed in
  //   placeholder() the box's placeholder (shown when label() is "")
  //   narrowed()    whether the pick narrows the list (accent border)
  //   choose(value) act on a pick
  //   enter()       Enter with the list closed, i.e. just after a pick:
  //                 move on to the level below
  //   advance()     the same move, after a pick made with Tab
  // Matching ignores case; rows whose label starts with the text come
  // before those that only contain it, so "sa" lists sales above
  // analytics_sandbox — once there is text, Enter takes the first match,
  // and so does Tab, which then moves on: db → schema → the tables' find.
  function combo(o) {
    const { input, list, wrap } = o;
    let rows = [], hi = -1;
    // moved: the arrows have walked the highlight since the list opened,
    // so it is on a row the user chose rather than the one it opened on
    let moved = false;

    function show() {
      input.value = o.label();
      input.placeholder = o.placeholder();
      wrap.classList.toggle("on", o.narrowed());
    }

    // open (re)draws the list for the text typed. fresh: the box was just
    // focused, so the current pick is highlighted (Enter keeps it) rather
    // than the first row.
    function open(text, fresh) {
      const q = text.trim().toLowerCase();
      const starts = [], contains = [];
      for (const r of o.items()) {
        const l = r.label.toLowerCase();
        if (!q || l.startsWith(q)) starts.push(r);
        else if (l.includes(q)) contains.push(r);
      }
      const lead = q ? null : o.lead();
      rows = lead ? [lead, ...starts] : [...starts, ...contains];
      hi = rows.length ? 0 : -1;
      moved = false;
      if (fresh) hi = Math.max(0, rows.findIndex((r) => r.value === o.current()));

      list.replaceChildren();
      if (!rows.length) list.append(el("li", "none", o.none));
      rows.forEach((r, i) => {
        list.append(el("li", { id: o.idPrefix + i, role: "option", "data-i": String(i), class: r.cls || "" },
          el("span", "sname", r.label), el("span", "scount", r.count === undefined ? "" : String(r.count))));
      });
      list.hidden = false;
      input.setAttribute("aria-expanded", "true");
      mark();
    }

    function close() {
      list.hidden = true;
      list.replaceChildren();
      input.setAttribute("aria-expanded", "false");
      input.removeAttribute("aria-activedescendant");
      rows = [];
      hi = -1;
    }

    // mark shows the highlight and keeps it in view as the arrows walk a
    // list taller than its box.
    function mark() {
      for (const li of list.querySelectorAll("li[data-i]")) {
        const on = Number(li.dataset.i) === hi;
        li.classList.toggle("hi", on);
        li.setAttribute("aria-selected", on ? "true" : "false");
        if (on) {
          li.scrollIntoView({ block: "nearest" });
          input.setAttribute("aria-activedescendant", li.id);
        }
      }
    }

    // typed: the box holds text the user typed, not the pick's name that
    // show() (or a fresh focus) put there.
    const typed = () => input.value.trim() !== "" && input.value !== o.label();

    function pick(i) {
      const r = rows[i];
      close();
      o.choose(r.value);
      show();
    }

    input.addEventListener("focus", () => {
      input.select(); // typing replaces the pick's name
      open("", true);
    });
    input.addEventListener("input", () => open(input.value, false));
    // leaving the box drops what was typed: the pick stands until another
    // is chosen. A click on a row is not a leave (mousedown below).
    input.addEventListener("blur", () => { close(); show(); });
    input.addEventListener("keydown", (e) => {
      const isOpen = !list.hidden;
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        if (!isOpen) { open(input.value, false); return; }
        if (!rows.length) return;
        const step = e.key === "ArrowDown" ? 1 : -1;
        hi = (hi + step + rows.length) % rows.length;
        moved = true;
        mark();
      } else if (e.key === "PageDown" || e.key === "PageUp") {
        if (!isOpen || !rows.length) return;
        e.preventDefault();
        const step = e.key === "PageDown" ? 10 : -10;
        hi = Math.min(rows.length - 1, Math.max(0, hi + step));
        moved = true;
        mark();
      } else if (e.key === "Enter") {
        e.preventDefault();
        if (isOpen && hi >= 0) pick(hi);
        else if (!isOpen && o.enter) o.enter();
      } else if (e.key === "Tab" && !e.shiftKey && isOpen && hi >= 0 && (typed() || moved)) {
        // Tab takes the highlighted row, as a shell completes to a match,
        // and moves on to the level below (o.advance): a schema picked
        // this way leaves the keyboard in the tables' find box, ready to
        // type a table's name. Left to the browser, Tab would move focus
        // on, and the blur below would put the box back to the pick
        // standing before — which reads as Tab choosing that other schema.
        //
        // Only once something is typed or the arrows have moved the
        // highlight: on a box just focused the list is open on the
        // current pick, and Tab there is the browser's, moving focus to
        // the next box down without picking anything.
        e.preventDefault();
        pick(hi);
        if (o.advance) o.advance();
      } else if (e.key === "Escape") {
        // first press drops the typing, a second leaves the box
        e.preventDefault();
        if (isOpen) { close(); show(); } else input.blur();
      }
    });
    // the search box's own clear (×): o.cleared, where the picker has an
    // "everything" to go back to. "search" fires for that and for Enter,
    // which keydown has already handled (and whose pick leaves the box
    // non-empty)
    input.addEventListener("search", () => {
      if (input.value === "" && o.cleared) o.cleared();
    });
    // a click in the box after a pick (focus never left it) reopens the list
    input.addEventListener("click", () => {
      if (list.hidden) { input.select(); open("", true); }
    });
    // mousedown would take focus from the box (closing the list under the
    // click); kept, the click lands on the row
    list.addEventListener("mousedown", (e) => e.preventDefault());
    list.addEventListener("click", (e) => {
      const li = e.target.closest("li[data-i]");
      if (li) pick(Number(li.dataset.i));
    });
    return { show, close };
  }

  // ── the schema picker ──────────────────────────────────────────────────
  // Shown when the database has more than one schema. Each row has its
  // table count — on a navigable server the server's, empty schemas
  // included (0); otherwise counted from the catalog on the page.
  //
  // The pick is per connection — a warehouse's "analytics" means nothing
  // to another connection, and each of a server's databases is a
  // connection of its own here ("ProdDr/analytics") — and kept in
  // schemaPicks, saved in the layout as "tableSchema.<conn>": "=<schema>",
  // or "" for every schema (the "=" keeps a driver's empty schema apart
  // from "all"). A connect sends it (pickFor), so the server opens on it;
  // a schema the database no longer has falls back to the default.
  const schemaPicks = {};
  const PICK_KEY = "tableSchema.";
  // picked: on a page-filtered catalog, the schema the list is narrowed
  // to, null for every schema. schemaCounts: schema → table count, sorted
  // by name.
  let picked = null;
  let schemaCounts = new Map();

  const schemaLabel = (name) => name || "(none)";

  // schemaPick is the schema the list shows, or null for all.
  function schemaPick() {
    if (els.tableFilter.hidden) return null;
    if (side.navigable) return side.schema ? side.schema : null;
    return picked;
  }

  // pickFor is what a connect to name asks to open on: the saved pick.
  function pickFor(name) {
    const v = schemaPicks[name];
    if (v === undefined) return {};
    return v === "" ? { all: true } : { schema: v.slice(1) };
  }

  // drawSchemaFilter reconciles the box with a newly drawn sidebar: shown
  // or hidden, and on a page-filtered catalog the connection's saved pick
  // applied if it still exists.
  function drawSchemaFilter() {
    let counts;
    if (side.navigable) {
      counts = new Map((side.schemas || []).map((s) => [s.name, s.tables]));
    } else {
      counts = new Map();
      for (const t of allTables) counts.set(t.schema, (counts.get(t.schema) || 0) + 1);
      counts = new Map([...counts].sort((x, y) => (x[0] < y[0] ? -1 : x[0] > y[0] ? 1 : 0)));
    }
    schemaCounts = counts;
    const multi = schemaCounts.size > 1;
    els.tableFilter.hidden = !multi;
    schemaPicker.close();
    if (!side.navigable) {
      const saved = schemaPicks[state.active];
      picked = multi && saved && schemaCounts.has(saved.slice(1)) ? saved.slice(1) : null;
    }
    schemaPicker.show();
  }

  // offersAll: whether "all schemas" is a row — always on a page-filtered
  // catalog, and on a navigable one only while it is small enough to list
  // whole (side.allowAll)
  const offersAll = () => !side.navigable || !!side.allowAll;

  // chooseSchema shows name's tables (null: every schema's) and remembers
  // the pick for the connection.
  function chooseSchema(name) {
    const v = name === null ? "" : "=" + name;
    schemaPicks[state.active] = v;
    saveLayout({ [PICK_KEY + state.active]: v });
    // another schema is another list: a find typed against the last one
    // goes with it. Here, not in drawFindBox, which keeps the box's text
    // while the keyboard is in it — and a pick made with Tab puts the
    // keyboard there before this schema's tables land.
    if (name !== schemaPick()) els.tableFind.value = "";
    if (!side.navigable) {
      picked = name;
      drawTables();
      els.tables.scrollTop = 0;
      return;
    }
    if (name === schemaPick()) return;
    // optimistic: the box and the heading move to the pick at once, and
    // the list says "loading…" until its tables land
    side.schema = name === null ? "" : name;
    loadingSchema = true;
    drawTables();
    els.tables.scrollTop = 0;
    api("POST", dbc.wsPath("/schema"), name === null ? { all: true } : { schema: name }).catch((e) => {
      log("err", e.message);
      loadingSchema = false;
      drawTables();
    });
  }

  const schemaPicker = combo({
    input: els.tableSchema, list: els.schemaList, wrap: els.tableFilter,
    idPrefix: "schema-opt-", none: "no schema matches",
    // an uncounted schema (-1) shows no count rather than a wrong one
    items: () => [...schemaCounts].map(([name, n]) => ({ value: name, label: schemaLabel(name), count: n < 0 ? undefined : n })),
    lead: () => (offersAll() ? { value: null, label: "all schemas", count: schemaTotal(), cls: "all" } : null),
    current: () => schemaPick(),
    label: () => (schemaPick() === null ? "" : schemaLabel(schemaPick())),
    placeholder: () => "all " + schemaCounts.size + " schemas · type to filter",
    narrowed: () => schemaPick() !== null,
    choose: chooseSchema,
    // with the list closed (just picked), Enter moves on to the tables,
    // and a pick made with Tab does at once. On a navigable server the
    // tables may still be loading: the find box takes what is typed
    // meanwhile, and applies it when they land (drawFindBox)
    enter: focusTables,
    advance: focusTables,
    // the box's × shows every schema again, where that is on offer
    cleared: () => { if (schemaPick() !== null && offersAll()) chooseSchema(null); },
  });

  // ── the database picker ────────────────────────────────────────────────
  // Shown when the server holds more than one database the user may
  // connect to (Postgres and MySQL, whose servers list theirs — on MySQL a
  // database is its one schema, so no schema picker follows it, unless its
  // tables happen to span more). Each row is a database; picking
  // one connects the tab to its connection — the configured one for the
  // database its DSN opens, "<conn>/<database>" for the others — which
  // closes the session on the database left, as any switch does.
  const dbPicker = (() => {
    // moveOn is the level below a database: the schema box, or, with none
    // shown (MySQL, a one-schema database), the tables' find box
    const moveOn = () => {
      if (!els.tableFilter.hidden) els.tableSchema.focus();
      else focusTables();
    };
    // chosen is the connection the last pick named; awaiting, the one a
    // pick made with Tab is connecting to, whose sidebar — drawn when the
    // connect lands (showSide → landed) — the keyboard then moves on into.
    // Not at once: until then the boxes below are the old database's, and
    // the redraw would wipe what was typed in them, or hide the box the
    // keyboard is in.
    let chosen = null, awaiting = null;
    const p = combo({
      input: els.tableDb, list: els.dbList, wrap: els.dbFilter,
      idPrefix: "db-opt-", none: "no database matches",
      items: () => (side.databases || []).map((d) => ({ value: d.conn, label: d.name })),
      lead: () => null,
      current: () => state.active,
      label: () => ((side.databases || []).find((d) => d.current) || { name: "" }).name,
      placeholder: () => (side.databases || []).length + " databases · type to filter",
      narrowed: () => false,
      choose: (conn) => {
        chosen = conn;
        if (conn !== state.active) connect(conn);
      },
      // Enter moves on to the next level down: the schema picker, or, with
      // none shown (MySQL, a one-schema database), the tables' find box
      enter: moveOn,
      // a pick made with Tab: the database already on moves on now,
      // another once its connect lands
      advance: () => {
        if (chosen === state.active) moveOn();
        else awaiting = chosen;
      },
    });
    return {
      draw() {
        els.dbFilter.hidden = (side.databases || []).length < 2;
        p.close();
        p.show();
      },
      // landed is called once a sidebar is drawn. The first after a Tab
      // pick settles it: the connection picked moves the keyboard on,
      // provided it is still in the database box (it has not gone
      // elsewhere meanwhile); anything else — a failed connect, which
      // leaves the tab where it was — drops the move.
      landed() {
        const to = awaiting;
        awaiting = null;
        if (to !== null && to === state.active && document.activeElement === els.tableDb) moveOn();
      },
    };
  })();

  // setRowCount shows a table's row count after its name, "cats (1,234)",
  // and leads its tooltip with the count in words, "cats with 1,234 rows".
  // The counts land seconds after the list (a "counts" event; see
  // db/rowcount.go), so this also runs on a row already drawn — patching
  // it in place, which keeps the selection and focus a redraw would drop.
  // The words come from the server, so they read as the TUI's do.
  function setRowCount(li, t) {
    const help = "double-click previews its rows, c shows its columns, e diagrams it, right-click for more";
    li.title = t.rowsHint ? t.rowsHint + "\n" + help : t.qname + " — " + help;
    let span = li.querySelector(".rows");
    if (!t.rows) { if (span) span.remove(); return; }
    if (!span) li.append(span = el("span", "rows"));
    span.textContent = " (" + t.rows + ")";
  }

  // showCounts patches the counts into the rows on screen, by qname. A
  // table the list does not show (it has changed since) is skipped.
  // The counts are also merged into allTables, so the rows of schemas the
  // filter hides have theirs when it is changed.
  function showCounts(tables) {
    const counted = new Map(tables.map((t) => [t.qname, t]));
    for (const t of allTables) {
      const c = counted.get(t.qname);
      if (c) { t.rows = c.rows; t.rowsHint = c.rowsHint; }
    }
    // tables' rows only: a view is never counted, and a routine may share a table's name
    const byName = new Map([...els.tables.querySelectorAll("li[data-name]:not([data-ri]):not(.view)")].map((li) => [li.dataset.name, li]));
    for (const t of tables) {
      const li = byName.get(t.qname);
      if (li) setRowCount(li, t);
    }
  }

  // selectRow makes li the list's selected row: the one Enter, c and e
  // act on, and the list's one Tab stop (a roving tabindex), so Tab from
  // the find box lands on it and Shift+Tab from it goes back. focus moves
  // the keyboard to the row; without it the keyboard stays where it is
  // (the find box) and the row is only scrolled into view.
  function selectRow(li, focus) {
    for (const x of els.tables.querySelectorAll("li.sel")) x.classList.remove("sel");
    for (const x of els.tables.querySelectorAll('li[tabindex="0"]')) x.tabIndex = -1;
    li.classList.add("sel");
    li.tabIndex = 0;
    if (focus) li.focus();
    else li.scrollIntoView({ block: "nearest" });
  }

  function pickTable(li) {
    selectRow(li, true);
  }

  els.tables.addEventListener("click", (e) => {
    // a section's header folds on one click, as a disclosure triangle does
    const head = e.target.closest("li.shead");
    if (head) { selectRow(head, true); toggleSection(head.dataset.section); return; }
    const li = e.target.closest("li[data-name], li.col");
    if (!li) return;
    pickTable(li);
    if (e.target.closest(".tw")) openCols(li.dataset.name, !colsOpen(li.dataset.name));
    else if (li.dataset.of && e.detail < 2) insertCol(li, true); // once for a double-click
  });
  els.tables.addEventListener("dblclick", (e) => {
    const li = e.target.closest("li[data-name]");
    if (li && !e.target.closest(".tw")) openRow(li);
  });
  // rowStep is the row after (d 1) or before (d -1) li that the arrows
  // stop on: a name or a section's header, never a note ("no views").
  function rowStep(li, d) {
    let n = d > 0 ? li.nextElementSibling : li.previousElementSibling;
    while (n && n.classList.contains("none")) n = d > 0 ? n.nextElementSibling : n.previousElementSibling;
    return n;
  }

  els.tables.addEventListener("keydown", (e) => {
    const at = e.target.closest("li[tabindex]");
    if (at && (e.key === "ArrowRight" || e.key === "ArrowLeft") && !e.ctrlKey && !e.metaKey && !e.altKey) {
      e.preventDefault();
      sideways(at, e.key === "ArrowRight");
      return;
    }
    const head = e.target.closest("li.shead");
    if (head) {
      // a header's keys: Enter or Space folds it, the arrows move on
      if (e.key === "Enter" || e.key === " ") { e.preventDefault(); toggleSection(head.dataset.section); return; }
      const next = e.key === "ArrowDown" ? rowStep(head, 1) : e.key === "ArrowUp" ? rowStep(head, -1) : null;
      if (next) { e.preventDefault(); pickTable(next); }
      return;
    }
    const col = e.target.closest("li.col");
    // c, e and D on a column are its table's
    const li = col ? ownerRow(col) : e.target.closest("li[data-name]");
    if (!li) return;
    let next = null;
    if (e.key === "Enter") { e.preventDefault(); if (col) insertCol(col, false); else openRow(li); return; }
    // plain c only: a chord with it (⌘C copying a selection) is not ours
    if ((e.key === "c" || e.key === "e") && !e.ctrlKey && !e.metaKey && !e.altKey && li.dataset.ri !== undefined) {
      e.preventDefault();
      log("warn", (e.key === "c" ? "Show columns" : "A diagram") + " is for tables and views, not routines");
      return;
    }
    // D: a view's definition, as its menu's "Show DDL"
    if (e.key === "D" && !e.ctrlKey && !e.metaKey && !e.altKey) {
      e.preventDefault();
      const v = viewOf(li);
      if (v) showViewDDL(v);
      else if (li.dataset.ri !== undefined) showDDL(routineOf(li));
      else log("warn", "Show DDL is for a view or a routine");
      return;
    }
    if (e.key === "c" && !e.ctrlKey && !e.metaKey && !e.altKey) {
      e.preventDefault(); columns(li.dataset.name); return;
    }
    if (e.key === "e" && !e.ctrlKey && !e.metaKey && !e.altKey) {
      e.preventDefault(); dbc.erd.open(li.dataset.name); return;
    }
    if (e.key === "ArrowDown") next = rowStep(col || li, 1);
    else if (e.key === "ArrowUp") next = rowStep(col || li, -1);
    if (next) { e.preventDefault(); pickTable(next); return; }
    // Typing on a row finds a table: / goes to the find box, keeping its
    // find, and any other character a table name is made of starts a new
    // find with it — c and e excepted, the row's own keys (above). The
    // character is put in by hand rather than left to land in the box
    // the focus moves to: whether a keypress follows focus moved during
    // its keydown is the browser's call, and WKWebView's may differ.
    if (e.ctrlKey || e.metaKey || e.altKey || els.findFilter.hidden) return;
    if (e.key === "/") {
      e.preventDefault();
      focusTables();
    } else if (/^[\p{L}\p{N}_$.-]$/u.test(e.key)) {
      e.preventDefault();
      els.tableFind.focus(); // selects the old find (focus listener) …
      els.tableFind.value = e.key; // … which this replaces, caret at its end
      refind();
    }
  });
  document.getElementById("erd-all").addEventListener("click", () => dbc.erd.open(""));
  // foldItems are the menus' rows that fold or show each section, worded
  // as what picking one does.
  function foldItems() {
    const item = (key, word) => ({ label: (sectionOpen(key) ? "Fold " : "Show ") + word, act: () => toggleSection(key) });
    return [item("tables", "tables"), item("views", "views"), ...(side.hasRoutines ? [item("routines", "routines")] : [])];
  }

  els.tables.addEventListener("contextmenu", (e) => {
    const head = e.target.closest("li.shead");
    if (head) {
      e.preventDefault();
      selectRow(head, true);
      dbc.menu.open(e.clientX, e.clientY, foldItems());
      return;
    }
    const li = e.target.closest("li[data-name], li.col");
    if (!li) return;
    e.preventDefault();
    pickTable(li);
    if (li.dataset.of) { colMenu(e.clientX, e.clientY, li); return; }
    if (li.dataset.ri !== undefined) { routineMenu(e.clientX, e.clientY, li); return; }
    const name = li.dataset.name, view = viewOf(li);
    dbc.menu.open(e.clientX, e.clientY, [
      { head: name },
      ...(view ? [{ label: "Show DDL", key: "D", act: () => showViewDDL(view) }] : []),
      { label: "Preview rows", key: "Enter", act: () => preview(name) },
      { label: (colsOpen(name) ? "Fold" : "Open") + " its columns", key: colsOpen(name) ? "←" : "→", act: () => openCols(name, !colsOpen(name)) },
      { label: "Show columns", key: "c", act: () => columns(name) },
      { label: "Diagram around it (ERD)", key: "e", act: () => dbc.erd.open(name) },
      { label: "Design a query from it", key: keyOf("design"), act: () => newDesign(name) },
      { label: "Insert the name at the caret", act: () => dbc.editor.insert(name) },
      { label: "Copy name", act: () => dbc.clip.copyText(name, view ? "the view name" : "the table name") },
      ...foldItems(),
    ]);
  });

  // countsLanded ends a tab's "counting…" mark: a counting answered,
  // failed or was switched off.
  function countsLanded(t) {
    t.counting = false;
  }

  // ── the event stream ───────────────────────────────────────────────────
  // ── the log journal: lines the stream did not bring (N-266) ──────────
  // The server numbers every log line it sends per window (seq) and keeps
  // the last thousand (web/journal.go). The page draws each line once, in
  // order, by its number:
  //
  //   live "log" ev ─► seq ≤ logSeq? ─yes─► already drawn (a catch-up had it)
  //                        │no
  //                        ▼
  //                  drawn; logSeq = seq
  //
  // catchUpLog runs when the stream (re)opens — the first attach after a
  // reload, where the page's logs start empty, and every reconnect, where
  // a drop may have lost lines. It fetches the lines after logSeq and
  // draws them as they would have been drawn live; live lines arriving
  // meanwhile wait in logHeld, and follow, so the order stays the
  // server's.
  let logSeq = 0;       // the newest numbered line drawn
  let logHeld = null;   // live log events held while a catch-up is fetched
  let logOld = false;   // the lines being drawn are a reload's: old news (foldLog)

  async function catchUpLog() {
    if (logHeld || !state.win) return; // one at a time; a second open finds the first's
    logHeld = [];
    const from = logSeq;
    try {
      const r = await api("GET", "/api/v1/win/" + state.win + "/log?after=" + from);
      // lines older than the journal keeps went for good: said, where the
      // gap is, once — not on a first attach, where nothing was drawn yet
      if (from > 0 && r.first > from + 1) {
        log("muted", "some log lines were missed while the stream was down (older than dbc web keeps)");
      }
      logOld = from === 0;
      try {
        for (const e of r.lines) drawLog({ type: "log", ws: e.ws, seq: e.seq, data: e.data });
      } finally { logOld = false; }
    } catch (_) { /* the stream's onerror says why; the next open tries again */ }
    const held = logHeld;
    logHeld = null;
    for (const ev of held) drawLog(ev);
  }

  // drawLog draws a numbered log event unless it was drawn already.
  function drawLog(ev) {
    if (ev.seq <= logSeq) return;
    logSeq = ev.seq;
    dispatch(ev);
  }

  function onEvent(ev) {
    if (ev.type === "log" && ev.seq) {
      if (logHeld) logHeld.push(ev);
      else drawLog(ev);
      return;
    }
    dispatch(ev);
  }

  // save has the browser download a file that is ready on the server
  // (web/download.go): a link, not a fetch, so that it goes to the disk as it
  // comes, with the browser's own progress, and never into the page's memory.
  // The run's own line in the log and the status bar says what it is.
  function save(f) {
    const a = el("a", { href: "/api/v1/download/" + encodeURIComponent(f.token), download: f.name });
    document.body.append(a);
    a.click();
    a.remove();
  }

  function dispatch(ev) {
    const d = ev.data;
    if (!ev.ws) {
      // window-level: the assistant's, or a connection added, edited or
      // removed (in this window or another — every window redraws its
      // sidebar, and follows a rename)
      if (ev.type === "conns") {
        dbc.conns.draw(d.conns);
        if (d.renamed) connRenamed(d.renamed.from, d.renamed.to);
        drawCare(onNoConn(state.tab) ? "" : state.active); // its label or colour may have changed
        renderTabs(); // on the tabs too; and the rows are new: their marks and tooltips (markInUse) with them
        syncResultTabs(); // an edit may have turned ai_rows on or off: canShare
        dbc.chat.refresh();
      } else if (ev.type === "inuse") {
        inuse = d.tabs || [];
        markInUse();
      } else if (ev.type === "console") {
        onConsoleSaved(d);
      } else if (ev.type === "consoles") {
        onConsolesChanged(d);
      } else if (ev.type === "scripts") {
        scriptKit.onEvent(d);
      } else if (ev.type === "designs") {
        designKit.savedChanged();
      } else if (ev.type === "snippets") {
        // a snippet saved or deleted, in this window or another: the list
        // the editor's Tab expands from, and an open dialog, follow it
        dbc.snippets.onEvent(d);
      } else if (ev.type === "pipelines" || ev.type === "jobs" || ev.type.startsWith("job.")) {
        // a pipeline or job saved, renamed, trashed (any window); a run's
        // progress, lines and end (any window's runs: the canvas of the
        // pipeline or job shows them, the Runs view lists them, and the
        // tab that started one is busy)
        if (ev.type === "pipelines" || ev.type === "jobs") scriptKit.refreshBrowser();
        if (ev.type === "pipelines") jobKit.pipelinesChanged();
        if (ev.type !== "jobs") pipeKit.onEvent(ev.type, d);
        if (ev.type.startsWith("job.")) runsKit.onEvent(ev.type, d);
        if (ev.type !== "pipelines") jobKit.onEvent(ev.type, d);
      } else if (ev.type === "plugins") {
        // the server reloaded the user's plugin files (web/plugins.go):
        // the palette and the browser's Plugins section redraw
        pipeKit.pluginsChanged();
        scriptKit.refreshBrowser();
      } else if (ev.type === "dump") {
        dbc.conns.onDump(d); // a running dump's lines and state (conns.js)
      } else if (ev.type.startsWith("chat.")) dbc.chat.onEvent(ev.type, d);
      // the window's own lines (the assistant's: its conversation could
      // not be saved), to the log on screen — they had no case here, and
      // were dropped unseen
      else if (ev.type === "log") log(d.level, d.text, undefined, d.at);
      return;
    }
    const t = tabOf(ev.ws);
    if (!t) return; // a tab closed since
    // the first thing ever run, in whichever tab: no more ways to start
    if (ev.type === "busy" && side.starters) { side.starters = null; dbc.grid.hint(); }
    // an export of every row has its file ready, whichever tab it ran in
    if (ev.type === "run" && d.download) save(d.download);
    if (t !== state.tab) { onBackground(t, ev.type, d); return; }
    switch (ev.type) {
      case "log":
        log(d.level, d.text, logRoute(t, d), d.at);
        break;
      case "busy":
      case "tick":
        setBusy(true);
        // a tick is the same run's time so far: shown, not spoken (setStatus)
        setStatus(d.status || d.tag + "…", "warn", ev.type === "tick");
        if (ev.type === "tick") { noteRun = { text: d.status, behind: !!d.behind }; drawNote(); }
        break;
      case "run": {
        setBusy(false);
        // a run lands in the result set of the connection it ran on: when
        // the tab has moved to another since, there is nothing to draw —
        // the result is waiting in that connection's set, its log lines in
        // that connection's log, and offScreen says so here. A script tab
        // is on no connection the page tracks, and never switches: its
        // runs are always its own.
        const here = sameConn(t, d);
        if (d.ok) logSettled(logRoute(t, d));
        if (here) setStatus(d.status || (d.ok ? "done" : "failed"), d.ok ? "" : d.stopped ? "warn" : "err");
        else offScreen("run", d);
        if (here && d.hasResult) {
          keepView(t); // the result it replaces (or the pinned one it left) keeps its view
          dbc.grid.load();
          if (dbc.cmd.showResults) dbc.cmd.showResults();
        }
        drawResultTabs(d);
        drawSets(d.sets);
        if (here && dbc.cmd.onRunPlan) dbc.cmd.onRunPlan(d);
        dbc.chat.refresh(); // the last statement, error or result moved
        break;
      }
      case "result": // a script's s.Show, mid-run
        if (!sameConn(t, d || {})) break; // see "run"
        keepView(t);
        dbc.grid.load();
        if (dbc.cmd.showResults) dbc.cmd.showResults();
        drawResultTabs(d);
        drawSets(d && d.sets);
        break;
      case "explain":
        setBusy(false);
        // its plan went to its own connection's (see "run"): loading "the
        // plan" now would fetch the one of the connection on screen
        if (d.ok) logSettled(logRoute(t, d));
        if (!sameConn(t, d)) { offScreen("explain", d); break; }
        if (dbc.cmd.onExplain) dbc.cmd.onExplain(d);
        break;
      case "connecting":
        // a refresh (POST /refresh) is a connect back to the connection
        // the tab is on: the row dials the same way — which is what lets
        // Ctrl+K stop it — but the status says what is happening
        connTried(d.name, "");
        markActive(state.active, d.name);
        setStatus((d.refresh ? "refreshing " : "connecting to ") + d.name + "…", "warn");
        break;
      case "conn":
        connLanded(d);
        if (firstFailed(d)) { onNowhere(t, d); break; }
        state.active = d.active;
        t.conn = d.active;
        t.counting = countsComing(d);
        markActive(d.active, "");
        leftHeld(t);
        showSide(d);
        // a relist after a run's DDL leaves the status to the run (its
        // result summary): the user asked for the run, not the re-read.
        // So does the catalog of a connect that landed earlier (d.loaded):
        // the bar already said "connected", and a statement may have run
        // since — the connection is usable while its tables load
        if (d.status) setStatus(d.status, d.level);
        else if (!state.busy && !d.relisted && !d.loaded) setStatus("ready on " + d.active);
        if (d.changed) {
          saveTab(t);
          // the results pane and the log follow the connection: its own
          // result set (tabs, the grid with the view it was left in, its
          // plan) and its own log
          showResultSet(t, d);
        }
        showLogOf(t);
        followConsole(t, d.console);
        // a design reads its connection's catalog: on a switch, and again
        // after a run's DDL (a relist), which may have made an index
        if (t.design) designKit.connChanged(t, !!(d.changed || d.relisted));
        dbc.chat.refresh(); // another catalog: other tables' schema
        break;
      case "counts":
        countsLanded(t);
        side.rowCounts = !!d.on;
        drawRowCountsBox();
        // for a connection this tab has since left: the next "conn" and
        // its own "counts" redraw the list
        if (d.active === state.active) showCounts(d.tables || []);
        break;
      case "routines":
        // for a connection this tab has since left: the next "conn" and
        // its own "routines" redraw the list
        if (d.active === state.active) routinesLanded(d);
        break;
      case "ddl":
        if (sameConn(t, d)) onDDL(d);
        break;
    }
    trackTab(t, ev.type, d);
  }

  // firstFailed says "conn" event d is a tab's FIRST connect failing (or
  // canceled): its workspace was never on a connection, and d.active is
  // only the config's default that a new workspace names (web/hub.go
  // connEvent.Connected) — not where the tab is. A tab already on one that
  // fails to switch is still connected, and stays on it as ever.
  const firstFailed = (d) => !!d.failed && !d.connected;

  // onNowhere draws a tab on screen whose first connect failed: on nothing,
  // as after a disconnect, but still headed where it was going. Its conn
  // is left as it is — so it stays in its group, keeps its saved place
  // and its console, and the next look at it (activate) or a click on the
  // connection tries again. Taking d.active as its connection moved it to
  // the default: out of its group (the orphan beside a Postgres in Docker
  // group while Docker was starting), saved there, and showing the
  // default's console in its editor.
  function onNowhere(t, d) {
    state.active = "";
    t.counting = false;
    markActive("", "");
    setHeld(t, null);
    showSide(d); // empty: the server sends none for a workspace on nothing
    setStatus(d.status || "not connected — the connect to " + (t.conn || "the connection") + " failed (see the log)",
      d.status ? d.level || "warn" : "err");
    showLogOf(t);
    renderTabs(); // the + no longer lands where the default's tab would
    dbc.chat.refresh();
  }

  // offScreen tells, in the log and status bar on screen, what became of a
  // run or explain (type) that landed on a connection the tab has since
  // left: its result or plan and its log lines are that connection's,
  // waiting for the tab to come back. The TUI's landedHere, in its words.
  function offScreen(type, d) {
    const failed = !d.ok && !d.stopped;
    const verb = d.ok ? "finished" : d.stopped ? "was stopped" : "failed";
    const what = failed ? "error" : type === "explain" ? "plan" : "result";
    const tag = d.tag + " on " + d.conn + " " + verb;
    log("muted", tag + " — its " + what + " and log lines are " + d.conn + "'s (switch back to " + d.conn + " to see them)");
    setStatus(tag, d.ok ? "" : d.stopped ? "warn" : "err");
  }

  // sameConn says whether event d (a "run", a "result") landed in the
  // result set tab t has on screen — its connection's.
  const sameConn = (t, d) => !!t.script || !!t.pipeline || !!t.job || !d.conn || d.conn === t.conn;

  // What a tab's session holds (web/hub.go heldState), t.held: null for
  // nothing. The topbar says "transaction open" with Commit and Rollback
  // for the tab on screen, the strip marks every tab that has one (◆), and
  // what would close the session asks first when that loses something.
  function setHeld(t, held) {
    t.held = held || null;
    if (t === state.tab) drawTx();
  }

  function drawTx() {
    const h = state.tab && state.tab.held;
    els.tx.hidden = !(h && h.tx);
    if (els.tx.hidden) return;
    els.txWord.textContent = h.tx;
    els.txWord.title = "The session on " + h.conn + " " + h.what + (h.loss ? ". Leaving the connection or closing the tab " + h.loss + "." : "");
    els.txCommit.disabled = h.failed;
    els.txCommit.title = h.failed ? "The transaction has failed: a rollback is all that is left" : "Commit the open transaction";
  }

  // leftHeld drops what the tab held on a connection it has left: that
  // session is closed with the switch.
  function leftHeld(t) {
    if (t.held && t.held.conn !== t.conn) setHeld(t, null);
  }

  async function endTx(commit) {
    try {
      await api("POST", dbc.wsPath("/tx"), { commit });
    } catch (e) {
      setStatus(e.message, e.status === 409 ? "warn" : "err"); // the server logged it
    }
    dbc.editor.focus();
  }
  els.txCommit.addEventListener("click", () => endTx(true));
  els.txRollback.addEventListener("click", () => endTx(false));

  // askLoss puts the question before something that closes t's session, when
  // that loses what it holds: ask is {title, doing ("Closing the tab"), yes,
  // no, kept (called when the answer is to stay, Esc included)}. The focus
  // is on staying.
  function askLoss(t, ask, go) {
    const h = t.held;
    if (!h || !h.loss) { go(); return; }
    const yes = el("button", { type: "button", class: "primary" }, ask.yes + (h.rolls ? " and roll back" : ""));
    const no = el("button", { type: "button" }, ask.no);
    let left = false;
    yes.addEventListener("click", () => { left = true; dbc.modal.close(); go(); });
    no.addEventListener("click", () => dbc.modal.close());
    dbc.modal.open({
      title: ask.title, focus: no, onClose: () => { if (!left && ask.kept) ask.kept(); },
      body: el("div", "confirm", el("p", null, t.title + "'s session on " + h.conn + " " + h.what + ". " + ask.doing + " " + h.loss + ".")),
      foot: el("div", "mfoot", yes, no),
    });
  }

  // trackTab keeps a tab's strip marks in step with its events: busy while
  // it runs, and what its session holds after each run.
  function trackTab(t, type, d) {
    const mark = () => [t.busy, !!(t.held && t.held.tx), t.done].join();
    const was = mark();
    if (type === "busy" || type === "tick") t.busy = true;
    else if (type === "run" || type === "explain") {
      t.busy = false;
      setHeld(t, d.held);
      t.failed = !d.ok && !d.stopped;
    }
    if (mark() !== was) renderTabs();
  }

  // onBackground handles a query tab's event while another is on screen:
  // its log lines go to its connection's log, named; its outcome marks the
  // tab; the rest (its result, its plan) is fetched when the tab is shown.
  function onBackground(t, type, d) {
    switch (type) {
      case "log":
        log(d.level, "[" + t.title + "] " + d.text, logRoute(t, d), d.at);
        break;
      case "run":
      case "explain":
        t.done = true;
        t.status = d.status || (d.ok ? "done" : "failed");
        t.level = d.ok ? "" : d.stopped ? "warn" : "err";
        // as the foreground would leave it: an explain shows its plan; a
        // run shows a plan it produced, else its result (onEvent's "run"
        // switches to the grid), else leaves the pane as it was
        if (type === "explain") t.planOpen = !!(d.ok && d.hasPlan);
        else if (d.hasPlan) t.planOpen = true;
        else if (d.hasResult) t.planOpen = false;
        savePlans();
        break;
      case "conn":
        connLanded(d);
        // what the bar says when the tab comes back: a switch that failed
        if (d.failed && d.status) { t.status = d.status; t.level = d.level || ""; }
        // a first connect that failed leaves it headed where it was (see
        // onNowhere)
        if (firstFailed(d)) break;
        t.conn = d.active;
        leftHeld(t);
        t.counting = countsComing(d);
        if (d.changed) saveTab(t);
        followConsole(t, d.console);
        break;
      case "counts":
        // its list is redrawn whole (GET …/ws) when it comes on screen
        countsLanded(t);
        break;
    }
    trackTab(t, type, d);
  }

  function attach() {
    const src = new EventSource("/api/v1/win/" + state.win + "/events");
    state.source = src;
    src.onmessage = (e) => {
      try { onEvent(JSON.parse(e.data)); } catch (err) { console.error("bad event", e.data, err); }
    };
    src.onopen = () => {
      // the "inuse" announcements made before this stream was on (at boot,
      // or while it was down) went to nobody here: start from the snapshot
      api("GET", "/api/v1/win/" + state.win).then((w) => {
        inuse = (w.inUse && w.inUse.tabs) || [];
        markInUse();
      }, () => {});
      if (!state.attached) {
        state.attached = true;
        // the runs going now, from before this page: once the stream is on,
        // so nothing that happens next is missed between the two
        pipeKit.sync();
        jobKit.sync();
        runsKit.sync();
        activate(activeAtBoot);
      } else {
        resync(); // back after a drop: catch up on anything missed
        retryNow(); // and the saves it failed meanwhile
      }
      // the log lines this page has not drawn: after a drop, those the
      // stream lost; on the first open, the window's lines from before a
      // reload (activate has put the tab on screen, so they route as
      // they did live)
      catchUpLog();
    };
    src.onerror = async () => {
      setStatus("disconnected — reconnecting…", "warn");
      // EventSource retries by itself, but not past a 404 or 401: find out
      // which it is. A window the server no longer has (a restart) means
      // starting over; a lost session means signing in again.
      try {
        await api("GET", "/api/v1/win/" + state.win);
      } catch (e) {
        if (e.status === 404) {
          src.close();
          forgetSession();
          location.reload();
        } else if (e.status === 401) {
          src.close();
          setStatus("signed out — open the link dbc web printed in the terminal", "err");
        }
      }
    };
  }

  // forgetSession drops the window and every workspace id this browser tab
  // kept. By prefix rather than by the strip's keys: at boot the strip is
  // not built yet, and a duplicated browser tab's copied ids name tabs it
  // may never show.
  function forgetSession() {
    sessionStorage.removeItem(WIN_KEY);
    for (let i = sessionStorage.length - 1; i >= 0; i--) {
      const k = sessionStorage.key(i);
      if (k && k.startsWith(wsKey(""))) sessionStorage.removeItem(k);
    }
  }

  // activate puts query tab t on screen: its document in the editor, its
  // workspace (opened now if this is its first showing), its connection,
  // tables, badge and status, its result with the grid's view as it was
  // left, its plan. Each await re-checks that t is still the one wanted —
  // a quick Alt+2 Alt+3 must end on tab 3, not on whichever answered last.
  let activeAtBoot = null;
  async function activate(t) {
    const prev = state.tab;
    if (prev && prev !== t) {
      if (!prev.pipeline && !prev.job) prev.buffer = dbc.editor.text(); // a pipeline or job tab's text is its file's
      if (prev.script) scriptKit.flush(); // its draft, now rather than in 400 ms
      if (prev.pipeline) pipeKit.hide();
      if (prev.job) jobKit.hide();
      if (prev.design) designKit.hide();
      const pc = cons.get(docOf(prev));
      if (pc) pc.text = prev.buffer; // what a textarea editor reopens it with
      prev.grid = dbc.grid.snapshot();
      prev.flip = dbc.grid.view().flip; // the tab's, with a result or without
      keepView(prev, prev.grid);
      prev.planOpen = dbc.cmd.planOpen();
      // A tab just closed is not saved: reallyClose brings its neighbour on
      // through here, and this PUT raced the close's DELETE — landing
      // second, it put the closed tab back on the server, and the next boot
      // claimed it: a tab the user had closed, back as an extra one outside
      // the group it was closed from. Its console is still saved (what was
      // typed is kept, as leaveDoc keeps it).
      if (tabs.includes(prev)) saveTab(prev);
      saveConsole(docOf(prev));
    }
    state.tab = t;
    state.ws = t.ws;
    t.done = false;
    setMode(t);
    showLogOf(t); // its connection's log (as saved; the workspace's answer corrects it)
    if (t.script) {
      // its file, read before it is shown (at boot, or when it was opened);
      // a read that failed then is tried again here
      let e = scriptKit.entry(t.script);
      if (!e) {
        try { e = await scriptKit.load(t.script); } catch (err) { log("err", "could not read " + t.script + ": " + err.message); }
        if (state.tab !== t) return;
      }
      dbc.editor.useDoc(docOf(t), e ? e.text : "", "go");
      scriptKit.check(t.script, false); // its markers, at once
    } else if (t.pipeline) {
      // the canvas, over the editor (which holds the pipeline's JSON for
      // the JSON view); a file that cannot be read says so and stays empty
      try { await pipeKit.show(t.pipeline); } catch (err) { log("err", "could not read " + t.pipeline + ": " + err.message); }
      if (state.tab !== t) return;
    } else if (t.job) {
      // the job's canvas, the same way
      try { await jobKit.show(t.job); } catch (err) { log("err", "could not read " + t.job + ": " + err.message); }
      if (state.tab !== t) return;
    } else if (t.design) {
      // the designer's canvas over the editor, which holds the design's SQL
      dbc.editor.useDoc(docOf(t), t.buffer || "");
      designKit.show(t);
    } else {
      const c = cons.get(docOf(t));
      if (c) showConsoleDoc(docOf(t), c);
      else dbc.editor.useDoc(docOf(t), t.buffer || "");
    }
    renderTabs();
    saveLayout(Object.assign({ tab: t.key }, plansChanged()));
    dbc.cmd.resetPlan();
    dbc.grid.orient(t.flip);
    dbc.grid.clear();
    drawResultTabs(null);
    drawSets(null);
    setBusy(false);
    drawTx();
    focusWork(t);

    let st = null;
    if (t.ws) {
      try { st = await api("GET", "/api/v1/ws/" + t.ws); } catch (_) { st = null; } // forgotten: open anew
    }
    if (state.tab !== t) return;
    // A workspace this page already had, with no active connection, was
    // disconnected on purpose (a new one always starts on the default
    // connection): it is shown as it is rather than connected again
    // behind the user's back. A new workspace — the first showing, or one
    // the server forgot (a restart) — connects as before.
    const disconnected = st && !st.active && !st.connecting;
    if (!st) {
      try {
        st = await api("POST", "/api/v1/ws", { win: state.win });
      } catch (e) {
        log("err", "could not open a workspace for " + t.title + ": " + e.message);
        return;
      }
      t.ws = st.id;
      sessionStorage.setItem(wsKey(t.key), t.ws);
    }
    if (state.tab !== t) return;
    state.ws = t.ws;
    // a script tab is never connected: it is drawn as it is
    if (st.connected || st.connecting || disconnected || t.script || t.pipeline || t.job) {
      applyState(st, true);
      return;
    }
    dbc.chat.onState(st);
    const known = (name) => connItem(name) !== null;
    connect(t.conn && known(t.conn) ? t.conn : state.active && known(state.active) ? state.active : st.active);
  }

  async function resync() {
    reclaim(); // a long drop may have let another browser tab take ours
    pipeKit.sync(); // runs that started, moved or ended while the stream was down
    jobKit.sync();
    runsKit.sync();
    // a connection added or removed while the stream was down sent its
    // "conns" event to nobody here
    api("GET", "/api/v1/conns").then((r) => { dbc.conns.draw(r.conns); markInUse(); }, () => {});
    const t = state.tab;
    try {
      const st = await api("GET", dbc.wsPath(""));
      if (state.tab === t) applyState(st, false);
    } catch (_) { /* onerror handles a lost window */ }
    // a background tab may have finished while the stream was down
    for (const b of tabs) {
      if (b === state.tab || !b.ws) continue;
      try {
        const st = await api("GET", "/api/v1/ws/" + b.ws);
        b.busy = st.busy;
        setHeld(b, st.held);
      } catch (_) { b.ws = ""; }
    }
    renderTabs();
  }

  // applyState draws a workspace's state. fresh: the tab just came on
  // screen, so its result is restored with the grid's view as it was left
  // (and its plan reopened if it was showing); otherwise the view on screen
  // is kept (a reattach after a dropped stream).
  function applyState(st, fresh) {
    const t = state.tab;
    if (t.script || t.pipeline || t.job) { applyScriptState(st, fresh); return; }
    // A workspace whose first connect has not landed (st.connected false
    // while it names a connection) is on nothing: still dialing — a Docker
    // that is slow to answer — or failed. Its active is only the config's
    // default, so the tab keeps the connection it was headed for (see
    // onNowhere): taking the default moved it out of its group whenever it
    // came back on screen mid-dial. A disconnected one names none, and is
    // on none.
    const on = st.connected ? st.active : "";
    state.active = on;
    if (st.connected || !st.active) t.conn = st.active;
    showLogOf(t);
    followConsole(t, st.console);
    markActive(on, st.connecting || "");
    showSide(st);
    setBusy(st.busy);
    t.busy = st.busy;
    setHeld(t, st.held);
    if (st.busy) setStatus(st.status, "warn");
    else if (st.connecting) setStatus("connecting to " + st.connecting + "…", "warn");
    else if (fresh && t.status) setStatus(t.status, t.level);
    else setStatus(on ? "ready on " + on : "not connected", "");
    if (st.hasResult) {
      if (fresh) dbc.grid.restore(viewFor(t, st) || t.grid); else dbc.grid.load();
    } else if (releasedNote(st)) dbc.grid.clear(releasedNote(st));
    drawResultTabs(st);
    drawSets(st.sets);
    if (dbc.cmd.onState) dbc.cmd.onState(Object.assign({}, st, { openPlan: fresh && t.planOpen }));
    dbc.chat.onState(st);
    if (t.design && st.connected) designKit.connChanged(t, false);
    renderTabs();
  }

  // applyScriptState is applyState for a script tab: the same busy mark,
  // status, result and plan, but no connection — no row lit in the
  // sidebar, no tables, the header naming the script instead. state.active
  // is left as the last query tab had it: a new tab opened from here, or
  // a template's connections, start from there.
  function applyScriptState(st, fresh) {
    const t = state.tab;
    showLogOf(t);
    markActive("", "");
    showSide({ tables: [] });
    drawScriptHead();
    // a pipeline tab is busy while a run it started is going: the
    // engine's, not its workspace's (which never runs anything)
    const busy = st.busy || (t.pipeline && !!pipeKit.liveOf(t.ws)) || (t.job && !!jobKit.liveOf(t.ws));
    setBusy(busy);
    t.busy = busy;
    setHeld(t, null);
    if (busy) setStatus(st.status || t.status, "warn");
    else if (fresh && t.status) setStatus(t.status, t.level);
    else if (t.pipeline) setStatus(t.pipeline + " — drag plugins onto a lane, ◎ previews, Ctrl+Enter saves and runs, Ctrl+S saves", "");
    else if (t.job) setStatus(t.job + " — drag pipelines onto the canvas, wire a card's ● to another, Ctrl+Enter saves and runs, Alt+R every run", "");
    else if (scriptKit.isPlugin(t.script)) setStatus(plugTitle(t.script) + " — a pipeline plugin: Ctrl+S saves and loads it (into the palette's Yours), Ctrl+Enter also checks it", "");
    else setStatus(t.script + " — Ctrl+Enter saves and runs it, Ctrl+S saves", "");
    if (st.hasResult) {
      if (fresh) dbc.grid.restore(viewFor(t, st) || t.grid); else dbc.grid.load();
    } else if (releasedNote(st)) dbc.grid.clear(releasedNote(st));
    drawResultTabs(st);
    drawSets(st.sets);
    if (dbc.cmd.onState) dbc.cmd.onState(Object.assign({}, st, { openPlan: fresh && t.planOpen }));
    dbc.chat.onState(st);
    renderTabs();
  }

  // ── commands ───────────────────────────────────────────────────────────
  // connect switches the tab to name, opening its sidebar on the schema
  // last picked there (pickFor).
  async function connect(name) {
    // a script tab is never on a connection (the Connections menu's
    // Connect, a connection just added): say where connecting happens
    // rather than quietly pin a session to a tab that never uses it
    if (state.tab && state.tab.script) {
      log("info", "a script tab is not on a connection — its script names the ones it uses; " +
        "a query tab (Alt+T) connects to " + name + ", and a click on it here puts its name in the script");
      return;
    }
    if (state.tab && state.tab.pipeline) {
      log("info", "a pipeline tab is not on a connection — each node names its own; " +
        "a query tab (Alt+T) connects to " + name + ", and a click on it here puts it in the selected node");
      return;
    }
    if (state.tab && state.tab.job) {
      log("info", "a job tab is not on a connection — its pipelines name their own; a query tab (Alt+T) connects to " + name);
      return;
    }
    // The tab, not the one on screen when the answer comes: the question may
    // stay up while another tab is picked.
    const t = state.tab, path = dbc.wsPath("/connect");
    const go = async () => {
      try {
        await api("POST", path, Object.assign({ name }, pickFor(name)));
      } catch (e) {
        log("err", e.message);
      }
    };
    if (!t || name === state.active) { go(); return; } // a reconnect keeps the session
    askLoss(t, { title: "Switch to " + name + "?", doing: "Switching", yes: "Switch", no: "Stay on " + state.active,
      kept: () => { dbPicker.draw(); dbPicker.landed(); } }, go); // its box shows the database picked, not the one kept
  }

  // disconnect takes the tab off its connection, which stays in the list
  // (POST /disconnect; the "conn" with no active connection empties the
  // sidebar). The server closes the connection's pool too unless another
  // query tab is still on it. A session with something to lose is asked
  // about first, as closing the tab is (askLoss).
  function disconnect() {
    const t = state.tab;
    const go = async () => {
      try {
        await api("POST", dbc.wsPath("/disconnect"));
      } catch (e) {
        log(e.status === 409 ? "warn" : "err", e.message);
      }
    };
    askLoss(t, { title: "Disconnect from " + state.active + "?", doing: "Disconnecting", yes: "Disconnect", no: "Stay connected" }, go);
  }

  // refresh re-reads the tab's connection's databases, schemas and tables
  // (POST /refresh, Workspace.Refresh): what another client created or
  // dropped since the connect shows up without leaving the connection, so
  // the session — and any transaction on it — stays. The sidebar comes
  // back on the schema it lists now; the outcome lands as a "conn", with
  // a "refreshed …" line in the connection's log saying what it found.
  async function refresh() {
    try {
      await api("POST", dbc.wsPath("/refresh"));
    } catch (e) {
      // the server logged the refusal's words already (not connected,
      // still connecting)
      setStatus(e.message, e.status === 409 ? "warn" : "err");
    }
  }

  // editorState is what a run or an explain sends: the buffer, the caret
  // and the selection. The server picks the statement from them. console is
  // the one the buffer is of, beside which it keeps the values that its
  // statements' parameters are given.
  const editorState = () => {
    const t = state.tab;
    return { buffer: dbc.editor.text(), caret: dbc.editor.caret(), selection: dbc.editor.selection(),
      console: t && t.console && t.cdb ? { host: t.cdb.host, database: t.cdb.database, name: t.console } : null };
  };

  async function run(all) {
    if (state.tab && state.tab.script) { runScriptTab(state.tab); return; }
    if (state.tab && state.tab.pipeline) { pipeKit.run(state.tab.pipeline, ""); return; }
    if (state.tab && state.tab.job) { jobKit.run(state.tab.job); return; }
    if (state.tab && state.tab.design && !designKit.valid(state.tab)) {
      setStatus("the design has errors to fix first — see its Guide", "warn");
      return;
    }
    await postRun(dbc.wsPath("/run"), Object.assign(editorState(), { all }));
  }

  // postRun sends a run or an explain, and puts the questions the server may
  // answer it with: the values of the statement's parameters
  // (workspace/params.go), then whether to run what confirm_writes covers
  // (workspace/ask.go). An answer sends the same body again, to the same
  // query tab, with the values or the question's key; the server takes a yes
  // only if it is still those statements on that connection, and asks again
  // if not. true when it runs, and false when it asked or was refused, for
  // which refused, when given, says why in place of the status bar.
  async function postRun(path, body, refused) {
    try {
      await api("POST", path, body);
      return true;
    } catch (e) {
      if (e.params) { askValues(e.params, (values) => postRun(path, Object.assign({}, body, { values }))); return false; }
      if (e.ask) { askRun(e.ask, () => postRun(path, Object.assign({}, body, { ok: e.ask.key }))); return false; }
      if (refused) { refused(e.message); return false; }
      // the server logged the refusal's words already (busy, nothing to run)
      setStatus(e.message, e.status === 409 ? "warn" : "err");
      return false;
    }
  }

  // askRun draws the question, Cancel focused, so an Enter still on its way
  // from the editor runs nothing.
  function askRun(ask, yes) {
    const go = el("button", { type: "button", class: "danger", id: "ask-run" }, ask.yes);
    const no = el("button", { type: "button", id: "ask-cancel" }, "Cancel");
    let picked = false;
    go.addEventListener("click", () => { picked = true; dbc.modal.close(); yes(); });
    no.addEventListener("click", () => dbc.modal.close());
    const body = el("div", "confirm askrun");
    for (const it of ask.items) body.append(el("p", null, it.why), el("pre", null, it.sql));
    if (ask.more) body.append(el("p", null, "and " + ask.more + " more"));
    body.append(el("p", "hint", ask.hint));
    dbc.modal.open({ title: ask.title, focus: no, body, foot: el("div", "mfoot", go, no),
      onClose: () => { if (!picked) setStatus("not run", ""); dbc.editor.focus(); } });
  }

  // askValues draws the form for a statement's parameters, a box for each with
  // the value last given in this console. Enter goes on from any of them, so
  // running again with the same values is one key more than without; with one
  // still blank it goes there instead, since a blank would mean an empty text
  // to the engine and seldom does to the user.
  function askValues(ask, go) {
    const boxes = ask.fields.map((f) => el("input", { type: "text", value: f.value, "data-k": f.key, "aria-label": f.label,
      spellcheck: "false", autocomplete: "off", autocapitalize: "off", "aria-describedby": "values-note" }));
    const note = el("p", { class: "hint", id: "values-note", role: "status" }, ask.hint);
    const yes = el("button", { type: "button", class: "primary", id: "values-go" }, ask.yes);
    const no = el("button", { type: "button", id: "values-cancel" }, "Cancel");
    let done = false;
    const submit = () => {
      const i = boxes.findIndex((b) => b.value === "");
      if (i >= 0) {
        note.textContent = ask.fields[i].label + " needs a value: '' is empty text";
        note.classList.add("bad");
        boxes[i].focus();
        return;
      }
      done = true;
      dbc.modal.close();
      go(Object.fromEntries(boxes.map((b) => [b.dataset.k, b.value])));
    };
    yes.addEventListener("click", submit);
    no.addEventListener("click", () => dbc.modal.close());
    for (const b of boxes) {
      b.addEventListener("keydown", (e) => { if (e.key === "Enter" && !e.isComposing) { e.preventDefault(); submit(); } });
      b.addEventListener("focus", () => b.select()); // typing replaces the last one
      b.addEventListener("input", () => { note.textContent = ask.hint; note.classList.remove("bad"); });
    }
    dbc.modal.open({ title: ask.title, focus: boxes.find((b) => b.value === "") || boxes[0],
      body: el("div", "confirm askvalues",
        ...ask.fields.map((f, i) => el("label", "ifield", el("span", "iname", f.label), boxes[i])), note),
      foot: el("div", "mfoot", yes, no),
      onClose: () => { if (!done) setStatus("not run", ""); dbc.editor.focus(); } });
  }

  async function preview(name) {
    try {
      await api("POST", dbc.wsPath("/preview"), { name });
    } catch (e) {
      setStatus(e.message, e.status === 409 ? "warn" : "err");
    }
  }

  // columns is "Show columns": the table's information_schema.columns rows,
  // run into the grid like a preview, so the grid's copies take them out
  async function columns(name) {
    try {
      await api("POST", dbc.wsPath("/columns"), { name });
    } catch (e) {
      setStatus(e.message, e.status === 409 ? "warn" : "err");
    }
  }

  async function stop() {
    if (state.tab && state.tab.pipeline) { pipeKit.stop(state.tab); return; }
    if (state.tab && state.tab.job) { jobKit.stop(state.tab); return; }
    try {
      await api("POST", dbc.wsPath("/cancel"));
    } catch (e) {
      log("err", e.message);
    }
  }

  // history is Ctrl+P: every statement run here or in the TUI (they share
  // the file), newest first, with a filter, and beside the list the whole of
  // the one under the cursor and how it ended (below it in a narrow window).
  // Enter inserts at the caret and never runs: a recalled statement is usually
  // one to edit first, and running someone's remembered DELETE is not a thing
  // to do on Enter. Run again is a button and a key of its own.
  //
  // It opens scoped to the tab's database when that database has history
  // (scope=auto), else on every database; Tab or the button switches, and
  // Shift+Tab or the ★ button keeps the starred ones of either. The TUI's
  // picker does the same (tui/history.go).
  function history() {
    const input = el("input", { type: "search", class: "hfilter", placeholder: "words in the SQL, the connection, an error… or failed",
      "aria-label": "Filter history", spellcheck: "false", autocomplete: "off", "aria-controls": "hlist" });
    const list = el("ul", { class: "hlist", id: "hlist", role: "listbox", "aria-label": "Statements" });
    const pane = el("div", { class: "hpane", tabindex: "0", role: "region", "aria-label": "The statement" });
    const count = el("span", { class: "hint", role: "status" });
    const scopeBtn = el("button", { type: "button", class: "linkish", id: "h-scope", title: "This database, or every database (Tab)" });
    const starsBtn = el("button", { type: "button", class: "linkish", id: "h-stars", title: "Only the starred ones (Shift+Tab)" });
    const insertBtn = el("button", { type: "button", class: "primary", id: "h-insert", title: "Into the editor at the caret, not run (Enter)" }, "Insert");
    const againBtn = el("button", { type: "button", id: "h-again", title: "Run it here, in a result tab of its own (Ctrl+Enter)" }, "▶ Run again");
    const starBtn = el("button", { type: "button", id: "h-star", title: "Keep it: the history drops the oldest, but none starred (Ctrl+S)" });
    let entries = [], total = 0, cur = 0, timer = 0, seq = 0;
    // scope is "auto" until the first answer, then whatever it settled on;
    // db is the tab's database ("" with no connection: no toggle then)
    let scope = "auto", db = "", starred = false;

    function drawScope() {
      scopeBtn.hidden = !db;
      scopeBtn.textContent = scope === "db" ? "● " + db + " · ○ all databases" : "○ " + db + " · ● all databases";
      starsBtn.textContent = starred ? "★ starred only" : "☆ starred only";
      starsBtn.setAttribute("aria-pressed", String(starred));
    }
    function flipScope() {
      if (!db) return;
      scope = scope === "db" ? "all" : "db";
      fetchList();
    }
    function flipStarred() { starred = !starred; fetchList(); }
    scopeBtn.addEventListener("click", () => { flipScope(); input.focus(); });
    starsBtn.addEventListener("click", () => { flipStarred(); input.focus(); });

    const MARKS = { failed: ["✖", "err", "failed"], stopped: ["■", "warn", "stopped"], "not run": ["–", "muted", "not run"] };
    const ran = (h) => new Date((h.result && h.result.at) || h.at);
    const count0 = () => (total > entries.length ? "the newest " + entries.length + " of " + dbc.plural(total, "statement") : dbc.plural(total, "statement"));

    function draw() {
      list.replaceChildren(...entries.map((h, i) => {
        const when = ran(h), m = MARKS[h.result && h.result.state];
        return el("li", { class: i === cur ? "cur" : "", role: "option", id: "h-" + i, "aria-selected": String(i === cur), "data-i": String(i) },
          el("span", m ? { class: "hmark " + m[1], role: "img", "aria-label": m[2] } : { class: "hmark" }, m ? m[0] : ""),
          el("span", { class: "hstar", "aria-label": h.star ? "starred" : "" }, h.star ? "★" : ""),
          el("span", "hsql", h.sql.slice(0, 400).replace(/\s+/g, " ").trim()),
          scope === "all" ? el("span", "hconn", h.conn) : null,
          el("span", "hwhen", when.toLocaleDateString() + " " + when.toTimeString().slice(0, 5)));
      }));
      say(entries.length ? "" : starred && !input.value.trim() ? "nothing is starred here"
        : scope === "db" && input.value.trim() ? "no statements match on " + db + " — Tab searches every database"
        : "no statements match");
      move(cur);
    }

    // say puts why a button did nothing in the footer, or the count again.
    function say(why) {
      count.textContent = why || count0();
      count.classList.toggle("bad", !!why && entries.length > 0);
    }

    // move puts the cursor on row i and its statement in the pane.
    function move(i) {
      const was = list.children[cur];
      if (was) { was.classList.remove("cur"); was.setAttribute("aria-selected", "false"); }
      cur = Math.max(0, Math.min(i, entries.length - 1));
      const c = list.children[cur], h = entries[cur];
      for (const b of [insertBtn, againBtn, starBtn]) b.disabled = !h;
      if (!h) { pane.replaceChildren(); input.removeAttribute("aria-activedescendant"); starBtn.textContent = "☆ Star"; return; }
      c.classList.add("cur");
      c.setAttribute("aria-selected", "true");
      input.setAttribute("aria-activedescendant", c.id);
      c.scrollIntoView({ block: "nearest" });
      starBtn.textContent = h.star ? "★ Unstar" : "☆ Star";
      const facts = el("p", "hfacts", h.ended ? el("span", h.level, h.ended) : null, h.ended ? " · " : "", ran(h).toLocaleString() + " · " + h.conn);
      pane.replaceChildren(facts);
      if (h.result && h.result.err) pane.append(el("p", "herr", h.result.err));
      if (h.valuesText) pane.append(el("p", "hvals", "with " + h.valuesText));
      // a dump's INSERT is drawn plain: colouring a megabyte takes longer
      // than an arrow held down leaves
      pane.append(el("pre", null, h.sql.length > 50000 ? h.sql : dbc.hl("sql", h.sql, state.driver)));
      pane.scrollTop = 0;
    }

    async function fetchList() {
      const n = ++seq;
      try {
        const got = await api("GET", dbc.wsPath("/history?q=" + encodeURIComponent(input.value) + "&scope=" + scope + (starred ? "&starred=1" : "")));
        if (n !== seq) return;
        entries = got.entries; total = got.total; scope = got.scope; db = got.db; cur = 0;
        drawScope(); draw();
      } catch (e) { log("err", "history: " + e.message); }
    }
    function pick(i) {
      const h = entries[i];
      if (!h) return;
      dbc.modal.close();
      dbc.editor.insert(h.sql);
      log("ok", "inserted a statement from the history — Ctrl+Enter runs it");
    }
    // again leaves the dialog open when it is refused, with the words in it:
    // the row that can be run may be the next one.
    async function again() {
      const h = entries[cur];
      if (h && await postRun(dbc.wsPath("/again"), { at: h.at, conn: h.conn }, say)) dbc.modal.close();
    }
    // star keeps the row where it is, also among the starred ones, until the
    // list is next asked for: a slip is taken back with the same key.
    async function star() {
      const h = entries[cur], i = cur;
      if (!h) return;
      try {
        await api("POST", "/api/v1/history/star", { at: h.at, conn: h.conn, on: !h.star });
      } catch (e) { say(e.message); return; }
      h.star = !h.star;
      if (entries[i] !== h) return; // another list by now
      const mark = list.children[i].querySelector(".hstar");
      mark.textContent = h.star ? "★" : "";
      mark.setAttribute("aria-label", h.star ? "starred" : "");
      if (i === cur) starBtn.textContent = h.star ? "★ Unstar" : "☆ Star";
    }
    insertBtn.addEventListener("click", () => pick(cur));
    againBtn.addEventListener("click", again);
    starBtn.addEventListener("click", () => { star(); input.focus(); });
    input.addEventListener("input", () => { clearTimeout(timer); timer = setTimeout(fetchList, 120); });
    list.addEventListener("click", (e) => { const li = e.target.closest("li[data-i]"); if (li) { say(""); move(+li.dataset.i); } });
    list.addEventListener("dblclick", (e) => { const li = e.target.closest("li[data-i]"); if (li) pick(+li.dataset.i); });

    drawScope();
    dbc.modal.open({
      title: "History", cls: "wide hist", focus: input,
      body: el("div", "history", input, el("div", "hbar", scopeBtn, starsBtn), el("div", "hbody", list, pane)),
      foot: el("div", "mfoot", insertBtn, againBtn, starBtn, count),
      onKey: (e) => {
        const mod = e.ctrlKey || e.metaKey;
        if (e.key === "Enter" && mod) { again(); return true; }
        if (mod && e.key.toLowerCase() === "s") { star(); return true; }
        if (e.target.closest(".mfoot, .hbar, .mtitle")) return false; // a button's own keys, and Tab from it
        const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 10, PageUp: -10 }[e.key];
        if (step && e.shiftKey) { pane.scrollTop += step * 18; return true; } // a line of it
        if (step) { say(""); move(cur + step); return true; }
        if (e.key === "Enter") { pick(cur); return true; }
        // Tab flips the scope rather than walking focus out of the filter:
        // the filter is the only field, and the buttons have keys
        if (e.key === "Tab" && e.shiftKey) { flipStarred(); return true; }
        if (e.key === "Tab" && db) { flipScope(); return true; }
        return false;
      },
      onClose: () => dbc.editor.focus(),
    });
    fetchList();
  }

  // scripts is Ctrl+O: the scripts browser (scripts.js) — run, edit, new
  // from a template, the built-in examples and the trash.
  function scripts() {
    scriptKit.browse();
  }

  // connRenamed moves this window's query tabs from a connection's old name
  // to its new one. The server refuses a rename while a tab with a
  // workspace is on the connection, so the tabs this finds are ones not
  // shown yet: their conn is only a note of what to connect to when they
  // are, and left on the old name they would fall back to another
  // connection. The server has moved the saved copies already; this keeps
  // the page's next save from writing the old name back. The "conns" event
  // and the edit's own response may both call it.
  //
  // A connection's other databases ("<from>/analytics", see
  // config.DatabaseSep) follow it too, to "<to>/analytics": their tabs and
  // their schema picks are as much the renamed connection's as its own, and
  // the server retags their saved tabs the same way (handleConnEdit). Left
  // on the old name, such a tab finds no row when shown (connItem) and
  // falls back to the window's connection, and its schema pick is never
  // asked for again.
  //
  // Idempotent by remembering the rename last applied, rather than by the
  // names it leaves: a rename to a name under the old one ("a" to "a/b")
  // would otherwise move "a/x" on to "a/b/x" and then, on the second call,
  // to "a/b/b/x". The same rename cannot rightly arrive twice in a row —
  // after "a" → "b" there is no "a" until something renames "b" back.
  let lastRename = "";
  function connRenamed(from, to) {
    const key = from + "\n" + to;
    if (key === lastRename) return;
    lastRename = key;
    const move = (name) => renamedConn(name, from, to);
    for (const t of tabs) if (t.conn) t.conn = move(t.conn);
    if (state.active) state.active = move(state.active);
    // connection groups follow too (the server has moved the saved ones,
    // moveGroupConns; this keeps this window's in step)
    if (groups.renameConn(move)) { saveGroups(); renderTabs(); }
    // the schema picks follow the connection to its new name; an old key
    // is blanked, as the layout has no delete. One write for them all, so
    // a rename is one layout save however many databases had a pick. The
    // server has already moved the saved ones (moveSchemaPicks), including
    // picks no open window holds; this keeps this window's in step.
    const values = {};
    for (const name of Object.keys(schemaPicks)) {
      const next = move(name);
      if (next === name) continue;
      schemaPicks[next] = schemaPicks[name];
      delete schemaPicks[name];
      values[PICK_KEY + next] = schemaPicks[next];
      values[PICK_KEY + name] = "";
    }
    if (Object.keys(values).length) saveLayout(values);
  }

  // renamedConn is name after the connection from is renamed to to: to
  // itself for from, "<to>/<database>" for a connection derived from it
  // ("<from>/<database>"), and name unchanged otherwise.
  //
  // A configured connection that only happens to be named "<from>/x" is
  // its own connection, not one of from's databases, and keeps its name —
  // the server's derivedFrom draws the same line. It is told apart by
  // having a row of its own in the Connections list, which the "conns"
  // event (or the edit's response) has redrawn before this runs.
  function renamedConn(name, from, to) {
    if (name === from) return to;
    if (!derivedConn(name, from)) return name;
    return to + "/" + name.slice(from.length + 1);
  }

  // derivedConn reports whether name is base's connection onto another of
  // its server's databases, "<base>/<database>" — and not a configured
  // connection that only happens to be named so, which has a row of its own
  // in the Connections list (the server's derivedFrom draws the same line).
  function derivedConn(name, base) {
    const prefix = base + "/";
    if (!name.startsWith(prefix) || name.length === prefix.length) return false;
    for (const b of els.conns.querySelectorAll(".conn-item")) {
      if (b.dataset.conn === name) return false;
    }
    return true;
  }

  // connUnder: a connection group on base holds a tab on conn (tabgroups.js).
  const connUnder = (conn, base) => conn === base || derivedConn(conn, base);

  // connBase is the configured connection conn is, or is one of the other
  // databases of: "prod" for "prod/analytics". An automatic tab group goes
  // on the base (tabgroups.js auto), as the Connections list draws a
  // connection's databases under it. A name with no row of its own and no
  // row it is derived from (a connection being removed) is its own base.
  function connBase(conn) {
    let best = "";
    for (const b of els.conns.querySelectorAll(".conn-item")) {
      const name = b.dataset.conn || "";
      if (name === conn) return conn;
      if (name.length > best.length && derivedConn(conn, name)) best = name;
    }
    return best || conn;
  }

  Object.assign(dbc.cmd, {
    dismissNote, // Esc in the grid; false with no note to take down
    run, stop, history, preview, editorState, postRun, toggleRows, scripts, help, newTab, pickTab, connect, disconnect, refresh, connRenamed,
    save: () => saveNow(state.tab), check: () => checkNow(state.tab), openScript,
    runs: (id) => runsKit.open(id),
    closeTab: () => closeTab(state.tab),
    newConsole: () => newConsole(state.tab),
    // newConsoleTab is the connection list's "New query console": a new
    // query tab on connection name, showing a new console of its database
    newConsoleTab: (name) => newTab(null, { conn: name, fresh: true }),
    learnTab,
    nextConsole: () => nextConsole(state.tab),
    exportMenu: () => dbc.grid.exportMenu(),
    // what commands.js gives and asks beside the above
    endTx, focusTables,
    toggleTheme: () => toggleTheme(),
    showSidebar: () => { if (narrow.matches) setDrawer(true); else setSideHidden(false); },
    resultTab: () => curResultTab(),
    tabCount: () => tabs.length,
  });

  // ── keys ───────────────────────────────────────────────────────────────
  // The table's chords (commands.js) and Alt+1…9. They are the TUI's where
  // the browser lets a page take them (Ctrl+R would otherwise reload,
  // Ctrl+P print), and the web's usual Ctrl+Enter beside them. Query tabs
  // are on Alt: a page cannot have Ctrl+T, Ctrl+W or Ctrl+1…9 — the browser
  // keeps its own tabs' keys. Monaco binds the same chords itself
  // (editor.js bindKeys) and marks the event handled, so they do not fire
  // twice.
  document.addEventListener("keydown", (e) => {
    if (e.defaultPrevented || dbc.modal.isOpen() || dbc.menu.isOpen() || dbc.commands.key(e)) return;
    // e.code, not e.key: on a Mac, Alt+1 types "¡"
    const n = e.altKey && !e.ctrlKey && !e.metaKey && /^Digit([1-9])$/.exec(e.code);
    if (n) { e.preventDefault(); pickTab(+n[1] - 1); }
  });

  const held = (b) => b.getAttribute("aria-disabled") === "true"; // see setBusy
  els.run.addEventListener("click", () => { if (!held(els.run)) run(false); });
  els.stop.addEventListener("click", stop);
  els.history.addEventListener("click", history);
  $("runs-btn").addEventListener("click", () => runsKit.open());

  // ── the top bar's menus ────────────────────────────────────────────────
  //
  //   [▶ Run|▾] [■ Stop]   [+ New ▾]   [⟲ History] [◷ Runs]   [✦ Assistant] [✎ Learn] [◐]
  //                                    └──────── below 1100 px: [⋯] ────────┘
  //
  // Each row is one of the table's commands (commands.js), so it has the
  // command's key and says why it cannot run.
  function row(id, label, why) {
    const c = dbc.commands.get(id);
    return { label, key: c.key, why: why || dbc.commands.lacks(c), act: () => dbc.commands.perform(c) };
  }
  const topMenu = (id, items) => $(id).addEventListener("click", () => dbc.menu.at($(id), items()));
  topMenu("run-menu", () => {
    const busy = held(els.run) ? "a run is going" : "";
    const design = state.tab && state.tab.design ? "a design is one statement" : "";
    return [row("run", "▶ Run the statement", busy), row("run-all", "▶▶ Run every statement", busy || design), { head: "" },
      row("explain", "◈ Explain", busy), row("analyze", "◈ Explain analyze (runs it, timed)", busy)];
  });
  topMenu("new-btn", () => [{ head: "new" }, row("new-tab", "Query tab"), row("design", "◇ Query design, on a canvas"),
    row("new-script", "▷ Go script…"), row("new-pipeline", "⧉ Pipeline…"), row("new-job", "⛁ Job of pipelines…"),
    { head: "open" }, row("scripts", "Scripts, pipelines and jobs…"), row("designs", "Saved designs…")]);
  topMenu("more-btn", () => {
    const on = (id) => ($(id).classList.contains("on") ? "● " : "");
    return [row("history", "⟲ History…"), row("runs", "◷ Runs of pipelines and jobs…"), { head: "" },
      row("chat", on("chat-btn") + "✦ Assistant"), row("learn", on("learn-btn") + "✎ Learn SQL"), row("theme", "◐ Switch light / dark"),
      { head: "" }, row("keys", "Every command and key…")];
  });
  dbc.cmd.newScript = () => scriptKit.newMenu($("new-btn"));
  dbc.cmd.newPipeline = () => pipeKit.newPipeline();
  dbc.cmd.newJob = () => jobKit.newJob();

  els.save.addEventListener("click", () => saveNow(state.tab));
  els.check.addEventListener("click", () => checkNow(state.tab));

  // a connection's row: a query tab switches to it; a script tab, which is
  // never on one, gets the name typed in at the caret as a Go string —
  // the argument s.Query and friends take
  //
  // A click NEVER types into a query tab's console. The typing goes
  // through typeConn, which writes only into the tab's own document: a
  // script, pipeline or job tab is state.tab from the moment it is
  // clicked, but until activate has read its file (or drawn its canvas)
  // the editor still shows the tab left — a console — and the name used
  // to land there.
  els.conns.addEventListener("click", (e) => {
    const b = e.target.closest(".conn-item");
    if (!b) return;
    const t = state.tab;
    if (t && t.script) { typeConn(t, b.dataset.conn); return; }
    // a pipeline tab: the selected node's connection field (in the JSON
    // view, at the caret, as a script tab types it)
    if (t && t.pipeline) {
      if (pipeKit.json(t.pipeline)) typeConn(t, b.dataset.conn);
      else pipeKit.useConn(b.dataset.conn);
      return;
    }
    // a job tab has no connection field of its own: its pipelines do
    if (t && t.job) {
      if (jobKit.json(t.job)) typeConn(t, b.dataset.conn);
      else setStatus("a job's steps run pipelines, which name their connections — open one (↗ in a step's inspector) to set it", "");
      return;
    }
    connect(b.dataset.conn);
  });

  // typeConn types connection name in at the caret of tab t's own document
  // as a Go/JSON string — or, while the editor is not on that document yet
  // (t is still opening), says so and types nothing (see above).
  function typeConn(t, name) {
    if (dbc.editor.docKey() !== docOf(t)) {
      setStatus(t.title + " is still opening — click " + name + " again once it shows", "warn");
      return;
    }
    dbc.editor.insert(JSON.stringify(name));
  }

  // ── the splitter: drag to size the editor; the height is remembered ────
  els.splitter.addEventListener("pointerdown", (e) => {
    e.preventDefault();
    const startY = e.clientY;
    const startH = dbc.editor.height();
    els.splitter.setPointerCapture(e.pointerId);
    els.splitter.classList.add("dragging");
    const move = (m) => {
      if (m.clientY !== startY) zoomResults(false); // a drag sizes the editor again, from where the bar is
      if (!zoomed()) setEditorHeight(startH + m.clientY - startY);
    };
    const up = () => {
      els.splitter.removeEventListener("pointermove", move);
      els.splitter.removeEventListener("pointerup", up);
      els.splitter.classList.remove("dragging");
      if (zoomed()) return; // a click: the height on screen is the zoom's, not one to keep
      dbc.putLayout({ editorHeight: String(Math.round(dbc.editor.height())) })
        .catch((err) => log("warn", "layout not saved: " + err.message));
    };
    els.splitter.addEventListener("pointermove", move);
    els.splitter.addEventListener("pointerup", up);
  });

  // double-click: back to the stylesheet's share of the column
  els.splitter.addEventListener("dblclick", () => {
    zoomResults(false);
    dbc.editor.element.style.removeProperty("height");
    saveLayout({ editorHeight: "" });
  });

  function setEditorHeight(px) {
    // the log sits below the results now at a height of its own choosing,
    // so the editor's room is what the column has less the log's
    const max = els.work.getBoundingClientRect().height - els.logBox.getBoundingClientRect().height - 120;
    dbc.editor.setHeight(Math.max(60, Math.min(px, max)));
  }

  // ── the results with the whole column (N-368) ─────────────────────────
  // z in the results, as in the TUI, or a double-click on their bar:
  //
  //   ┌ editor ───┐        ┌ editor ───┐  three lines, so that the statement
  //   │           │        ├ results ──┤  the rows came from stays in sight
  //   ├ results ──┤   z    │           │
  //   │           │  ◄──►  │           │
  //   ├ log ──────┤        │           │
  //   └───────────┘        └───────────┘
  //
  // It is a class on the page over the heights, which keep what drags gave
  // them, so going back is taking it off. Nor is it saved: it is a look at one
  // result, and a page that opened without its log would only puzzle.
  // toggleRows makes the grid's rows comfortable to hit or compact (grid.js
  // setRows), and keeps the choice with the layout ("gridRows").
  function toggleRows() {
    const on = !dbc.grid.comfortable();
    dbc.grid.setRows(on);
    saveLayout({ gridRows: on ? "comfortable" : "" });
    setStatus(on ? "comfortable rows" : "compact rows");
  }

  const zoomed = () => els.app.classList.contains("zoomed");
  function zoomResults(on = !zoomed()) {
    if (on === zoomed()) return;
    els.app.classList.toggle("zoomed", on);
    dbc.editor.showCaret();
    dbc.grid.showCursor();
    // the way back is said: the double-click may not have been meant
    setStatus(on ? "the results have the whole column — z, or a double-click on their bar, goes back" : "the editor and the log are back");
  }
  dbc.cmd.zoomResults = zoomResults;
  const rbar = els.results.querySelector(".rbar");
  // the bar itself and its line: a tab's double-click renames it, and two
  // clicks on a button are two clicks
  const onBar = (e) => !e.target.closest("button, input, [role=tab]");
  rbar.addEventListener("mousedown", (e) => { if (e.detail > 1 && onBar(e)) e.preventDefault(); }); // or it selects a word
  rbar.addEventListener("dblclick", (e) => { if (onBar(e)) zoomResults(); });

  // ── row bars: results | log, and Connections | Tables ─────────────────
  // dragRows wires a horizontal bar that sizes the pane on one side of it.
  // start() reads that pane's height when the press lands; set(h) applies a
  // height (clamping is set's own business); dir is +1 when the pane is
  // above the bar (dragging down grows it), -1 when below. done() runs on a
  // release that actually moved — a bare click must not turn a natural
  // height into a fixed one — and reset() on a double-click.
  function dragRows(bar, { start, set, dir, done, reset }) {
    bar.addEventListener("pointerdown", (e) => {
      if (e.button !== 0) return;
      e.preventDefault();
      const startY = e.clientY, startH = start();
      let moved = false;
      bar.setPointerCapture(e.pointerId);
      bar.classList.add("dragging");
      document.body.classList.add("row-dragging");
      const move = (m) => {
        if (Math.abs(m.clientY - startY) > 2) moved = true;
        if (moved) set(startH + dir * (m.clientY - startY));
      };
      const up = () => {
        bar.removeEventListener("pointermove", move);
        bar.removeEventListener("pointerup", up);
        bar.removeEventListener("pointercancel", up);
        bar.classList.remove("dragging");
        document.body.classList.remove("row-dragging");
        if (moved) done();
      };
      bar.addEventListener("pointermove", move);
      bar.addEventListener("pointerup", up);
      bar.addEventListener("pointercancel", up);
    });
    bar.addEventListener("dblclick", reset);
  }

  // The log: at least a few lines, at most what leaves the results pane
  // its bar and a couple of rows. Measured live — the editor's height and
  // the window's both move that ceiling.
  function setLogHeight(px) {
    const room = els.logBox.getBoundingClientRect().height + els.results.getBoundingClientRect().height - 90;
    els.work.style.setProperty("--log-h", Math.round(Math.max(40, Math.min(px, room))) + "px");
  }
  dragRows(els.logSplit, {
    start: () => els.logBox.getBoundingClientRect().height,
    set: setLogHeight,
    dir: -1, // the log is below its bar: dragging up grows it
    done: () => saveLayout({ logHeight: String(Math.round(els.logBox.getBoundingClientRect().height)) }),
    reset: () => { els.work.style.removeProperty("--log-h"); saveLayout({ logHeight: "" }); },
  });

  // Connections: from one row under its heading to all but a sliver of the
  // column, which Tables keeps for its own heading. A height here replaces
  // the stylesheet's cap (.sized); the reset hands the cap back.
  function setConnsHeight(px) {
    const h2 = els.sideConns.querySelector("h2");
    const min = (h2 ? h2.offsetHeight : 0) + 30;
    const max = Math.max(min, els.sidebar.clientHeight - 70);
    els.sideConns.style.setProperty("--conns-h", Math.round(Math.max(min, Math.min(px, max))) + "px");
    els.sideConns.classList.add("sized");
  }
  // a saved height the boot could not apply because the column was folded;
  // the first reveal applies it (setSideHidden)
  let pendingConnsH = 0;
  dragRows(els.sideHsplit, {
    start: () => els.sideConns.getBoundingClientRect().height,
    set: setConnsHeight,
    dir: 1,
    done: () => saveLayout({ connsHeight: String(Math.round(els.sideConns.getBoundingClientRect().height)) }),
    reset: () => {
      pendingConnsH = 0;
      els.sideConns.classList.remove("sized");
      els.sideConns.style.removeProperty("--conns-h");
      saveLayout({ connsHeight: "" });
    },
  });

  // ── the sidebar: drag its edge to size it, ‹ or Ctrl+B to fold it ──────
  // Both are saved with the layout ("sideWidth", "sideHidden"), as the
  // assistant pane's width and openness are. The fold is also rendered into
  // the page by the server (Workbench.SideHidden), so a reload does not
  // flash the column before hiding it; the width is applied at boot.
  //
  // The width goes on the root element as --side-w, not on .app: folding
  // sets --side-w on .app (.app.side-off), which has to win while folded yet
  // leave the chosen width untouched, so revealing lands back on it.
  const SIDE_MIN = 150;
  // Dragging the edge this far left of the floor folds the column — live,
  // under the pointer, and dragging back past the same mark brings it
  // straight back. Folding as a preview rather than on release makes the
  // gesture explain itself: the column dragged into nothing stays gone.
  const SIDE_FOLD = Math.round(SIDE_MIN * 0.55);
  // Room for the work column: the widest the sidebar may grow still leaves
  // the editor this much.
  const sideMax = () => Math.max(SIDE_MIN, innerWidth - 400);

  function setSideWidth(px) {
    const w = Math.round(Math.max(SIDE_MIN, Math.min(px, sideMax())));
    document.documentElement.style.setProperty("--side-w", w + "px");
  }

  const sideHidden = () => els.app.classList.contains("side-off");

  // setSideHidden folds or reveals the column. save is false while a drag
  // is still under way: the drag's release saves once, rather than every
  // pass across the fold mark.
  function setSideHidden(hide, save) {
    if (hide === sideHidden()) return;
    els.app.classList.toggle("side-off", hide);
    syncSideTitle();
    if (!hide && pendingConnsH) { setConnsHeight(pendingConnsH); pendingConnsH = 0; }
    // focus inside the column would be left on an element that is gone
    if (hide && els.sidebar.contains(document.activeElement)) dbc.editor.focus();
    if (save !== false) saveLayout({ sideHidden: hide ? "1" : "" });
  }

  // the edge's tooltip says what a press on it does; the server renders
  // the same wording (pages.sideSplitTitle) for the first paint
  function syncSideTitle() {
    els.sideSplit.title = sideHidden()
      ? "Show the sidebar (Ctrl+B)"
      : "Drag to resize the sidebar (double-click to reset, Ctrl+B to hide)";
  }

  // ‹ lives in the column, so it only ever folds; the › tab that takes its
  // place on the edge is what brings the column back
  els.sideFold.addEventListener("click", () => dbc.cmd.toggleSidebar());

  // ── the sidebar as a drawer ────────────────────────────────────────────
  // Below 700 px (app.css) the sidebar lies over the work column, and is
  // closed until asked for: ☰, Ctrl+B, or a command that goes to one of its
  // lists. It closes on what shows that the user is done with it: a run (a
  // table's preview), the keyboard going to the work column, a press beside
  // it, Esc. Picking a connection keeps it open, for its tables are next.
  const narrow = matchMedia("(max-width: 700px)");
  const drawerOpen = () => els.app.classList.contains("side-open");

  function setDrawer(open) {
    if (open === drawerOpen()) return;
    const had = els.sidebar.contains(document.activeElement), btn = $("side-btn");
    els.app.classList.toggle("side-open", open);
    btn.setAttribute("aria-expanded", open ? "true" : "false");
    if (open) {
      if (pendingConnsH) { setConnsHeight(pendingConnsH); pendingConnsH = 0; }
      const at = els.conns.querySelector(".conn-item.active") || els.conns.querySelector(".conn-item") || $("conn-add");
      at.focus();
    } else if (had) {
      btn.focus(); // not the editor: on a phone that brings up the keyboard
    }
  }

  $("side-btn").addEventListener("click", () => setDrawer(!drawerOpen()));
  // the dimmed part is .app's own (::before), so a press on it is on .app
  els.app.addEventListener("pointerdown", (e) => { if (e.target === els.app) setDrawer(false); });
  els.app.addEventListener("focusin", (e) => { if (e.target.closest(".work, .chat, .learn")) setDrawer(false); });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && !e.defaultPrevented && drawerOpen() && !dbc.modal.isOpen()) { e.preventDefault(); setDrawer(false); }
  });
  narrow.addEventListener("change", () => {
    setDrawer(false);
    if (pendingConnsH && els.sidebar.clientHeight) { setConnsHeight(pendingConnsH); pendingConnsH = 0; }
  });

  // ── F6: from pane to pane ──────────────────────────────────────────────
  //
  //   sidebar ─► editor ─► results ─► log ─► (the sidebar again)
  //
  // Shift+F6 goes back. A folded pane is passed over, and from anywhere else
  // (the top bar, the assistant) F6 goes to the editor. The pane reached is
  // ringed until the next key or click: an editor's caret, or a log, which
  // has none, does not show well enough where the keyboard went.
  const PANES = [
    { box: els.sidebar, on: () => !!els.sidebar.clientHeight, go: () => {
      const at = els.conns.querySelector(".conn-item.active") || els.conns.querySelector(".conn-item") || $("conn-add");
      at.focus();
    } },
    { box: $("editor-wrap"), on: () => true, go: () => focusWork(state.tab) },
    { box: els.results, on: () => true, go: () => {
      const start = document.querySelector("#grid-msg .starters button");
      if (els.results.classList.contains("plan-on")) $("plan").focus();
      else if (!$("grid").hidden) dbc.grid.focus();
      else if (start && !$("grid-msg").hidden) start.focus();
      else $("grid-msg").focus();
    } },
    { box: $("log").parentElement, on: () => !logFolded() && !zoomed(), go: () => $("log").focus() },
  ];
  dbc.cmd.stepPane = (dir) => {
    const at = PANES.findIndex((p) => p.box.contains(document.activeElement));
    let i = at < 0 ? 1 : at;
    if (at >= 0) do i = (i + dir + PANES.length) % PANES.length; while (!PANES[i].on());
    PANES[i].go();
    unring();
    PANES[i].box.classList.add("ringed");
  };
  function unring() { for (const p of PANES) p.box.classList.remove("ringed"); }
  document.addEventListener("pointerdown", unring, true);
  document.addEventListener("keydown", (e) => { if (e.key !== "F6" && e.key !== "Shift") unring(); }, true);

  // Ctrl+B / ⌘B from inside the editor, which Monaco must be given as a
  // command of its own (editor.js bindKeys): on a Mac it takes Ctrl+B for
  // its emacs-style cursor-left, so the key never reaches the document
  // listener above.
  dbc.cmd.toggleSidebar = () => { if (narrow.matches) setDrawer(!drawerOpen()); else setSideHidden(!sideHidden()); };

  // A press that only revealed the column must not have its second half
  // read as a double-click, which would also reset the width it revealed.
  let sideRevealedAt = 0;
  els.sideSplit.addEventListener("pointerdown", (e) => {
    if (e.button !== 0) return;
    e.preventDefault();
    els.sideSplit.setPointerCapture(e.pointerId);
    els.sideSplit.classList.add("dragging");
    document.body.classList.add("side-dragging");
    // Where on the edge it was grabbed, measured from the column's right
    // border (0 when folded — the tab is the whole column), so the edge
    // stays under the pointer rather than jumping by the grab offset on
    // the first move. The sidebar starts at the window's left edge, so the
    // wanted width is simply the pointer's x less that offset.
    const startHidden = sideHidden(), startX = e.clientX;
    const edge = startHidden ? 0 : els.sidebar.getBoundingClientRect().right;
    const grab = startHidden ? 0 : e.clientX - edge;
    // the width before the drag: a drag that ends folded passed through
    // every narrower width on the way down, and the reveal should land on
    // this one, not the last of those
    const startW = document.documentElement.style.getPropertyValue("--side-w");
    let moved = false;
    const move = (m) => {
      if (Math.abs(m.clientX - startX) > 3) moved = true;
      if (!moved) return;
      const want = m.clientX - grab;
      if (want < SIDE_FOLD) { setSideHidden(true, false); return; }
      setSideHidden(false, false); // dragged back out of the fold zone
      setSideWidth(want);
    };
    const up = () => {
      els.sideSplit.removeEventListener("pointermove", move);
      els.sideSplit.removeEventListener("pointerup", up);
      els.sideSplit.removeEventListener("pointercancel", up);
      els.sideSplit.classList.remove("dragging");
      document.body.classList.remove("side-dragging");
      // A press on the folded tab that never became a drag is a click,
      // and the one thing a click there can mean is "show it again".
      if (startHidden && !moved) {
        setSideHidden(false, false);
        sideRevealedAt = Date.now();
      }
      if (sideHidden() && !startHidden) {
        if (startW) document.documentElement.style.setProperty("--side-w", startW);
        else document.documentElement.style.removeProperty("--side-w");
      }
      const values = {};
      if (sideHidden() !== startHidden) values.sideHidden = sideHidden() ? "1" : "";
      // Only a real drag that ended with the column showing is a new
      // width: folding it is its own setting, not a width of 0.
      if (moved && !sideHidden()) values.sideWidth = String(Math.round(els.sidebar.getBoundingClientRect().width));
      if (Object.keys(values).length) saveLayout(values);
    };
    els.sideSplit.addEventListener("pointermove", move);
    els.sideSplit.addEventListener("pointerup", up);
    els.sideSplit.addEventListener("pointercancel", up);
  });
  // double-click hands the column back to the stylesheet's default width;
  // "" because the layout has no delete
  els.sideSplit.addEventListener("dblclick", () => {
    if (sideHidden() || Date.now() - sideRevealedAt < 600) return; // the reveal click, twice
    document.documentElement.style.removeProperty("--side-w");
    saveLayout({ sideWidth: "" });
  });

  // ── consoles: a tab's text is one of its database's SQL consoles ───────
  // The running .sql files the TUI keeps too (web/consoles.go), namespaced
  // host ─► database ─► name. A tab shows ONE console of the database its
  // connection is on, and follows the connection:
  //
  //   "conn" {console: {host, database, label, names}} ─► followConsole(t)
  //      same database as the tab's console ─► nothing
  //      another ─► save the old console, then show, of the new database,
  //                 the first console no other tab here shows — or a new
  //                 one ("console-2"…), which gets its file once typed in
  //
  // A tab from before consoles (its own buffer, never moved in because it
  // had no connection then) seeds a new console with that buffer instead.
  //
  // Documents are per console, not per tab (docOf): two tabs here showing
  // one console share it, edits and all. The files are shared with other
  // windows, the TUI and any editor, so a save says the revision it was
  // made from, and the server refuses to overwrite a file that moved on:
  //
  //   PUT {text, base: rev} ─► {rev}                 saved
  //                         ─► {conflict, text, rev} not saved: the file's
  //                            text is loaded as ONE undoable edit, so
  //                            Ctrl+Z gets this tab's text back (and the
  //                            next save, from the new rev, writes it)
  //
  // Another window's save arrives as "console" and is loaded the same way
  // when this window has no unsaved edits to that console; with some, the
  // next save meets the conflict above.
  //
  // cons: doc key ─► {cdb, name, rev, saved, text, saving, again,
  //                    unsaved, retry, noDraft, drafted, stale}
  //   rev: the file's revision as last loaded or saved ("" = no file)
  //   saved: the text at that revision; text: the text when last seen
  //   (what a textarea editor reopens it with); saving: the PUT in flight
  //   unsaved, retry: the last save's failure, and whether to try it
  //   again (saveTrouble); noDraft: its text could not be kept in this
  //   browser either; drafted: a draft of it may be in localStorage;
  //   stale: a draft older than the file, shown once (showConsoleDoc)
  //
  // When dbc web cannot take a save (it stopped, is restarting, or the
  // network is gone) the text is kept in this browser as a DRAFT
  // (drafts.js, kit dbc.console.draft.), the tabs showing the console are
  // marked ⚠, and the save is tried again. The next load of the console —
  // this page's reload, or the next window to open it — puts the draft
  // back (N-265):
  //
  //   save fails ─► draft {base: rev, text} ─► ⚠ + retry ─► a save lands ─► draft dropped
  //   load: draft.text = the file's ─► dropped (it was saved after all)
  //         draft.base = the file's rev ─► the draft is the text, saved now
  //         draft.base older ─► the file moved on meanwhile: shown as a
  //           conflict is, the file's text over the draft as one edit
  //           (Ctrl+Z brings the draft back)
  //
  // The page's goodbye writes the draft too, before anything is sent: its
  // keepalive requests may not fit, or may not reach a server that is down.
  const cons = new Map();
  const consoleDrafts = dbc.drafts.kit("dbc.console.draft.", log);
  // draftName is a console's name in the draft store: unique per database
  const draftName = (c) => c.cdb.host + "/" + c.cdb.database + "/" + c.name;
  const consoleWhat = (c) => "console " + (c.cdb.label || c.cdb.database) + " · " + c.name;
  const ckey = (cdb, name) => "c:" + cdb.host + "/" + cdb.database + "/" + name;
  const cpath = (cdb, name) => "/api/v1/consoles/" + encodeURIComponent(cdb.host) + "/" +
    encodeURIComponent(cdb.database) + (name === undefined ? "" : "/" + encodeURIComponent(name));
  const sameDB = (a, b) => !!a && !!b && a.host === b.host && a.database === b.database;
  // docOf is the editor document a tab shows: its script's, its console's,
  // else its own
  const docOf = (t) => (t.script ? "s:" + t.script : t.pipeline ? "p:" + t.pipeline : t.job ? "j:" + t.job :
    t.design ? "d:" + t.key : t.console && t.cdb ? ckey(t.cdb, t.console) : t.key);

  // textOf is a tab's text: its document's, wherever that is
  function textOf(t) {
    const v = dbc.editor.docText(docOf(t));
    if (v !== null) return v;
    const c = cons.get(docOf(t));
    return c ? c.text : t.buffer || "";
  }

  // nextConsoleName is userdata.NextConsoleName: "console" if free, else
  // the lowest free "console-n"
  function nextConsoleName(taken) {
    if (!taken.includes("console")) return "console";
    let n = 2;
    while (taken.includes("console-" + n)) n++;
    return "console-" + n;
  }

  // loadConsole reads a console once; later calls get the copy here, which
  // the saves and "console" events keep current. The first read also puts
  // back a draft of it this browser kept (putBackDraft).
  async function loadConsole(cdb, name) {
    const k = ckey(cdb, name);
    if (cons.has(k)) return cons.get(k);
    const r = await api("GET", cpath(cdb, name));
    if (cons.has(k)) return cons.get(k);
    const c = { cdb, name, rev: r.rev, saved: r.text, text: r.text, saving: null, again: false };
    cons.set(k, c);
    putBackDraft(c, k);
    return c;
  }

  // putBackDraft is the load half of the drafts (see cons above): the
  // draft of console c that this window kept — or a closed window left —
  // put back into it. A live window's draft is left to that window, which
  // is still saving it.
  function putBackDraft(c, k) {
    const { d, liveN } = consoleDrafts.adopt(draftName(c));
    if (liveN) {
      log("info", consoleWhat(c) + " has unsaved edits in another open window of dbc web — they are saved from there");
    }
    if (!d) return;
    if (d.text === c.saved) { consoleDrafts.write(draftName(c), null); return; } // it reached the file after all
    c.drafted = true;
    const when = new Date(d.at || Date.now()).toLocaleTimeString();
    if (d.base === c.rev) {
      // nothing else wrote the file since: the draft is simply the text,
      // and it is saved now. A save that fails again keeps the draft.
      c.text = d.text;
      log("info", consoleWhat(c) + ": edits from " + when + " that dbc web could not save were kept in this browser " +
        "— they are back, and saved now");
      saveConsole(k);
      return;
    }
    // the file moved on (the TUI, an editor, another window) after the
    // draft was typed: neither may silently win, so the draft waits to be
    // shown under the file's text (showConsoleDoc)
    c.stale = { text: d.text, when };
  }

  // showConsoleDoc puts console c's document (key k) on screen. A draft
  // older than the file is shown the way a save's conflict is: the draft
  // first, then the file's text over it as ONE edit, so the screen shows
  // the file and Ctrl+Z brings the draft back (and saves it over the
  // file, from the file's revision). Done on first showing, not at load:
  // only an open document has the undo history that keeps the draft.
  function showConsoleDoc(k, c) {
    if (!c.stale) { dbc.editor.useDoc(k, c.text); drawSpot(); return; }
    const d = c.stale;
    c.stale = null;
    dbc.editor.useDoc(k, d.text);
    dbc.editor.replaceDoc(k, c.text);
    drawSpot();
    log("warn", consoleWhat(c) + ": edits from " + d.when + " that dbc web could not save were kept in this browser, " +
      "but the console was changed elsewhere since — this tab shows that version; Ctrl+Z brings back yours, " +
      "which then saves over it");
  }

  // saveConsole writes document k's console if it changed. One PUT at a
  // time per console: a second save waits for the first's revision rather
  // than send a stale base and meet a conflict of its own making.
  //
  // A save dbc web did not take (no answer, or an error) is not dropped:
  // consoleTrouble keeps the text as a draft, marks the tabs and retries
  // (N-265). Before, the failure was swallowed and the edits since the
  // last good save were gone on the next reload.
  function saveConsole(k, keepalive) {
    const c = cons.get(k);
    if (!c) return Promise.resolve(); // not a console's document
    if (c.saving) { c.again = true; return c.saving; }
    const text = dbc.editor.docText(k) ?? c.text;
    c.text = text;
    if (text === c.saved) { settleDraft(c, k); return Promise.resolve(); }
    c.saving = fetch(cpath(c.cdb, c.name) + winQuery(), {
      method: "PUT", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ text, base: c.rev }), keepalive: !!keepalive,
    }).then(async (res) => {
      const env = await res.json().catch(() => null); // a proxy's or a dead server's page is no JSON
      if (!res.ok || !env || !env.success) {
        consoleTrouble(c, text, (env && env.error) || res.status + " " + res.statusText, retryable(res.status));
        return;
      }
      const r = env.data;
      saveFixed(c, consoleWhat(c));
      if (r.conflict) {
        adopt(c, r.text, r.rev);
        log("warn", "console " + c.cdb.label + " · " + c.name + " was changed elsewhere (another window, the TUI or " +
          "an editor) — this tab now shows that version; Ctrl+Z brings back yours, which then saves over it");
      } else {
        c.rev = r.rev;
        c.saved = text;
      }
      settleDraft(c, ckey(c.cdb, c.name));
    }, () => consoleTrouble(c, text, "dbc web did not answer", true)).finally(() => {
      c.saving = null;
      if (c.again) { c.again = false; saveConsole(ckey(c.cdb, c.name)); } // its key may have been renamed meanwhile
    });
    return c.saving;
  }

  // consoleTrouble is a console save that did not land: its text is kept
  // in this browser first (the draft, against the revision it was typed
  // from), then said and retried.
  function consoleTrouble(c, text, msg, retry) {
    c.noDraft = !consoleDrafts.write(draftName(c), { base: c.rev, text, at: Date.now() });
    if (!c.noDraft) c.drafted = true;
    saveTrouble(c, consoleWhat(c), msg, retry, c.noDraft ? "" : "its text is kept in this browser meanwhile");
  }

  // settleDraft drops console c's draft once what is on screen is what the
  // file holds. Text typed while a save was out keeps it: the save that
  // follows settles it, or fails and rewrites it.
  //
  // A stale draft not shown yet (showConsoleDoc) is not settled: the
  // file's text in c is not the user's word on it, only the screen is.
  function settleDraft(c, k) {
    if (!c.drafted || c.stale || (dbc.editor.docText(k) ?? c.text) !== c.saved) return;
    consoleDrafts.write(draftName(c), null);
    c.drafted = false;
  }

  // keepConsoleDrafts is the goodbye's first step: every console with
  // edits not yet in its file is kept in this browser, synchronously,
  // before any request is tried; one whose edits are all saved drops a
  // draft it had. The requests that follow may not fit the keepalive
  // quota, or may not reach a dbc web that is down — the draft does not
  // depend on either. The next load of the console sorts it out
  // (putBackDraft): a draft whose text did reach the file is dropped there.
  function keepConsoleDrafts() {
    for (const [k, c] of cons) {
      if (c.stale) continue; // its draft, never shown, stays as it is
      const text = dbc.editor.docText(k) ?? c.text;
      if (text !== c.saved) {
        if (consoleDrafts.write(draftName(c), { base: c.rev, text, at: Date.now() })) c.drafted = true;
      } else {
        settleDraft(c, k);
      }
    }
  }

  // adopt makes text, at rev, the console's — in its document as one edit.
  function adopt(c, text, rev) {
    c.rev = rev;
    c.saved = text;
    c.text = text;
    dbc.editor.replaceDoc(ckey(c.cdb, c.name), text);
  }

  // onConsoleSaved is another window's save: loaded here unless this window
  // has edits of its own to the console still unsaved. The event names the
  // revision only (N-284), so the text is read here, by the windows that
  // will take it, and taken only if nothing changed while it was read.
  function onConsoleSaved(d) {
    if (d.win === state.win) return;
    const k = ckey(d, d.name);
    const c = cons.get(k);
    const clean = () => c && !c.saving && (dbc.editor.docText(k) ?? c.text) === c.saved;
    if (!clean() || c.rev === d.rev) return;
    api("GET", cpath(c.cdb, c.name)).then((r) => {
      if (cons.get(k) === c && clean() && r.rev !== c.rev) adopt(c, r.text, r.rev);
    }, () => {}); // not read: the next save meets the conflict and loads it then
  }

  // leaveDoc is for document k once no tab here shows it. Its text is
  // saved first (saveConsole reads it now, so nothing typed is lost). A
  // console's document is then KEPT for the page's life, so a tab that
  // comes back to the console — a connect back to its database, Alt+C, the
  // tab menu, a new tab — finds its caret, scroll and undo history where
  // they were, as the TUI does. That is safe because the document stays
  // current while hidden: another window's save lands in it ("console" ─►
  // adopt ─► replaceDoc works on any document, shown or not), and a save
  // from it that meets a newer file loads that file as one undoable edit.
  // The cost is one Monaco model per console opened, a handful of small
  // texts. A tab's own document (no console) has no one to come back to
  // it, and a deleted console's goes with it (onConsolesChanged), so those
  // are dropped.
  function leaveDoc(k) {
    saveConsole(k);
    if (!cons.has(k)) dbc.editor.dropDoc(k);
  }

  // followConsole keeps tab t on a console of the database its connection
  // is on (ref, from a sidebar; null with no connection, when the tab keeps
  // the console it has). Chained per tab, so two connects in a row swap in
  // order.
  function followConsole(t, ref) {
    if (!ref || t.script || t.pipeline || t.job || t.design) return; // a script, pipeline, job or design tab shows its own text, never a console
    if (t.console && sameDB(t.cdb, ref)) {
      t.cdb.names = ref.names; // the freshest list
      return;
    }
    t.chain = (t.chain || Promise.resolve()).then(() => {
      if (!tabs.includes(t) || (t.console && sameDB(t.cdb, ref))) return;
      const text = t.console ? "" : textOf(t);
      const seed = text.trim() !== "" ? text : "";
      const used = tabs.filter((o) => o !== t && o.console && sameDB(o.cdb, ref)).map((o) => o.console);
      // a tab opened as a new console (newConsoleTab) skips the reuse of
      // an unshown console and takes the next free name; the flag is spent
      // here, so a later connect elsewhere follows the usual rule
      const fresh = !!t.fresh;
      delete t.fresh;
      let name = seed || fresh ? "" : ref.names.find((n) => !used.includes(n));
      if (!name) name = nextConsoleName(ref.names.concat(used));
      // said when a connection switch swaps the text on screen for another
      // database's. A tab's first console replaces nothing, and its line
      // was the second a new tab logged (N-352): the tab's tooltip has it
      const swaps = !!t.console;
      return showConsole(t, ref, name, seed).then((shown) => {
        if (shown && swaps && t === state.tab) log("info", "console: " + ref.label + " · " + name);
      });
    });
  }

  // showConsole puts console name of database cdb in tab t, saving the one
  // it showed. seed, for a console with no text yet, becomes its first
  // text (and is saved). It reports whether the console could be read.
  async function showConsole(t, cdb, name, seed) {
    const oldKey = docOf(t);
    if (t.console) await saveConsole(oldKey);
    let c;
    try {
      c = await loadConsole(cdb, name);
    } catch (e) {
      log("err", "could not open console " + name + ": " + e.message);
      return false;
    }
    // closed while the console was read — a slow connect's swap lands
    // late: saving it now would put the closed tab back (see activate)
    if (!tabs.includes(t)) return false;
    t.cdb = cdb;
    t.console = name;
    const k = docOf(t);
    if (seed && c.text === "" && dbc.editor.docText(k) === null) c.text = seed;
    t.buffer = c.text;
    if (t === state.tab) showConsoleDoc(k, c);
    // the document left, if no tab here shows it now: anything typed into
    // it while this was loading is saved (leaveDoc)
    if (oldKey !== k && !tabs.some((o) => docOf(o) === oldKey)) leaveDoc(oldKey);
    saveTab(t);
    if (seed) saveConsole(k);
    renderTabs();
    return true;
  }

  // refreshNames re-reads a database's console list into cdb.names, giving
  // up quietly: the list on hand is only a little stale.
  function refreshNames(cdb) {
    return api("GET", cpath(cdb)).then((r) => { cdb.names = r.names; }, () => {});
  }

  // consoleNames is the console list a menu or Alt+C offers for t: the
  // database's files, plus consoles tabs here show that have none yet.
  function consoleNames(t) {
    const names = (t.cdb.names || []).slice();
    for (const o of tabs) {
      if (o.console && sameDB(o.cdb, t.cdb) && !names.includes(o.console)) names.push(o.console);
    }
    return names;
  }

  // consoleItems are the tab menu's console rows: the database's consoles
  // (the tab's marked, others' tabs named), and new, rename and delete.
  function consoleItems(t) {
    if (!t.cdb) return [];
    const items = [{ head: "consoles · " + t.cdb.label }];
    for (const n of consoleNames(t)) {
      const other = tabs.find((o) => o !== t && o.console === n && sameDB(o.cdb, t.cdb));
      items.push({ label: (n === t.console ? "● " : "   ") + n + (other ? "  · in " + other.title : ""),
        why: n === t.console ? "it is the one in this tab" : "", act: () => showConsole(t, t.cdb, n, "") });
    }
    return items.concat([
      { label: "+ New console", key: keyOf("new-console"), act: () => newConsole(t) },
      { label: "Next console", key: keyOf("next-console"), act: () => nextConsole(t) },
      { label: "Rename console…", act: () => renameConsole(t) },
      { label: "Delete console…", act: () => deleteConsole(t) },
    ]);
  }

  // newConsole (Alt+N) puts a fresh console of the tab's database in it.
  async function newConsole(t) {
    if (!t || !t.cdb) { log("warn", "no console to add to: connect to a database first"); return; }
    await refreshNames(t.cdb);
    await showConsole(t, t.cdb, nextConsoleName(consoleNames(t)), "");
    if (t === state.tab) { log("info", "console: " + t.cdb.label + " · " + t.console); dbc.editor.focus(); }
  }

  // nextConsole (Alt+C) moves the tab to its database's next console.
  async function nextConsole(t) {
    if (!t || !t.cdb) { log("warn", "no consoles: connect to a database first"); return; }
    await refreshNames(t.cdb);
    const names = consoleNames(t);
    if (names.length < 2) { log("info", "this database has one console — Alt+N adds another"); return; }
    await showConsole(t, t.cdb, names[(names.indexOf(t.console) + 1) % names.length], "");
    if (t === state.tab) { log("info", "console: " + t.cdb.label + " · " + t.console); dbc.editor.focus(); }
  }

  // renameConsole asks for a new name. The server tells every window, and
  // each moves its tabs along (onConsolesChanged).
  function renameConsole(t) {
    if (!t.cdb || !t.console) return;
    const input = el("input", { class: "hfilter", value: t.console, maxlength: "64", "aria-label": "Console name", spellcheck: "false" });
    const go = el("button", { type: "button", class: "primary" }, "Rename");
    const no = el("button", { type: "button" }, "Cancel");
    const submit = async () => {
      const to = input.value.trim();
      dbc.modal.close();
      if (!to || to === t.console) return;
      await saveConsole(docOf(t)); // its latest text goes with it
      api("POST", cpath(t.cdb, t.console) + "/rename", { to }).catch((e) => log("err", "rename: " + e.message));
    };
    go.addEventListener("click", submit);
    no.addEventListener("click", () => dbc.modal.close());
    input.addEventListener("keydown", (e) => { if (e.key === "Enter") { e.preventDefault(); submit(); } });
    dbc.modal.open({ title: "Rename console " + t.console, focus: input,
      body: el("div", "confirm", el("p", null, "Letters, digits, '.', '-' and '_'. Every tab showing it follows."), input),
      foot: el("div", "mfoot", go, no) });
  }

  // deleteConsole removes the tab's console file, after asking. Tabs
  // showing it, in every window, move to another console of the database.
  function deleteConsole(t) {
    if (!t.cdb || !t.console) return;
    const name = t.console, cdb = t.cdb;
    const yes = el("button", { type: "button", class: "primary" }, "Delete");
    const no = el("button", { type: "button" }, "Keep it");
    yes.addEventListener("click", () => {
      dbc.modal.close();
      api("DELETE", cpath(cdb, name)).catch((e) => log("err", "delete: " + e.message));
    });
    no.addEventListener("click", () => dbc.modal.close());
    dbc.modal.open({ title: "Delete console " + name + "?", focus: no,
      body: el("div", "confirm", el("p", null, "The console " + cdb.label + " · " + name + " and the SQL in it are deleted, " +
        "here, in other windows and for the TUI. Tabs showing it move to another console.")),
      foot: el("div", "mfoot", yes, no) });
  }

  // onConsolesChanged is the "consoles" event: a database's consoles were
  // renamed or deleted, by this window or another.
  function onConsolesChanged(d) {
    for (const t of tabs) if (t.cdb && sameDB(t.cdb, d)) t.cdb.names = d.names;
    if (d.renamed) {
      const from = ckey(d, d.renamed.from), to = ckey(d, d.renamed.to);
      const c = cons.get(from);
      if (c) { cons.delete(from); c.name = d.renamed.to; cons.set(to, c); }
      // its drafts follow it, this window's and closed windows' (a live
      // window moves its own on this same event)
      const at = d.host + "/" + d.database + "/";
      consoleDrafts.rename(at + d.renamed.from, at + d.renamed.to);
      dbc.editor.renameDoc(from, to);
      for (const t of tabs) {
        if (t.cdb && sameDB(t.cdb, d) && t.console === d.renamed.from) { t.console = d.renamed.to; saveTab(t); }
      }
      renderTabs();
    }
    if (d.deleted) {
      const k = ckey(d, d.deleted);
      cons.delete(k); // nothing more is saved to it
      // nor kept: a draft left behind would be put into the next console
      // to take the name
      consoleDrafts.drop(d.host + "/" + d.database + "/" + d.deleted);
      // a document no tab here shows (kept by leaveDoc) goes now; one a
      // tab shows goes once that tab has moved to another console
      if (!tabs.some((o) => docOf(o) === k)) dbc.editor.dropDoc(k);
      for (const t of tabs.filter((o) => docOf(o) === k)) {
        const cdb = t.cdb;
        t.console = "";
        t.buffer = "";
        // as a connect would, but with nothing to seed: the SQL went with
        // the console, on purpose
        const used = tabs.filter((o) => o.console && sameDB(o.cdb, cdb)).map((o) => o.console);
        const name = d.names.find((n) => !used.includes(n)) || nextConsoleName(d.names.concat(used));
        t.chain = (t.chain || Promise.resolve()).then(() => showConsole(t, cdb, name, "")).then(() => {
          if (!tabs.some((o) => docOf(o) === k)) dbc.editor.dropDoc(k);
        });
      }
    }
  }

  // ── script tabs ────────────────────────────────────────────────────────
  // A script tab edits one Go script of scripts_dir (t.script) instead of
  // SQL. What it edits — the file, its revision, the unsaved draft, the
  // check's markers — is scripts.js's; what is here is how it sits in the
  // strip and the workbench:
  //
  //   topbar   ▶ Run (Ctrl+Enter: save, then run)  ✓ Check  ⤓ Save (Ctrl+S)  ■ Stop
  //            — Run all and Explain are SQL's, and hidden (.script-mode)
  //   header   ▷ copy_mytable.go ●       the script, ● while unsaved
  //   editor   Monaco in Go, with sdb completion and the check's markers
  //   results  the grid, for s.Show — "Result 1 · 2 · 3" when it showed
  //            more than one (drawSets); the log, for s.Print
  //   sidebar  no connection: a click on one types its name at the caret
  //
  // It is still a workspace (/api/v1/ws/:id), so Run, Stop, the run slot
  // and the stream are the ones any script run uses — it just never
  // connects, as a script opens the connections it names itself.
  //
  // RUN SAVES FIRST, so what runs is what is on disk — what `dbc script`
  // or cron would run, and what the run's log line names. A save that meets
  // a conflict stops the run: the file's version is now in the editor, and
  // running it would run something the user has not seen.
  const scriptKit = dbc.scripts.create({
    win: () => state.win,
    winQuery: () => winQuery(),
    conn: () => state.active,
    focus: () => focusWork(state.tab),
    open: (name) => openScript(name),
    run: (name) => runScriptIn(state.tab, name),
    connNames: () => [...els.conns.querySelectorAll(".conn-item")].map((b) => b.dataset.conn),
    // the browser's Pipelines section acts through the pipeline kit, made
    // just below (read when the browser opens, by then long made)
    pipes: () => pipeKit,
    // and its Jobs section through the job kit
    jobs: () => jobKit,
    // the unsaved mark flipped, or a check landed: the strip and the
    // header redraw
    changed: (name) => {
      renderTabs();
      if (state.tab && state.tab.script === name) drawScriptHead();
    },
    checked: (name) => { if (state.tab && state.tab.script === name) drawScriptHead(); },
    // a script was renamed (here or in another window): its tabs follow,
    // and so does its log — whether or not a tab has it open, since the
    // log is the name's (see "the log" below), and left under the old name
    // it would be stranded, or read by a later script of that name.
    // Applied twice in this window (response and event); the second move
    // finds nothing to move (core.js moveLog).
    renamed: (from, to) => {
      dbc.moveLog(scriptLogKey(from), scriptLogKey(to));
      let moved = false;
      for (const t of tabs) {
        if (t.script !== from) continue;
        t.script = to;
        t.title = plugTitle(to);
        saveTab(t);
        moved = true;
      }
      if (moved) {
        renderTabs();
        if (state.tab && state.tab.script === to) {
          drawScriptHead();
          // the log's header named the old name ("Log · <script>"); only
          // for the script on screen, as a re-show scrolls the log down
          showLogOf(state.tab);
        }
      }
    },
  });
  dbc.editor.ready((monaco) => scriptKit.register(monaco));

  // ── pipeline tabs ──────────────────────────────────────────────────────
  // A pipeline tab edits one pipeline of pipelines_dir (t.pipeline) on a
  // canvas laid over the editor. What it edits and draws — the file, the
  // canvas, the inspector, the check, its runs — is pipelines.js's; what is
  // here is how it sits in the strip and the workbench:
  //
  //   topbar   ▶ Run (Ctrl+Enter: save, then run)  ✓ Check  ⤓ Save  ■ Stop
  //            — as a script tab's (.script-mode), plus .pipe-mode for the canvas
  //   editor   the canvas; { } JSON swaps the editor back in (.pipe-json),
  //            on the pipeline's JSON
  //   results  the grid, for a preview's rows ("Result 1 · 2" for two
  //            branches); the log, for the run's lines — the pipeline's own
  //   sidebar  no connection: a click on one sets the selected node's
  //
  // It is still a workspace (/api/v1/ws/:id) — the grid's results live in
  // one — but its runs are the server's engine's (web/pipelines.go): the
  // tab is busy while one it started runs, and its Stop stops that run.
  const pipeKit = dbc.pipelines.create({
    win: () => state.win,
    winQuery: () => winQuery(),
    conn: () => state.active,
    open: (name) => openPipeline(name),
    tabOf: (name) => tabs.find((t) => t.pipeline === name) || null,
    scripts: () => scriptKit,
    changed: (name) => {
      renderTabs();
      if (state.tab && state.tab.pipeline === name) drawScriptHead();
    },
    // the status bar: the tab on screen's, which is the one acting
    status: (text, level) => setStatus(text, level),
    setJSON: (on) => {
      els.app.classList.toggle("pipe-json", on);
      if (!on) document.querySelector("#pipe .pcanvas").focus({ preventScroll: true });
    },
    // a pipeline was renamed (here or in another window): its tabs follow
    // (its log and run marks were moved by the kit)
    renamed: (from, to) => {
      let moved = false;
      for (const t of tabs) {
        if (t.pipeline !== from) continue;
        t.pipeline = to;
        t.title = to;
        saveTab(t);
        moved = true;
      }
      if (moved) {
        renderTabs();
        if (state.tab && state.tab.pipeline === to) { drawScriptHead(); showLogOf(state.tab); }
      }
    },
    // a run started or ended: the tab that started it (by its workspace)
    // is busy, then done — its status the run's summary
    runState: (r, running, line) => engineRunState(r, running, line, (r.preview ? "previewing " : "running ") + r.name + "…"),
    progress: (r, f) => {
      const t = tabOf(r.origin);
      if (!t || t !== state.tab || f.status === "queued") return;
      setStatus((r.preview ? "preview of " : "") + r.name + " · " + f.name + " " + f.status + " · " +
        dbc.rows(f.rows || (f.nodes || []).reduce((n, x) => Math.max(n, x.out || 0), 0)), f.status === "failed" ? "err" : "warn",
        true); // progress mid-run: shown, not spoken (a failure still is)
    },
  });

  // engineRunState is a run of the server's engine starting or ending,
  // for the tab that started it (by its workspace): busy, then done — its
  // status the run's summary. Pipeline and job tabs both.
  function engineRunState(r, running, line, doing) {
    const t = tabOf(r.origin);
    if (!t) return;
    t.busy = running;
    if (!running) {
      t.failed = r.status === "failed";
      t.done = t !== state.tab;
      t.status = line;
      t.level = r.status === "succeeded" ? "" : r.status === "canceled" ? "warn" : "err";
    }
    if (t === state.tab) {
      setBusy(running);
      if (running) setStatus(doing, "warn");
      else setStatus(line, t.level);
    }
    renderTabs();
  }

  // ── design tabs ────────────────────────────────────────────────────────
  // A design tab is a query tab whose editor is the query designer's
  // canvas (designer.js; the rules, the SQL and the story are package
  // designer's, served by web/design.go). It connects, runs and explains
  // as any query tab: its editor document ("d:<key>") holds the SQL the
  // design writes, kept there on every analysis — so ▶ Run, ◈ Explain,
  // the history and the assistant need nothing of their own here.
  //
  //   topbar   + New ▾ (Alt+D) opens one; a table's right-click
  //            "Design a query from it" opens one on that table
  //   editor   the canvas (.design-mode hides the editor under it)
  //   results  the grid and the plan, as for a query tab
  //   saved    t.design (JSON) with the tab, the SQL as its buffer; and,
  //            once named (⤓ Save as…), under that name as well
  //            (t.designName, web/designs.go), so it outlives the tab
  //
  // Run is refused while the design has errors: its SQL is not the
  // query the user is building until they are fixed.
  //
  // A NAMED design is saved there on every save of its tab, as a console
  // is: there is no Ctrl+S to forget. Each save names the revision it was
  // made from (t.designRev, kept with the tab across reloads), so a save
  // over a design another window changed or deleted is refused — and the
  // tab then lets go of the name, keeping its own copy (designNameLost),
  // rather than overwrite work it has not seen.
  //
  //   edit ─500ms─► saveNamed (POST /api/v1/designs, rev) ─► t.designRev
  //                     │ 409/404: designNameLost              │
  //                     └──────────────► saveTab (design, name, rev)
  const designKit = dbc.designer.create({
    // the design (or its SQL) changed: the editor's document follows, and
    // the tab is saved
    changed: (t, sql) => {
      t.buffer = sql;
      if (t === state.tab) {
        if (dbc.editor.text() !== sql) dbc.editor.setText(sql);
      } else dbc.editor.replaceDoc(docOf(t), sql);
      scheduleDesignSave(t);
    },
    saved: (t) => scheduleDesignSave(t),
    status: (text, level) => setStatus(text, level),
    openQuery: (sql) => newTab(null, { buffer: sql }),
    saveAs: (t) => saveDesignAs(t),
    openSaved: (d) => openSavedDesign(d),
    run: () => run(false),
    explain: () => dbc.cmd.explain(false),
  });

  // a design's saves are debounced on their own timer: a card dragged
  // across the canvas is one save, not one per pixel. The timer is the
  // tab's own, so an edit in a second design tab within the pause does not
  // cancel the first one's save (its saved design would miss it: switching
  // tabs saves the tab, not the name).
  function scheduleDesignSave(t) {
    clearTimeout(t.designSaveTimer);
    t.designSaveTimer = setTimeout(() => flushDesignSave(t), 500);
  }
  async function flushDesignSave(t) {
    clearTimeout(t.designSaveTimer);
    t.designSaveTimer = 0;
    if (!tabs.includes(t)) return;
    if (t.designName) await saveNamed(t);
    saveTab(t); // after: it keeps the revision saveNamed got back
  }

  // saveNamed writes a design tab's design to the saved design it keeps.
  // One save at a time per tab: each is made from the revision the last
  // returned, so two in flight would refuse each other — an edit during
  // one is saved when it lands (namedAgain).
  async function saveNamed(t) {
    if (!t.designName) return;
    if (t.namedBusy) { t.namedAgain = true; return; }
    t.namedBusy = true;
    try {
      const r = await api("POST", "/api/v1/designs", { old: t.designName, rev: t.designRev || "", name: t.designName,
        conn: t.conn || "", design: JSON.stringify(t.design), sql: t.buffer || "" });
      t.designRev = r.rev;
    } catch (err) {
      if (err.status === 409 || err.status === 404) designNameLost(t, err);
      else log("err", "the saved design " + t.designName + " was not saved: " + err.message + " — the next change tries again");
    } finally {
      t.namedBusy = false;
      if (t.namedAgain) { t.namedAgain = false; if (t.designName) saveNamed(t).then(() => saveTab(t)); }
    }
  }

  // designNameLost lets go of the saved design a tab kept, when a save of
  // it was refused: another window saved over it (409), or deleted or
  // renamed it (404). The tab's design stays — in the tab only, as any
  // unnamed design — and the message says how to keep it.
  function designNameLost(t, err) {
    log("warn", "“" + t.designName + "” was not saved from " + t.title + ": " + err.message +
      ". The tab keeps its copy, now only in the tab — ⤓ Save as… keeps it under a name, ⤒ Open… shows the saved one");
    t.designName = "";
    t.designRev = "";
    designKit.named(t);
    if (t === state.tab) setStatus("this design is now kept only in its tab — see the log", "warn");
  }

  // saveDesignAs keeps tab t's design under a name the user gives — the
  // tab's title to start with — and ties the tab to it: the tab takes the
  // name as its title, and its saves go there from now on. A name already
  // taken is refused under the field (opening that one is ⤒ Open…), so a
  // saved design is never replaced by accident. On a tab that already
  // keeps one, it is Save As: a copy under the new name, which the tab
  // keeps instead; the old one stays as last saved.
  function saveDesignAs(t, then) {
    if (!t || !t.design) return;
    const input = el("input", { class: "gname", value: t.designName ? t.designName + " copy" : t.title, maxlength: "40",
      "aria-label": "Design name", spellcheck: "false", autocomplete: "off" });
    const why = el("p", "gwhy");
    const okBtn = el("button", { type: "button", class: "primary" }, "Save");
    const cancel = el("button", { type: "button" }, "Cancel");
    const submit = async () => {
      const name = input.value.trim();
      if (!name) { why.textContent = "a design needs a name"; input.focus(); return; }
      clearTimeout(t.designSaveTimer); // the save below writes everything a pending one would
      let r;
      try {
        r = await api("POST", "/api/v1/designs", { old: "", rev: "", name, conn: t.conn || "",
          design: JSON.stringify(t.design), sql: t.buffer || "" });
      } catch (err) {
        why.textContent = err.message;
        input.focus();
        return;
      }
      dbc.modal.close();
      t.designName = r.name;
      t.designRev = r.rev;
      t.title = r.name;
      saveTab(t);
      renderTabs();
      designKit.named(t);
      log("ok", "saved the design as “" + r.name + "” — its changes are kept there as you go; ⤒ Open… (Alt+Shift+D) reopens it");
      if (then) then();
    };
    okBtn.addEventListener("click", submit);
    cancel.addEventListener("click", () => dbc.modal.close());
    input.addEventListener("input", () => { why.textContent = ""; });
    dbc.modal.open({
      title: t.designName ? "Save “" + t.designName + "” as…" : "Save the design as…", focus: input,
      body: el("div", "gprompt", el("p", "hint", "Saved designs outlive their tab: ⤒ Open… (Alt+Shift+D) lists them · up to 40 characters"), input, why),
      foot: el("div", "mfoot", okBtn, cancel),
      onKey: (e) => {
        if (e.key !== "Enter") return false;
        submit();
        return true;
      },
    });
    input.select();
  }

  // openSavedDesign opens a saved design (designer.js pickSaved): the tab
  // here that already keeps it, or a new design tab on its connection —
  // the window's own when that connection is gone — tied to it.
  function openSavedDesign(d) {
    const have = tabs.find((x) => x.designName === d.name);
    if (have) { activate(have); return; }
    const design = parseDesign(d.design);
    if (!design) { log("err", "the saved design " + d.name + " does not parse; it cannot be opened"); return; }
    const conn = d.conn && connItem(d.conn) ? d.conn : newTabConn();
    if (d.conn && conn !== d.conn) log("warn", d.name + " was designed on " + d.conn + ", which is not a connection here — it opens on " + (conn || "none"));
    const t = { key: newKey(), title: d.name, conn, buffer: d.sql || "", ws: "", design, designName: d.name, designRev: d.rev };
    tabs.splice(tabs.indexOf(state.tab) + 1, 0, t);
    if (groups.joinNew(state.tab, t)) saveGroups();
    saveOrder();
    saveTab(t);
    activate(t);
  }

  // parseDesign reads a saved tab's design; one that does not parse (the
  // server refuses those, but a store is a file) opens as a plain query
  // tab on its SQL rather than not at all
  function parseDesign(text) {
    if (!text) return null;
    try { return JSON.parse(text); } catch (_) { return null; }
  }

  // newDesign opens a design tab beside the tab on screen, on its
  // connection; label, when given, is a sidebar table to start from (added
  // once the tab's catalog has been read). opts.design starts it on a
  // design (designFromQuery), opts.conn on that connection.
  function newDesign(label, opts) {
    opts = opts || {};
    const used = new Set(tabs.map((t) => t.title));
    let n = 1;
    while (used.has("Design " + n)) n++;
    const t = { key: newKey(), title: "Design " + n, conn: opts.conn || newTabConn(), buffer: opts.sql || "", ws: "",
      design: opts.design || designKit.emptyDesign(), pendingAdd: label || "" };
    tabs.splice(tabs.indexOf(state.tab) + 1, 0, t);
    if (groups.joinNew(state.tab, t)) saveGroups();
    saveOrder();
    saveTab(t);
    activate(t);
  }
  dbc.cmd.newDesign = () => newDesign("");
  dbc.cmd.savedDesigns = () => designKit.pickSaved();

  // designFromQuery opens query tab t's statement — the one Ctrl+Enter
  // would run: the selection, else the statement under the caret — as a
  // design (designer.Import, web/design.go), in a new design tab beside it
  // on its connection, where the guide and the story judge it. What was
  // read in the designer's own terms goes to the log; a statement the
  // designer cannot express stays as it is, and the status bar says why.
  async function designFromQuery(t) {
    if (!t || t.design || t.script || t.pipeline || t.job) return;
    if (!t.ws) { setStatus("connect the tab first: the design reads its connection's tables", "warn"); return; }
    let r;
    try {
      r = await api("POST", "/api/v1/ws/" + t.ws + "/design/import", editorState());
    } catch (err) {
      setStatus("not opened as a design — " + err.message, "warn");
      log("warn", "not opened as a design: " + err.message);
      return;
    }
    for (const n of r.notes || []) log("info", "opened as a design: " + n);
    newDesign("", { design: r.analysis.design, conn: t.conn, sql: r.analysis.sql });
    log("ok", "opened the query as a design — its Guide judges it, its Story tells it");
  }

  // ── the Runs view ──────────────────────────────────────────────────────
  // Every run of a job or a pipeline, and a run page drilling into one
  // (runs.js): Alt+R and ◷ Runs open it as a dialog; a job tab shows it as
  // its Runs face. The kit keeps the runs from the job.* events; what it
  // needs of the workbench is how to get to a run's file, its origin tab,
  // and a fresh preview.
  const runsKit = dbc.runs.create({
    focus: () => focusWork(state.tab),
    canOpen: (r) => r.kind === "job" || r.kind === "pipeline",
    openFile: (r) => {
      const file = r.source || r.name + ".json";
      return r.kind === "job" ? jobKit.edit(file) : pipeKit.edit(file);
    },
    tabOfOrigin: (ws) => (ws ? tabOf(ws) || null : null),
    // a run page's ↻ Resume (N-339): the job's file, resumed from run r;
    // the job's tab, when one is open, is the new run's origin, as its
    // ▶ Run would make it, so its previews and its Stop go there
    resume: (r) => {
      const file = r.source || r.name + ".json";
      const t = tabs.find((x) => x.job === file);
      return api("POST", "/api/v1/jobs/" + encodeURIComponent(file) + "/run",
        { resume: r.id, ws: t && t.ws ? t.ws : undefined });
    },
    // a run page's ◎ Open preview: the tab whose grid holds its rows — the
    // job tab on screen itself, folded under its run page, shows its
    // canvas again, and the grid with it
    showOrigin: (ws) => {
      const t = tabOf(ws);
      if (t && t !== state.tab) activate(t);
      else if (t && t.job) jobKit.setFace(t.job, "design");
    },
    // a fragment's preview again, now: its pipeline in a tab (once the
    // tab has its workspace, where the rows land), then ◎ on the fragment
    preview: async (pipe, frag) => {
      const name = /\.json$/i.test(pipe) ? pipe : pipe + ".json";
      await pipeKit.edit(name);
      const t = tabs.find((x) => x.pipeline === name);
      if (!t) return;
      for (let i = 0; i < 60 && !t.ws; i++) await new Promise((r) => setTimeout(r, 50));
      pipeKit.preview(name, frag);
    },
  });

  // ── job tabs ───────────────────────────────────────────────────────────
  // A job tab edits one job of jobs_dir (t.job): a DAG of pipelines on a
  // canvas laid over the editor, as a pipeline tab's is (jobs.js owns the
  // file, the canvas, the inspector, the check and its runs). It sits in
  // the workbench as a pipeline tab does — .script-mode and .pipe-mode,
  // ▶ Run saves and runs, ■ Stop stops the run it started — with a second
  // face, its runs (◷ Runs in its bar), where a run it starts lands.
  const jobKit = dbc.jobs.create({
    win: () => state.win,
    winQuery: () => winQuery(),
    open: (name) => openJob(name),
    tabOf: (name) => tabs.find((t) => t.job === name) || null,
    runs: () => runsKit,
    openPipeline: (name) => pipeKit.edit(/\.json$/i.test(name) ? name : name + ".json"),
    onScreen: (file) => !!(state.tab && state.tab.job === file),
    // runsFace: the job tab on screen shows its runs (on) or its canvas;
    // the results fold away under a run page (app.css .job-runs, N-184)
    runsFace: (on) => els.app.classList.toggle("job-runs", on),
    changed: (name) => {
      renderTabs();
      if (state.tab && state.tab.job === name) drawScriptHead();
    },
    status: (text, level) => setStatus(text, level),
    setJSON: (on) => {
      els.app.classList.toggle("pipe-json", on);
      const c = !on && document.querySelector("#jobp .pcanvas");
      if (c) c.focus({ preventScroll: true });
    },
    renamed: (from, to) => {
      let moved = false;
      for (const t of tabs) {
        if (t.job !== from) continue;
        t.job = to;
        t.title = to;
        saveTab(t);
        moved = true;
      }
      if (moved) {
        renderTabs();
        if (state.tab && state.tab.job === to) { drawScriptHead(); showLogOf(state.tab); }
      }
    },
    runState: (r, running, line) => engineRunState(r, running, line, "running job " + r.name + "…"),
  });

  // focusWork puts the keyboard where tab t is edited: the editor, or a
  // pipeline or job tab's canvas — whose hidden editor must not take keys
  // meant for the canvas (it holds the file's JSON) — or a job tab's runs.
  function focusWork(t) {
    if (t && t.design) { designKit.focus(); return; }
    if (t && t.pipeline && !pipeKit.json(t.pipeline)) {
      const c = document.querySelector("#pipe .pcanvas");
      if (c) c.focus({ preventScroll: true });
      return;
    }
    if (t && t.job && !jobKit.json(t.job)) {
      const c = document.querySelector(jobKit.face(t.job) === "runs" ? "#jobp .rv" : "#jobp .pcanvas");
      if (c) c.focus({ preventScroll: true });
      return;
    }
    dbc.editor.focus();
  }

  // setMode puts the workbench in a script or pipeline tab's shape, or a
  // query tab's: the CSS hides what does not apply (.script-mode; and
  // .pipe-mode lays the canvas over the editor), and Run says what it will
  // do.
  function setMode(t) {
    const on = !!(t && (t.script || t.pipeline || t.job));
    const job = !!(t && t.job);
    const pipe = !!(t && t.pipeline) || job; // a job tab lays its canvas over the editor too
    const what = job ? "job" : "pipeline";
    els.app.classList.toggle("script-mode", on);
    els.app.classList.toggle("pipe-mode", pipe);
    els.app.classList.toggle("job-mode", job);
    if (!job) els.app.classList.remove("job-runs"); // the job kit sets it while its run page is up
    els.app.classList.toggle("pipe-json", pipe && (job ? jobKit.json(t.job) : pipeKit.json(t.pipeline)));
    els.app.classList.toggle("design-mode", !!(t && t.design));
    els.run.title = pipe ? "Save the " + what + ", then run it (" + keyOf("run") + ")" :
      (on ? "Save the script, then run it (" : "Run the statement under the caret (") + keyOf("run") + ")";
    els.check.title = pipe ? "Check the " + what + " without running it, and list what is wrong (marked on the canvas as you edit)" :
      "Compile the script without running it, and list what is wrong (errors are also marked as you type)";
    els.save.title = pipe ? "Save the " + what + " (" + keyOf("save") + ") — Run saves first too" : "Save the script (" + keyOf("save") + ") — Run saves first too";
  }

  // drawScriptHead is the header for a script or pipeline tab: its name,
  // ● while it has unsaved changes, and a count of the check's findings.
  function drawScriptHead() {
    const t = state.tab;
    if (!t || !(t.script || t.pipeline || t.job)) return;
    const name = t.script || t.pipeline || t.job;
    const kit = t.script ? scriptKit : t.job ? jobKit : pipeKit;
    const dirty = kit.dirty(name), diags = kit.diags(name);
    const errs = diags.filter((d) => d.severity === "error").length, warns = diags.length - errs;
    els.active.classList.remove("none");
    els.active.textContent = (t.script ? (scriptKit.isPlugin(t.script) ? "◈ " : "▷ ") : t.job ? "⧉ " : "⛓ ") +
      (t.script ? plugTitle(name) : name) + (dirty ? " ●" : "") +
      (errs ? " · " + dbc.plural(errs, "error") : "") + (warns ? " · " + dbc.plural(warns, "warning") : "");
    els.active.title = (dirty ? "unsaved changes — Ctrl+S saves. " : "") + (!diags.length ? "" : t.script ?
      "The check's findings are marked in the editor (F8 walks them; ✓ Check lists them)." :
      "The check's findings are marked ⚠ on the canvas and listed in the inspector (✓ Check logs them).");
  }

  // drawSets is the results bar's switcher between the results a script
  // run showed, when it showed more than one ({n, at, cut}, web/hub.go
  // resultSets; null hides it). They are numbered as the script showed
  // them: with the first ones dropped past the cap (cut), from cut+1.
  //   Result 1 · 2 · [3]
  function drawSets(sets) {
    const box = els.rsets;
    box.replaceChildren();
    box.hidden = !sets || sets.n < 2;
    if (box.hidden) return;
    box.append(el("span", "rslabel", "Result"));
    for (let i = 0; i < sets.n; i++) {
      const b = el("button", { type: "button", class: i === sets.at ? "on" : "", "data-set": String(i),
        title: "the script's s.Show number " + (sets.cut + i + 1) }, String(sets.cut + i + 1));
      box.append(b);
    }
  }
  els.rsets.addEventListener("click", async (e) => {
    const b = e.target.closest("button[data-set]");
    if (!b || b.classList.contains("on")) return;
    try {
      const r = await api("POST", dbc.wsPath("/show-result"), { i: Number(b.dataset.set) });
      drawSets(r.sets);
      if (r.status) setStatus(r.status, ""); // the picked result's, not the run's last
      dbc.grid.load();
      if (dbc.cmd.showResults) dbc.cmd.showResults();
    } catch (err) {
      setStatus(err.message, err.status === 409 ? "warn" : "err");
    }
  });

  // ── result tabs ────────────────────────────────────────────────────────
  // The results bar's strip: the result tabs of the query tab's connection
  // (web/resulttabs.go, workspace/results.go). A run replaces the result in
  // the tab it started on unless that tab is pinned (⚑), in which case it
  // opens a new one, up to resultTabMax; switching the query tab's
  // connection puts that connection's set on screen.
  //
  //   ▦ Results  ◈ Plan │ [1 cats ×] [2 ⚑ owners] [3 select now()] 3/10 │ Result 1 · 2 │ 8 rows …
  //
  // ⚑ rather than 📌: a glyph in the text's own color and width, so a
  // pinned tab is not wider or louder than its neighbours, and the same
  // mark the TUI draws on its strip.
  //
  // Each result's GRID VIEW (sort, hidden columns, widths, scroll, cursor)
  // is kept per query tab, keyed by the result's seq — the workspace's
  // number for it, unique across all of the tab's connections — so going
  // back to a result tab, or to a connection, finds the grid as it was
  // left. The map is bounded rather than pruned to the strip on screen:
  // the strip shows one connection's tabs, and pruning to it would throw
  // away every other connection's views. VIEWS_MAX of the most recently
  // kept are plenty for 10 tabs on a few connections, and a view is a few
  // small arrays.
  const VIEWS_MAX = 64;
  const viewsOf = (t) => t.rviews || (t.rviews = new Map());

  // keepView stores the grid's view of the result it shows (snap, or a
  // fresh snapshot) under that result's seq, for when it comes back.
  function keepView(t, snap) {
    if (!t) return;
    snap = snap === undefined ? dbc.grid.snapshot() : snap;
    if (!snap) return;
    const m = viewsOf(t);
    m.delete(snap.seq); // re-inserted last: the map's order is the age
    m.set(snap.seq, snap);
    while (m.size > VIEWS_MAX) m.delete(m.keys().next().value);
  }

  // viewFor is the kept view of the result d says is on screen (d: a
  // workspace state, an event or a strip answer), or null. A rerun's
  // result that has no view of its own yet — it landed while the page was
  // on another query tab or connection — gets the view of the result it
  // replaced (cur.rerunOf): grid.restore carries that one's sort and
  // layout over when the columns match, as grid.load does for a rerun
  // that lands on screen.
  function viewFor(t, d) {
    const cur = d && (d.resultTabs || []).find((r) => r.id === d.resultTab);
    if (!cur) return null;
    const m = viewsOf(t);
    return m.get(cur.seq) || (cur.rerunOf && m.get(cur.rerunOf)) || null;
  }

  // releasedNote is what the grid says in place of the result d says is on
  // screen when that result tab's rows were released (N-335): dbc web
  // drops them an idle hour (conn_idle_timeout) after a browser tab closes,
  // and a page that comes back ("reopen closed tab", a restored session)
  // finds the tabs, statements and all, but no rows. "" when the tab on
  // screen is not released. (The grid's kept views live in this page's
  // memory only, so a reopened page's rerun starts unsorted, as any new
  // result does.)
  function releasedNote(d) {
    const cur = d && (d.resultTabs || []).find((r) => r.id === d.resultTab);
    if (!cur || !cur.released) return "";
    return "Released — this result's rows were dropped to free memory while its browser tab was closed. " +
      (cur.stmt ? "r (or ↻) reruns its query into this tab." : "Run the script again to show its results.");
  }

  // showResultOf puts on the grid the result d says is on screen: with
  // its kept view, or loaded fresh (which keeps the transpose and, for
  // the same columns, the hidden ones), or nothing.
  function showResultOf(t, d) {
    if (!d.hasResult) { dbc.grid.clear(releasedNote(d)); return; }
    const snap = viewFor(t, d);
    if (snap) dbc.grid.restore(snap); else dbc.grid.load();
  }

  // showResultSet redraws the results pane for the connection the query
  // tab just moved to (a "conn" that changed it, a disconnect): its result
  // tabs, the result on screen there, its script switcher, and its plan —
  // the Plan tab stays up if it was and the new connection has a plan.
  function showResultSet(t, d) {
    keepView(t);
    drawResultTabs(d);
    drawSets(d.sets);
    showResultOf(t, d);
    const open = dbc.cmd.planOpen();
    dbc.cmd.resetPlan();
    if (d.hasPlan) dbc.cmd.onState({ hasPlan: true, openPlan: open });
    else if (open) dbc.cmd.onPlanPane(false);
  }

  // drawResultTabs draws the strip from d's resultTabs / resultTab /
  // resultTabMax (null or an empty set hides it).
  let rtabState = null; // the set last drawn, for the keys and the menus
  function drawResultTabs(d) {
    const box = $("rstrip");
    noteRun = null; // its next tick, if it is still going, draws it again
    noteFail = (d && d.failure) || null;
    drawNote();
    if (rtEdit) rtEdit.moving = true; // the detach below is not the user leaving the box
    // the buttons are about to be replaced, and a removed one gets no
    // pointerout to take its card down. The next move over the strip
    // brings the card back, drawn from the set as it now is
    dbc.hovercard.hide();
    box.replaceChildren();
    rtabState = d && d.resultTabs && d.resultTabs.length ? d : null;
    box.hidden = !rtabState;
    if (!rtabState) { if (rtEdit) rtEdit.cancel(); return; }
    rtabState.resultTabs.forEach((r, i) => {
      const what = resultWhat(r);
      const tip = (r.stmt || r.title) + "\n" + what + (r.pinned ? " · pinned: a run opens a new tab instead of replacing this one" : "") +
        (r.shared ? " · shared with the assistant: it goes with every question on this connection" : "") +
        "\nclick shows it · ↻ or r reruns it · double-click or F2 renames it · right-click: rerun, pin, share, rename, close";
      // The tab's description goes in aria-description, not title. Seen,
      // it is the hover card (resultTabCard below); a title too would put
      // the browser's plain box over the card. Screen readers still read
      // the same text the title used to carry.
      box.append(el("button", { type: "button", role: "tab", class: "rt" + (r.id === rtabState.resultTab ? " on" : "") + (r.released ? " rel" : ""),
        "data-rt": String(r.id), "aria-selected": r.id === rtabState.resultTab ? "true" : "false", "aria-description": tip },
      el("span", "n", String(i + 1)),
      r.pinned ? el("span", { class: "pin", "aria-label": "pinned" }, "⚑") : null,
      r.shared ? el("span", { class: "shr", "aria-label": "shared with the assistant", title: "shared with the assistant" }, "✦") : null,
      el("span", "tt", r.title),
      // ↻ on the tab on screen only: a click on another tab shows it, so
      // its rerun is one click further anyway (or its right-click menu's
      // row), and a ↻ on every tab would crowd a strip that shrinks titles
      // first. A script's tab has no statement to rerun, so no ↻.
      r.id === rtabState.resultTab && r.stmt ? el("span", { class: "rr", "data-rerun": String(r.id),
        title: "Rerun its query into this tab (r)" + (r.writes ? " — it may change the database: asks first" : "") }, "↻") : null,
      el("span", { class: "x", "data-close": String(r.id), title: "Close this result tab (x)" }, "×")));
    });
    box.append(el("span", { class: "rcount", title: "result tabs on this connection, and how many it keeps (result_tabs)" },
      rtabState.resultTabs.length + "/" + rtabState.resultTabMax));
    // a name being typed survives the redraw — a run landing, a share in
    // another pane: the same edit box goes back in place of its tab's
    // fresh button, text and caret as they were. Its tab gone (closed,
    // dropped past the cap), the edit goes with it.
    if (rtEdit) {
      const b = box.querySelector('button[data-rt="' + rtEdit.id + '"]');
      if (b) rtEdit.attach(b); else rtEdit.cancel();
    }
  }

  // renameResultTab edits result tab r's name in place, as a query tab's
  // is: Enter or leaving the box keeps it, Esc does not. The workspace
  // holds the name (op rename, Workspace.RenameResultTab): it names the
  // RESULT, so ↻ keeps it and another query landing in the tab clears it.
  // An empty box takes the name away, and the tab is named after its
  // query again.
  //
  // The box replaces the whole tab button, not just its title: an <input>
  // inside a <button> is not reliably clickable or editable across
  // browsers, and the strip's click handler would take a click in it for
  // "show this tab". drawResultTabs re-attaches it (rtEdit) when the strip
  // is redrawn mid-edit, setting `moving` first: the box detached, then
  // put back, is not the user leaving it, should the browser fire a blur.
  let rtEdit = null; // the edit in progress: { id, moving, attach(button), cancel() }
  function renameResultTab(r) {
    // another tab's edit still open (a menu's Rename… reached without
    // leaving it) is dropped, and its button drawn back first
    if (rtEdit) { rtEdit.cancel(); drawResultTabs(rtabState); }
    const b = r && $("rstrip").querySelector('button[data-rt="' + r.id + '"]');
    if (!b) return;
    const input = el("input", { class: "rrename", value: r.title, maxlength: "60", spellcheck: "false",
      "aria-label": "Result tab name", placeholder: "empty: named after its query",
      title: "Enter keeps the name · Esc leaves it as it was · empty: named after its query again" });
    const wrap = el("span", { class: "rt on rtedit" }, el("span", "n", b.querySelector(".n").textContent), input);
    let done = false;
    const finish = (keep) => {
      if (done) return;
      done = true;
      if (rtEdit === edit) rtEdit = null;
      const v = input.value.trim();
      // sent only when it changes what the tab is called; "" takes a
      // name away (and is a no-op on a tab that had none)
      if (keep && v !== r.title) resultTabOp("rename", r.id, { name: v });
      else drawResultTabs(rtabState);
      dbc.grid.focus();
    };
    const edit = rtEdit = {
      id: r.id,
      moving: false,
      attach(btn) {
        edit.moving = true;
        btn.replaceWith(wrap);
        input.focus(); // detached, it lost the focus it had
        edit.moving = false;
      },
      cancel() { done = true; if (rtEdit === edit) rtEdit = null; },
    };
    input.addEventListener("keydown", (e) => {
      // the results pane's keys (r reruns, x closes …) and the page's
      // (? opens the key list) are letters typed here
      e.stopPropagation();
      if (e.key === "Enter") { e.preventDefault(); finish(true); }
      else if (e.key === "Escape") { e.preventDefault(); finish(false); }
    });
    input.addEventListener("blur", () => { if (!edit.moving) finish(true); });
    rtEdit.attach(b);
    input.focus();
    input.select();
  }

  // resultTabOp is a click on the strip, its menu, or a key: the workspace
  // does it (POST …/result-tab) and answers with the set as it now is.
  async function resultTabOp(op, id, extra) {
    const t = state.tab;
    if (!t || !t.ws) return;
    const before = dbc.grid.snapshot();
    keepView(t, before);
    let r;
    try {
      r = await api("POST", dbc.wsPath("/result-tab"), Object.assign({ id, op }, extra));
    } catch (e) {
      // a tab gone meanwhile (closed elsewhere, dropped by a run past the
      // cap), a share on a connection without ai_rows: the server has
      // logged why; redraw from the set as it is
      setStatus(e.message, e.status === 409 ? "warn" : "err");
      await syncResultTabs();
      return;
    }
    if (state.tab !== t) return;
    drawResultTabs(r);
    drawSets(r.sets);
    if (op === "share" || op === "unshare") { dbc.chat.refresh(); return; } // what the next question sends moved
    if (op === "pin" || op === "unpin" || op === "rename") return; // nothing moved on screen
    const cur = (r.resultTabs || []).find((x) => x.id === r.resultTab);
    if (!before || !cur || cur.seq !== before.seq) {
      showResultOf(t, r);
      if (r.hasResult && dbc.cmd.showResults) dbc.cmd.showResults();
    }
    if (r.status) setStatus(r.status, "");
    dbc.chat.refresh(); // the result the assistant would be shown moved
  }

  // stepResultTab is { (-1) and } (+1): the neighbouring tab, stopping at
  // either end as the TUI's does.
  function stepResultTab(dir) {
    const d = rtabState;
    if (!d) { log("warn", "no result tabs on this connection yet — run a query"); return; }
    const i = d.resultTabs.findIndex((r) => r.id === d.resultTab) + dir;
    if (i >= 0 && i < d.resultTabs.length) resultTabOp("show", d.resultTabs[i].id);
  }

  // curResultTab is the result tab on screen, or null.
  const curResultTab = () => (rtabState ? rtabState.resultTabs.find((r) => r.id === rtabState.resultTab) || null : null);

  function togglePin() {
    const r = curResultTab();
    if (!r) { log("warn", "no result tab to pin — run a query"); return; }
    resultTabOp(r.pinned ? "unpin" : "pin", r.id);
  }

  function renameCurrent() {
    const r = curResultTab();
    if (!r) { log("warn", "no result tab to rename — run a query"); return; }
    renameResultTab(r);
  }

  function closeCurrent() {
    const r = curResultTab();
    if (r) resultTabOp("close", r.id);
  }

  // rerun runs result tab r's statement again, back into that tab — a
  // pinned one included, which stays pinned (POST …/rerun,
  // Workspace.RerunResultTab). The outcome lands as any run's: a "run"
  // event, which redraws the strip and loads the grid.
  //
  // A tab not on screen is shown first, so the grid the rerun's result
  // loads into is that tab's own: grid.load keeps the hidden columns of a
  // result with the same columns, as a refresh has — and, for a rerun of
  // the result on screen, its sort — but only from the grid it replaces. A statement that may write (r.writes: the tab of an
  // INSERT's "n affected") is asked about first — r sits among the grid's
  // keys, and a write run twice is not undone by a third keypress.
  async function rerun(r) {
    if (!r) return;
    if (!r.stmt) { log("warn", "a script's results — run the script again to refresh them"); return; }
    const go = async () => {
      if (rtabState && r.id !== rtabState.resultTab) await resultTabOp("show", r.id);
      try {
        await api("POST", dbc.wsPath("/rerun"), { id: r.id });
      } catch (e) {
        // the server logged the refusal's words already (busy, a tab gone)
        setStatus(e.message, e.status === 409 ? "warn" : "err");
      }
    };
    if (!r.writes) { go(); return; }
    const yes = el("button", { type: "button", class: "primary" }, "Run it again");
    const no = el("button", { type: "button" }, "Keep the result");
    yes.addEventListener("click", () => { dbc.modal.close(); go(); });
    no.addEventListener("click", () => dbc.modal.close());
    dbc.modal.open({
      title: "Run this statement again?", focus: no,
      body: el("div", "confirm", el("p", null, "It may change the database — rerunning it does that again:"),
        el("pre", null, r.stmt)),
      foot: el("div", "mfoot", yes, no),
    });
  }

  function rerunCurrent() {
    const r = curResultTab();
    if (!r) { log("warn", "no result tab to rerun — run a query"); return; }
    rerun(r);
  }

  // toggleShare is S: share the result tab on screen with the assistant,
  // or stop sharing it. (s is taken: the grid sorts by it, the plan saves.)
  function toggleShare() {
    const r = curResultTab();
    if (!r) { log("warn", "no result tab to share — run a query"); return; }
    if (!r.shared && !rtabState.canShare) { log("warn", noShare()); return; }
    resultTabOp(r.shared ? "unshare" : "share", r.id);
  }
  const noShare = () => "set ai_rows = true on " + (state.tab && state.tab.conn || "this connection") +
    " to share its results with the assistant";

  // syncResultTabs redraws the strip from the workspace — after a refusal,
  // and when a connection's ai_rows may have changed (the "conns" event),
  // which is what canShare reads.
  async function syncResultTabs() {
    const t = state.tab;
    if (!t || !t.ws) return;
    try {
      const st = await api("GET", dbc.wsPath(""));
      if (state.tab === t) drawResultTabs(st);
    } catch (_) { /* the stream's onerror deals with a lost window */ }
  }
  dbc.cmd.syncResultTabs = syncResultTabs;
  // lastRun is the run a pipeline or job tab's canvas shows, for the
  // assistant (chat.js request): its error goes with a question
  dbc.cmd.lastRun = (t) => (t.pipeline ? pipeKit.lastRun(t.pipeline) : t.job ? jobKit.lastRun(t.job) : "");

  // sharedView is the grid view kept for the result tab shared with the
  // assistant, when it is not the one on screen (the grid's own view
  // covers that), for chat.js to send with a question: the server needs
  // its hidden columns and sort, or what the user hid there would reach
  // the model. null when nothing is shared off screen, or no view was
  // kept — the tab was never left with anything hidden or sorted.
  dbc.cmd.sharedView = function () {
    const t = state.tab, d = rtabState;
    const sh = d && d.resultTabs.find((r) => r.shared);
    if (!t || !sh || sh.id === d.resultTab) return null;
    const snap = viewsOf(t).get(sh.seq);
    return snap ? { seq: sh.seq, sort: snap.sort, desc: snap.desc, filter: snap.filter, hidden: snap.hidden } : null;
  };

  // resultTabItems is the strip's menu for tab r (and, for the tab on
  // screen, the grid's menu's last section).
  function resultTabItems(r) {
    if (!r) return [];
    const unpinned = rtabState ? rtabState.resultTabs.filter((x) => !x.pinned).length : 0;
    return [
      { head: "result tab" },
      // picking the row is the ask, but a write still gets rerun's
      // confirm: a menu row is one misclick away from its neighbours
      { label: "↻ Rerun query" + (r.writes ? " — it writes again" : ""), key: keyOf("rerun"),
        why: r.stmt ? "" : "a script's results — run the script again to refresh them", act: () => rerun(r) },
      // the tab's whole statement as it was run (r.stmt, the tooltip's
      // text — not the title, a cut preview or the user's name for the
      // tab); a script's tab has none, and the row says so, as rerun's
      { label: "⧉ Copy query", why: r.stmt ? "" : "a script's results — there is no single query to copy",
        act: () => dbc.clip.copyText(r.stmt, "the query") },
      { label: r.pinned ? "Unpin — a run may replace it" : "Pin — a run opens a new tab instead", key: keyOf("pin"),
        act: () => resultTabOp(r.pinned ? "unpin" : "pin", r.id) },
      { label: r.shared ? "✦ Stop sharing with the assistant" : "✦ Share with the assistant", key: keyOf("share"),
        why: r.shared || rtabState.canShare ? "" : noShare(),
        act: () => resultTabOp(r.shared ? "unshare" : "share", r.id) },
      { label: "Rename…", key: "F2", act: () => renameResultTab(r) },
      { label: "Close this result tab", key: keyOf("close-result"), act: () => resultTabOp("close", r.id) },
      { label: "Close unpinned tabs", why: unpinned ? "" : "every tab is pinned", act: () => resultTabOp("close-unpinned", 0) },
    ];
  }
  dbc.cmd.resultTabItems = () => resultTabItems(curResultTab());

  $("rstrip").addEventListener("click", (e) => {
    const x = e.target.closest("[data-close]");
    if (x) { resultTabOp("close", Number(x.dataset.close)); return; }
    // ↻ goes through rerun as r does, so a statement that writes still
    // asks first; the tab is looked up in the set drawn, not trusted
    // from the attribute, so a strip redrawn meanwhile reruns nothing stale
    const rr = e.target.closest("[data-rerun]");
    if (rr) {
      const r = rtabState && rtabState.resultTabs.find((t) => t.id === Number(rr.dataset.rerun));
      if (r) rerun(r);
      return;
    }
    const b = e.target.closest("button[data-rt]");
    if (!b) return;
    if (b.classList.contains("on")) { if (dbc.cmd.showResults) dbc.cmd.showResults(); return; }
    resultTabOp("show", Number(b.dataset.rt));
  });
  // a double-click renames: its first click has shown the tab, so the
  // button is looked up again by id in the strip as it now is
  $("rstrip").addEventListener("dblclick", (e) => {
    const b = e.target.closest("button[data-rt]");
    if (!b || e.target.closest("[data-close], [data-rerun]") || !rtabState) return;
    renameResultTab(rtabState.resultTabs.find((x) => x.id === Number(b.dataset.rt)));
  });
  $("rstrip").addEventListener("contextmenu", (e) => {
    const b = e.target.closest("button[data-rt]");
    if (!b || !rtabState) return;
    e.preventDefault();
    const r = rtabState.resultTabs.find((x) => x.id === Number(b.dataset.rt));
    const items = resultTabItems(r);
    if (r && r.id !== rtabState.resultTab) items.splice(1, 0, { label: "Show it", act: () => resultTabOp("show", r.id) });
    dbc.menu.open(e.clientX, e.clientY, items);
  });

  // ── the result tab's hover card ──
  // Resting the pointer on a result tab shows what it holds, in place of
  // the browser's one-line `title` box (ui.js dbc.hovercard):
  //
  //   ┌───────────────────────────────────────────────┐
  //   │ [2] monitor - Active jobs             19 rows │  number, heading, size
  //   │ ┌───────────────────────────────────────────┐ │
  //   │ │ SELECT * FROM srv.monitor t               │ │  the statement as it was run,
  //   │ │ where t.is_active = 'Y'                   │ │  highlighted, cut at CARD_LINES
  //   │ └───────────────────────────────────────────┘ │
  //   │ ⚑ Pinned — a run opens a new tab instead …    │  what its marks mean
  //   │ ───────────────────────────────────────────── │
  //   │ click show · ↻ r rerun · F2 rename · …        │  what acts on it
  //   └───────────────────────────────────────────────┘
  //
  // The key row is for the tab under the pointer. r, F2 and x act on the
  // tab on screen, and ↻ is drawn only there, so another tab's card offers
  // a click and a double-click instead.
  //
  // The card is drawn from rtabState when it opens, so it never shows a
  // set older than the strip. drawResultTabs takes it down on a redraw.
  const CARD_LINES = 12;   // the statement's lines shown before "… N more lines"
  const CARD_CHARS = 1600; // and its characters: a one-line 10 KB INSERT wraps into a wall

  // resultWhat is what a tab holds, in words: "19 rows", "first 1,000
  // rows" (cut at max_rows), "3 rows affected", "2 results shown".
  function resultWhat(r) {
    if (r.released) return "released"; // its rows went while the browser tab was closed (N-335)
    return r.exec ? dbc.plural(r.affected || 0, "row") + " affected"
      : r.shows ? dbc.plural(r.shows, "result") + " shown"
        : r.truncated ? dbc.firstRows(r.rows) : dbc.plural(r.rows, "row");
  }

  // stmtPreview is workspace.Preview: the statement's whitespace
  // collapsed and cut at 60 code points. It is what an unnamed editor
  // run's tab is titled, so a title equal to it says nothing the SQL below
  // will not. Array.from splits by code point, as Go's []rune does. (Not
  // "preview": that is the table preview's name in this scope, and a
  // second function declaration would silently replace it.)
  function stmtPreview(stmt) {
    const s = Array.from(stmt.trim().split(/\s+/).join(" "));
    return s.length > 60 ? s.slice(0, 59).join("") + "…" : s.join("");
  }

  // cardHeading splits a tab into its card's heading and the SQL to show
  // under it:
  //
  //   - a name the user gave it, or a tag the app gave it ("preview
  //     cats"): that is the heading, and the statement is shown whole;
  //   - a statement opening with a `--` comment ("--- monitor: active
  //     jobs ---"): the comment's words are the heading, and the line is
  //     left out of the SQL rather than shown twice. The dashes are the
  //     comment's frame, not its words;
  //   - otherwise no heading: the title would only repeat the SQL's
  //     first words.
  //
  // A script's tab has no statement: its title is all there is.
  function cardHeading(r) {
    const stmt = (r.stmt || "").trim();
    if (!stmt) return { head: r.title, sql: "" };
    if (r.named || r.title !== stmtPreview(stmt)) return { head: r.title, sql: stmt };
    const lines = stmt.split("\n");
    const m = /^\s*--+\s*(.*?)\s*-*\s*$/.exec(lines[0]);
    if (m && m[1]) return { head: m[1], sql: lines.slice(1).join("\n").trim() };
    return { head: "", sql: stmt };
  }

  // cardSQL is the statement, highlighted, cut at CARD_LINES lines and
  // CARD_CHARS characters, with a muted note of what was left out. The
  // full statement is a right-click away (⧉ Copy query).
  function cardSQL(sql) {
    let lines = sql.split("\n");
    const more = Math.max(0, lines.length - CARD_LINES);
    lines = lines.slice(0, CARD_LINES);
    let text = lines.join("\n");
    let cut = false;
    if (text.length > CARD_CHARS) { text = text.slice(0, CARD_CHARS); cut = true; }
    const pre = el("pre", "hc-sql", dbc.hl("sql", text, dbc.state.driver));
    if (cut || more) pre.append(el("span", "hc-more", (cut ? "…" : "") + (more ? "\n… " + dbc.plural(more, "more line") : "")));
    return pre;
  }

  function resultTabCard(b) {
    if (!rtabState) return null;
    const i = rtabState.resultTabs.findIndex((x) => x.id === Number(b.dataset.rt));
    if (i < 0) return null;
    const r = rtabState.resultTabs[i];
    const onScreen = r.id === rtabState.resultTab;
    const { head, sql } = cardHeading(r);
    const frag = document.createDocumentFragment();
    frag.append(el("div", "hc-head",
      el("span", "hc-n", String(i + 1)),
      head ? el("span", "hc-title", head) : null,
      el("span", "hc-what", resultWhat(r))));
    if (sql) frag.append(cardSQL(sql));
    // all that two tabs of one statement may differ in
    if (r.values) frag.append(el("div", "hc-note hc-values", el("span", "g", "="), "With " + r.values));
    // what the tab's marks mean: each line only when the tab has the mark
    const note = (cls, glyph, text) => el("div", "hc-note", el("span", "g " + cls, glyph), text);
    if (r.released) frag.append(note("", "○", "Released — its rows were dropped to free memory while the browser tab was closed; " +
      (r.stmt ? "rerun it to get them back" : "run the script again to get them back")));
    if (!r.stmt) frag.append(note("", "▤", "A script's results — run the script again to refresh them"));
    if (r.pinned) frag.append(note("pin", "⚑", "Pinned — a run opens a new tab instead of replacing this one"));
    if (r.shared) frag.append(note("shr", "✦", "Shared with the assistant — it goes with every question on this connection"));
    if (r.writes) frag.append(note("wr", "↻", "Rerunning it may change the database, so it asks first"));
    const key = (keys, what) => el("span", "hc-key", ...keys.map((k) => el("kbd", null, k)), " " + what);
    frag.append(el("div", "hc-keys",
      key(["click"], "show"),
      onScreen && r.stmt ? key(["↻", "r"], "rerun") : null,
      onScreen ? key(["F2"], "rename") : key(["double-click"], "rename"),
      onScreen ? key(["x"], "close") : null,
      key(["right-click"], "more")));
    return frag;
  }
  dbc.hovercard.bind($("rstrip"), "button[data-rt]", resultTabCard, (b) => b.dataset.rt);

  // The strip's keys, anywhere in the results pane — the grid or the plan
  // (both pass keys they do not use up to here), and an exec result's
  // message: { } step, P pins or unpins, r reruns, S shares with the
  // assistant or stops, F2 renames, x closes. None of them is a key the
  // grid or the plan view has.
  els.results.addEventListener("keydown", (e) => {
    if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.target.closest("input, textarea, select, [contenteditable]")) return;
    const acts = { "{": () => stepResultTab(-1), "}": () => stepResultTab(1), P: togglePin, r: rerunCurrent, x: closeCurrent,
      S: toggleShare, F2: renameCurrent, z: () => zoomResults() };
    const f = acts[e.key];
    if (f) { e.preventDefault(); f(); }
  });

  // ── the log ────────────────────────────────────────────────────────────
  // One log per connection (core.js): the pane shows the active query
  // tab's. A script tab is on no connection — its scripts name their own —
  // so it keeps a log of its own, which its runs' lines go to whatever
  // connection they name.
  //
  // A SCRIPT'S LOG IS KEYED BY THE SCRIPT'S NAME, not by the tab showing
  // it. One tab per script (openScript), so while the tab is open the two
  // are the same log; the difference is what outlives the tab. Keyed by
  // the tab, closing it and opening the script again (a new tab, a new
  // key) started an empty log, and the last run's lines were unreachable
  // for the rest of the page's life (N-148). Keyed by the name:
  //
  //   open report.go   ─► "\x01script:report.go"  ◄─ runs, checks, saves
  //   close the tab    ─►   (the lines stay, like any connection's)
  //   open it again    ─► the same key: the lines are there
  //   rename to x.go   ─► moved to "\x01script:x.go" (scriptKit.renamed)
  //   trash / restore  ─► same name, same log: a trashed script's tab stays
  //                       open (Ctrl+S saves it back), and so does its log
  //
  // The cost is that a later script given a name used earlier in the page
  // (after the first was trashed) reads on in the earlier one's lines.
  // Each line is timestamped, and a ✕ clear starts it afresh. Logs are
  // still the page's: a reload starts every log empty.
  const SCRIPT_LOG = "\u0001script:"; // cannot be a connection name's start
  const scriptLogKey = (name) => SCRIPT_LOG + name;
  // A pipeline tab's log is keyed by its pipeline the same way
  // ("\x01pipeline:<name>", pipelines.js logKey): its runs' lines — from
  // the engine, to every window — land there whichever tab started them.
  const logKeyOf = (t) => (!t ? "" : t.script ? scriptLogKey(t.script) : t.pipeline ? pipeKit.logKey(t.pipeline) :
    t.job ? jobKit.logKey(t.job) : t.conn || "");
  dbc.logKey = () => logKeyOf(state.tab);

  // logRoute is the log a line of tab t's event goes to: the connection
  // the server stamped on it, else the tab's — except in a script tab,
  // whose own log takes every line.
  const logRoute = (t, d) => (t.script || t.pipeline || t.job ? logKeyOf(t) : d.conn || t.conn || "");

  // showLogOf puts tab t's log on screen, its header naming whose it is.
  function showLogOf(t) {
    if (t !== state.tab) return;
    dbc.showLog(logKeyOf(t), !t ? "" : t.script || t.pipeline || t.job ? t.title : t.conn || "");
  }

  // ── the log folded to one line ─────────────────────────────────────────
  // Folded, the log is its header alone, with its newest message in it:
  //
  //   ▸ LOG · lite   15:24:10 connected to lite
  //
  // The TUI's rules (tui/logfold.go): what the user chose is kept apart for
  // a tall window, which starts with the log open ("logFolded" in the
  // layout), and a short one, which starts with it folded ("logOpen"). An
  // error opens a folded log until a run on its connection succeeds; that
  // changes neither.
  const shortWin = matchMedia("(max-height: 600px)");
  const logPick = { folded: false, open: false }; // the saved two
  const logPeek = new Set(); // the logs an error has opened, by key

  const logFolded = () => !logPeek.has(dbc.logKey()) && (shortWin.matches ? !logPick.open : logPick.folded);

  let logDrawn = false; // drawLogFold is due at the next frame
  function drawLogFold() {
    if (logDrawn) return; // a burst of lines is drawn once
    logDrawn = true;
    requestAnimationFrame(() => {
      logDrawn = false;
      const fold = logFolded(), btn = $("log-fold"), last = $("log-last"), was = els.app.classList.contains("log-folded");
      els.app.classList.toggle("log-folded", fold);
      btn.setAttribute("aria-expanded", fold ? "false" : "true");
      btn.title = (fold ? "Open the log (" : "Fold the log to one line (") + keyOf("log-fold") + ")";
      const l = fold ? dbc.logLast() : null;
      last.replaceChildren(...(l ? [el("span", "t", l.at), el("span", l.level, l.text)] : []));
      last.title = l ? l.text : "";
      if (was && !fold) els.log.scrollTop = els.log.scrollHeight;
    });
  }

  function foldLog(fold) {
    logPeek.delete(dbc.logKey()); // the user has decided
    if (shortWin.matches) { logPick.open = !fold; saveLayout({ logOpen: fold ? "" : "1" }); }
    else { logPick.folded = fold; saveLayout({ logFolded: fold ? "1" : "" }); }
    drawLogFold();
  }
  // Under the zoomed results it is out of sight, folded or open: asked for
  // there, it comes back open.
  dbc.cmd.gotoError = gotoError;
  dbc.cmd.hasSpot = () => spotAt >= 0;
  dbc.cmd.toggleLog = () => {
    const fold = !zoomed() && !logFolded();
    zoomResults(false);
    foldLog(fold);
  };
  // logSettled: a run on log key's connection has succeeded, so the error
  // that opened the log is old news
  const logSettled = (key) => { if (logPeek.delete(key)) drawLogFold(); };

  dbc.onLog = (key, level) => {
    // not the lines a reload brings back: those errors were seen
    if (level === "err" && !logOld) logPeek.add(key);
    // the holding log's lines went to this one (core.js showLog), and so did
    // the error among them
    if (dbc.logKey() !== "" && logPeek.delete("")) logPeek.add(dbc.logKey());
    drawLogFold();
  };
  shortWin.addEventListener("change", drawLogFold);
  $("log-fold").addEventListener("click", () => dbc.cmd.toggleLog());
  // folded, the whole line opens it
  els.logBox.addEventListener("click", (e) => { if (logFolded() && !e.target.closest("button")) foldLog(false); });

  $("log-copy").addEventListener("click", () => dbc.clip.copyText(dbc.logText(), "the log"));
  $("log-clear").addEventListener("click", () => dbc.clearLog());

  // plugTitle is a script tab's title: its script's name, or — a plugin
  // file's tab, "plugin:<file>" (scripts.js) — the file's.
  const plugTitle = (name) => (scriptKit.isPlugin(name) ? name.slice("plugin:".length) : name);

  // runScriptTab is Run in a script tab: save, then run the saved file. A
  // plugin file has nothing to run: Run saves it, checks it and says what
  // the loader made of it (scripts.js applyPlugin).
  async function runScriptTab(t) {
    if (scriptKit.isPlugin(t.script)) { await scriptKit.applyPlugin(t.script); if (state.tab === t) drawScriptHead(); return; }
    if (!(await scriptKit.save(t.script))) {
      setStatus(t.script + " was not run — it is not saved (see the log)", "warn");
      return;
    }
    if (state.tab === t) drawScriptHead();
    await runScriptIn(t, t.script);
  }

  // runScriptIn runs a saved script in tab t's workspace (the browser's
  // Enter runs it in whichever tab is on screen, as Ctrl+O always has).
  async function runScriptIn(t, name) {
    if (!t || !t.ws) return;
    try {
      await api("POST", "/api/v1/ws/" + t.ws + "/script", { name });
    } catch (e) {
      if (t === state.tab) setStatus(e.message, e.status === 409 ? "warn" : "err");
      else log("err", e.message);
    }
  }

  // saveNow is Ctrl+S: a script tab's save; a query tab's console and tab
  // written now rather than after the autosave's pause.
  async function saveNow(t) {
    if (!t) return;
    if (t.pipeline) {
      if (await pipeKit.save(t.pipeline)) { if (t === state.tab) setStatus("saved " + t.pipeline, ""); }
      return;
    }
    if (t.job) {
      if (await jobKit.save(t.job)) { if (t === state.tab) setStatus("saved " + t.job, ""); }
      return;
    }
    if (!t.script) { saveTab(t); saveConsole(docOf(t)); return; }
    if (await scriptKit.save(t.script)) {
      if (t === state.tab) setStatus("saved " + t.script, "");
    }
  }

  // checkNow is ✓ Check: the check at once, its findings listed in the log.
  function checkNow(t) {
    if (t && t.pipeline) { pipeKit.check(t.pipeline, true); return; }
    if (t && t.job) { jobKit.check(t.job, true); return; }
    if (!t || !t.script) { log("info", "✓ Check is for script, pipeline and job tabs — Ctrl+O opens one"); return; }
    scriptKit.check(t.script, true);
  }

  // openScript shows the script in a tab: the one already on it, or a new
  // one beside the tab on screen. One tab per script, so there is one
  // editor — one undo history, one unsaved draft — per file. The kit has
  // read the file by now (scripts.js edit).
  function openScript(name) {
    const have = tabs.find((t) => t.script === name);
    if (have) {
      if (have !== state.tab) activate(have);
      else dbc.editor.focus();
      return;
    }
    const t = { key: newKey(), title: plugTitle(name), conn: "", buffer: "", ws: "", script: name };
    tabs.splice(tabs.indexOf(state.tab) + 1, 0, t);
    saveOrder();
    saveTab(t);
    activate(t);
  }

  // openPipeline shows the pipeline in a tab: the one already on it, or a
  // new one beside the tab on screen — one tab per pipeline, as per script.
  function openPipeline(name) {
    const have = tabs.find((t) => t.pipeline === name);
    if (have) {
      if (have !== state.tab) activate(have);
      return;
    }
    const t = { key: newKey(), title: name, conn: "", buffer: "", ws: "", pipeline: name };
    tabs.splice(tabs.indexOf(state.tab) + 1, 0, t);
    saveOrder();
    saveTab(t);
    activate(t);
  }

  // openJob shows the job in a tab: the one already on it, or a new one
  // beside the tab on screen — one tab per job.
  function openJob(name) {
    const have = tabs.find((t) => t.job === name);
    if (have) {
      if (have !== state.tab) activate(have);
      return;
    }
    const t = { key: newKey(), title: name, conn: "", buffer: "", ws: "", job: name };
    tabs.splice(tabs.indexOf(state.tab) + 1, 0, t);
    saveOrder();
    saveTab(t);
    activate(t);
  }

  // jobTabItems is a job tab's right-click menu.
  function jobTabItems(t, x, y) {
    const name = t.job;
    return [
      { head: name },
      { label: "Save", key: keyOf("save"), act: () => saveNow(t) },
      { label: "Save and run", key: keyOf("run"), act: () => jobKit.run(name) },
      { label: "Run with parameters…", act: () => jobKit.run(name, true) },
      { label: "Check", act: () => checkNow(t) },
      { label: jobKit.face(name) === "runs" ? "Back to the canvas" : "Its runs", act: () => jobKit.setFace(name, jobKit.face(name) === "runs" ? "design" : "runs") },
      { label: jobKit.json(name) ? "Back to the canvas" : "Edit as JSON", act: () => jobKit.toggleJSON(name) },
      { label: "Rename…", act: () => jobKit.rename(name) },
      { label: "Duplicate…", act: () => jobKit.duplicate(name) },
      { label: "Move to the trash", act: () => jobKit.trash(name) },
      { label: "Copy path", act: () => jobKit.copyPath(name) },
      { head: "" },
      { label: "Close tab", key: keyOf("close-tab"), why: tabs.length > 1 ? "" : "the last tab stays", act: () => closeTab(t) },
      { label: "New query tab", key: keyOf("new-tab"), act: newTab },
      { label: "Every run…", key: keyOf("runs"), act: () => runsKit.open() },
      { label: "Scripts, pipelines and jobs…", key: keyOf("scripts"), act: scripts },
    ].concat(groups.tabItems(t, x, y));
  }

  // pipelineTabItems is a pipeline tab's right-click menu.
  function pipelineTabItems(t, x, y) {
    const name = t.pipeline;
    return [
      { head: name },
      { label: "Save", key: keyOf("save"), act: () => saveNow(t) },
      { label: "Save and run", key: keyOf("run"), act: () => pipeKit.run(name, "") },
      { label: "Run with parameters…", act: () => pipeKit.run(name, "", true) },
      { label: "Preview", act: () => pipeKit.preview(name, "") },
      { label: "Check", act: () => checkNow(t) },
      { label: pipeKit.json(name) ? "Back to the canvas" : "Edit as JSON", act: () => pipeKit.toggleJSON(name) },
      { label: "Export as Go…", act: () => pipeKit.exportGo(name) },
      { label: "Rename…", act: () => pipeKit.rename(name) },
      { label: "Duplicate…", act: () => pipeKit.duplicate(name) },
      { label: "Move to the trash", act: () => pipeKit.trash(name) },
      { label: "Copy path", act: () => pipeKit.copyPath(name) },
      { head: "" },
      { label: "Close tab", key: keyOf("close-tab"), why: tabs.length > 1 ? "" : "the last tab stays", act: () => closeTab(t) },
      { label: "New query tab", key: keyOf("new-tab"), act: newTab },
      { label: "Scripts and pipelines…", key: keyOf("scripts"), act: scripts },
    ].concat(groups.tabItems(t, x, y));
  }

  // scriptTabItems is a script tab's right-click menu.
  function scriptTabItems(t, x, y) {
    const name = t.script;
    return [
      { head: name },
      { label: "Save", key: keyOf("save"), act: () => saveNow(t) },
      { label: "Save and run", key: keyOf("run"), act: () => runScriptTab(t) },
      { label: "Check", act: () => checkNow(t) },
      { label: "Rename…", act: () => scriptKit.rename(name) },
      { label: "Duplicate…", act: () => scriptKit.duplicate(name) },
      { label: "Move to the trash", act: () => scriptKit.trash(name) },
      { label: "Copy path", act: () => scriptKit.copyPath(name) },
      { head: "" },
      { label: "Close tab", key: keyOf("close-tab"), why: tabs.length > 1 ? "" : "the last tab stays", act: () => closeTab(t) },
      { label: "New query tab", key: keyOf("new-tab"), act: newTab },
      { label: "Scripts…", key: keyOf("scripts"), act: scripts },
    ].concat(groups.tabItems(t, x, y));
  }

  // closeDirtyScript asks before closing a script tab with unsaved
  // changes: save them, throw them away, or keep the tab.
  function closeDirtyScript(t) {
    const save = el("button", { type: "button", class: "primary" }, "Save and close");
    const drop = el("button", { type: "button" }, "Discard changes");
    const keep = el("button", { type: "button" }, "Keep it open");
    const name = t.script || t.pipeline || t.job;
    save.addEventListener("click", async () => {
      dbc.modal.close();
      if (await (t.script ? scriptKit : t.job ? jobKit : pipeKit).save(name)) reallyClose(t);
    });
    drop.addEventListener("click", () => { dbc.modal.close(); t.discard = true; reallyClose(t); });
    keep.addEventListener("click", () => dbc.modal.close());
    dbc.modal.open({
      title: "Close " + name + "?", focus: keep,
      body: el("div", "confirm", el("p", null, name + " has changes that are not saved to the file. " +
        "Discarding them leaves the file as it was last saved.")),
      foot: el("div", "mfoot", save, drop, keep),
    });
  }

  // ── saving tabs: every tab's buffer, title and connection survive a restart
  let saveTimer = 0;

  function scheduleSave() {
    // a script tab saves only when asked; an edit keeps its draft and
    // re-checks it (scripts.js edited)
    if (state.tab && state.tab.script) { scriptKit.edited(state.tab.script); return; }
    // a pipeline tab's editor is its JSON view: the kit takes the text
    if (state.tab && state.tab.pipeline) { pipeKit.edited(state.tab.pipeline); return; }
    if (state.tab && state.tab.job) { jobKit.edited(state.tab.job); return; }
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => { saveTimer = 0; saveTab(state.tab); saveConsole(docOf(state.tab)); }, 600);
  }

  // tabBody is what a save sends for t: its text (the editor's when it is
  // on screen) and the console it shows. With a console the text is the
  // console's file's alone, and the row's buffer is empty (N-284): it used
  // to hold the console's text too, so every typing pause sent and stored
  // the buffer twice. A dbc from before consoles then opens such a tab
  // empty, and a console that cannot be read at load opens its tab empty
  // (the text is in the console's file, which the log line names).
  //
  // The connection is always t.conn, never state.active, even for the tab
  // on screen. The two agree once the tab's state has landed (the "conn"
  // event, applyState and connRenamed write both together), but activate
  // puts a tab on screen (state.tab = t) before its workspace answers, and
  // until then state.active is still the previous tab's connection. A save
  // in that gap — a quick click on another tab, whose activate saves this
  // one as prev — wrote the previous tab's connection into this one, and
  // after a reload it came back on the wrong database (N-120).
  function tabBody(t) {
    // a script tab's text is its file (and its draft): the saved tab only
    // names the script
    if (t.script) return { title: t.title, conn: "", buffer: "", console: "", script: t.script };
    if (t.pipeline) return { title: t.title, conn: "", buffer: "", console: "", pipeline: t.pipeline };
    if (t.job) return { title: t.title, conn: "", buffer: "", console: "", job: t.job };
    // a design tab: its design, and its SQL as the buffer (what a dbc
    // without the designer would open the tab on)
    if (t.design) {
      return { title: t.title, conn: t.conn || "", buffer: t.buffer || "", console: "", design: JSON.stringify(t.design),
        designName: t.designName || "", designRev: t.designRev || "" };
    }
    if (t.console) return { title: t.title, conn: t.conn || "", buffer: "", console: t.console };
    const active = t === state.tab;
    return { title: t.title, conn: t.conn || "",
      buffer: active ? dbc.editor.text() : textOf(t), console: "" };
  }

  // winQuery names this window on a save, a delete or a layout write: the
  // server checks it against the tab's claim (web/claims.go).
  const winQuery = () => "?win=" + encodeURIComponent(state.win);

  function saveTab(t, keepalive) {
    if (!t) return;
    if (t === state.tab) {
      // This save stands in for the debounced one (scheduleSave), so its
      // timer goes — but that timer also carried the console's save, and
      // dropping it lost text: type into a new tab, rename it (or let a
      // connect's showConsole save it) within the pause, and the console
      // file was never written; the tab came back empty after a restart
      // (N-110). So the console is saved here too. saveConsole is a no-op
      // when nothing changed, and one PUT at a time per console.
      clearTimeout(saveTimer);
      saveTimer = 0;
      saveConsole(docOf(t), keepalive);
    }
    if (t.lost) return; // not ours to save any more
    // keepalive lets the last save outlive the page when it is closing.
    // A save dbc web did not take is said and tried again (saveTrouble),
    // where it used to be dropped without a word (N-265).
    return fetch("/api/v1/tabs/" + encodeURIComponent(t.key) + winQuery(), {
      method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify(tabBody(t)),
      keepalive: !!keepalive,
    }).then(async (res) => {
      // another browser tab holds it: not a trouble to retry, nor a save —
      // the tab is lost here (⊘ in place of any ⚠)
      if (res.status === 409) { t.unsaved = ""; t.retry = false; markLost(t); return; }
      const env = await res.json().catch(() => null);
      if (res.ok && env && env.success) { saveFixed(t, t.title); return; }
      saveTrouble(t, t.title, (env && env.error) || res.status + " " + res.statusText, retryable(res.status), ownText(t) ? "" :
        "its text is in its console");
    }, () => saveTrouble(t, t.title, "dbc web did not answer", true, ownText(t) ? "" : "its text is in its console"));
  }

  // ── save trouble: a save dbc web did not take is said, marked, retried ─
  // Tab rows (saveTab) and consoles (saveConsole) both report here. Before
  // N-265 a failed save was dropped without a word: dbc web stopped or
  // restarting while the user typed, and everything since the last good
  // save was gone on the next reload.
  //
  //   save fails ─► o.unsaved = why ─► ⚠ on the tabs it covers, one log line
  //       │                             (not one per attempt)
  //       ▼
  //   retry: 2 s, 4 s … 30 s, and at once when the event stream is back
  //       │
  //   a save lands ─► o.unsaved = "" ─► the ⚠ goes, "saved again" logged
  //
  // o is a tab or a console's entry (cons). A refusal that cannot change
  // by asking again — a 400: too big, not a name — is not retried on a
  // timer; the next edit tries again, and the ⚠ says why meanwhile.
  let retryTimer = 0, retryDelay = 0;
  let boutN = 0; // how many tabs and consoles failed since everything was last saved

  // retryable says whether a failed save's status may pass by itself: no
  // answer (0), a server error, a lapsed sign-in, a timeout or a throttle.
  const retryable = (status) => status === 0 || status >= 500 || status === 401 || status === 408 || status === 429;

  // ownText: tab t's text is in its saved row alone — no console, script,
  // pipeline or job file holds it — so a row that cannot be saved puts the
  // text itself at risk (a tab that never connected, or a design).
  const ownText = (t) => !t.console && !t.script && !t.pipeline && !t.job;

  // saveTrouble records that o's save failed: what (its name in the log),
  // why, and whether to retry. The log hears of it once per bout and per
  // reason, with kept (where the text is safe meanwhile, or "" when
  // nowhere but here): a dbc web that is down fails every save at once —
  // a tab's row and its console, each tab left — and one line says it;
  // the ⚠ marks say which tabs.
  function saveTrouble(o, what, why, retry, kept) {
    const others = unsavedAll();
    if (!others.length) boutN = 0; // a new bout (the last may have ended in a lost tab, unlogged)
    const told = !!o.unsaved || others.some((x) => x.unsaved === why);
    if (!o.unsaved) boutN++;
    o.unsaved = why;
    o.retry = retry;
    if (!told) {
      log("warn", what + " not saved: " + why + " — " + (kept ? kept + "; " : "") +
        (retry ? "dbc web tries again" : "the next edit tries again") +
        (kept ? "" : " (keep this page open until it says saved)"));
    }
    redrawStrip();
    scheduleRetry();
  }

  // saveFixed clears o's trouble after a save landed. The log hears of it
  // once nothing is left unsaved — the bout's end — naming what when it
  // was the only one that failed.
  function saveFixed(o, what) {
    if (!o.unsaved) return;
    o.unsaved = "";
    o.retry = false;
    if (!unsavedAll().length) {
      log("info", (boutN === 1 && what ? what : "everything") + " saved again");
      boutN = 0;
      clearTimeout(retryTimer);
      retryTimer = 0;
      retryDelay = 0;
    }
    redrawStrip();
  }

  // unsavedAll lists every tab and console whose last save failed.
  function unsavedAll() {
    return tabs.filter((t) => t.unsaved && !t.lost).concat([...cons.values()].filter((c) => c.unsaved));
  }

  // troubled lists the saves to retry: {o, go} — go makes the attempt.
  function troubled() {
    const out = [];
    for (const t of tabs) if (t.unsaved && t.retry && !t.lost) out.push({ o: t, go: () => saveTab(t) });
    for (const [k, c] of cons) if (c.unsaved && c.retry) out.push({ o: c, go: () => saveConsole(k) });
    return out;
  }

  // scheduleRetry arms the one retry timer, backing off from 2 s to 30 s
  // while saves keep failing (a dbc web that is down is asked twice a
  // minute, not on every keystroke's pause).
  function scheduleRetry() {
    if (retryTimer || !troubled().length) return;
    retryDelay = Math.min(retryDelay ? retryDelay * 2 : 2000, 30000);
    retryTimer = setTimeout(() => { retryTimer = 0; for (const x of troubled()) x.go(); }, retryDelay);
  }

  // retryNow is for the event stream coming back: dbc web answers again,
  // so the failed saves go now, and the back-off starts over.
  function retryNow() {
    clearTimeout(retryTimer);
    retryTimer = 0;
    retryDelay = 0;
    for (const x of troubled()) x.go();
  }

  // atRisk says whether closing the page now would lose text: text whose
  // only copy is on this page. A console's text is kept in this browser
  // (its draft) and a script's, pipeline's or job's in theirs, so what is
  // left is a tab's own text (ownText) that dbc web has not taken, a
  // console whose draft storage refused, and the tab on screen's own
  // text, still waiting for its save, if it is too big to ride the
  // goodbye (release). beforeunload asks only then.
  function atRisk() {
    if (tabs.some((t) => t.unsaved && !t.lost && ownText(t))) return true;
    for (const c of cons.values()) if (c.unsaved && c.noDraft) return true;
    const t = state.tab;
    return !!(t && saveTimer && !t.lost && ownText(t) && bytes(JSON.stringify({ save: tabBody(t) })) > KEEPALIVE_ROOM);
  }

  function saveLayout(values) {
    dbc.putLayout(values, winQuery()).catch((err) => log("warn", "layout not saved: " + err.message));
  }

  // ── claims: which browser tab of dbc web shows which saved tab ─────────
  // A saved tab is shown — and saved — by one window at a time; the server
  // keeps the claims (web/claims.go). Boot claims the free ones; a save
  // claims a new one; the page's goodbye (pagehide) releases them all, so a
  // browser tab opened next, or this one reloading, takes them.

  // markLost: another window holds t now (this one's stream was gone long
  // enough for it to be taken). Its copy here stays usable — its session
  // may hold a transaction to finish — but is no longer saved: saving it
  // would overwrite the other window's edits, the very loss claims exist
  // to prevent.
  function markLost(t) {
    if (!t || t.lost) return;
    t.lost = true;
    log("warn", t.title + " is open in another browser tab of dbc web — edits to it here are no longer saved " +
      "(close it here, or reload this page once that one is closed)");
    renderTabs();
  }

  // reclaim re-asserts this window's claims after the stream was away (or
  // the page came back from the back-forward cache, after its pagehide let
  // them go). A tab another window took meanwhile is marked lost. Lost tabs
  // are not asked for again: their text here may be older than the saved.
  async function reclaim() {
    if (!state.win) return;
    const keys = tabs.filter((t) => !t.lost).map((t) => t.key);
    try {
      const got = await api("POST", "/api/v1/win/" + state.win + "/tabs", { keys });
      for (const k of got.held) markLost(tabs.find((t) => t.key === k));
    } catch (_) { /* a lost window: the stream's onerror starts over */ }
  }

  // KEEPALIVE_ROOM is what the goodbye's requests may carry in all. The
  // Fetch spec caps the bodies of a page's in-flight keepalive requests at
  // 64 KiB together, and refuses a request past it outright: before
  // N-265 a console over about 32 KB (sent twice, as the console and as
  // the tab's buffer) made the one goodbye request fail, so neither the
  // last edits nor the release went, and the tabs stayed claimed for
  // claimGrace — a browser tab opened meanwhile was told they were "open
  // in another browser tab". 4 KiB is left for anything else in flight.
  const KEEPALIVE_ROOM = 60 * 1024;
  const bytes = (s) => new Blob([s]).size; // UTF-8 length, what the quota counts

  // release is the page's goodbye: the window's claims let go, and the
  // last edits sent, as far as the keepalive quota allows.
  //
  //   1. every console's unsaved edits kept in this browser (drafts) —
  //      synchronous, so they survive whatever the requests below manage
  //   2. the release, carrying the active tab's last save when it fits.
  //      One request, so the save cannot land after the release and claim
  //      the tab straight back. Too big: the release goes alone — it must
  //      always go — and a tab whose text is its own (no console) loses
  //      the edits of its last pause; atRisk asked about that before the
  //      page went (beforeunload)
  //   3. the shown console's last edits, a PUT of their own if they fit.
  //      Room is kept for them before the tab's save: the tab's buffer
  //      only repeats the console's text (for a dbc from before
  //      consoles), and a console save claims nothing, so it is safe
  //      after the release
  function release() {
    if (!state.win) return;
    const t = state.tab;
    clearTimeout(saveTimer);
    saveTimer = 0;
    keepConsoleDrafts();
    let room = KEEPALIVE_ROOM;
    // the shown console's last edits, if any are unsaved (a background
    // tab's were saved when it was left). Not while a save of it is out:
    // that save moves the revision, so this one would meet a conflict of
    // its own making — the draft has the newer text either way
    const c = t && cons.get(docOf(t));
    const text = c && dbc.editor.text();
    let cBody = c && text !== c.saved && !c.saving ? JSON.stringify({ text, base: c.rev }) : "";
    if (cBody && bytes(cBody) > room) cBody = ""; // kept in the draft only
    if (cBody) room -= bytes(cBody);
    const save = t && !t.lost ? Object.assign({ id: t.key }, tabBody(t)) : undefined;
    let body = save ? JSON.stringify({ save }) : "{}";
    if (bytes(body) > room) body = "{}";
    fetch("/api/v1/win/" + encodeURIComponent(state.win) + "/release", {
      method: "POST", headers: { "Content-Type": "application/json" }, body, keepalive: true,
    }).catch(() => { /* the claims lapse on their own after the grace */ });
    if (cBody) {
      fetch(cpath(c.cdb, c.name) + winQuery(), {
        method: "PUT", headers: { "Content-Type": "application/json" }, body: cBody, keepalive: true,
      }).catch(() => { /* kept in the draft: the next load puts it back */ });
    }
  }

  // ── saving which tabs show their plan ──────────────────────────────────
  // One layout key, "plans": the keys of the query tabs whose results pane
  // was on the plan, comma-separated. A layout key rather than a column on
  // the tabs table: bytdb has no ADD COLUMN IF NOT EXISTS, so a column
  // would need a hand-rolled migration, and the order and the active tab
  // already live in the layout. One key rather than one per tab: it is
  // rewritten whole, so a closed tab drops out of it instead of leaving a
  // key behind (the layout has no delete).
  //
  // Only the tab's wish is kept, not the plan: after a reload the page
  // reattaches to the same workspace, whose plan onState reloads and, with
  // planOpen set, shows. After a server restart the workspace is new and
  // has no plan, so the flag is simply not acted on.
  let savedPlans = null; // the value last sent; null before boot reads it

  function plansValue() {
    return tabs.filter((t) => t.planOpen).map((t) => t.key).join(",");
  }

  // plansChanged is {plans} when the value differs from the one last
  // sent, else {} — for merging into another layout write.
  function plansChanged() {
    const v = plansValue();
    if (savedPlans === null || v === savedPlans) return {};
    savedPlans = v;
    return { plans: v };
  }

  function savePlans() {
    const v = plansChanged();
    if (v.plans !== undefined) saveLayout(v);
  }

  // onPlanPane: the active tab's results pane switched between the grid
  // and the plan (a click, p, an explain landing, a run's result).
  dbc.cmd.onPlanPane = (open) => {
    const t = state.tab;
    if (!t || t.planOpen === open) return;
    t.planOpen = open;
    savePlans();
  };

  dbc.editor.onChange(scheduleSave);
  // once Monaco's change event is over: marks set inside it are an error to it
  let spotDue = false;
  dbc.editor.onChange(() => {
    if (spotDue || !(noteFail && noteFail.spot)) return;
    spotDue = true;
    queueMicrotask(() => { spotDue = false; drawSpot(); });
  });
  window.addEventListener("pagehide", () => { scriptKit.flush(); pipeKit.flush(); jobKit.flush(); release(); });
  // the browser's "leave this page?" — only when leaving would lose text
  // (atRisk), never for edits that are safe on the server or in a draft
  window.addEventListener("beforeunload", (e) => {
    if (!atRisk()) return;
    e.preventDefault();
    e.returnValue = ""; // older browsers ask only when this is set
  });
  window.addEventListener("pageshow", (e) => { if (e.persisted) reclaim(); });

  // ── the query tab strip ────────────────────────────────────────────────
  //   [Query 1 ●][Query 2 •][Query 3 ×] [+]
  // ● running · • finished while in the background (red when it failed) ·
  // ◆ its session has a transaction open.
  // Click switches; double-click renames; × (or Alt+W) closes; + (Alt+T)
  // opens one; Alt+1…9 picks by position. The order and the active tab
  // are saved with the layout.
  //
  // Tab groups (tabgroups.js) put a chip in front of a group's tabs, which
  // sit together and are underlined in its colour; the chip folds them
  // (click) and opens the group's menu (right-click):
  //   [prod][Query 1 ×][Query 3 ×] [wip +2][Query 4 ×] [+]
  // The + is drawn in the colour of the group a new tab would join, and a
  // right-click on it opens the tab in any group instead.
  // renaming is the tab whose title is being edited. The strip is not
  // redrawn under it — a double-click on a background tab starts the rename
  // while that tab's activation is still loading, and its redraw would
  // throw the field away mid-word — but once the rename ends.
  let renaming = null;

  // groups are the strip's tab groups. The host is what the module needs
  // of the strip; changed() is its one way back — every group edit saves
  // the groups, and the redraw re-arranges (and saves the order if a tab
  // moved).
  const groups = dbc.groups.create({
    tabs: () => tabs,
    active: () => state.tab,
    under: connUnder,
    base: connBase,
    care: careOf,
    careColors: () => [...els.conns.querySelectorAll(".conn-item[data-color]")].map((b) => b.dataset.color),
    activate: (t) => activate(t),
    newTab: (g) => newTab(g),
    close: (t) => reallyClose(t),
    changed: () => { saveGroups(); renderTabs(); },
    log,
  });

  // saveGroups writes the groups whole, as the "groups" layout key (see
  // web/groups.go for its shape and the merge across windows).
  function saveGroups() {
    saveLayout({ groups: groups.encode(), groupsOff: groups.encodeOff() });
  }

  // redrawStrip is renderTabs for the save-trouble marks, which a save
  // made during boot (a console draft put back, putBackDraft) can change
  // before the strip exists: drawing it then would run the groups'
  // arrangement before they are restored from the layout.
  let stripReady = false;
  function redrawStrip() {
    if (stripReady) renderTabs();
  }

  function renderTabs() {
    markInUse(); // the tab on screen, or a title, may have changed
    if (renaming) return;
    // Groups are contiguous because the array itself is reordered (see
    // tabgroups.js), here at every redraw — a tab that switched onto a
    // grouped connection, say, moves in beside its group. Only an actual
    // move is saved.
    // The automatic connection groups first (tabgroups.js auto): a tab
    // that just landed on a connection gets its group, and is gathered
    // beside it by the arrange below, on this same redraw.
    if (groups.auto()) saveGroups();
    const arranged = groups.arrange(tabs);
    if (arranged !== tabs) { tabs = arranged; saveOrder(); }
    const at = els.qtabs.scrollLeft; // emptied, the strip would go back to its start
    els.qtabs.replaceChildren();
    tabs.forEach((t, i) => {
      const c = groups.chip(tabs, i);
      if (c) {
        els.qtabs.append(el("button", { type: "button", class: "qchip g" + groups.color(c.g) + (c.g.collapsed ? " folded" : ""),
          "data-group": c.g.name, "aria-expanded": c.g.collapsed ? "false" : "true",
          title: c.g.name + " — " + groups.describe(c.g) + " · click " + (c.g.collapsed ? "expands" : "collapses") +
            ", right-click for the group's menu" }, c.text));
      }
      if (groups.hidden(t)) return; // folded into its chip
      const g = groups.groupOf(t);
      const marks = el("span", "qmark");
      if ((t.script && scriptKit.dirty(t.script)) || (t.pipeline && pipeKit.dirty(t.pipeline)) || (t.job && jobKit.dirty(t.job))) {
        marks.append(el("span", { class: "qdirty", title: "unsaved changes — Ctrl+S saves (Run saves first)" }, "●"));
      }
      if (t.busy) marks.append(el("span", { class: "qbusy", title: "running" }, "●"));
      else if (t.done) marks.append(el("span", { class: t.failed ? "qfail" : "qdone", title: "finished in the background" }, "•"));
      if (t.held && t.held.tx) marks.append(el("span", { class: "qstate", title: "its session " + t.held.what }, "◆"));
      if (t.lost) marks.append(el("span", { class: "qlost", title: "open in another browser tab of dbc web — not saved here" }, "⊘"));
      else {
        // ⚠: its save failed (saveTrouble) — its own row's, or its
        // console's, which every tab showing that console shares
        const c = cons.get(docOf(t));
        const why = t.unsaved || (c && c.unsaved);
        if (why) {
          marks.append(el("span", { class: "qunsaved", title: "not saved: " + why +
            (c && c.unsaved && !c.noDraft ? " — kept in this browser meanwhile" : "") +
            ((c && c.unsaved ? c.retry : t.retry) ? "; dbc web tries again" : "; the next edit tries again") }, "⚠"));
        }
      }
      // the connection's mark: its colour along the tab's top edge (the
      // bottom one is its group's), and its label, which a connection
      // group's chip says for all its tabs
      const care = careOf(onNoConn(t) ? "" : t.conn);
      const b = el("div", { class: "qtab" + (t === state.tab ? " on" : "") + (t.lost ? " lost" : "") +
          (t.script ? " script" : "") + (t.pipeline ? " pipeline" : "") + (t.job ? " job" : "") + (t.design ? " design" : "") + (g ? " grp g" + groups.color(g) : ""), role: "tab", tabindex: "-1",
        "aria-selected": t === state.tab ? "true" : "false", "data-key": t.key, "data-color": care.color || null,
        title: (t.script ? (scriptKit.isPlugin(t.script) ? "plugin file " : "script ") : t.pipeline ? "pipeline " : t.job ? "job " : t.design ? "query design " : "") + t.title + (i < 9 ? " (Alt+" + (i + 1) + ")" : "") +
          (t.console ? " — console " + t.cdb.label + " · " + t.console : "") + (g ? " — group " + g.name : "") +
          (care.label || care.color ? " — on " + t.conn + (care.label ? " (" + care.label + ")" : "") : "") +
          (care.readOnly ? " — read-only" : "") +
          (t.script ? " — double-click renames the script" : t.pipeline ? " — double-click renames the pipeline" :
            t.job ? " — double-click renames the job" : " — double-click renames") },
      t.script ? el("span", "qgo", scriptKit.isPlugin(t.script) ? "◈" : "▷") : t.pipeline ? el("span", "qgo", "⛓") : t.job ? el("span", "qgo", "⧉") :
        t.design ? el("span", "qgo", "◇") : null,
      // the console's name stays off the tab — it crowds the strip and
      // reads as noise beside the title; the tooltip above still names it,
      // and Alt+C's menu lists a database's consoles by name
      el("span", "qt", t.title), care.label && !(g && g.conn) ? el("span", "clabel", care.label) : null, marks,
      tabs.length > 1 ? el("button", { type: "button", class: "qx", title: "Close (Alt+W)", "data-close": t.key }, "×") : null);
      els.qtabs.append(b);
    });
    // a connection group with no tab here: a hollow chip after the tabs,
    // so the group stays in sight (tabgroups.js idle) — a click opens a
    // tab on its connection rather than folding nothing
    for (const g of groups.idle()) {
      els.qtabs.append(el("button", { type: "button", class: "qchip idle g" + groups.color(g), "data-group": g.name,
        title: g.name + " — " + groups.describe(g) + " · click opens a tab on " + g.conn +
          ", right-click for the group's menu" }, groups.title(g)));
    }
    markNew($("qnew"));
    els.qtabs.scrollLeft = at;
    fitStrip();
  }

  // fitStrip keeps the strip usable once the tabs outrun it (N-350): the
  // tab on screen in view, and the ▾ list shown while a tab is out of
  // sight — scrolled away, or folded into its group.
  //
  // The tab is brought into view when it, its place or the strip's width
  // changed, not on every redraw. Redraws also come from other tabs (a run
  // starting or ending behind), and one of those must not pull the strip
  // back from where the user has just scrolled it to look for a tab.
  //
  // ▾ is measured with itself out of the way: shown, it takes room of its
  // own, and could then be the only reason the tabs do not fit.
  let shownAt = "";
  function fitStrip() {
    const s = els.qtabs, all = $("qall"), at = s.scrollLeft;
    all.hidden = true;
    all.hidden = !(s.scrollWidth > s.clientWidth + 1 || tabs.some((t) => groups.hidden(t)));
    s.scrollLeft = at; // the wider strip of that measure cannot scroll as far, and was moved back
    const now = [state.tab && state.tab.key, tabs.indexOf(state.tab), tabs.length, s.clientWidth].join("|");
    if (now !== shownAt) { shownAt = now; revealTab(); }
  }
  // revealTab scrolls the strip, and nothing else (scrollIntoView would
  // move any scrolling box around it too), until the tab on screen is whole
  // in view, with a little of its neighbour to say there is one.
  function revealTab() {
    const s = els.qtabs, b = s.querySelector(".qtab.on");
    if (!b) return;
    const r = b.getBoundingClientRect(), box = s.getBoundingClientRect(), pad = 24;
    if (r.left - pad < box.left) s.scrollLeft -= box.left - r.left + pad;
    else if (r.right + pad > box.right) s.scrollLeft += r.right + pad - box.right;
  }
  new ResizeObserver(() => fitStrip()).observe($("qbar"));
  // a plain mouse wheel only turns one way: over the strip it goes sideways.
  // A trackpad's own sideways scroll is left to the browser
  els.qtabs.addEventListener("wheel", (e) => {
    if (!e.deltaY || Math.abs(e.deltaX) > Math.abs(e.deltaY) || els.qtabs.scrollWidth <= els.qtabs.clientWidth) return;
    e.preventDefault();
    els.qtabs.scrollLeft += e.deltaY;
  }, { passive: false });

  // tabList is the ▾: every tab by name, in strip order under its group,
  // the ones out of sight included. Alt+1…9 stops at nine; this does not.
  $("qall").addEventListener("click", () => {
    const items = [];
    let last = null;
    tabs.forEach((t, i) => {
      const g = groups.groupOf(t) || null;
      if (g !== last) items.push({ head: g ? g.name : "" });
      last = g;
      items.push({ label: (t === state.tab ? "✓ " : "\u2003 ") + t.title + (t.busy ? " ●" : t.done ? " •" : ""), key: i < 9 ? "Alt+" + (i + 1) : "",
        act: () => { if (t === state.tab) revealTab(); else activate(t); } });
    });
    dbc.menu.at($("qall"), items);
  });

  // markNew tells, on the + itself, where Alt+T or a click puts the new
  // tab: the button takes the landing group's colour (and underline, as its
  // tabs have) and its tooltip names the group and the connection. With
  // several groups on the strip, a plain + read as "somewhere".
  function markNew(plus) {
    const here = newTabConn();
    const g = groups.landing(state.tab, here);
    plus.className = "qnew" + (g ? " grp g" + groups.color(g) : "");
    plus.title = "New query tab" + (g ? " in group " + g.name : "") +
      " on " + (here || "the default connection") + " (Alt+T)" +
      (groups.count() ? " · right-click picks another group" : "");
  }

  // the chip: a click folds or unfolds its group; a right-click opens the
  // group's menu (the tab's own menu carries the same rows)
  const chipGroup = (e) => {
    const c = e.target.closest(".qchip");
    return c ? groups.byName(c.dataset.group) : null;
  };

  els.qtabs.addEventListener("click", (e) => {
    const c = e.target.closest(".qchip");
    if (c) {
      const g = chipGroup(e);
      if (g && c.classList.contains("idle")) newTab(g);
      else if (g) groups.toggle(g);
      return;
    }
    const x = e.target.closest("[data-close]");
    if (x) { closeTab(tabs.find((t) => t.key === x.dataset.close)); return; }
    const b = e.target.closest(".qtab");
    if (b && !b.querySelector("input")) {
      const t = tabs.find((x) => x.key === b.dataset.key);
      if (t && t !== state.tab) activate(t);
    }
  });
  els.qtabs.addEventListener("dblclick", (e) => {
    const b = e.target.closest(".qtab");
    if (b && !e.target.closest("[data-close]")) rename(tabs.find((x) => x.key === b.dataset.key));
  });
  els.qtabs.addEventListener("auxclick", (e) => { // middle-click closes, as in a browser
    const b = e.target.closest(".qtab");
    if (b && e.button === 1) closeTab(tabs.find((x) => x.key === b.dataset.key));
  });
  $("qnew").addEventListener("contextmenu", (e) => { e.preventDefault(); openNewMenu(e.clientX, e.clientY); });
  els.qtabs.addEventListener("contextmenu", (e) => {
    const g = chipGroup(e);
    if (g) { e.preventDefault(); groups.openGroupMenu(g, e.clientX, e.clientY); return; }
    const b = e.target.closest(".qtab");
    if (!b) return;
    e.preventDefault();
    const t = tabs.find((x) => x.key === b.dataset.key);
    const x = e.clientX, y = e.clientY;
    if (t.script) { dbc.menu.open(x, y, scriptTabItems(t, x, y)); return; }
    if (t.pipeline) { dbc.menu.open(x, y, pipelineTabItems(t, x, y)); return; }
    if (t.job) { dbc.menu.open(x, y, jobTabItems(t, x, y)); return; }
    const items = () => [
      { head: t.title },
      { label: "Rename…", act: () => rename(t) },
      { label: "Close tab", key: keyOf("close-tab"), why: tabs.length > 1 ? "" : "the last tab stays — clear its editor instead",
        act: () => closeTab(t) },
      { head: "" },
      { label: "New query tab", key: keyOf("new-tab"), act: newTab },
      { label: "New design tab", key: keyOf("design"), act: () => newDesign("") },
      { label: "Open a saved design…", key: keyOf("designs"), act: () => designKit.pickSaved() },
    ].concat(t.design ? [{ label: t.designName ? "Save the design as… (a copy)" : "Save the design as…", act: () => saveDesignAs(t) }] : [],
      groups.tabItems(t, x, y), t.design ? [] : consoleItems(t));
    // the database's consoles as they are now — another window or the
    // TUI may have added one — but the menu does not wait long for them
    if (!t.cdb) { dbc.menu.open(x, y, items()); return; }
    refreshNames(t.cdb).finally(() => dbc.menu.open(x, y, items()));
  });
  $("qnew").addEventListener("click", () => newTab());

  // ── the editor's right-click menu ──────────────────────────────────────
  // editorMenu is the editor's context menu (right-click, Shift+F10): the
  // TUI's (tui/menu.go openEditorMenu) row for row in a query tab, then
  // the tab's consoles as its tab menu lists them. Its rows follow the
  // menu grammar (ui.js): one that cannot run now stays, dim, and says why
  // when picked.
  //
  //   query tab                     script tab        pipeline / job (JSON)
  //   ▶ Run <what Run runs>         ▶ Save and run    ▶ Save and run
  //   ▶ Run <all n statements>      ■ Stop            ■ Stop
  //   ■ Stop                        Save · Check      Save · Check
  //   ◈ Explain · Explain analyze   ── edit rows ──   ── edit rows ──
  //   ── edit rows ──               Suggest · Ask     Command palette
  //   History · Suggest · Ask       ── symbols ──
  //   ── symbols ──                 palette
  //   ── fold rows ── palette
  //   consoles · <db> …
  //
  // WHAT RUN WOULD RUN. A query tab's Run rows are labelled by the server
  // (POST /api/v1/picks — workspace.Pick and PickAll, the splitter a run
  // itself uses): "Run statement 2/4", "Run selection", "Run all 4
  // statements". Run all is dimmed where it would do what Run does — one
  // statement in the buffer, or a selection already covering them all —
  // the TUI's rule, so the two rows never read as a choice that is not
  // one. Should the request fail the rows fall back to plain words, never
  // dim: the run itself still says why when it cannot start.
  //
  // The picks and the console list (another window or the TUI may have
  // added a console) are fetched together before the menu opens, as the
  // tab menu waits for its console list; both are local and quick. A
  // second right-click before they land wins (menuSeq), and a menu for a
  // tab no longer on screen is dropped.
  let menuSeq = 0;
  async function editorMenu(x, y) {
    const t = state.tab;
    if (!t) return;
    const seq = ++menuSeq;
    const sql = !t.script && !t.pipeline && !t.job;
    const [p] = await Promise.all([
      sql ? api("POST", "/api/v1/picks", Object.assign(editorState(), { driver: state.driver })).catch(() => null) : null,
      sql && t.cdb ? refreshNames(t.cdb) : null,
    ]);
    if (seq !== menuSeq || t !== state.tab) return;
    const trigger = (id) => () => dbc.editor.trigger(id);
    const sel = dbc.editor.selection(), noSel = sel ? "" : "nothing is selected";
    const can = dbc.editor.undoable();
    const stopWhy = els.stop.disabled ? "nothing is running or connecting" : "";
    const edit = [
      { head: "" },
      { label: "Cut", why: noSel, act: () => dbc.editor.cut() },
      { label: "Copy", why: noSel, act: () => dbc.clip.copyText(sel, "the selection") },
      { label: "Paste", act: () => dbc.editor.paste() },
      { label: "Select all", key: keyOf("select-all"), act: trigger("editor.action.selectAll") },
      { label: "Undo", key: keyOf("undo"), why: can.undo ? "" : "nothing to undo", act: trigger("undo") },
      { label: "Redo", key: keyOf("redo"), why: can.redo ? "" : "nothing to redo", act: trigger("redo") },
    ];
    // SQL only (editor.js registerFormatting): the selection when there is
    // one, as the TUI's row, else the whole buffer
    const format = sel
      ? { label: "Format selection", key: keyOf("format"), act: trigger("editor.action.formatSelection") }
      : { label: "Format SQL", key: keyOf("format"), act: trigger("editor.action.formatDocument") };
    // with a selection, the dialog's pick wraps it ($SELECTION$): the row
    // says so, as the TUI's
    const snippets = { label: sel ? "Surround with snippet…" : "Insert snippet…", key: keyOf("snippets"), act: () => dbc.snippets.open() };
    // the language's providers answer these — registerSymbols for SQL,
    // scripts.js for Go — and Monaco says so in place when the caret is
    // on nothing they know ("No definition found"), so they are never
    // dimmed here: asking the server first would be a third copy of the
    // symbol rules. A pipeline's JSON has no providers, so no such rows.
    const symbols = [
      { head: "" },
      { label: "Go to definition", key: keyOf("definition"), act: trigger("editor.action.revealDefinition") },
      { label: "Go to usages", key: keyOf("usages"), act: trigger("dbc.goToUsages") },
      { label: "Rename…", key: keyOf("rename"), act: trigger("editor.action.rename") },
    ];
    // Monaco's own command palette was reached through its right-click
    // menu (F1 is dbc's key list), so it moves here
    const palette = { label: "Command palette…", act: trigger("editor.action.quickCommand") };
    const suggest = { label: "Suggest…", key: keyOf("suggest"), act: trigger("editor.action.triggerSuggest") };
    let items;
    if (t.script) {
      items = [
        { label: "▶ Save and run", key: keyOf("run"), act: () => runScriptTab(t) },
        { label: "■ Stop", key: keyOf("stop"), why: stopWhy, act: stop },
        { label: "Save", key: keyOf("save"), act: () => saveNow(t) },
        { label: "Check", act: () => checkNow(t) },
        ...edit,
        // the Go snippets (N-229): the dialog lists them first here
        snippets,
        { head: "" },
        suggest,
        { label: "✦ Ask the assistant about this script", act: () => dbc.cmd.askAbout("Explain this script.") },
        ...symbols, palette,
      ];
    } else if (!sql) {
      // run and stop route by the tab (run, stop above): the pipeline's
      // or the job's own. Stop is not dimmed — the Stop button follows the
      // workspace's runs, not these.
      items = [
        { label: "▶ Save and run", key: keyOf("run"), act: () => run(false) },
        { label: "■ Stop", key: keyOf("stop"), act: stop },
        { label: "Save", key: keyOf("save"), act: () => saveNow(t) },
        { label: "Check", act: () => checkNow(t) },
        ...edit,
        { head: "" },
        palette,
      ];
    } else {
      const runWhy = p && !p.n ? "nothing to run — type a query first" : "";
      const tag = (p && p.tag) || "statement";
      let allLabel = (p && p.allTag) || "all", allWhy = "";
      if (p && !p.all) [allWhy, allLabel] = [runWhy, "all"];
      else if (p && p.all === 1) [allWhy, allLabel] = ["the buffer holds one statement — Ctrl+Enter runs it", "all"];
      else if (p && p.same) allWhy = "the selection already covers every statement";
      items = [
        { label: "▶ Run " + tag, key: keyOf("run"), why: runWhy, act: () => run(false) },
        { label: "▶ Run " + allLabel, key: keyOf("run-all"), why: allWhy, act: () => run(true) },
        { label: "■ Stop", key: keyOf("stop"), why: stopWhy, act: stop },
        { label: "◈ Explain " + tag, key: keyOf("explain"), why: runWhy, act: () => dbc.cmd.explain(false) },
        { label: "◈ Explain analyze (runs it, timed)", key: keyOf("analyze"), why: runWhy, act: () => dbc.cmd.explain(true) },
        ...edit,
        format,
        snippets,
        { head: "" },
        { label: "History…", key: keyOf("history"), act: history },
        // the right-click put the caret where it was clicked (editor.js
        // bindMenu), so the suggestions are for that spot
        suggest,
        { label: "✦ Ask the assistant about this query", why: runWhy, act: () => dbc.cmd.askAbout("Explain this query.") },
        { label: "◇ Open as a design", why: runWhy || (t.ws ? "" : "the tab is not connected"), act: () => designFromQuery(t) },
        ...symbols,
        // Monaco's fold commands over the server's ranges (editor.js
        // registerFolding). Fold takes the innermost range at the caret —
        // a (…) block before its statement. "Fold the other statements"
        // is fold level 1: the statements are the outermost ranges, so
        // their inner blocks stay as they were and open with them, and
        // Monaco leaves the range holding the caret open — the statement
        // just right-clicked, so the row reads as "focus on this one" (on
        // a line between statements, every one folds). Monaco's fold-all
        // chords start with Ctrl+K, which is Stop's — hence these rows.
        { head: "" },
        { label: "Fold", key: keyOf("fold"), act: trigger("editor.fold") },
        { label: "Unfold", key: keyOf("unfold"), act: trigger("editor.unfold") },
        { label: "Fold the other statements", act: trigger("editor.foldLevel1") },
        { label: "Unfold all", act: trigger("editor.unfoldAll") },
        palette,
        ...consoleItems(t),
      ];
    }
    dbc.menu.open(x, y, items);
  }
  dbc.editor.onMenu(editorMenu);

  // openNewMenu is the + button's right-click menu: a new tab in any group,
  // listed as the strip shows them (left to right), the one a plain click
  // would pick marked ●; then the plain click itself, beside the tab on
  // screen, for when no group is wanted to steer it.
  function openNewMenu(x, y) {
    const land = groups.landing(state.tab, newTabConn());
    const items = [{ head: "new query tab in" }];
    for (const g of groups.ordered()) {
      items.push({ label: (g === land ? "● " : "") + g.name + "  · " + groups.describe(g), act: () => newTab(g) });
    }
    if (!groups.count()) items.push({ label: "no groups yet — right-click a tab → Add to group…", why: "nothing to pick" });
    items.push({ head: "" }, { label: "Beside " + state.tab.title + (land ? " (" + land.name + ")" : ""), key: keyOf("new-tab"), act: () => newTab() });
    dbc.menu.open(x, y, items);
  }

  // newKey mints a saved tab's key: it sorts after the saved ones. Unique
  // enough — one person, one click at a time.
  const newKey = () => Date.now().toString(36);

  // newTabConn is the connection a plain new tab (Alt+T, a click on +)
  // starts on: the tab on screen's own, not state.active — right after a
  // tab switch state.active is still the previous tab's until the new
  // one's state lands (see tabBody), and a tab whose first connect failed
  // is on none (onNowhere) while still headed for its own. A script tab
  // has none, so it, and a tab never sent anywhere, fall back to
  // state.active as before. The + chip's colour and its menu's ● ask this
  // too (markNew, openNewMenu), so where they say a tab lands is where it
  // does.
  const newTabConn = () => (state.tab && !state.tab.script && !state.tab.pipeline && !state.tab.job && state.tab.conn) || state.active;

  // newTab opens a query tab on the active tab's connection — or, given a
  // group g (the group menu, the + button's right-click), in g, on g's
  // connection (tabgroups.js connFor). Its title is the lowest "Query N"
  // not in use; its first save claims it for this window.
  //
  // opts, from the connection list's "New query console" (newConsoleTab):
  //   conn   the connection to open it on, over the ones above
  //   fresh  its console is a NEW one of that database, not the first one
  //          no tab here shows (followConsole) — asked for by name, "new"
  //          should mean an empty editor, not yesterday's leftover console
  //   buffer its text (a design's ⇪ Query: the SQL, to edit by hand). Its
  //          console then starts from it: see followConsole
  function newTab(g, opts) {
    opts = opts || {};
    // a connection group outlives its connection being removed; a tab
    // opened there would connect to another (activate falls back to a
    // connection the list has) and land outside the group it was opened
    // in — so it is refused, as the TUI refuses it (newTabIn)
    if (g && g.conn && !connItem(g.conn)) {
      log("warn", "group " + g.name + " is for " + g.conn + ", which is no longer a connection — Ungroup (right-click its chip) removes the group");
      return;
    }
    const used = new Set(tabs.map((t) => t.title));
    let n = 1;
    while (used.has("Query " + n)) n++;
    const here = newTabConn();
    // opts.title names it (the Learn SQL pane's tab) unless a tab here has
    // that title already; else it is the next free "Query n"
    const title = opts.title && !used.has(opts.title) ? opts.title : "Query " + n;
    const t = { key: newKey(), title, conn: opts.conn || (g ? groups.connFor(g, here) : here), buffer: opts.buffer || "", ws: "" };
    // not saved with the tab (tabBody): it only steers the first console
    // pick, which happens once the connect below lands
    if (opts.fresh) t.fresh = true;
    // Beside the tab on screen; into a group, after its last tab — where
    // the redraw's arrange would gather it anyway, and a connection group
    // with no tab here gets it beside the tab on screen.
    const ms = g ? tabs.filter((x) => groups.groupOf(x) === g) : [];
    tabs.splice(ms.length ? tabs.indexOf(ms[ms.length - 1]) + 1 : tabs.indexOf(state.tab) + 1, 0, t);
    if (g) {
      groups.place(t, g);
      saveGroups();
    } else if (groups.joinNew(state.tab, t)) {
      // opened from a tab in an ad-hoc group, it joins that group (a
      // connection group takes it by its connection anyway)
      saveGroups();
    }
    saveOrder();
    saveTab(t);
    activate(t);
  }

  // ── the Learn SQL pane's tab (learn.js) ───────────────────────────────
  // learnTab puts the course's query tab on screen, connected to conn, and
  // resolves once it is ready to type into and run in:
  //
  //   the active tab, when it is a query tab on conn ─┐
  //   else the first query tab on conn (one titled    ├─► activate ─┐
  //     title first)                                  ┘             ├─► settled? ─► {ok, created}
  //   else a new tab titled title, its text seed ────► newTab ──────┘
  //
  // "Ready" is: still the tab on screen, connected to conn, and its console
  // swap (followConsole's chain) done, so the editor shows the document the
  // tab will keep. Text written before then could land in a document that
  // is about to be swapped out. It gives up after 15 s (a connect that
  // never lands) with ok false, as it does if the user moves to another
  // tab meanwhile.
  //
  // A plain query tab only: a script, pipeline, job or design tab on conn
  // has text of its own the course must not write into.
  async function learnTab(conn, title, seed) {
    const plainTab = (x) => !x.script && !x.pipeline && !x.job && !x.design;
    let t = state.tab && plainTab(state.tab) && state.tab.conn === conn ? state.tab
      : tabs.find((x) => plainTab(x) && x.conn === conn && x.title === title) || tabs.find((x) => plainTab(x) && x.conn === conn);
    let created = false;
    if (!t) {
      newTab(null, { conn, buffer: seed || "", title });
      t = state.tab;
      created = true;
    } else if (t !== state.tab) {
      await activate(t);
    }
    const ok = await new Promise((resolve) => {
      const until = Date.now() + 15000;
      const tick = () => {
        if (state.tab !== t || !tabs.includes(t)) { resolve(false); return; }
        if (state.active === conn && t.ws) {
          (t.chain || Promise.resolve()).then(() => resolve(state.tab === t && dbc.editor.docKey() === docOf(t)));
          return;
        }
        if (Date.now() > until) { resolve(false); return; }
        setTimeout(tick, 60);
      };
      tick();
    });
    return { ok, created };
  }

  // closeTab closes a query tab and releases its session. A session that
  // holds something — an open transaction — is asked about first: closing
  // rolls it back, which is not a thing to do by a stray click.
  function closeTab(t) {
    if (!t) return;
    if (tabs.length === 1) { log("warn", "the last tab stays — clear its editor instead"); return; }
    if (t.script && scriptKit.dirty(t.script)) { closeDirtyScript(t); return; }
    if (t.pipeline && pipeKit.dirty(t.pipeline)) { closeDirtyScript(t); return; }
    if (t.job && jobKit.dirty(t.job)) { closeDirtyScript(t); return; }
    if (t.design && !t.designName && designKit.tables(t) > 0 && !t.discard) { closeUnsavedDesign(t); return; }
    askLoss(t, { title: "Close " + t.title + "?", doing: "Closing the tab", yes: "Close", no: "Keep it" }, () => reallyClose(t));
  }

  // closeUnsavedDesign asks before closing a design kept only in its tab:
  // closing it is the end of the design (⇪ Query would keep the SQL, not
  // the design).
  function closeUnsavedDesign(t) {
    const save = el("button", { type: "button", class: "primary" }, "Save as… and close");
    const drop = el("button", { type: "button" }, "Close without saving");
    const keep = el("button", { type: "button" }, "Keep it open");
    // once saved it closes as any named design does (its last save
    // written first, in reallyClose)
    save.addEventListener("click", () => { dbc.modal.close(); saveDesignAs(t, () => closeTab(t)); });
    drop.addEventListener("click", () => { dbc.modal.close(); t.discard = true; closeTab(t); });
    keep.addEventListener("click", () => dbc.modal.close());
    dbc.modal.open({
      title: "Close " + t.title + "?", focus: keep,
      body: el("div", "confirm", el("p", null, t.title + "'s design is kept only in this tab, so closing it loses the design. " +
        "Saved under a name, it can be reopened from ⤒ Open… (Alt+Shift+D).")),
      foot: el("div", "mfoot", save, drop, keep),
    });
  }

  async function reallyClose(t) {
    const i = tabs.indexOf(t);
    if (i < 0) return;
    // a named design's pending save is written now: the tab's own copy
    // goes with the tab, the saved one must not miss the last edit
    if (t.design && t.designSaveTimer) {
      clearTimeout(t.designSaveTimer);
      t.designSaveTimer = 0;
      if (t.designName) saveNamed(t);
    }
    tabs.splice(i, 1);
    if (groups.forgetTab(t)) saveGroups();
    if (t === state.tab) activate(tabs[Math.min(i, tabs.length - 1)]);
    else renderTabs();
    saveOrder();
    sessionStorage.removeItem(wsKey(t.key));
    // a console another tab here still shows keeps its document
    const k = docOf(t);
    if (!tabs.some((o) => docOf(o) === k)) leaveDoc(k);
    if (t.script) scriptKit.forget(t.script, t.discard);
    if (t.pipeline) pipeKit.forget(t.pipeline, t.discard);
    if (t.job) jobKit.forget(t.job, t.discard);
    if (t.design) designKit.forget(t);
    if (t.ws) api("DELETE", "/api/v1/ws/" + t.ws).catch(() => { /* already gone */ });
    // a lost tab's saved copy is the other window's: closing it here
    // leaves that alone
    if (!t.lost) api("DELETE", "/api/v1/tabs/" + encodeURIComponent(t.key) + winQuery()).catch(() => {});
    log("info", "closed " + t.title + (t.ws ? " — its session was released" : ""));
  }

  function rename(t) {
    if (!t) return;
    if (t.script) { scriptKit.rename(t.script); return; } // its title is its file's name
    if (t.pipeline) { pipeKit.rename(t.pipeline); return; }
    if (t.job) { jobKit.rename(t.job); return; }
    const b = els.qtabs.querySelector('.qtab[data-key="' + t.key + '"]');
    if (!b) return;
    const input = el("input", { class: "qrename", value: t.title, maxlength: "40", "aria-label": "Tab name", spellcheck: "false" });
    const label = b.querySelector(".qt");
    label.replaceWith(input);
    input.select();
    renaming = t;
    let done = false;
    const finish = (keep) => {
      if (done) return;
      done = true;
      renaming = null;
      const v = input.value.trim();
      if (keep && v && v !== t.title && t.designName) { renameDesign(t, v); return; }
      if (keep && v && v !== t.title) { t.title = v; saveTab(t); }
      renderTabs();
      if (t === state.tab) dbc.editor.focus();
    };
    input.addEventListener("keydown", (e) => {
      e.stopPropagation();
      if (e.key === "Enter") { e.preventDefault(); finish(true); }
      else if (e.key === "Escape") { e.preventDefault(); finish(false); }
    });
    input.addEventListener("blur", () => finish(true));
  }

  // renameDesign renames a named design tab and the saved design with it:
  // its title is the design's name. A name taken, or the design changed
  // elsewhere, keeps the old title and says why.
  async function renameDesign(t, name) {
    clearTimeout(t.designSaveTimer); // the save below carries any pending edit
    try {
      const r = await api("POST", "/api/v1/designs", { old: t.designName, rev: t.designRev || "", name, conn: t.conn || "",
        design: JSON.stringify(t.design), sql: t.buffer || "" });
      t.designName = r.name;
      t.designRev = r.rev;
      t.title = r.name;
      saveTab(t);
    } catch (err) {
      if (err.status === 404) designNameLost(t, err);
      else log("warn", "not renamed: " + err.message);
    }
    renderTabs();
    designKit.named(t);
  }

  // saveOrder writes the strip's order — and the plans key with it, so a
  // closed tab leaves that too.
  function saveOrder() {
    saveLayout(Object.assign({ tabs: tabs.map((t) => t.key).join(",") }, plansChanged()));
  }

  function pickTab(n) {
    const t = tabs[n];
    if (t && t !== state.tab) activate(t);
  }

  // ── light and dark ─────────────────────────────────────────────────────
  // The palettes are /theme.css's (the theme package's); the choice is the
  // root's data-theme, rendered into the page by the server so a reload
  // does not flash the other one.
  function toggleTheme() {
    const t = document.documentElement.dataset.theme === "light" ? "dark" : "light";
    document.documentElement.dataset.theme = t;
    dbc.editor.retheme();
    dbc.cmd.planTheme(t);
    saveLayout({ theme: t });
  }
  els.theme.addEventListener("click", toggleTheme);

  // ── the palette ────────────────────────────────────────────────────────
  // places are what the palette finds beside the commands (palette.js): the
  // tables and views the sidebar lists, the connections, and the consoles of
  // the tab's database. Enter does to each what a click or a double-click
  // on it does.
  dbc.cmd.places = () => {
    const t = state.tab, out = [];
    for (const x of allTables) out.push({ name: x.qname, kind: x.view ? "view" : "table", act: () => preview(x.qname) });
    for (const b of els.conns.querySelectorAll(".conn-item")) {
      const name = b.dataset.conn;
      out.push({ name, kind: "connection", why: name === state.active ? "this tab is on it" : "", act: () => b.click() });
    }
    if (t && t.cdb) {
      for (const n of consoleNames(t)) {
        out.push({ name: n, kind: "console", why: n === t.console ? "it is in the editor" : "", act: () => showConsole(t, t.cdb, n, "") });
      }
    }
    return out;
  };
  function help() { dbc.palette.open(); }
  els.help.addEventListener("click", help);

  // ── boot ───────────────────────────────────────────────────────────────
  async function boot() {
    try {
      const layout = await api("GET", "/api/v1/layout");
      // the log first: the editor's ceiling is measured against it
      logPick.folded = layout.logFolded === "1";
      logPick.open = layout.logOpen === "1";
      drawLogFold();
      if (layout.gridRows === "comfortable") dbc.grid.setRows(true);
      if (Number(layout.logHeight) > 0) setLogHeight(Number(layout.logHeight));
      if (layout.editorHeight) setEditorHeight(Number(layout.editorHeight));
      if (Number(layout.sideWidth) > 0) setSideWidth(Number(layout.sideWidth));
      // skipped while folded, or a closed drawer: the column has no height to measure against
      // (setConnsHeight clamps to it), and the stylesheet's cap serves until
      // the next drag
      if (Number(layout.connsHeight) > 0) {
        if (!els.sidebar.clientHeight) pendingConnsH = Number(layout.connsHeight);
        else setConnsHeight(Number(layout.connsHeight));
      }
      dbc.chat.boot(layout);
      dbc.learn.boot(layout); // the Learn SQL pane: open, its width, the lesson it was on
      dbc.inspector.boot(layout); // the canvas tabs' inspector width
      // the Tables list's schema picks, before the first list is drawn
      for (const [k, v] of Object.entries(layout)) {
        if (k.startsWith(PICK_KEY) && v) schemaPicks[k.slice(PICK_KEY.length)] = v;
      }

      // the window: this browser tab's, if the server still has it — and
      // if it is not being shown by another browser tab right now, which
      // is what a duplicated tab (sessionStorage copied) looks like. The
      // boot claim tells: 409 for a copy, which then opens its own window.
      // The window comes first because the claim is made in its name.
      let win = sessionStorage.getItem(WIN_KEY) || "", live = [], first = "", claim = null;
      if (win) {
        try { live = (await api("GET", "/api/v1/win/" + win)).tabs; } catch (_) { win = ""; }
      }
      if (win) {
        try {
          claim = await api("POST", "/api/v1/win/" + win + "/tabs", { boot: true });
        } catch (e) {
          if (e.status !== 409) throw e;
          log("info", "this browser tab is a copy of another one of dbc web — it gets a window (and sessions) of its own");
          // and its own drafts (scripts, pipelines, jobs): the copied
          // sessionStorage holds the original's draft owner id (drafts.js)
          dbc.drafts.newOwner();
          win = "";
          live = [];
        }
      }
      if (!win) {
        forgetSession();
        const st = await api("POST", "/api/v1/ws", {});
        for (const w of st.warnings || []) log("warn", w);
        win = st.win;
        first = st.id;
        claim = await api("POST", "/api/v1/win/" + win + "/tabs", { boot: true });
      }
      state.win = win;
      sessionStorage.setItem(WIN_KEY, win);

      // the claimed tabs, in the saved order; any the order does not name
      // (saved by an older page) after them. The order may name tabs
      // another window holds; they are skipped.
      const saved = claim.tabs;
      const byKey = new Map(saved.map((t) => [t.id, t]));
      const order = (layout.tabs || "").split(",").filter((k) => byKey.has(k));
      for (const t of saved) if (!order.includes(t.id)) order.push(t.id);
      const plans = new Set((layout.plans || "").split(","));
      tabs = order.map((k) => {
        const t = byKey.get(k);
        return { key: t.id, title: (t.script && plugTitle(t.script)) || t.pipeline || t.job || t.title || "Query", conn: t.conn, buffer: t.buffer, ws: "", planOpen: plans.has(t.id),
          cdb: t.console && t.consoleDb ? t.consoleDb : null, console: t.console && t.consoleDb ? t.console : "",
          script: t.script || "", pipeline: t.pipeline || "", job: t.job || "", design: parseDesign(t.design),
          designName: t.designName || "", designRev: t.designRev || "" };
      });
      // each tab's console, read before any is shown; one that cannot be
      // read leaves its tab on the buffer saved with it — empty since
      // N-284, so it says where the text is — and the tab's connection
      // gives it a console once it lands
      await Promise.all(tabs.filter((t) => t.console).map((t) => loadConsole(t.cdb, t.console)
        .then((c) => { t.buffer = c.text; }, (e) => {
          log("warn", "could not read console " + t.console + " of " + (t.cdb.label || t.cdb.database) + " (" + e.message +
            ") — tab " + t.title + " opens without it; its text is in that console's file");
          t.console = ""; t.cdb = null;
        })));
      // each script tab's file (and any draft of it kept here); one that
      // cannot be read is tried again when its tab is shown
      await Promise.all(tabs.filter((t) => t.script).map((t) => scriptKit.load(t.script)
        .catch((e) => log("err", "could not read " + t.script + ": " + e.message))));
      // each pipeline tab's file likewise, and the runs going now — a
      // pipeline tab whose run is still going comes back busy
      await Promise.all(tabs.filter((t) => t.pipeline).map((t) => pipeKit.load(t.pipeline)
        .catch((e) => log("err", "could not read " + t.pipeline + ": " + e.message))));
      // and each job tab's
      await Promise.all(tabs.filter((t) => t.job).map((t) => jobKit.load(t.job)
        .catch((e) => log("err", "could not read " + t.job + ": " + e.message))));
      // no tab to show: the first boot, or every saved tab is open in
      // another browser tab of dbc web — this one starts a fresh tab of
      // its own. Its key is new, never "1": a key another window holds
      // would be refused on the first save.
      if (!tabs.length) {
        tabs = [{ key: newKey(), title: "Query 1", conn: "", buffer: "", ws: "", planOpen: false }];
      }
      if (claim.held.length) {
        log("info", dbc.plural(claim.held.length, "saved query tab") + " open in another browser tab of dbc web " +
          (claim.held.length === 1 ? "stays" : "stay") + " there — this one shows " +
          (saved.length ? "the rest" : "a fresh tab"));
      }
      savedPlans = layout.plans || "";
      // the groups, against the tabs this window claimed; the first
      // renderTabs gathers each group's tabs together
      groups.restore(layout.groups, layout.groupsOff);
      activeAtBoot = tabs.find((t) => t.key === layout.tab) || tabs[0];

      for (const t of tabs) {
        const ws = sessionStorage.getItem(wsKey(t.key));
        if (ws && live.includes(ws)) t.ws = ws;
      }
      if (first) {
        activeAtBoot.ws = first;
        sessionStorage.setItem(wsKey(activeAtBoot.key), first);
      }
      state.tab = null;
      stripReady = true;
      renderTabs();
      attach(); // its first open activates activeAtBoot
    } catch (e) {
      setStatus(e.message, "err");
      log("err", "could not start: " + e.message);
    }
  }

  boot();
})();
