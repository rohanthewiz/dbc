// dbc web — the shared core every other module builds on: the API call, the
// log, the status bar, and the page's state. Loaded first; each module after
// it hangs its piece on window.dbc:
//
//   core.js    dbc.api, dbc.putLayout, dbc.log (one per connection), dbc.setStatus, dbc.state, dbc.cmd
//   ui.js      dbc.menu, dbc.modal, dbc.clip        (menus, dialogs, clipboard)
//   commands.js dbc.commands                        (the commands table: what each does, its keys)
//   editor.js  dbc.editor                           (textarea → Monaco)
//   grid.js    dbc.grid                             (the virtualized results grid)
//   plan.js    DbcPlan                              (the plan view, shared with the standalone page)
//   hl.js      dbc.hl                               (code-block syntax highlighting)
//   chat.js    dbc.chat                             (the assistant pane)
//   tabgroups.js dbc.groups                         (query-tab groups: the model and its menus)
//   palette.js dbc.palette                          (F1: find a command, a table, a script; every key)
//   app.js     boot, query tabs, the event stream, commands, keys
//
// dbc.cmd is the command table (run, stop, explain, history, …). app.js
// fills it; the editor's key bindings and the menus call through it, so a
// module never needs to know which other module implements a command.
(function () {
  "use strict";

  const dbc = (window.dbc = window.dbc || {});
  const $ = (id) => document.getElementById(id);

  dbc.state = {
    win: "",         // the window (this browser tab): its stream and assistant
    tab: null,       // the active query tab (app.js); its workspace is ws
    ws: "",          // the active query tab's workspace id
    active: "",      // the active connection
    driver: "",      // its driver, for the editor's SQL dialect
    busy: false,
    source: null,    // the EventSource
    attached: false, // the stream has opened at least once
  };

  dbc.cmd = {};

  // wsPath is a path under this tab's workspace.
  dbc.wsPath = (p) => "/api/v1/ws/" + dbc.state.ws + p;

  // ── the API ────────────────────────────────────────────────────────────
  // Every response is the {success, data, error} envelope. A refusal or a
  // failure throws an Error carrying the status and the server's words.
  //
  // signal (optional) is an AbortSignal. Aborting rejects the call with the
  // browser's AbortError, and the browser drops the request's connection,
  // so that connection is free for the next request (N-275). There is no
  // timeout of its own: a run, an explain or a dump may rightly take
  // minutes, so only a caller that knows its answer has gone stale (a
  // superseded completion) aborts.
  dbc.api = async function (method, path, body, signal) {
    const opts = { method, headers: {} };
    if (signal) opts.signal = signal;
    if (body !== undefined) {
      opts.headers["Content-Type"] = "application/json";
      opts.body = JSON.stringify(body);
    }
    const res = await fetch(path, opts);
    let env = {};
    try { env = await res.json(); } catch (_) { /* not JSON: a 403 text page */ }
    if (!res.ok || !env.success) {
      const err = new Error(env.error || res.status + " " + res.statusText);
      err.status = res.status;
      err.ask = env.ask; // a run's questions, which app.js's postRun puts
      err.params = env.params;
      throw err;
    }
    return env.data;
  };

  // putLayout writes layout values (PUT /api/v1/layout plus query, e.g.
  // app.js's ?win=), one write at a time and in the order asked. Each
  // write is a separate request, and the browser spreads requests over
  // several connections, so two sent back to back can reach the server in
  // either order — and the store keeps whichever lands last. Ctrl+B twice
  // in quick succession could leave "sideHidden" saved as "1" under an
  // open sidebar (folded again on the next load); a run of strip changes
  // could save an older "tabs" order or "groups" after a newer one
  // (N-120). Chaining them costs one round trip on localhost per queued
  // write. A write that fails does not stop the ones after it; its caller
  // still sees the error.
  //
  //   putLayout(a); putLayout(b); putLayout(c)   (in one tick)
  //   PUT a ──answered──► PUT b ──answered──► PUT c
  let layoutWrites = Promise.resolve();
  dbc.putLayout = function (values, query) {
    const p = layoutWrites.then(() => dbc.api("PUT", "/api/v1/layout" + (query || ""), values));
    layoutWrites = p.catch(() => {});
    return p;
  };

  // ── the log and the status bar ─────────────────────────────────────────
  // A LOG PER CONNECTION. The log pane shows the log of the active query
  // tab's connection, so what was said about pg is under pg and what was
  // said about lite under lite, and switching connections (or tabs) swaps
  // the lines shown. Each log is an array of line nodes kept off-screen
  // while another is shown — swapping is a replaceChildren, not a rebuild —
  // and lives for the page's life.
  //
  //   logs: "pg"   ─► [div, div, …]   ◄── shown (#log holds these nodes)
  //         "lite" ─► [div, …]
  //         ""     ─► the holding log: lines about no connection
  //         "\x01script:report.go" ─► a script's (app.js keys a script
  //                                   tab's log by its script, not the tab)
  //
  // A line names its log (the server stamps a run's lines with the
  // connection it ran on, so a pg run's outcome lands in pg's log even
  // after the tab moved to lite); without one, it goes to the log on
  // screen (dbc.logKey, set by app.js).
  //
  // The "" log is a HOLDING log: it takes lines only while it is the one
  // shown (no connection yet, or after a Disconnect), and when the pane
  // moves on to a connection its lines are folded into that connection's
  // log. Nothing is ever left in a log no screen shows: the page's first
  // words, before any connection, read on in the first connection's log.
  const LOG_MAX = 500; // per log: a long session must not grow the DOM forever
  const logs = new Map();
  let shownLog = "";
  const linesOf = (key) => {
    let l = logs.get(key);
    if (!l) logs.set(key, (l = []));
    return l;
  };
  // trim drops a log's oldest lines past LOG_MAX (from the screen too, when
  // it is the one shown)
  const trim = (lines) => { while (lines.length > LOG_MAX) lines.shift().remove(); };

  // logKey is the log a line with no connection of its own goes to: the
  // one on screen. app.js replaces it with the active query tab's.
  dbc.logKey = () => shownLog;

  // stickToEnd scrolls the shown log to its last line, once per frame
  // however many lines arrived in it (N-266). Reading scrollHeight forces
  // a layout, and it was read for every line: a script printing in a loop
  // laid the page out per line, which slowed the page's reading of the
  // stream and made the very burst that overflowed it worse. Appending a
  // node costs no layout; the one read happens when the frame is drawn
  // (or when the page is shown again, for a hidden one).
  let stickQueued = false;
  function stickToEnd() {
    if (stickQueued) return;
    stickQueued = true;
    requestAnimationFrame(() => {
      stickQueued = false;
      const log = $("log");
      log.scrollTop = log.scrollHeight;
    });
  }

  // log adds a line to log key. at, when given, is when the server sent it
  // (unix ms): a line drawn late — fetched after a dropped stream or a
  // reload (app.js catchUpLog) — shows its own time, not the drawing's.
  dbc.log = function (level, text, key, at) {
    if (key === undefined || key === null || key === "") key = dbc.logKey();
    if (key === "" && shownLog !== "") key = shownLog; // see the holding log above
    const line = document.createElement("div");
    const t = document.createElement("span");
    t.className = "t";
    t.textContent = (at ? new Date(at) : new Date()).toTimeString().slice(0, 8);
    const msg = document.createElement("span");
    msg.className = level || "info";
    msg.textContent = text;
    line.append(t, msg);
    const lines = linesOf(key);
    lines.push(line);
    if (key === shownLog) {
      $("log").append(line);
      trim(lines);
      stickToEnd();
    } else {
      trim(lines);
    }
    logged(key, level);
  };

  // logged tells app.js that a log changed: key's got a line of this level,
  // or, with neither, that the shown one is another or was emptied. It folds
  // the pane, and an error opens it.
  const logged = (key, level) => { if (dbc.onLog) dbc.onLog(key, level); };
  // logLast is the shown log's newest line: {at, text, level}, or null.
  dbc.logLast = () => {
    const l = linesOf(shownLog).at(-1);
    return l ? { at: l.firstChild.textContent, text: l.lastChild.textContent, level: l.lastChild.className } : null;
  };

  // showLog puts log key on screen, its header naming it (title: the
  // connection, a script's name; "" for none).
  dbc.showLog = function (key, title) {
    key = key || "";
    if (key !== shownLog && shownLog === "" && key !== "") {
      // leaving the holding log for a connection's: its lines go along
      const held = linesOf("");
      if (held.length) {
        const into = linesOf(key);
        into.push(...held.splice(0));
        trim(into);
      }
    }
    shownLog = key;
    const log = $("log");
    log.replaceChildren(...linesOf(key));
    log.scrollTop = log.scrollHeight;
    const h = $("log-conn");
    if (h) h.textContent = title ? "· " + title : "";
    logged();
  };

  // logText is the shown log as plain text, a line each: "HH:MM:SS message".
  dbc.logText = () => linesOf(shownLog).map((l) => l.textContent.slice(0, 8) + " " + l.textContent.slice(8)).join("\n");

  // clearLog empties the shown log, and only it.
  dbc.clearLog = function () {
    linesOf(shownLog).length = 0;
    $("log").replaceChildren();
    logged();
  };

  // moveLog moves log from's lines to log to — a script's log following
  // its rename. They are APPENDED to whatever to already holds rather than
  // replacing it, for two reasons:
  //   - a rename is applied twice in the window that made it (its response
  //     and its "scripts" event, scripts.js renamed); the second move finds
  //     from empty, and an append of nothing leaves to as the first made it,
  //     where a replace would wipe it;
  //   - to may already hold lines (a trashed script of that name whose tab
  //     is still open), and nothing in a log is dropped but by its ✕ clear.
  // The shown log follows the move, so a script tab on screen keeps showing
  // its lines (its header is the caller's: showLog with the new title).
  dbc.moveLog = function (from, to) {
    if (from === to || from === "" || to === "") return; // the holding log is not a script's
    const moved = logs.get(from);
    logs.delete(from);
    if (moved && moved.length) {
      const into = linesOf(to);
      into.push(...moved);
      trim(into);
    }
    if (shownLog === from) shownLog = to;
    if (shownLog === to) {
      const log = $("log");
      log.replaceChildren(...linesOf(to));
      log.scrollTop = log.scrollHeight;
    }
  };

  // setStatus writes the status bar — the active query tab's — and keeps
  // it with the tab, so switching back shows what it last said.
  //
  // It also hands the text to announce, for a screen reader. The visible
  // bar is not itself a live region: a running query rewrites it on every
  // tick (the time so far) and a pipeline run on every node's progress,
  // which a reader would speak over and over. Those callers pass quiet, and
  // their spell is heard as its first line ("running…") and its last
  // ("done · 3 rows"). An error is spoken even when quiet.
  dbc.setStatus = function (text, level, quiet) {
    const s = $("status");
    s.textContent = text;
    s.className = level || "";
    if (dbc.state.tab) Object.assign(dbc.state.tab, { status: text, level: level || "" });
    if (!quiet || level === "err") announce(text);
  };

  // announce writes text into #announce, a visually hidden role=status
  // region (polite: spoken when the reader is idle, not over what it is
  // reading). A region speaks a CHANGE, so the same line twice in a row —
  // two runs that both end "done · 1 row" — would be heard once; the copy
  // alternates a trailing no-break space so every call differs from the
  // last.
  let announceFlip = false;
  function announce(text) {
    const a = $("announce");
    if (!a) return;
    announceFlip = !announceFlip;
    a.textContent = text + (announceFlip ? "\u00a0" : "");
  }

  // tell is for the outcome of something done that leaves no other mark on the
  // page: a copy, a download, and why one failed. It logs text, as log does,
  // and says it (or short, when the log's line runs on) in one line at the
  // right of the status bar, where the log may be folded or out of the eye's
  // way:
  //
  //   done · 8 rows                     copied 3×4 cells ✕ ⌨ keys
  //
  // It is in the bar, in place of the key hints, rather than a box over the
  // page: there is nothing under it to cover, and it may stay. Good news goes
  // by itself; an error stays until its ✕ or the next line, which is about
  // something done since. Not for the server's own news: that is the log's.
  let noteTimer = 0;
  dbc.tell = function (level, text, short) {
    dbc.log(level, text);
    const n = $("note"), msg = short || text;
    if (!n) return;
    clearTimeout(noteTimer);
    n.className = level;
    n.firstElementChild.textContent = msg;
    n.title = text; // whole, where the bar cuts it
    n.hidden = false;
    announce(msg);
    if (level !== "err") noteTimer = setTimeout(dropNote, 5000);
  };
  function dropNote() {
    clearTimeout(noteTimer);
    $("note").hidden = true;
  }
  if ($("note")) {
    const x = $("note").lastElementChild;
    // the press keeps the focus where it is: on the grid, in a dialog
    x.addEventListener("mousedown", (e) => e.preventDefault());
    x.addEventListener("click", dropNote);
  }

  // el builds an element: el("div", "cls", "text") or el("div", {class, title, …}, child…)
  dbc.el = function (tag, attrs, ...kids) {
    const e = document.createElement(tag);
    if (typeof attrs === "string") e.className = attrs;
    else if (attrs) for (const k in attrs) {
      if (k === "class") e.className = attrs[k];
      else if (k === "text") e.textContent = attrs[k];
      else if (attrs[k] !== undefined && attrs[k] !== null && attrs[k] !== false) e.setAttribute(k, attrs[k]);
    }
    for (const k of kids) if (k !== null && k !== undefined) e.append(k);
    return e;
  };

  // firstRows counts the rows of a result cut at max_rows, where a plain
  // "1000 rows" would read as all of them; cutNote is what a copy or an
  // export of one says of itself. export/cut.go's CutRows and CutNote.
  dbc.firstRows = (n) => n === 1 ? "first row" : "first " + n.toLocaleString("en-US") + " rows";
  dbc.cutNote = (n) => "incomplete: the " + dbc.firstRows(n);
  // rows is a row count in words, "1 row" or "42 rows" (model.CountRows);
  // text is the number as shown, when that is not n itself ("12.3k").
  dbc.rows = (n, text) => (text === undefined ? n : text) + (Number(n) === 1 ? " row" : " rows");
  dbc.plural = (n, word) => n === 1 ? "1 " + word : n + " " + word + "s";
})();
