// dbc web — the page's commands: what each one does, and which key gives it.
//
//   the table (Go, package commands) ──► <script id="commands"> ──► here
//
//   a key on the page ─► key(e) ────────┐
//   a key in Monaco   ─► everywhere() ──┼─► give(id) ─► acts[id]
//   the palette (F1)  ─► perform(c) ────┤
//                                       └─► a pane's own command: focus the
//                                           pane, press its key there
//
// The names, the chords and the keys list are the table's, which the TUI
// reads too, so a chord is spelled in one place. What a command DOES is in
// acts below. The grid's, the result tabs' and the plan's single letters
// stay in those modules' own switches, beside the movement keys, and the
// palette presses them; web/commands_test.go holds the table, acts and the
// switches to each other.
(function () {
  "use strict";

  const dbc = window.dbc, state = dbc.state;
  const $ = (id) => document.getElementById(id);
  const table = JSON.parse($("commands").textContent);
  const byId = new Map(table.commands.map((c) => [c.id, c]));

  const fileTab = () => !!(state.tab && (state.tab.script || state.tab.pipeline || state.tab.job));
  const editor = (id) => () => dbc.editor.trigger(id);
  // the sidebar's, which is brought back first when it is folded away
  const side = (fn) => () => { dbc.cmd.showSidebar(); fn(); };

  // acts carries out each command that has no pane's key to press. The
  // functions are looked up when it is given: the modules that make them
  // load after this one.
  const acts = {
    run: () => dbc.cmd.run(false),
    "run-all": () => dbc.cmd.run(true),
    explain: () => dbc.cmd.explain(false),
    analyze: () => dbc.cmd.explain(true),
    stop: () => dbc.cmd.stop(),
    commit: () => dbc.cmd.endTx(true),
    rollback: () => dbc.cmd.endTx(false),
    format: () => dbc.editor.format(),
    suggest: editor("editor.action.triggerSuggest"),
    snippets: () => dbc.snippets.open(),
    definition: editor("editor.action.revealDefinition"),
    usages: editor("dbc.goToUsages"),
    rename: editor("editor.action.rename"),
    error: () => dbc.cmd.gotoError(),
    undo: editor("undo"),
    redo: editor("redo"),
    "select-all": editor("editor.action.selectAll"),
    fold: editor("editor.fold"),
    unfold: editor("editor.unfold"),
    save: () => dbc.cmd.save(),
    check: () => dbc.cmd.check(),
    history: () => dbc.cmd.history(),
    export: () => dbc.cmd.exportMenu(),
    "fetch-more": () => dbc.grid.getRest("fetch-more"),
    "fetch-all": () => dbc.grid.getRest("fetch-all"),
    "export-all": () => { dbc.cmd.showResults(); dbc.grid.getRest("export-all"); },
    "only-value": () => { dbc.cmd.showResults(); dbc.grid.byCell(false); },
    "not-value": () => { dbc.cmd.showResults(); dbc.grid.byCell(true); },
    unfilter: () => dbc.grid.unfilter(),
    "row-height": () => dbc.cmd.toggleRows(),
    scripts: () => dbc.cmd.scripts(),
    runs: () => dbc.cmd.runs(),
    chat: () => dbc.cmd.assistant(),
    learn: () => dbc.learn.toggle(),
    sidebar: () => dbc.cmd.toggleSidebar(),
    theme: () => dbc.cmd.toggleTheme(),
    keys: () => dbc.palette.open(),
    "new-tab": () => dbc.cmd.newTab(),
    "close-tab": () => dbc.cmd.closeTab(),
    "new-console": () => dbc.cmd.newConsole(),
    "next-console": () => dbc.cmd.nextConsole(),
    design: () => dbc.cmd.newDesign(),
    designs: () => dbc.cmd.savedDesigns(),
    "new-script": () => dbc.cmd.newScript(),
    "new-pipeline": () => dbc.cmd.newPipeline(),
    "new-job": () => dbc.cmd.newJob(),
    "add-conn": () => dbc.conns.openAdd(),
    docker: () => dbc.conns.openPGDocker(),
    disconnect: () => dbc.cmd.disconnect(),
    refresh: () => dbc.cmd.refresh(),
    "find-table": side(() => dbc.cmd.focusTables()),
    "erd-all": () => dbc.erd.open(""),
    counts: side(() => $("row-counts").click()),
    "show-plan": () => dbc.cmd.showPlan(),
    "next-pane": () => dbc.cmd.stepPane(1),
    "prev-pane": () => dbc.cmd.stepPane(-1),
    "copy-log": () => dbc.clip.copyText(dbc.logText(), "the log"),
    "log-fold": () => dbc.cmd.toggleLog(),
    "clear-log": () => dbc.clearLog(),
  };

  // OF_TAB are the results' commands that are about the result tab, which a
  // statement with no rows has too, or the whole pane; the others need a grid.
  const OF_TAB = new Set(["rerun", "pin", "share", "close-result", "prev-result", "next-result", "zoom"]);

  // has says whether each need of the table's is met, for command c.
  const has = {
    // a script, a pipeline or a job names its own connections
    conn: (c) => !!state.active || (fileTab() && c.id.startsWith("run")),
    result: (c) => (OF_TAB.has(c.id) ? !!dbc.cmd.resultTab() : dbc.grid.hasResult()),
    plan: () => dbc.cmd.hasPlan(),
    cut: () => dbc.grid.isCut(),
    filter: () => dbc.grid.isFiltered(),
    ref: () => dbc.grid.hasRef(),
    spot: () => dbc.cmd.hasSpot(),
    // a pipeline's and a job's runs are not the workspace's, which the Stop
    // button follows
    run: () => !$("stop").disabled || !!(state.tab && (state.tab.pipeline || state.tab.job)),
    tx: () => !!(state.tab && state.tab.held && state.tab.held.tx),
    tab: () => dbc.cmd.tabCount() > 1,
    // a design writes SQL to run and explain, and has no text of its own
    sql: (c) => !fileTab() && !(state.tab && state.tab.design && c.id !== "explain" && c.id !== "analyze"),
    file: fileTab,
  };

  // lacks says why command c cannot run now, "" when it can.
  function lacks(c) {
    const n = (c.needs || []).find((x) => has[x] && !has[x](c));
    return n ? table.why[n] : "";
  }

  // give carries out a command that works everywhere. It does not ask
  // lacks: what the act itself says to a key pressed too early (which tab,
  // which connection) is more use than the table's few words.
  function give(id) { acts[id](); }

  // perform carries out command c from anywhere, a pane's own by pressing
  // its key in the pane: the palette and the key then cannot differ.
  function perform(c) {
    if (acts[c.id]) { give(c.id); return; }
    const chord = c.chords[0], key = chord === "enter" ? "Enter" : chord;
    let at = document; // the plan's keys are the page's while it is on screen (planview.js)
    if (c.in === "plan") {
      dbc.cmd.showPlan();
      if (document.activeElement) document.activeElement.blur();
    } else {
      // a result tab's keys work over the plan too, and leave it there
      if (!OF_TAB.has(c.id)) dbc.cmd.showResults();
      dbc.grid.focus();
      const grid = $("grid");
      at = grid.contains(document.activeElement) ? document.activeElement : $("results");
    }
    at.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
  }

  // ── keys ───────────────────────────────────────────────────────────────

  // norm writes a chord the one way it is looked up by: Ctrl, Alt, Shift,
  // then the key. The table writes them as they are shown (Shift+Alt+F).
  function norm(chord) {
    if (chord.length === 1) return chord;
    const parts = chord.split("+"), key = parts.pop();
    return ["ctrl", "alt", "shift"].filter((m) => parts.includes(m)).concat(key).join("+");
  }

  // everywhere are the commands with a key that works in the whole page:
  // [{id, chord}], for this module's own listener and for Monaco's bindings
  // (editor.js bindKeys). An editor command's key is Monaco's own, and a
  // pane's its module's.
  const everywhere = [];
  for (const c of table.commands) {
    if (c.in || !acts[c.id]) continue;
    for (const chord of c.chords || []) everywhere.push({ id: c.id, chord: norm(chord) });
  }
  const byChord = new Map(everywhere.map(({ id, chord }) => [chord, id]));

  // chordOf is the key press e as norm writes it. ⌘ is Ctrl on a Mac. With
  // Alt the key is e.code's: a Mac's Alt+T types "†". With Ctrl it is the
  // letter itself, so a chord is where the keyboard's layout has it. A
  // character standing alone is as typed: Shift is in it already.
  function chordOf(e) {
    const ctrl = e.ctrlKey || e.metaKey;
    let key = e.key;
    if (e.altKey && /^Key[A-Z]$/.test(e.code)) key = e.code.slice(3);
    if (key.length === 1 && !ctrl && !e.altKey) return key;
    return (ctrl ? "ctrl+" : "") + (e.altKey ? "alt+" : "") + (e.shiftKey ? "shift+" : "") + key.toLowerCase();
  }

  // typing is whether a key is going into text — where "?" is a character,
  // not a request for help.
  const typing = (t) => !!t && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName));

  // leaves says when a page-wide key is not the command's after all, and
  // goes on to mean what it does in a browser. Ctrl+X is the one bent to
  // fit: with a selection it is cut, so it explains only from the editor
  // with nothing selected, or from a design outside its fields; Ctrl+Shift+X
  // and Alt+X from the same places. In Monaco the same rules are its "when"
  // (editor.js bindKeys).
  const noExplain = (e) => fileTab() ||
    !(state.tab && state.tab.design ? !typing(e.target) : dbc.editor.hasFocus());
  const leaves = {
    keys: (e) => e.key === "?" && typing(e.target),
    explain: (e) => noExplain(e) || !!dbc.editor.selection(),
    analyze: noExplain,
    // a letter with an accent on a Mac, in any other field
    format: (e) => fileTab() || (typing(e.target) && !dbc.editor.hasFocus()),
  };

  // key gives the command e's chord means everywhere on the page, and says
  // whether there was one.
  function key(e) {
    const id = byChord.get(chordOf(e));
    if (!id || (leaves[id] && leaves[id](e))) return false;
    e.preventDefault();
    give(id);
    return true;
  }

  dbc.commands = {
    all: table.commands, get: (id) => byId.get(id), keys: table.keys, acts, everywhere, lacks, give, perform, key, chordOf,
    // keyOf is the key shown beside a menu row that gives command id
    keyOf: (id) => (byId.get(id) || {}).key || "",
  };
})();
