// dbc web — the results grid.
//
// VIRTUALIZED, both ways: only the rows and columns in view are in the DOM,
// and rows arrive from the server a page at a time (GET …/result), so a
// 50,000-row result costs what a 50-row one does. The TUI's grid (tui/grid.go)
// is the model for everything it does, and its words are reused.
//
//   #grid  (the scroll container, focusable)
//   ├ .gh  header, sticky to the top: ┌ # ┬ name ▲ ┬ age ┬ …   (.rz = resize handle)
//   └ .gb  body, as tall as every row: rows positioned absolutely at row × rowH,
//          each holding only the visible columns' cells
//
// COORDINATES, as in the TUI. A "row" is a DISPLAY row: an index into the
// server's sorted order — the page never holds the order itself, it asks
// for display rows and gets them sorted. A "col" is a DISPLAY column: an
// index into vis, the result's columns minus the hidden ones. What belongs
// to the data (widths, numeric, hidden) is kept by RESULT column, so it
// survives a column being hidden and shown again.
//
//   result cols   0    1    2    3    4        hidden = {1, 3}
//   vis         [ 0,        2,        4 ]      display col 1 → result col 2
//
// The VIEW (sort, hidden, widths, cursor, range) lives here and travels
// with each request that needs it — a copy names its columns and rows, the
// sort and the result's seq, and the server projects exactly that.
//
// TRANSPOSED (t, or ⇄ Transpose): the grid on its side — each record a
// column, each result column a line with its name in the gutter, as psql's
// \x shows a wide row. Only the PICTURE turns. The cursor, the range, the
// sort and the hidden set stay in the coordinates above (row = record,
// col = result column), so hiding, sorting, inspecting and copying need no
// second implementation; drawing, hit-testing and the arrow keys swap axes,
// and a copy or export asks the server to turn its piece the same way.
//
//   upright              transposed
//   # │ id │ name        column │ 1   │ 2
//   1 │ 1  │ ann    ⇒    id     │ 1   │ 2
//   2 │ 2  │ bob         name   │ ann │ bob
//
// Every record column has ONE width (the widest of the shown columns' auto
// widths, until a drag or a fit sets it), so the columns in view are found
// by division rather than a walk — a 50,000-row result is 50,000 columns
// here. Dragging any record's border resizes them all (flipResizeMove).
(function () {
  "use strict";

  const dbc = window.dbc;
  const el = dbc.el;

  // px per row: every row's, which is what makes the virtual scroll
  // arithmetic. One of two (setRows), and app.css's --rh with it
  const COMPACT = 22, COMFORTABLE = 28;
  let rowH = COMPACT;
  const HEAD_H = 36;     // px of a header with the types under the names (.gh.typed)
  const PAGE = 200;      // rows per fetch
  const OVERSCAN = 6;    // rows drawn beyond the view each way, so a scroll step rarely shows blanks
  const PAD = 18;        // a cell's padding (8 + 8) and its border (1), plus 1 px of slack, so a value that fits is not ellipsized
  const MIN_CH = 3;      // the narrowest a column can be dragged, in characters
  const MAX_CH = 400;    // the widest (a runaway drag cannot build absurd layouts)
  const NAME_CH = 40;    // transposed: the widest the gutter of column names grows, in characters
  const NO_RESULT = "nothing to copy yet — run a query first";

  const root = document.getElementById("grid");
  const msg = document.getElementById("grid-msg");
  const info = document.getElementById("grid-info");
  // ARIA: the root is a role=grid (workbench.go), the header line its
  // first row, and the body a rowgroup of the rows in view. The drawing is
  // virtual — only the rows and columns on screen exist — so every row and
  // cell carries its aria-rowindex / aria-colindex in the whole result, and
  // the root the whole result's counts (setCounts), which is how a screen
  // reader says "row 5,000 of 120,000" of a grid it never sees whole. The
  // cursor is not DOM focus (the root keeps it) but aria-activedescendant
  // naming the current cell (activeCell).
  const head = el("div", { class: "gh", role: "row", "aria-rowindex": "1" });
  const body = el("div", { class: "gb", role: "rowgroup" });
  root.append(head, body);

  // g is the grid's whole state.
  const g = {
    seq: 0,            // the result on show (the server's number); 0 = none
    conn: "",
    cols: [], numeric: [], auto: [], content: [],
    info: [],          // what each column is: { type, key, ref, to, of } (workspace.ColInfo)
    total: 0,          // display rows (max_display_rows applied)
    rows: 0,           // the result's rows
    more: "",          // cut at max_rows: where the rest is ("more on the server"); "" = rows is all of them
    rest: [],          // and the ways to get it: [{ id, label, why }], "Get more"'s rows
    sort: -1, desc: false,
    filter: null,      // the rows left out: { q, hidden, tests } (workspace.Filter), null = none
    kept: "", tests: "", // its words, the server's: "2 of 1000 rows" and "breed is Tabby"
    hidden: new Set(), // result columns
    userW: new Map(),  // result column → width set by hand, in px
    vis: [],           // display col → result col
    colX: [], colW: [], width: 0, // layout of the visible columns, px
    rnW: 40,           // the row-number gutter's width
    pages: new Map(),  // page index → { cells: rows (arrays of cells; null is NULL), cut } — see pageOf
    pending: new Set(),
    cur: { row: 0, col: 0 }, anc: { row: 0, col: 0 }, sel: false,
    flip: false,       // transposed: records across, columns down
    fnW: 0, recW: 0,   // transposed: the names gutter's width and every record column's, px
    recFit: 0,         // transposed: a record width set by a drag or "fit", px; 0 = auto
    fnFit: 0,          // transposed: a names-gutter width set by a drag or a fit, px; 0 = auto
  };

  // charW is the width of one character of the grid's font — measured, not
  // assumed, so widths in characters (the server's, the TUI's) become px.
  // Measured in the grid itself, with the font it actually renders: a
  // canvas measure would resolve "ui-monospace" differently (or not at
  // all) and size every column a few characters short. Needs the grid on
  // screen, so it is taken on the first layout and kept.
  let charW = 0;
  function measureChar() {
    if (charW) return;
    const probe = el("span", "probe", "0000000000");
    root.append(probe);
    charW = probe.getBoundingClientRect().width / 10 || 7.2;
    probe.remove();
  }

  const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  // flatten keeps one value on one line, as the TUI draws it
  const flat = (s) => (/[\n\r\t]/.test(s) ? s.replace(/\r\n|\n|\r/g, "↵").replace(/\t/g, " ") : s);

  // ── loading ────────────────────────────────────────────────────────────
  // pageOf is what g.pages keeps of a fetched page: its rows, and which of
  // their cells hold only their head. The server sends a long value's first
  // 500 characters (cellClip in web/grid.go) — a cell can never show more,
  // and whole, a column of 100 KB documents made multi-MB pages that were
  // flattened and escaped on every scroll frame (N-277). d.cut lists those
  // cells as [row in the page, result column]; cut keys them i × columns +
  // column, so a draw asks with one Set lookup. null when nothing was cut.
  function pageOf(d) {
    const n = d.columns.length;
    return { cells: d.cells, cut: d.cut && d.cut.length ? new Set(d.cut.map(([i, rc]) => i * n + rc)) : null };
  }

  // isCut: the value at display row r, result column rc arrived as a head
  // only (pg is r's page) — drawn with "…", and inspected by asking for it
  // whole.
  const isCut = (pg, r, rc) => !!pg.cut && pg.cut.has((r % PAGE) * g.cols.length + rc);

  function query(from, sort, desc, filter, extra) {
    return dbc.api("GET", dbc.wsPath("/result?from=" + from + "&n=" + PAGE + "&" + viewParams(sort, desc, filter) + (extra || "")));
  }

  // viewParams names a view of the result in a request's query: what puts a
  // row at its display index. They go wherever a row is named by one.
  const viewParams = (sort, desc, filter) => "sort=" + sort + "&desc=" + (desc ? 1 : 0) + filterParam("filter", filter);
  const filterParam = (name, f) => (f ? "&" + name + "=" + encodeURIComponent(JSON.stringify(f)) : "");

  // load fetches the tab's result — after a run, a script's s.Show, or a
  // reattach. The same result (same seq) keeps its view; a new one resets
  // it, keeping hidden columns and hand-set widths when its columns are the
  // same as the last one's: the common loop is edit-the-WHERE-and-rerun,
  // and losing the layout on every run would make hiding not worth doing.
  //
  // The SORT is kept only across a rerun of the result on screen (the r
  // key, ↻: d.rerunOf is the seq it replaced) with the same columns. A
  // refresh is the same question asked again, and a pinned result you had
  // sorted should come back sorted; an edited statement run into the tab
  // is a new question, whose rows start in the order it returned them.
  // The page was asked for under the old sort, so a kept sort costs no
  // second fetch — only a reset one does. The filter goes with the sort.
  async function load() {
    let d, filter;
    const ws = dbc.state.ws;
    try {
      filter = g.seq ? g.filter : null;
      d = await query(0, g.seq ? g.sort : -1, g.desc, filter);
      if (d && d.seq !== g.seq && (d.sort !== -1 || filter) && !rerunOf(d, g.seq, g.cols)) {
        filter = null;
        d = await query(0, -1, false); // a new result starts unsorted, with every row
      }
    } catch (e) {
      dbc.log("err", "could not load the result: " + e.message);
      return;
    }
    if (ws !== dbc.state.ws) return; // the user switched query tabs meanwhile
    if (!d) { clear(); return; }
    if (d.seq === g.seq) {
      if (filter !== g.filter) return; // filtered meanwhile, by newer rows than these
      g.pages.clear();
      g.pages.set(0, pageOf(d));
      render();
      return;
    }
    adopt(d, filter);
    viewChanged();
  }

  // describe asks what the columns are once more, for a result whose first
  // page came before the server had read the schema: the marks of its keys and
  // the way along a foreign key. The server answers within a moment, and says
  // when the reading goes on for longer; it is then asked again, a few times
  // and less and less often.
  async function describe(seq, tries) {
    let d;
    try { d = await dbc.api("GET", dbc.wsPath("/describe?seq=" + seq)); } catch (_) { return; } // the types stay
    if (seq !== g.seq || !d.info) return;
    g.info = d.info;
    layout(); // the marks may want room
    render();
    if (d.later && tries < 5) setTimeout(() => { if (seq === g.seq) describe(seq, tries + 1); }, 1000 * 2 ** tries);
  }

  // What the header says of result column rc: its marks and type, "PK int4",
  // and the same in words for the title.
  const infoOf = (rc) => g.info[rc] || {};
  const marksOf = (c) => (c.key ? "PK" : "") + (c.ref ? "↗" : "");
  const underName = (rc) => { const c = infoOf(rc); return [marksOf(c), c.type].filter(Boolean).join(" "); };
  const inWords = (rc) => {
    const c = infoOf(rc), w = [c.type, c.key && "primary key", c.ref && "→ " + c.ref].filter(Boolean).join(", ");
    return g.cols[rc] + (w ? ": " + w : "");
  };
  // The header has a line for them when any column has one. On its side, the
  // grid has them beside the names in the gutter.
  const typed = () => g.info.some((_, rc) => underName(rc));
  // setRows makes the rows comfortable to hit, or compact again, with the row
  // that was at the top still there. The choice is the page's (app.js), for
  // every result.
  function setRows(comfortable) {
    const at = root.scrollTop / rowH;
    rowH = comfortable ? COMFORTABLE : COMPACT;
    root.classList.toggle("comfortable", comfortable);
    draw(); // first, for the scroll to have the new height to go by
    root.scrollTop = at * rowH;
    render();
  }

  const headH = () => (!g.flip && typed() ? HEAD_H : rowH);

  // sameCols: two results' columns are the same names in the same order —
  // what makes a view's column indexes (hidden, widths, sort) mean the
  // same columns on both.
  const sameCols = (a, b) => !!a && a.length === b.length && a.every((c, i) => c === b[i]);

  // rerunOf: page d is a rerun of the result seq (cols its columns) with
  // the same columns, so a view of that result carries over to it whole,
  // sort included. A result with no columns (an exec's) has no view.
  const rerunOf = (d, seq, cols) => !!seq && d.rerunOf === seq && d.columns.length > 0 && sameCols(cols, d.columns);

  // adopt makes page d the grid's result. The sort is the page's own — the
  // order its rows came in, which load and restore settled on — so the
  // header's arrow always matches the rows under it. filter is the one it was
  // asked for under.
  function adopt(d, filter) {
    const same = sameCols(g.cols, d.columns);
    Object.assign(g, {
      seq: d.seq, conn: d.conn, cols: d.columns, numeric: d.numeric, auto: d.widths, content: d.content, info: d.info || [],
      total: d.total, rows: d.rows, more: d.truncated ? d.more : "", rest: d.rest || [], sort: d.sort, desc: d.desc,
      cur: { row: 0, col: 0 }, anc: { row: 0, col: 0 }, sel: false,
    });
    if (!same) { g.hidden = new Set(); g.userW = new Map(); g.recFit = 0; g.fnFit = 0; }
    g.pages = new Map([[0, pageOf(d)]]);
    g.pending = new Set();
    filtered(d, filter);
    if (d.infoLater) describe(d.seq, 0);
    if (d.exec) {
      // affected is omitempty on the wire (web/grid.go): a DDL, or a write
      // that matched nothing, arrives without it, which is 0 rows
      showMsg(dbc.rows(d.affected || 0) + " affected", "exec");
      setInfo("", "");
      return;
    }
    if (!d.columns.length) {
      showMsg("the statement returned no columns", "");
      return;
    }
    msg.hidden = true;
    root.hidden = false;
    rebuildVis();
    root.scrollTop = 0;
    root.scrollLeft = 0;
    render();
  }

  // viewFns hear about every change to the grid's view of its result — a
  // new result, a sort, a column hidden or shown — which is what the
  // assistant's context chip forecasts from.
  const viewFns = [];
  const viewChanged = () => { for (const f of viewFns) f(); };

  // ── query tabs ─────────────────────────────────────────────────────────
  // The grid shows one query tab's result at a time. Switching away takes a
  // snapshot of its view — sort, hidden columns, hand-set widths, cursor,
  // scroll — and switching back restores it, if the result is still the one
  // the snapshot was of (its seq): a result that changed in the background
  // starts fresh, as any new result does.
  function snapshot() {
    if (!g.seq) return null;
    return { seq: g.seq, cols: g.cols, sort: g.sort, desc: g.desc, filter: g.filter, hidden: [...g.hidden], userW: [...g.userW],
      cur: Object.assign({}, g.cur), top: root.scrollTop / rowH /* in rows: their height may change meanwhile */, left: root.scrollLeft, flip: g.flip, recFit: g.recFit, fnFit: g.fnFit };
  }

  async function restore(snap) {
    clear();
    // the orientation belongs to the tab whatever became of its result: a
    // tab left transposed comes back transposed, even to a rerun's rows
    g.flip = !!(snap && snap.flip);
    syncFlip();
    const ws = dbc.state.ws;
    let d, filter = (snap && snap.filter) || null;
    try {
      d = await query(0, snap ? snap.sort : -1, snap ? snap.desc : false, filter);
      if (d && (!snap || d.seq !== snap.seq) && (d.sort !== -1 || filter) && !(snap && rerunOf(d, snap.seq, snap.cols))) {
        filter = null;
        d = await query(0, -1, false);
      }
    } catch (e) {
      dbc.log("err", "could not load the result: " + e.message);
      return;
    }
    if (ws !== dbc.state.ws) return;
    if (!d) { clear(); return; }
    adopt(d, filter);
    if (snap && d.seq === snap.seq && d.columns.length) {
      Object.assign(g, { sort: snap.sort, desc: snap.desc, hidden: new Set(snap.hidden), userW: new Map(snap.userW),
        recFit: snap.recFit || 0, fnFit: snap.fnFit || 0 });
      g.cur = { row: Math.min(snap.cur.row, Math.max(g.total - 1, 0)), col: snap.cur.col };
      g.anc = Object.assign({}, g.cur);
      rebuildVis();
      render();
      root.scrollTop = snap.top * rowH;
      root.scrollLeft = snap.left;
    } else if (snap && rerunOf(d, snap.seq, snap.cols)) {
      // a rerun of the snapshot's result that landed while this tab was
      // away: its layout carries over as load would have carried it on
      // screen (sort already applied by the query above), but not the
      // cursor or scroll — the rows under them are new
      Object.assign(g, { hidden: new Set(snap.hidden), userW: new Map(snap.userW),
        recFit: snap.recFit || 0, fnFit: snap.fnFit || 0 });
      rebuildVis();
      render();
    }
    viewChanged();
  }

  // clear empties the grid. note, when given, is what to say in its place
  // instead of the "how to run" hint: a result tab whose rows were
  // released (app.js showResultOf, N-335) says so and how to get them back.
  function clear(note) {
    closeFind(); // it is about the rows that were here
    filtered({}, null);
    Object.assign(g, { seq: 0, cols: [], vis: [], total: 0, rows: 0, more: "", rest: [], pages: new Map() });
    viewChanged();
    if (typeof note === "string" && note) {
      showMsg(note, "released");
      setInfo("", "");
      return;
    }
    showHint();
    setInfo("", "");
  }

  // showHint is what an empty grid says. It is drawn again when what it is
  // drawn from changes (hint, below), so it is marked as being on show.
  function showHint() {
    const ways = dbc.starters ? dbc.starters() : [];
    if (ways.length) { showStarters(ways); return; }
    // the hint follows the tab: a script tab's editor holds Go, not SQL,
    // and a pipeline tab's is the canvas
    const t = dbc.state.tab;
    showMsg(t && t.pipeline
      ? "◎ Preview shows here what each branch of the pipeline produces — nothing is written; Ctrl+Enter saves and runs it."
      : dbc.editor.isScript()
        ? "Ctrl+Enter saves the script and runs it: its s.Show results land here, its s.Print lines in the log."
        : HOW_TO_RUN, "");
    msg.dataset.hint = "1";
  }
  const HOW_TO_RUN = "Ctrl+Enter runs the statement under the caret; Ctrl+Shift+Enter runs them all.";

  // hint draws it again, if it is on show.
  function hint() { if (!msg.hidden && msg.dataset.hint) showHint(); }

  // showStarters offers the ways to start while nothing has ever been run
  // (workspace/firstrun.go): buttons, so Tab and Enter reach them.
  function showStarters(ways) {
    showMsg("", "");
    msg.dataset.hint = "1";
    const list = el("div", "starters");
    for (const w of ways) {
      const b = el("button", { type: "button", "data-start": w.id }, el("b", "", w.label), el("span", "", w.note));
      b.addEventListener("click", () => dbc.cmd.start(w));
      list.append(b);
    }
    msg.append(el("p", "", "Nothing has been run yet. A few ways to start:"), list, el("p", "muted", "Or type SQL above: " + HOW_TO_RUN));
  }

  function showMsg(text, cls) {
    delete msg.dataset.hint;
    msg.textContent = text;
    msg.className = "grid-msg " + cls;
    msg.hidden = false;
    root.hidden = true;
  }

  // page fetches one page of display rows under the current sort; drawn
  // when it lands, unless the view moved on meanwhile.
  //
  // A fetch that fails (the server down, the network gone) is retried with
  // a backoff rather than on the next frame. draw asks for every missing
  // page in view on every frame, so without one a dead server meant a
  // request and a logged error per scroll frame, and a still view never
  // asked again at all — its "…" cells stayed until the user scrolled.
  // Now a failed page waits RETRY_MIN, doubling to RETRY_MAX, and a timer
  // redraws when the wait is up, so the view fills in by itself once the
  // server is back. The log hears of the outage once and of its end once.
  const RETRY_MIN = 1000, RETRY_MAX = 16000; // ms
  const failed = new Map(); // page → { key, until, wait } (key: the result and sort it was asked under)
  let fetchDown = false;    // an outage is logged: say so once more when a page lands
  async function page(p) {
    if (g.pending.has(p)) return;
    const seq = g.seq, view = viewParams(g.sort, g.desc, g.filter), key = seq + "/" + view;
    const f = failed.get(p);
    if (f && f.key === key && performance.now() < f.until) return; // backing off
    g.pending.add(p);
    try {
      const d = await query(p * PAGE, g.sort, g.desc, g.filter);
      failed.delete(p);
      if (fetchDown) { fetchDown = false; dbc.log("ok", "rows load again"); }
      if (!d || d.seq !== seq) { load(); return; } // a new result landed: start over
      if (seq !== g.seq || view !== viewParams(g.sort, g.desc, g.filter)) return; // re-sorted or filtered since
      g.pages.set(p, pageOf(d));
      render();
    } catch (e) {
      // the wait doubles only for the same question; a new result or sort
      // starts again from RETRY_MIN
      const wait = f && f.key === key ? Math.min(f.wait * 2, RETRY_MAX) : RETRY_MIN;
      failed.set(p, { key, until: performance.now() + wait, wait });
      setTimeout(render, wait + 50); // past until, which a timer can undershoot by a tick
      if (!fetchDown) { fetchDown = true; dbc.log("err", "could not load rows: " + e.message + " — retrying"); }
    } finally {
      g.pending.delete(p);
    }
  }

  function cellAt(row, col) {
    const pg = g.pages.get(Math.floor(row / PAGE));
    if (!pg) return undefined;
    const r = pg.cells[row % PAGE];
    return r ? r[g.vis[col]] : undefined;
  }

  // ── columns ────────────────────────────────────────────────────────────
  // An auto width has room for what is under the name too, in its smaller
  // letters (.ht), but for a type as long as an enum's list of values.
  const TYPE_EM = 0.85, TYPE_CH = 16;
  const widthOf = (rc) => g.userW.get(rc) ||
    Math.round(Math.max(g.auto[rc], Math.min(underName(rc).length, TYPE_CH) * TYPE_EM) * charW) + PAD;
  const clampW = (px) => Math.max(MIN_CH * charW + PAD, Math.min(px, MAX_CH * charW + PAD));

  // rebuildVis recomputes vis from hidden, keeping the cursor and the
  // range's anchor on the RESULT columns they were on — display indices
  // shift when a column before them comes or goes. One that was itself
  // hidden moves to the next visible column to its right (or the last one),
  // the way deleting a spreadsheet column moves the cursor.
  function rebuildVis() {
    const curRC = g.vis[g.cur.col], ancRC = g.vis[g.anc.col];
    g.vis = [];
    g.cols.forEach((_, c) => { if (!g.hidden.has(c)) g.vis.push(c); });
    g.cur.col = displayOf(curRC);
    g.anc.col = displayOf(ancRC);
    layout();
  }

  function displayOf(rc) {
    if (rc === undefined) return 0;
    const i = g.vis.findIndex((c) => c >= rc);
    return i >= 0 ? i : Math.max(g.vis.length - 1, 0);
  }

  function layout() {
    measureChar();
    g.rnW = Math.round(String(Math.max(g.total, 1)).length * charW) + PAD;
    let x = 0;
    g.colX = []; g.colW = [];
    for (const rc of g.vis) {
      const w = widthOf(rc);
      g.colX.push(x); g.colW.push(w);
      x += w;
    }
    g.width = x;

    // transposed: the gutter fits the longest shown name (plus room for a
    // sort arrow), capped so one long name cannot crowd out the records;
    // a record column fits the widest shown column — the auto widths are
    // already capped, so one long TEXT value cannot make every record wide
    let nameCh = 0, recCh = String(Math.max(g.total, 1)).length + 1;
    for (const rc of g.vis) {
      const u = underName(rc);
      nameCh = Math.max(nameCh, g.cols[rc].length + 2 + (u ? u.length + 1 : 0));
      recCh = Math.max(recCh, g.auto[rc]);
    }
    g.fnW = g.fnFit || Math.round(Math.min(nameCh, NAME_CH) * charW) + PAD;
    g.recW = g.recFit || Math.round(recCh * charW) + PAD;
  }

  // ── drawing ────────────────────────────────────────────────────────────
  let raf = 0, lastHead = "", lastBody = "";
  function render() {
    if (!raf) raf = requestAnimationFrame(() => { raf = 0; draw(); });
  }

  function bounds() {
    if (!g.sel) return [g.cur.row, g.cur.col, g.cur.row, g.cur.col];
    return [Math.min(g.cur.row, g.anc.row), Math.min(g.cur.col, g.anc.col),
      Math.max(g.cur.row, g.anc.row), Math.max(g.cur.col, g.anc.col)];
  }

  function draw() {
    if (!g.seq || root.hidden) return;
    if (g.flip) { drawFlip(); return; }
    const full = g.rnW + g.width;
    head.style.width = body.style.width = full + "px";
    body.style.height = g.total * rowH + "px";

    // the columns in view: the scroll position less the gutter, which stays put
    const left = root.scrollLeft, vw = root.clientWidth - g.rnW;
    let c0 = 0;
    while (c0 < g.vis.length - 1 && g.colX[c0] + g.colW[c0] <= left) c0++;
    let c1 = c0;
    while (c1 < g.vis.length - 1 && g.colX[c1 + 1] < left + vw) c1++;

    // the rows in view
    const top = root.scrollTop, vh = root.clientHeight - headH();
    const r0 = Math.max(0, Math.floor(top / rowH) - OVERSCAN);
    const r1 = Math.min(g.total - 1, Math.ceil((top + vh) / rowH) + OVERSCAN);

    const [s0, sc0, s1, sc1] = bounds();
    const focused = document.activeElement === root;

    // header
    setCounts(g.total + 1, g.vis.length + 1);
    head.classList.toggle("typed", typed());
    let h = '<div class="rn hrn" role="columnheader" aria-colindex="1" style="width:' + g.rnW + 'px">#</div>';
    for (let c = c0; c <= c1; c++) {
      const rc = g.vis[c];
      let cls = "hc";
      if (g.numeric[rc]) cls += " num";
      if (rc === g.sort) cls += " sorted";
      if (c >= sc0 && c <= sc1 && g.sel) cls += " in";
      if (hiddenAfter(c)) cls += " gap";
      const arrow = rc === g.sort ? (g.desc ? " ▼" : " ▲") : "";
      h += '<div class="' + cls + '" role="columnheader" aria-colindex="' + (c + 2) + '"' +
        (rc === g.sort ? ' aria-sort="' + (g.desc ? "descending" : "ascending") + '"' : "") +
        ' data-c="' + c + '" style="left:' + (g.rnW + g.colX[c]) + "px;width:" + g.colW[c] +
        'px" title="' + esc(inWords(rc)) + ' — click to sort, right-click for more"><span class="hn">' + esc(g.cols[rc]) + arrow +
        '</span>' + typeSpan(rc) + '<span class="rz" data-rz="' + c + '" title="Drag to resize · double-click to fit"></span></div>';
    }
    // written only when it changed: replacing nodes needlessly would
    // detach the one under a pointer mid-gesture
    if (h !== lastHead) head.innerHTML = lastHead = h;

    // body
    let b = "";
    for (let r = r0; r <= r1; r++) {
      const pg = g.pages.get(Math.floor(r / PAGE));
      if (!pg) page(Math.floor(r / PAGE));
      const row = pg && pg.cells[r % PAGE];
      const inRows = r >= s0 && r <= s1;
      b += '<div class="gr' + (r % 2 ? " odd" : "") + '" role="row" aria-rowindex="' + (r + 2) + '" style="top:' + r * rowH +
        'px"><div class="rn" role="rowheader" aria-colindex="1" style="width:' + g.rnW + 'px" data-rn="' + r + '">' + (r + 1) + "</div>";
      for (let c = c0; c <= c1; c++) {
        const rc = g.vis[c];
        let cls = "gc";
        let text;
        if (!row) { text = "…"; cls += " wait"; }
        else if (row[rc] === null) { text = "NULL"; cls += " null"; }
        else { text = flat(row[rc]) + (isCut(pg, r, rc) ? "…" : ""); if (g.numeric[rc]) cls += " num"; }
        const sel = g.sel && inRows && c >= sc0 && c <= sc1;
        if (sel) cls += " in";
        const cur = r === g.cur.row && c === g.cur.col;
        if (cur) cls += focused ? " cur" : " cur blur";
        if (hiddenAfter(c)) cls += " gap";
        b += '<div class="' + cls + '" role="gridcell" aria-colindex="' + (c + 2) + '"' + cellAria(sel, cur, !row) +
          ' style="left:' + (g.rnW + g.colX[c]) + "px;width:" + g.colW[c] + 'px">' + esc(text) + "</div>";
      }
      b += "</div>";
    }
    if (!g.total && g.filter) b += '<div class="gnone">no row here has it</div>';
    if (b !== lastBody) body.innerHTML = lastBody = b;
    activeCell();
    drawInfo();
  }

  // typeSpan is what a column is, under its name. Not for a screen reader,
  // which has it in the title's words and would hear the marks read out.
  const typeSpan = (rc) => { const u = underName(rc); return u ? '<span class="ht" aria-hidden="true">' + esc(u) + "</span>" : ""; };

  // ── ARIA bookkeeping (see head and body, above) ───────────────────────
  // setCounts writes the root's aria-rowcount / aria-colcount — the whole
  // result's, header line and gutter included — when they change.
  function setCounts(rows, cols) {
    if (root.getAttribute("aria-rowcount") !== String(rows)) root.setAttribute("aria-rowcount", rows);
    if (root.getAttribute("aria-colcount") !== String(cols)) root.setAttribute("aria-colcount", cols);
  }

  // cellAria is a data cell's state attributes: selected when in the range,
  // the cursor's id when it is the current cell (activeCell points the
  // root at it), busy while its page is still being fetched.
  function cellAria(sel, cur, waiting) {
    return (sel ? ' aria-selected="true"' : "") + (cur ? ' id="' + curID() + '"' : "") + (waiting ? ' aria-busy="true"' : "");
  }

  // curID names the current cell by position (and result), not one fixed
  // id: a screen reader speaks a move when aria-activedescendant CHANGES,
  // and a fixed id on a redrawn node would read as no move at all.
  const curID = () => "gcur-" + g.seq + "-" + g.cur.row + "-" + g.cur.col;

  // activeCell points aria-activedescendant at the current cell when it is
  // drawn, and drops it when the cursor is scrolled out of the drawn rows
  // (an id that names nothing is an error to assistive tech).
  function activeCell() {
    const id = curID();
    if (document.getElementById(id)) {
      if (root.getAttribute("aria-activedescendant") !== id) root.setAttribute("aria-activedescendant", id);
    } else root.removeAttribute("aria-activedescendant");
  }

  // drawFlip is draw on its side: screen line i is display column i (its
  // name in the sticky gutter), screen column j is display row j. The
  // header numbers the records; a click there selects one, as a click on a
  // row number does upright, and a click on a name sorts by it, as a click
  // on a header does.
  function drawFlip() {
    const W = g.recW, gw = g.fnW, nf = g.vis.length;
    head.classList.remove("typed");
    head.style.width = body.style.width = gw + g.total * W + "px";
    body.style.height = nf * rowH + "px";

    // the records in view: uniform widths make this a division
    const left = root.scrollLeft, vw = root.clientWidth - gw;
    const j0 = Math.min(Math.floor(left / W), Math.max(g.total - 1, 0));
    const j1 = Math.min(g.total - 1, Math.floor((left + vw) / W));
    // the columns (lines) in view
    const top = root.scrollTop, vh = root.clientHeight - rowH;
    const i0 = Math.max(0, Math.floor(top / rowH) - OVERSCAN);
    const i1 = Math.min(nf - 1, Math.ceil((top + vh) / rowH) + OVERSCAN);

    const [s0, sc0, s1, sc1] = bounds();
    const focused = document.activeElement === root;

    // the pages the records in view live on; page() fetches each once
    if (j1 >= j0) {
      for (let p = Math.floor(j0 / PAGE); p <= Math.floor(j1 / PAGE); p++) if (!g.pages.has(p)) page(p);
    }

    // resize handles, as upright: the corner's widens the names gutter
    // (data-rzn), a record's widens EVERY record (data-rzr = its index,
    // which the drag needs to keep that record's left edge in place)
    // ARIA, turned: a screen row is a display column, a screen column a
    // record — the indices follow the screen, as a reader walks it
    setCounts(nf + 1, g.total + 1);
    let h = '<div class="rn hrn fn" role="columnheader" aria-colindex="1" style="width:' + gw + 'px">column' +
      '<span class="rz" data-rzn="1" title="Drag to resize the names · double-click to fit the longest"></span></div>';
    for (let j = j0; j <= j1; j++) {
      const cls = "hc rec" + (g.sel && j >= s0 && j <= s1 ? " in" : "");
      h += '<div class="' + cls + '" role="columnheader" aria-colindex="' + (j + 2) + '" data-r="' + j + '" style="left:' + (gw + j * W) + "px;width:" + W +
        'px" title="Row ' + (j + 1) + ' — click to select it, right-click for more">' + (j + 1) +
        '<span class="rz" data-rzr="' + j + '" title="Drag to resize every row · double-click to fit"></span></div>';
    }
    if (h !== lastHead) head.innerHTML = lastHead = h;

    let b = "";
    for (let i = i0; i <= i1; i++) {
      const rc = g.vis[i];
      let ncls = "rn fn";
      if (rc === g.sort) ncls += " sorted";
      if (g.sel && i >= sc0 && i <= sc1) ncls += " in";
      const arrow = rc === g.sort ? (g.desc ? " ▼" : " ▲") : "";
      // a hidden column between this line and the next: the upright ║,
      // turned — a heavier rule under the line (.gr.gap)
      b += '<div class="gr' + (i % 2 ? " odd" : "") + (hiddenAfter(i) ? " gap" : "") + '" role="row" aria-rowindex="' + (i + 2) +
        '" style="top:' + i * rowH + 'px"><div class="' + ncls + '" role="rowheader" aria-colindex="1"' +
        (rc === g.sort ? ' aria-sort="' + (g.desc ? "descending" : "ascending") + '"' : "") +
        ' style="width:' + gw + 'px" data-fn="' + i + '" title="' + esc(inWords(rc)) +
        ' — click to sort, right-click for more">' + esc(g.cols[rc]) + arrow + typeSpan(rc) + "</div>";
      const inCols = i >= sc0 && i <= sc1;
      for (let j = j0; j <= j1; j++) {
        const pg = g.pages.get(Math.floor(j / PAGE));
        const row = pg && pg.cells[j % PAGE];
        // values stay left-aligned on their side: a record column mixes
        // numbers and text, and right-aligning only some would be ragged
        let cls = "gc";
        let text;
        if (!row) { text = "…"; cls += " wait"; }
        else if (row[rc] === null) { text = "NULL"; cls += " null"; }
        else text = flat(row[rc]) + (isCut(pg, j, rc) ? "…" : "");
        const sel = g.sel && inCols && j >= s0 && j <= s1;
        if (sel) cls += " in";
        const cur = j === g.cur.row && i === g.cur.col;
        if (cur) cls += focused ? " cur" : " cur blur";
        b += '<div class="' + cls + '" role="gridcell" aria-colindex="' + (j + 2) + '"' + cellAria(sel, cur, !row) +
          ' style="left:' + (gw + j * W) + "px;width:" + W + 'px">' + esc(text) + "</div>";
      }
      b += "</div>";
    }
    if (!g.total && g.filter) b += '<div class="gnone">no row here has it</div>';
    if (b !== lastBody) body.innerHTML = lastBody = b;
    activeCell();
    drawInfo();
  }

  // hiddenAfter: a hidden column sits between display col c and the next
  // one, which the TUI marks with ║ — here a heavier border.
  function hiddenAfter(c) {
    const next = c + 1 < g.vis.length ? g.vis[c + 1] : g.cols.length;
    return next - g.vis[c] > 1;
  }

  // setInfo writes the results bar's line: cut, a cut result's notice, in
  // the warning colour, then rest. Only when it changed: drawInfo runs on
  // every frame of a scroll, and the line is an aria-live region, where a
  // node replaced by its equal can be read out again.
  let lastInfo = "\n";
  function setInfo(cut, rest) {
    const now = cut + "\n" + rest;
    if (now === lastInfo) return;
    lastInfo = now;
    info.title = rest; // whole, where the line has no room for it
    const c = cut ? el("span", { class: "cut", title: "The statement had more rows than max_rows (in the config) lets dbc fetch. " +
      "Copies and exports hold only the rows fetched." }, cut) : "";
    info.replaceChildren(c, (cut && rest ? " · " : "") + rest);
  }

  // drawInfo says what the grid holds. The row count comes first, so it is
  // the last thing the line's ellipsis takes, and a result cut at max_rows
  // says so there, not only in the status bar, whose next message replaces
  // it: "first 1,000 rows · more on the server". Only a range's totals go
  // before the count: they were asked for just now, and in a narrow window
  // they would be the first to go.
  function drawInfo() {
    const parts = [];
    let cut = "";
    if (g.kept) { // the filter's count, in the colour a cut result's has: the rest may have more of what it keeps
      if (g.more) cut = g.kept + " · " + g.more; else parts.push(g.kept);
    } else if (g.more) cut = (g.total < g.rows ? "showing " + g.total + " of the " : "") + dbc.firstRows(g.rows) + " · " + g.more;
    else parts.push(g.total < g.rows ? "showing " + g.total + " of " + g.rows + " rows" : dbc.plural(g.rows, "row"));
    if (g.sort >= 0) parts.push("sorted by " + g.cols[g.sort] + (g.desc ? " desc" : " asc"));
    if (g.hidden.size) parts.push(g.hidden.size + " hidden");
    if (g.flip) parts.push("transposed");
    if (g.sel) {
      const [r0, c0, r1, c1] = bounds(), adds = totals();
      if (adds) parts.unshift(...adds);
      else parts.push((r1 - r0 + 1) + "×" + (c1 - c0 + 1) + " selected");
    }
    setInfo(cut, parts.join(" · "));
    restBtn.hidden = !g.more;
  }

  // totals is what the range's numbers come to, in parts ("12 cells",
  // "sum 1,204.50", …), or null when it has none or they are not here yet.
  // The server adds them up (GET …/totals): it has every row. A range is asked
  // about once it has stood still for TOTALS_MS and the last answer is in, so a
  // drag asks a few times and not at every cell.
  const TOTALS_MS = 60;
  let sums = { key: "", parts: null }, summing = false, sumTimer = 0;
  function totals() {
    const [r0, c0, r1, c1] = bounds();
    const q = "seq=" + g.seq + "&" + viewParams(g.sort, g.desc, g.filter) + "&rows=" + r0 + "," + r1 + "&cols=" + g.vis.slice(c0, c1 + 1).join(",");
    const key = dbc.state.ws + "?" + q; // two query tabs' results may have one number
    if (key === sums.key) return sums.parts;
    if (summing) return null; // its answer draws again, which asks for this one
    clearTimeout(sumTimer);
    sumTimer = setTimeout(async () => {
      summing = true;
      try {
        sums = { key, parts: (await dbc.api("GET", dbc.wsPath("/totals?" + q))).parts };
      } catch (_) {
        sums = { key, parts: null }; // its size says enough; what is wrong shows elsewhere
      } finally {
        summing = false;
        render();
      }
    }, TOTALS_MS);
    return null;
  }

  root.addEventListener("scroll", render, { passive: true });
  new ResizeObserver(render).observe(root);
  root.addEventListener("focus", render);
  root.addEventListener("blur", render);

  // ── the cursor and the range ───────────────────────────────────────────
  function moveTo(row, col, extend) {
    if (!g.seq || !g.total) return;
    row = Math.max(0, Math.min(row, g.total - 1));
    col = Math.max(0, Math.min(col, g.vis.length - 1));
    if (!extend) { g.anc = { row, col }; g.sel = false; }
    else g.sel = true;
    g.cur = { row, col };
    if (g.sel && g.cur.row === g.anc.row && g.cur.col === g.anc.col) g.sel = false;
    ensureVisible();
    render();
  }

  // ensureVisible scrolls the cursor's cell into view, clear of the sticky
  // header and gutter.
  function ensureVisible() {
    if (g.flip) {
      // on its side: the record is the screen column, the result column the line
      const y = g.cur.col * rowH, vh = root.clientHeight - rowH;
      if (y < root.scrollTop) root.scrollTop = y;
      else if (y + rowH > root.scrollTop + vh) root.scrollTop = y + rowH - vh;
      const x = g.cur.row * g.recW, w = g.recW, vw = root.clientWidth - g.fnW;
      if (x < root.scrollLeft) root.scrollLeft = x;
      else if (x + w > root.scrollLeft + vw) root.scrollLeft = Math.min(x, x + w - vw);
      return;
    }
    const y = g.cur.row * rowH, vh = root.clientHeight - headH();
    if (y < root.scrollTop) root.scrollTop = y;
    else if (y + rowH > root.scrollTop + vh) root.scrollTop = y + rowH - vh;
    const x = g.colX[g.cur.col], w = g.colW[g.cur.col], vw = root.clientWidth - g.rnW;
    if (x < root.scrollLeft) root.scrollLeft = x;
    else if (x + w > root.scrollLeft + vw) root.scrollLeft = Math.min(x, x + w - vw);
  }

  // hit finds the display cell under a pointer. The gutter is judged on
  // SCREEN x, against the grid's own left edge: it is sticky, so once the
  // grid scrolls sideways it sits over cells whose content x is far past
  // it, and a content-x test would read a click on a row number (or, on
  // its side, a column name) as a click on the cell underneath.
  function hit(e) {
    const r = body.getBoundingClientRect();
    const gutter = e.clientX - root.getBoundingClientRect().left < (g.flip ? g.fnW : g.rnW);
    if (g.flip) {
      const x = e.clientX - r.left - g.fnW, y = e.clientY - r.top;
      const col = Math.max(0, Math.min(Math.floor(y / rowH), g.vis.length - 1));
      // in the gutter the record stays the cursor's: a name names a line, not a record
      const row = gutter ? g.cur.row : Math.max(0, Math.min(Math.floor(x / g.recW), g.total - 1));
      return { row, col, gutter };
    }
    const x = e.clientX - r.left - g.rnW, y = e.clientY - r.top;
    const row = Math.max(0, Math.min(Math.floor(y / rowH), g.total - 1));
    let col = 0;
    while (col < g.vis.length - 1 && x >= g.colX[col] + g.colW[col]) col++;
    return { row, col, gutter };
  }

  // selectRow selects display row r whole — a click on its number upright,
  // on its header transposed.
  function selectRow(r) {
    g.anc = { row: r, col: 0 };
    g.cur = { row: r, col: g.vis.length - 1 };
    g.sel = g.vis.length > 1;
    render();
  }

  // ── sorting, hiding, resizing ──────────────────────────────────────────
  // sortBy cycles a (display) column through ascending → descending →
  // result order, the three states a header click steps through. The sort
  // is kept by result column, so hiding the sorted column leaves the rows
  // as they are. The server sorts; the loaded pages are dropped.
  function sortBy(col) {
    const rc = g.vis[col];
    if (rc === undefined) return;
    if (g.sort !== rc) { g.sort = rc; g.desc = false; }
    else if (!g.desc) g.desc = true;
    else { g.sort = -1; g.desc = false; }
    g.pages = new Map();
    g.pending = new Set();
    render();
    viewChanged();
  }

  // hide hides display columns c0…c1. It refuses to hide every visible
  // column: an empty grid with a result behind it reads as a failed query,
  // and there would be no header left to right-click to get them back.
  function hide() {
    if (!g.seq) { dbc.log("warn", NO_RESULT); return; }
    const [, c0, , c1] = bounds();
    if (c1 - c0 + 1 >= g.vis.length) {
      dbc.log("warn", "can't hide every column — show some first (+), or narrow the range");
      return;
    }
    const what = c1 > c0 ? dbc.plural(c1 - c0 + 1, "column") : g.cols[g.vis[c0]];
    for (let c = c0; c <= c1; c++) g.hidden.add(g.vis[c]);
    g.sel = false; // the range spanned what just vanished; a shrunken one would mislead
    rebuildVis();
    render();
    refilter();
    viewChanged();
    dbc.log("info", "hid " + what + " — + or the right-click menu shows it again; copies leave hidden columns out");
  }

  // show brings result column rc back and puts the cursor on it, so the
  // user sees where it came back.
  function show(rc) {
    if (!g.hidden.delete(rc)) return;
    rebuildVis();
    g.cur.col = displayOf(rc);
    g.sel = false;
    ensureVisible();
    render();
    refilter();
    viewChanged();
  }

  function showAll() {
    const n = g.hidden.size;
    if (!n) { dbc.log("info", "no columns are hidden"); return; }
    g.hidden.clear();
    rebuildVis();
    render();
    refilter();
    viewChanged();
    dbc.log("info", "showing " + dbc.plural(n, "hidden column") + " again");
  }

  // fit sizes a column to its content — not capped as auto-sizing is:
  // asking to see a column whole is exactly when the cap is in the way.
  function fit(col) {
    if (g.flip) {
      // on its side every record shares one width: fit it to the widest
      // shown column's content, past the auto cap, as an upright fit does
      let ch = 0;
      for (const rc of g.vis) ch = Math.max(ch, g.content[rc]);
      g.recFit = clampW(Math.round(ch * charW) + PAD);
      layout();
      render();
      return;
    }
    const rc = g.vis[col];
    if (rc === undefined) return;
    g.userW.set(rc, clampW(Math.round(g.content[rc] * charW) + PAD));
    layout();
    render();
  }

  // ── transposing ────────────────────────────────────────────────────────
  const flipBtn = document.getElementById("flip-btn");
  const restBtn = document.getElementById("rest-btn");

  // syncFlip shows the orientation on the ⇄ Transpose button.
  function syncFlip() {
    flipBtn.setAttribute("aria-pressed", g.flip ? "true" : "false");
  }

  // orient turns the grid the way a query tab coming on screen was left. A
  // tab with a result has it from its snapshot too (restore); one with none
  // has no snapshot, and kept the way of the tab before it: a transposed
  // tab's neighbour got its first result on its side.
  function orient(flip) {
    g.flip = !!flip;
    syncFlip();
  }

  // transpose turns the grid on its side, or back. Allowed with no result:
  // it is then the orientation the next result arrives in. The scroll goes
  // home — its axes just swapped, so the old offsets mean nothing — and
  // the cursor's cell is brought back into view.
  function transpose() {
    g.flip = !g.flip;
    syncFlip();
    root.scrollTop = 0;
    root.scrollLeft = 0;
    if (g.seq) {
      layout();
      ensureVisible();
      render();
    }
    viewChanged();
    dbc.log("info", g.flip ? "transposed — each row is a column now; copies and exports come out the same way (t turns it back)"
      : "upright again — rows across");
  }

  // ── copying, exporting, inspecting ─────────────────────────────────────
  const FORMATS = [
    ["Table for Teams / Outlook / Docs (HTML)", "html"],
    ["Markdown table", "markdown"],
    ["CSV", "csv"],
    ["TSV (pastes into a spreadsheet)", "tsv"],
    ["JSON", "json"],
    ["SQL INSERTs", "sql-inserts"],
  ];

  // copy renders a piece of the grid on the server and puts it on the
  // clipboard. scope: "sel" (the range, or the cursor's cell), "row" (the
  // cursor's row), "col" (every row of its column), "whole" (every row,
  // visible columns). format "plain" is
  // the y key's copy: values, tab-separated, no header.
  function copy(format, scope) {
    if (!g.seq || !g.total && scope !== "whole") { dbc.tell("warn", NO_RESULT); return; }
    // transpose: the piece comes back on its side, as the grid shows it
    const req = { seq: g.seq, sort: g.sort, desc: g.desc, filter: g.filter || {}, format, hidden: g.hidden.size, transpose: g.flip };
    if (scope === "whole") req.cols = g.vis.slice();
    else if (scope === "col") req.cols = [g.vis[g.cur.col]];
    else if (scope === "row") { req.cols = g.vis.slice(); req.rows = [g.cur.row, g.cur.row]; req.row = true; }
    else {
      const [r0, c0, r1, c1] = bounds();
      req.cols = g.vis.slice(c0, c1 + 1);
      req.rows = [r0, r1];
    }
    const html = format === "html";
    const p = dbc.api("POST", dbc.wsPath("/copy"), req);
    dbc.clip.copy(p, html).then(async ({ rich }) => {
      const o = await p;
      let how = "";
      if (html) how = rich ? " — paste into Teams, Outlook or a doc for a formatted table"
        : " — as aligned text (the browser would not take the HTML flavor)";
      dbc.tell("ok", "copied " + o.what + how, "copied " + o.what);
    }, (e) => dbc.tell("err", "copy failed: " + e.message));
  }

  const EXPORTS = [
    ["CSV", "csv"], ["TSV", "tsv"], ["Markdown", "markdown"], ["HTML page", "html"],
    ["JSON", "json"], ["Aligned text", "text"],
  ];

  // exportAs downloads the whole result — display order, hidden columns
  // out, the view a whole-result copy takes — as a file. Fetched rather
  // than linked, so a refusal lands in the log instead of a saved error.
  async function exportAs(format, label) {
    if (!g.seq) { dbc.tell("warn", "no result to export — run a query first"); return; }
    const url = dbc.wsPath("/export?format=" + format + "&seq=" + g.seq + "&" + viewParams(g.sort, g.desc, g.filter) + "&cols=" + g.vis.join(",") + (g.flip ? "&t=1" : ""));
    // the words for the log, taken with the request: another result may be
    // on the grid by the time the file is here
    let what = "the result (" + viewSize();
    const cut = g.more || g.kept ? " — " + viewSize() : "";
    if (g.hidden.size) what += ", " + dbc.plural(g.hidden.size, "column") + " hidden";
    if (g.flip) what += ", transposed";
    try {
      const res = await fetch(url);
      if (!res.ok) {
        let m = res.status + " " + res.statusText;
        try { m = (await res.json()).error || m; } catch (_) { /* not JSON */ }
        throw new Error(m);
      }
      const blob = await res.blob();
      const name = (/filename="([^"]+)"/.exec(res.headers.get("Content-Disposition") || "") || [])[1] || "result." + format;
      const a = el("a", { href: URL.createObjectURL(blob), download: name });
      document.body.append(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(a.href), 10000);
      dbc.tell("ok", "downloaded " + name + " — " + what + ") as " + label, "downloaded " + name + cut);
    } catch (e) {
      dbc.tell("err", "export failed: " + e.message);
    }
  }

  // inspect shows one value in full — the grid truncates and flattens,
  // which is right for scanning and wrong for reading a JSON document or a
  // long text. JSON is pretty-printed; anything else is shown as it is.
  //
  // A value its page carried only the head of (isCut) is asked for whole
  // first (GET …/cell), under the seq and sort the grid shows: a result
  // replaced meanwhile is refused (409) rather than shown in its place.
  async function inspect() {
    let v = cellAt(g.cur.row, g.cur.col);
    if (v === undefined) { dbc.log("warn", "no cell selected"); return; }
    const rc = g.vis[g.cur.col], col = g.cols[rc], row = g.cur.row;
    if (v !== null && isCut(g.pages.get(Math.floor(row / PAGE)), row, rc)) {
      try {
        const d = await dbc.api("GET", dbc.wsPath("/cell?seq=" + g.seq + "&" + viewParams(g.sort, g.desc, g.filter) +
          "&row=" + row + "&col=" + rc));
        v = d.value;
      } catch (e) {
        dbc.log("err", "could not read the whole value: " + e.message);
        return;
      }
    }
    let text = v, pretty = false;
    if (v !== null) {
      const t = v.trim();
      if (t.startsWith("{") || t.startsWith("[")) {
        try { text = JSON.stringify(JSON.parse(t), null, 2); pretty = true; } catch (_) { /* not JSON */ }
      }
    }
    const pre = el("pre", "ival" + (v === null ? " null" : ""), v === null ? "NULL" : text);
    const cp = el("button", { type: "button", class: "primary" }, "⧉ Copy value");
    const doCopy = () => dbc.clip.copyText(v === null ? "NULL" : v, col + " of row " + (row + 1));
    cp.addEventListener("click", doCopy);
    // the TUI inspector's question; the row number is the one on screen
    const ask = el("button", { type: "button", title: "Draft a question about this value in the assistant" }, "✦ Ask");
    ask.addEventListener("click", () => {
      dbc.modal.close();
      dbc.cmd.askAbout("Explain the " + col + " value in row " + (row + 1) + " of this result.");
    });
    const bodyEl = el("div", "inspect",
      el("div", "ihead", col + " · row " + (row + 1) + (pretty ? " · JSON, formatted" : "")), pre);
    const foot = el("div", "mfoot", cp, ask, el("span", "hint", "y copies · Esc closes"));
    dbc.modal.open({
      title: "Inspect", body: bodyEl, foot, focus: cp, cls: "wide",
      onKey: (e) => {
        if (e.key === "y" && !e.ctrlKey && !e.metaKey) { doCopy(); return true; }
        if (e.key === "Enter" || e.key === "q") { dbc.modal.close(); return true; }
        return false;
      },
    });
  }

  // refHere is the way from the cursor's value along its foreign key: what
  // the menu calls the row it points to, and why there is none. null where
  // the column is no foreign key, or a part of it is not in the result.
  function refHere() {
    const c = infoOf(g.vis[g.cur.col]);
    if (!c.to || !g.total) return null;
    const pg = g.pages.get(Math.floor(g.cur.row / PAGE)), row = pg && pg.cells[g.cur.row % PAGE];
    if (!row) return null;
    const none = c.of.find((rc) => row[rc] === null);
    if (none !== undefined) return { label: c.to, why: g.cols[none] + " is NULL here, so it points to no row" };
    let v = c.of.map((rc) => row[rc]).join(", ").trim().replace(/\s+/g, " ");
    if (v.length > 24) v = v.slice(0, 23) + "…";
    return { label: c.to + " " + v, why: "" };
  }

  // follow opens that row in a result tab of its own. The server has the
  // whole of the value and writes the statement.
  function follow() {
    const go = refHere();
    if (!go || go.why) {
      dbc.tell("warn", go ? go.why : "no foreign key here that dbc knows of, so there is no row to go to");
      return;
    }
    dbc.api("POST", dbc.wsPath("/follow"), { seq: g.seq, sort: g.sort, desc: g.desc, filter: g.filter || {}, row: g.cur.row, col: g.vis[g.cur.col] })
      .catch((e) => dbc.tell("warn", e.message));
  }

  // ── menus ──────────────────────────────────────────────────────────────
  const why = () => (g.seq ? "" : NO_RESULT);
  const copyItems = (scope) => FORMATS.map(([label, f]) => ({ label, why: why(), act: () => copy(f, scope) }));

  // inItem is the row for a column as the list of an IN: the selection's, when
  // it is of one column, else the cursor's whole.
  function inItem() {
    if (!g.sel) return { label: "SQL IN (…) of " + (g.cols[g.vis[g.cur.col]] || "a column"), why: why(), act: () => copy("sql-in", "col") };
    const [, c0, , c1] = bounds();
    return { label: "SQL IN (…)", why: why() || (c1 > c0 ? "pick cells of one column" : ""), act: () => copy("sql-in", "sel") };
  }

  // gridMenu is the results pane's context menu — the TUI's, row for row.
  function gridMenu(x, y) {
    const items = [];
    if (g.sel) {
      const [r0, c0, r1, c1] = bounds();
      items.push({ label: "Copy " + (r1 - r0 + 1) + "×" + (c1 - c0 + 1) + " cells", key: "y", why: why(), act: () => copy("plain", "sel") },
        { head: g.flip ? "copy selection, transposed, as" : "copy selection as" }, ...copyItems("sel"), inItem());
    } else {
      items.push({ label: "Copy value", key: "y", why: why(), act: () => copy("plain", "sel") },
        { label: "Copy row", key: dbc.commands.keyOf("copy-row"), why: why(), act: () => copy("plain", "row") },
        { label: "Inspect value", key: dbc.commands.keyOf("inspect"), why: why(), act: inspect });
      const go = refHere();
      if (go) items.push({ label: "Go to " + go.label, key: dbc.commands.keyOf("go-ref"), why: go.why, act: follow });
    }
    items.push({ head: wholeHead() }, ...copyItems("whole"), ...(g.sel ? [] : [inItem()]),
      { head: "" }, { label: "Find…", key: dbc.commands.keyOf("find-cell"), why: why(), act: openFind },
      { label: "Sort by this column", why: why(), act: () => sortBy(g.cur.col) },
      ...columnItems(),
      { head: "rows" }, ...filterItems(),
      { head: "" }, { label: g.flip ? "Turn upright (rows across)" : "Transpose (each row a column)", key: "t", act: transpose },
      { label: rowH === COMPACT ? "Comfortable rows" : "Compact rows", act: () => dbc.cmd.toggleRows() });
    if (dbc.cmd.showPlan && dbc.cmd.hasPlan && dbc.cmd.hasPlan()) {
      items.push({ head: "" }, { label: "◈ Show the plan", key: "p", act: dbc.cmd.showPlan });
    }
    if (g.more) items.push(restHead(), ...restItems(x, y));
    items.push({ head: "" }, { label: "Export to file…", key: "^E", why: why(), act: () => exportMenuAt(x, y) },
      { label: "✦ Ask the assistant about this result", key: "^I", why: why(),
        act: () => dbc.cmd.askAbout("Explain this result — anything notable in it?") });
    // the result tab this result is in: pin it, close it (app.js)
    if (dbc.cmd.resultTabItems) items.push(...dbc.cmd.resultTabItems());
    dbc.menu.open(x, y, items);
  }

  // wholeHead heads the whole-result copies, saying so when they will come
  // out on their side — a copy that does not look like the result it was
  // pasted from should not be a surprise.
  const wholeHead = () => (g.flip ? "copy whole result, transposed, as" : "copy whole result as");

  // columnItems: hide the cursor's column (or the range's), fit it, and
  // bring hidden ones back — by name, since after hiding several the user
  // remembers names, not positions.
  function columnItems() {
    const [, c0, , c1] = bounds();
    let hideLabel = "Hide column " + (g.cols[g.vis[g.cur.col]] || "");
    if (g.sel && c1 > c0) hideLabel = "Hide " + dbc.plural(c1 - c0 + 1, "column");
    let hideWhy = why();
    if (!hideWhy && c1 - c0 + 1 >= g.vis.length) hideWhy = "can't hide every column — at least one has to stay";
    const items = [
      { label: hideLabel, key: "-", why: hideWhy, act: hide },
      { label: "Fit column to its content", key: "=", why: why(), act: () => fit(g.cur.col) },
    ];
    if (!g.hidden.size) return items;
    items.push({ head: "hidden columns" });
    const hidden = [...g.hidden].sort((a, b) => a - b);
    hidden.slice(0, 8).forEach((rc) => items.push({ label: "Show " + g.cols[rc], act: () => show(rc) }));
    if (hidden.length > 8) items.push({ label: "  … and " + (hidden.length - 8) + " more", why: "use Show all" });
    items.push({ label: "Show all columns", key: "+", act: showAll });
    return items;
  }

  // copyMenuAt is the ⧉ Copy dropdown: the selection when there is one,
  // and the whole result.
  function copyMenuAt(x, y) {
    const items = g.sel ? [{ head: g.flip ? "copy selection, transposed, as" : "copy selection as" }, ...copyItems("sel"), inItem(),
      { head: wholeHead() }]
      : [{ head: g.flip ? "copy result, transposed, as" : "copy result as" }];
    items.push(...copyItems("whole"));
    if (!g.sel) items.push(inItem());
    dbc.menu.open(x, y, items);
  }

  // ── the rest of a cut result ───────────────────────────────────────────
  // "Get more" beside the notice, the grid's menu, the Export menu and the
  // palette's three commands. What can be had, and the words for it, come with
  // the result (g.rest, workspace/rest.go). A fetch lands in this tab as a
  // rerun does; an export is a run too, at whose end its "run" event names the
  // file for the browser to download (app.js).

  const ROWWISE = EXPORTS.filter(([, f]) => ["csv", "tsv", "json"].includes(f)); // export.StreamsRows

  const restHead = () => ({ head: dbc.firstRows(g.rows) + " · " + g.more, warn: true });

  function restItems(x, y) {
    return g.rest.map((r) => ({ label: r.label, why: r.why || "", act: () => getRest(r.id, x, y) }));
  }

  // exportAllItems download every row, read again from the server
  function exportAllItems() {
    const r = g.rest.find((x) => x.id === "export-all");
    if (!r) return [];
    const order = (g.filter ? ", not only the filter's" : "") + (g.sort >= 0 || g.flip ? ", in the statement's own order" : "");
    return [{ head: "or run it again for every row" + order + ", as" },
      ...ROWWISE.map(([label, f]) => ({ label: "All rows as " + label, why: r.why || "", act: () => postRest("export-all", f) }))];
  }

  // getRest is one of the ways, by its id; an export asks for its format first
  function getRest(id, x, y) {
    if (!g.more) { dbc.tell("info", "nothing more to get: the result has every row"); return; }
    if (id !== "export-all") { postRest(id); return; }
    const [head, ...rows] = exportAllItems();
    dbc.menu.open(x, y, [{ head: head.head.replace(/^or /, "") }, ...rows]);
  }

  async function postRest(act, format) {
    const t = dbc.cmd.resultTab();
    if (!t) return;
    try {
      await dbc.api("POST", dbc.wsPath("/rest"), { id: t.id, act, format: format || "", cols: g.vis });
    } catch (e) {
      // the server logged the refusal's words already (busy, a tab gone)
      dbc.setStatus(e.message, e.status === 409 ? "warn" : "err");
    }
  }

  // exportMenuAt is the export's one dialog, so it is where a cut result
  // says so before the file is written (the TUI's export dialog does too).
  function exportMenuAt(x, y) {
    dbc.menu.open(x, y, [...(g.more ? [{ head: "▲ " + viewSize() + " — " + g.more, warn: true }]
      : g.kept ? [{ head: "▽ " + viewSize() }] : []),
      { head: g.flip ? "download the result, transposed, as" : "download the result as" },
      ...EXPORTS.map(([label, f]) => ({ label, why: g.seq ? "" : "no result to export — run a query first", act: () => exportAs(f, label) })),
      ...exportAllItems()]);
  }

  const under = (btn) => { const r = btn.getBoundingClientRect(); return [r.left, r.bottom + 2]; };

  // ── mouse ──────────────────────────────────────────────────────────────
  // DOUBLE-CLICKS ARE COUNTED HERE, not left to the browser's dblclick: a
  // press moves the cursor, which redraws the rows under the pointer, and
  // a click whose press and release land on different nodes is not a
  // click (nor a double one) to the browser. Presses are counted by the
  // cell they hit, which a redraw does not change.
  const DOUBLE_MS = 400;
  let lastPress = { t: 0, key: "" };
  function isDouble(e, key) {
    const double = e.timeStamp - lastPress.t < DOUBLE_MS && lastPress.key === key;
    lastPress = double ? { t: 0, key: "" } : { t: e.timeStamp, key };
    return double;
  }

  let drag = null;   // a range drag in progress
  let resize = null; // a column-border drag in progress
  let justResized = false;

  body.addEventListener("pointerdown", (e) => {
    if (e.button !== 0 || !g.total) return;
    root.focus({ preventScroll: true });
    const h = hit(e);
    if (!h.gutter && !e.shiftKey && isDouble(e, "c" + h.row + ":" + h.col)) {
      moveTo(h.row, h.col, false);
      inspect();
      return;
    }
    if (h.gutter) {
      // transposed, the gutter holds the column names — the header's
      // part, so a click sorts; upright it holds row numbers: the whole row
      if (g.flip) sortBy(h.col);
      else selectRow(h.row);
      return;
    }
    moveTo(h.row, h.col, e.shiftKey);
    drag = { id: e.pointerId };
    body.setPointerCapture(e.pointerId);
  });
  body.addEventListener("pointermove", (e) => {
    if (!drag) return;
    const h = hit(e);
    // past an edge: scroll that way, so a range can outgrow the view
    const r = root.getBoundingClientRect();
    if (e.clientY > r.bottom - 4) root.scrollTop += rowH;
    else if (e.clientY < r.top + headH() + 4) root.scrollTop -= rowH;
    // on its side the rows run sideways, so a range grows past the side edges too
    if (g.flip && e.clientX > r.right - 4) root.scrollLeft += g.recW;
    else if (g.flip && e.clientX < r.left + g.fnW + 4) root.scrollLeft -= g.recW;
    if (h.row !== g.cur.row || h.col !== g.cur.col) moveTo(h.row, h.col, true);
  });
  const endDrag = () => { drag = null; };
  body.addEventListener("pointerup", endDrag);
  body.addEventListener("pointercancel", endDrag);

  root.addEventListener("contextmenu", (e) => {
    e.preventDefault();
    root.focus({ preventScroll: true });
    const hc = e.target.closest(".hc");
    if (hc && g.flip) {
      // a record's header: "this row" in the menu means that one
      const r = +hc.dataset.r;
      if (!g.sel || r < bounds()[0] || r > bounds()[2]) { g.cur.row = r; g.anc.row = r; g.sel = false; render(); }
    } else if (hc) {
      const c = +hc.dataset.c;
      if (!g.sel || c < bounds()[1] || c > bounds()[3]) { g.cur.col = c; g.anc.col = c; g.sel = false; render(); }
    } else if (body.contains(e.target) && g.total) {
      const h = hit(e);
      const [r0, c0, r1, c1] = bounds();
      // a right-click outside the range moves the cursor there first, so
      // the menu's "this column" means the one under the pointer
      if (!g.sel || h.row < r0 || h.row > r1 || h.col < c0 || h.col > c1) moveTo(h.row, h.col, false);
    }
    gridMenu(e.clientX, e.clientY);
  });

  head.addEventListener("pointerdown", (e) => {
    if (e.button !== 0) return;
    if (g.flip && flipResizeStart(e)) return;
    const rz = e.target.closest("[data-rz]");
    if (!rz) return;
    e.preventDefault();
    const c = +rz.dataset.rz;
    if (isDouble(e, "rz" + c)) { fit(c); return; } // double-click a border: fit
    // the column's left edge stays put for the whole drag — only its own
    // width changes — so the new width is simply pointer x minus that edge
    resize = { c, rc: g.vis[c], x0: e.clientX, w0: g.colW[c] };
    head.setPointerCapture(e.pointerId);
    head.classList.add("resizing");
  });
  head.addEventListener("pointermove", (e) => {
    if (!resize) return;
    if (resize.kind) { flipResizeMove(e); return; }
    g.userW.set(resize.rc, clampW(resize.w0 + e.clientX - resize.x0));
    layout();
    render();
  });

  // Transposed resizing. Two borders can be dragged, and a double-click
  // on either fits it, as upright:
  //
  //   column ┃ 1       │ 2       │ 3 …     ┃ = the names gutter's border (data-rzn)
  //   id     ┃ 1       │ 2       │         │ = a record's border (data-rzr = j)
  //
  // Every record shares ONE width (that is what lets drawFlip find the
  // records in view by division), so dragging record j's border widens all
  // of them — and records 0…j-1 widen too, which would carry j's border
  // away from the pointer, j times faster than it moves. The drag scrolls
  // to compensate: scrollLeft grows by j × the width change, so record j's
  // left edge stays put on screen and its right border tracks the pointer,
  // the way an upright column's does.
  function flipResizeStart(e) {
    const rn = e.target.closest("[data-rzn]"), rr = e.target.closest("[data-rzr]");
    if (!rn && !rr) return false;
    e.preventDefault();
    if (rn) {
      if (isDouble(e, "rzn")) { fitNames(); return true; }
      resize = { kind: "names", x0: e.clientX, w0: g.fnW };
    } else {
      const j = +rr.dataset.rzr;
      if (isDouble(e, "rzr" + j)) { fit(g.cur.col); return true; }
      resize = { kind: "rec", j, x0: e.clientX, w0: g.recW, sl0: root.scrollLeft };
    }
    head.setPointerCapture(e.pointerId);
    head.classList.add("resizing");
    return true;
  }

  //
  // The scroll cannot always compensate: a result narrower than the pane
  // has nothing to scroll, and narrowing near either end hits a limit.
  // Then the records left of j move the border as well, so the drag is
  // shared among the j+1 widths that carry it, less whatever scroll the
  // browser did give: with s the scroll it settled on,
  //
  //   border on screen = (j+1)·W − s   (plus constants)
  //   ⇒ W = w0 + (dx + s − sl0) / (j+1)   keeps it under the pointer
  //
  // One correction pass is enough: s barely moves between the two.
  function flipResizeMove(e) {
    const dx = e.clientX - resize.x0;
    if (resize.kind === "names") {
      g.fnFit = clampW(resize.w0 + dx);
      layout();
      render();
      return;
    }
    const { j, w0, sl0 } = resize;
    const apply = (w) => {
      g.recFit = Math.round(w); // whole px: drawFlip divides by it
      layout();
      // grow the scroll area now — draw runs a frame later — or the
      // browser clamps the compensating scrollLeft to the old width
      head.style.width = body.style.width = g.fnW + g.total * g.recW + "px";
      root.scrollLeft = sl0 + j * (g.recW - w0);
    };
    const want = clampW(w0 + dx);
    apply(want);
    const s = root.scrollLeft;
    if (Math.abs(s - (sl0 + j * (want - w0))) > 1) apply(clampW(w0 + (dx + s - sl0) / (j + 1)));
    render();
  }

  // fitNames widens (or narrows) the names gutter to the longest shown name
  // plus room for the sort arrow — past the auto cap, as a fit is.
  function fitNames() {
    let ch = 0;
    for (const rc of g.vis) ch = Math.max(ch, g.cols[rc].length + 2);
    g.fnFit = clampW(Math.round(ch * charW) + PAD);
    layout();
    render();
  }
  const endResize = () => {
    if (!resize) return;
    resize = null;
    head.classList.remove("resizing");
    justResized = true; // the click that ends a drag must not sort
    setTimeout(() => { justResized = false; }, 0);
  };
  head.addEventListener("pointerup", endResize);
  head.addEventListener("pointercancel", endResize);
  head.addEventListener("click", (e) => {
    if (justResized || e.target.closest(".rz")) return;
    const rec = e.target.closest("[data-r]");
    if (rec) { // transposed: a record's number selects it whole
      root.focus({ preventScroll: true });
      selectRow(+rec.dataset.r);
      return;
    }
    const hc = e.target.closest(".hc");
    if (hc) sortBy(+hc.dataset.c);
  });

  // ── find ───────────────────────────────────────────────────────────────
  // The TUI's find line (tui/find.go), under the grid:
  //
  //   │ 41  Ada       ada@example.com   ◄ the cursor, on the match      │
  //   │ ⌕ [example      ]  wrapped to the top              ↑  ↓  ✕      │
  //
  // / opens it or goes back into it; typing goes to the first match from the
  // cursor on; Enter and ↓ to the next, Shift+Enter and ↑ to the one before;
  // Esc closes it and leaves the cursor there. In the grid, n and N repeat
  // it. The search is the server's (GET …/find), over every row, where the
  // page has a few hundred. The browser's own Ctrl+F is left alone, and sees
  // only what is drawn.
  const findBar = el("div", { class: "gfind", hidden: "" });
  const findIn = el("input", { type: "text", spellcheck: "false", autocomplete: "off", placeholder: "find in the results", "aria-label": "Find in the results" });
  const findNote = el("span", { class: "gfnote", role: "status" });
  const findBtn = (label, title, act) => {
    const b = el("button", { type: "button", title, "aria-label": title }, label);
    b.addEventListener("click", act);
    return b;
  };
  findBar.append(el("span", { "aria-hidden": "true" }, "⌕"), findIn, findNote,
    findBtn("↑", "Previous match (Shift+Enter; N in the grid)", () => findStep(-1, true)),
    findBtn("↓", "Next match (Enter; n in the grid)", () => findStep(1, true)),
    findBtn("✕", "Close (Esc)", () => closeFind(true)));
  root.parentElement.after(findBar);

  // Steps are taken one at a time, each from where the last one landed: two
  // quick Enters are two matches on. Of the ones typing asks for only the
  // newest is worth taking (findTyped).
  let findQueue = Promise.resolve(), findTyped = 0;
  function findStep(dir, next, typed) {
    findQueue = findQueue.then(async () => {
      const q = findIn.value;
      if (typed && typed !== findTyped) return;
      if (!q || !g.seq || !g.total) { findSays("", false); return; }
      const seq = g.seq;
      try {
        const r = await dbc.api("GET", dbc.wsPath("/find?seq=" + seq + "&" + viewParams(g.sort, g.desc, g.filter) + "&cols=" + g.vis.join(",") +
          "&row=" + g.cur.row + "&col=" + g.cur.col + "&dir=" + dir + "&next=" + (next ? 1 : 0) + "&q=" + encodeURIComponent(q)));
        if (r.seq !== g.seq) return; // another result is on the grid by now
        if (r.found) moveTo(r.row, r.col, false);
        findSays(!r.found ? "no match" : !r.wrapped ? "" : dir > 0 ? "wrapped to the top" : "wrapped to the end", !r.found);
      } catch (e) {
        if (seq === g.seq) findSays(e.message, true);
      }
    });
  }
  function findSays(text, miss) {
    findNote.textContent = text;
    findBar.classList.toggle("miss", miss);
  }
  function openFind() {
    findBar.hidden = false;
    findIn.focus();
    findIn.select(); // typing replaces the last find; Enter repeats it
  }
  function closeFind(back) {
    if (findBar.hidden) return false;
    const had = findBar.contains(document.activeElement);
    findBar.hidden = true;
    findSays("", false);
    if (back || had) root.focus({ preventScroll: true });
    return true;
  }
  findIn.addEventListener("input", () => findStep(1, false, ++findTyped));
  findBar.addEventListener("keydown", (e) => {
    const step = { Enter: e.shiftKey ? -1 : 1, ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (e.key === "Escape") closeFind(true);
    else if (step && e.target === findIn && !e.ctrlKey && !e.metaKey && !e.altKey) findStep(step, true);
    else return;
    e.preventDefault();
  });

  // ── the filter ─────────────────────────────────────────────────────────
  // Rows left out of the view (N-364), as hidden columns are. The server picks
  // them (workspace/filter.go), from every row where the page has a few
  // hundred, and a display row is from then on one of those kept: every
  // request that names a row carries the filter (viewParams).
  //
  //   │ 2  Cleo   Bengal   3                                            │
  //   │ ▽ breed is Bengal  [leo        ]                              ✕ │
  //       └ from the menu ┘  └ typed, in the columns shown
  //
  // f opens the line and typing narrows the rows; Enter goes back to them with
  // the filter on; Esc, there or here, clears it, and the cursor stays on its
  // row. The line is there for as long as the filter is: rows left out look
  // like rows that are not there. The TUI's is the same (tui/filter.go).
  const filterBar = el("div", { class: "gfind gfilter", hidden: "" });
  const filterIn = el("input", { type: "text", spellcheck: "false", autocomplete: "off", placeholder: "only rows with…", "aria-label": "Filter the rows of the result" });
  const filterTests = el("span", { class: "gftests" });
  filterBar.append(el("span", { "aria-hidden": "true" }, "▽"), filterTests, filterIn, el("span", { class: "gfnote" }, "Enter keeps it · Esc clears it"),
    findBtn("✕", "Clear the filter (Esc)", () => { unfilter(); root.focus({ preventScroll: true }); }));
  findBar.after(filterBar);

  // filtered takes filter f as the one page d came under, and draws its line.
  // The line stays while it is typed in, with nothing left in it too. The text
  // is written only for another filter than the one being typed.
  let asked = null, asks = 0; // the filter wanted, until its rows are here; and how many were
  function filtered(d, f) {
    asked = null;
    asks++;
    Object.assign(g, { filter: f || null, kept: d.kept || "", tests: d.tests || "" });
    drawFilter();
  }
  function drawFilter() {
    const typing = document.activeElement === filterIn;
    filterBar.hidden = !g.filter && !(typing && g.seq);
    if (!typing) filterIn.value = g.filter ? g.filter.q : "";
    filterTests.textContent = filterTests.title = g.tests;
    filterBar.classList.toggle("miss", !!g.filter && !g.total);
  }

  // setFilter asks for the rows { q, tests } keeps. The rows on screen stay
  // until those are here, one request at a time, and of the letters typed
  // meanwhile only the last is asked for.
  let filterQueue = Promise.resolve();
  function setFilter(want) {
    const on = want.q || want.tests.length;
    asked = on ? { q: want.q, tests: want.tests, hidden: want.q ? [...g.hidden].sort((a, b) => a - b) : [] } : { q: "", tests: [] };
    const n = ++asks, f = on ? asked : null;
    filterQueue = filterQueue.then(() => landFilter(n, f));
    return filterQueue;
  }
  async function landFilter(n, f) {
    if (n !== asks || !g.seq) return;
    const seq = g.seq, sort = g.sort, desc = g.desc;
    let d;
    try {
      d = await query(0, sort, desc, f, "&at=" + g.cur.row + filterParam("was", g.filter));
    } catch (e) {
      if (n === asks) { asked = null; dbc.tell("err", "could not filter the rows: " + e.message); }
      return;
    }
    if (n !== asks) return; // typed on, or another result is here
    if (!d || d.seq !== seq) { load(); return; }
    if (sort !== g.sort || desc !== g.desc) return landFilter(n, f); // sorted meanwhile
    Object.assign(g, { total: d.total, pages: new Map([[0, pageOf(d)]]), pending: new Set(), sel: false });
    g.cur.row = d.at || 0;
    g.anc = Object.assign({}, g.cur);
    filtered(d, f);
    layout(); // the gutter is as wide as the last row's number
    draw();   // now: the scroll below needs the new height
    ensureVisible();
    render();
    viewChanged();
  }
  const wanted = () => asked || g.filter || { q: "", tests: [] };
  const unfilter = () => setFilter({ q: "", tests: [] });
  // refilter is for a column hidden or shown under a text, which is looked for
  // in the columns shown
  function refilter() { if (wanted().q) setFilter(wanted()); }

  function openFilter() {
    const no = why() || (g.rows ? "" : "the result has no rows");
    if (no) { dbc.log("warn", no); return; }
    filterBar.hidden = false;
    filterIn.focus();
    filterIn.select();
  }

  // cellWhy says why the cursor's value cannot be filtered by. One the page has
  // only the head of is not: the filter travels in each request's address.
  function cellWhy() {
    if (why()) return why();
    const v = cellAt(g.cur.row, g.cur.col);
    if (v === undefined) return "no value under the cursor";
    return v !== null && isCut(g.pages.get(Math.floor(g.cur.row / PAGE)), g.cur.row, g.vis[g.cur.col]) ? "too long a value to filter by" : "";
  }
  // byCell keeps only the rows with the cursor's value, or with not the others.
  // The same test again is one, and its opposite takes its place (Filter.With).
  function byCell(not) {
    const no = cellWhy();
    if (no) { dbc.log("warn", no); return; }
    const v = cellAt(g.cur.row, g.cur.col), t = { col: g.vis[g.cur.col], not, value: v === null ? "" : v, null: v === null };
    const f = wanted();
    setFilter({ q: f.q, tests: [...f.tests.filter((o) => o.col !== t.col || o.value !== t.value || o.null !== t.null), t] });
  }

  function filterItems() {
    const no = cellWhy();
    return [{ label: "Only this value", why: no, act: () => byCell(false) },
      { label: "Not this value", why: no, act: () => byCell(true) },
      { label: "Filter the rows…", key: dbc.commands.keyOf("filter"), why: why(), act: openFilter },
      ...(g.filter ? [{ label: "Clear the filter", act: unfilter }] : [])];
  }

  // viewSize says how much of the result a copy or an export of every row in
  // view holds, in workspace.ViewSize's words.
  function viewSize() {
    if (g.kept) return (g.more ? "incomplete: " : "") + g.kept.replace(/, \d+ shown$/, "") + ", filtered";
    return g.more ? dbc.cutNote(g.rows) : dbc.plural(g.rows, "row");
  }

  filterIn.addEventListener("input", () => setFilter({ q: filterIn.value, tests: wanted().tests }));
  filterIn.addEventListener("blur", () => { if (!asked) drawFilter(); }); // left empty, it goes
  filterBar.addEventListener("keydown", (e) => {
    if (e.key === "Escape") unfilter();
    else if (e.target !== filterIn || !["Enter", "ArrowDown", "ArrowUp"].includes(e.key)) return;
    e.preventDefault();
    root.focus({ preventScroll: true });
  });

  // ── keys (the grid focused) ────────────────────────────────────────────
  root.addEventListener("keydown", (e) => {
    if (!g.seq || e.defaultPrevented) return;
    const k = e.key, shift = e.shiftKey, mod = e.ctrlKey || e.metaKey;
    const pageRows = Math.max(1, Math.floor((root.clientHeight - headH()) / rowH) - 1);
    // The arrows follow the SCREEN: down is the next line, whatever that
    // is. Upright a line is a row; transposed it is a column, and the rows
    // run across. vert/horiz move n that way (moveTo clamps, so ±Infinity
    // is "to the far end").
    const vert = (n) => (g.flip ? moveTo(g.cur.row, g.cur.col + n, shift) : moveTo(g.cur.row + n, g.cur.col, shift));
    const horiz = (n) => (g.flip ? moveTo(g.cur.row + n, g.cur.col, shift) : moveTo(g.cur.row, g.cur.col + n, shift));
    let done = true;
    if (mod) {
      if (k === "c" && !String(window.getSelection())) copy("plain", "sel");
      else if (k === "a") { g.anc = { row: 0, col: 0 }; g.cur = { row: g.total - 1, col: g.vis.length - 1 }; g.sel = true; render(); }
      else if (k === "Home") vert(-Infinity);
      else if (k === "End") vert(Infinity);
      else done = false;
    } else switch (k) {
      case "ArrowUp": vert(-1); break;
      case "ArrowDown": vert(1); break;
      case "ArrowLeft": horiz(-1); break;
      case "ArrowRight": horiz(1); break;
      case "PageUp": vert(-pageRows); break;
      case "PageDown": vert(pageRows); break;
      case "Home": horiz(-Infinity); break;
      case "End": horiz(Infinity); break;
      case "g": moveTo(0, g.cur.col, false); break;
      case "G": moveTo(g.total - 1, g.cur.col, false); break;
      case "/": openFind(); break;
      case "f": openFilter(); break;
      case "n": case "N": // the last find again, its line open or closed
        if (findIn.value) findStep(k === "n" ? 1 : -1, true); else openFind();
        break;
      case "Escape": // the find line, a selection, the filter, then the note over the grid (app.js)
        if (closeFind()) break;
        if (g.sel) { g.sel = false; render(); } else if (g.filter) unfilter();
        else done = !!(dbc.cmd.dismissNote && dbc.cmd.dismissNote());
        break;
      case "Enter": inspect(); break;
      case "d": follow(); break;
      case "y": copy("plain", "sel"); break;
      case "Y": copy("plain", "row"); break;
      case "-": hide(); break;
      case "+": showAll(); break;
      case "=": fit(g.cur.col); break;
      case "s": sortBy(g.cur.col); break;
      case "t": transpose(); break;
      case "p": dbc.cmd.showPlan(); break; // the TUI's p: over to the plan
      case "ContextMenu": case "c": {
        const r = root.getBoundingClientRect();
        if (g.flip) {
          gridMenu(r.left + g.fnW + g.cur.row * g.recW - root.scrollLeft + 10,
            r.top + rowH * (g.cur.col + 2) - root.scrollTop);
        } else {
          gridMenu(r.left + g.rnW + g.colX[g.cur.col] - root.scrollLeft + 10,
            r.top + headH() + rowH * (g.cur.row + 1) - root.scrollTop);
        }
        break;
      }
      default: done = false;
    }
    if (done) e.preventDefault();
  });

  document.getElementById("copy-btn").addEventListener("click", (e) => copyMenuAt(...under(e.currentTarget)));
  document.getElementById("export-btn").addEventListener("click", (e) => exportMenuAt(...under(e.currentTarget)));
  flipBtn.addEventListener("click", transpose);
  restBtn.addEventListener("click", () => { const at = under(restBtn); dbc.menu.open(...at, [restHead(), ...restItems(...at)]); });

  dbc.grid = {
    load, clear, hint, snapshot, restore, orient,
    focus: () => { if (!root.hidden) root.focus(); },
    showCursor: () => { if (g.seq && g.total) { ensureVisible(); render(); } }, // after the pane's height changed
    hasResult: () => !!g.seq,
    onView: (fn) => viewFns.push(fn),
    exportMenu: () => exportMenuAt(...under(document.getElementById("export-btn"))),
    isCut: () => !!g.more,
    getRest: (id) => getRest(id, ...under(document.getElementById("export-btn"))),
    transpose, byCell, unfilter, setRows,
    comfortable: () => rowH === COMFORTABLE,
    isFiltered: () => !!g.filter,
    hasRef: () => !!refHere(),
    info: () => g.info,
    // the view, for tests and for the assistant's context (chat.js)
    view: () => ({ seq: g.seq, sort: g.sort, desc: g.desc, filter: g.filter, total: g.total, hidden: [...g.hidden], vis: g.vis.slice(), flip: g.flip, recW: g.recW, fnW: g.fnW,
      cur: Object.assign({}, g.cur), sel: g.sel, bounds: bounds(), widths: g.vis.map(widthOf) }),
  };
  clear();
})();
