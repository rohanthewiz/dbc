// dbc web — the SQL editor: a <textarea>, upgraded to Monaco once it loads.
//
// THE TEXTAREA IS THE SOURCE OF TRUTH (gonotes' pattern). The page works the
// moment it loads, with the plain textarea; Monaco is loaded right after,
// from the copy embedded in the binary (scripts/vendor_monaco.sh — never a
// CDN: dbc works offline and the CSP allows only this server), and takes
// over the same text. While Monaco is up, every edit is mirrored back into
// the textarea, so the tab autosave and anything else reading the textarea
// keep working, and if Monaco fails to load nothing is lost — the textarea
// just stays.
//
//   textarea.value ──(load)──► Monaco model ──onDidChangeModelContent──┐
//        ▲                                                             │
//        └──────────── mirrored, + an "input" event ◄──────────────────┘
//
// Offsets are UTF-16 code units everywhere here — JavaScript string
// indexes, which is also what Monaco's getOffsetAt returns — and the server
// converts them to bytes (web/api.go byteOffset).
//
// THE STATEMENT UNDER THE CARET is marked in the gutter, as the TUI marks
// it, so it is plain which statement Ctrl+Enter will run. The server finds
// it (POST /api/v1/stmt) with the very splitter a run uses, rather than a
// JavaScript copy of it that would disagree about some quote one day.
//
// COMPLETIONS come from the server for the same reason (POST
// /api/v1/ws/:id/complete, package sqlcomplete): the columns of the tables
// the statement names, join clauses from foreign keys, the tables after
// FROM, the dialect's keywords, functions and types — the rules the TUI's
// popup follows, computed once in Go from the connection's schema. Monaco
// asks as a word starts and after "." or "::", and filters what came back
// as the word grows; a list the server cut short (incomplete) is asked for
// again on each keystroke instead.
//
// GO TO DEFINITION, USAGES AND RENAME of a table alias, a CTE name or a
// column the statement names (a CTE's output column, a select alias) come
// from the server too (POST /api/v1/ws/:id/symbol and …/rename), from the
// scanner completion reads the statement with: F12, Shift+F12 and F2.
//
// FOLDING. Each statement that spans lines folds to its first line of code,
// and so does each multi-line (…) inside it — a CTE's body, a subquery —
// from the gutter's arrows, Ctrl+Shift+[ and ], or the right-click menu's
// Fold rows. The ranges are the server's (POST /api/v1/folds,
// sqlsplit.Folds), from the splitter a run uses: a folded statement is
// exactly what Ctrl+Enter on it runs. Script and pipeline tabs keep
// Monaco's own indentation folding.
//
// SCRIPT TABS edit Go, not SQL (scripts.js). Their documents are opened
// with a FIXED language ("go"): the connection's dialect (setDriver) never
// touches them, the statement marker and the SQL providers leave them
// alone, and the chords that mean something only for SQL (Ctrl+X explain)
// step aside through the dbcScript context key, so Monaco's own Ctrl+X
// (cut the line) works there. Go completion, hover and the check's
// markers are scripts.js's, hung on the editor through ready() and
// setMarkers().
(function () {
  "use strict";

  const dbc = window.dbc;
  // Keep in sync with scripts/vendor_monaco.sh.
  const MONACO_VERSION = "0.52.2";
  const BASE = "/static/vendor/monaco";

  const wrap = document.getElementById("editor-wrap");
  const ta = document.getElementById("editor");
  const host = document.getElementById("monaco");

  let ed = null;         // the Monaco editor, once loaded
  let decos = null;      // its statement-marker decorations
  let lang = "sql";
  const changeFns = [];
  const menuFns = [];   // onMenu callbacks: open the editor's right-click menu at (x, y)

  // ONE DOCUMENT PER QUERY TAB. With Monaco, each tab gets its own model,
  // so switching tabs keeps each one's undo history, cursor and scroll —
  // swapping the text in and out of one model would throw all three away.
  // With consoles the document is the console's (app.js docOf), and it
  // outlives the tabs showing it (app.js leaveDoc), so a console swapped
  // out and back keeps all three too. The plain textarea has no such state
  // to keep, so it just swaps text.
  const docs = new Map(); // tab key → {model, view}
  let docKey = "";
  // fixed: document key → its language, for a document that is not SQL (a
  // script tab's "go"). Kept apart from docs so the plain textarea, which
  // has no models, still knows what the document on screen is.
  const fixed = new Map();
  const readyFns = []; // ready(fn) callbacks waiting for Monaco
  let scriptCtx = null; // the dbcScript context key, once Monaco is up
  // dbcSnippetWord: the word the caret ends names a snippet of the
  // document's language (snippetLang), so Tab expands it; once Monaco is up
  let snipCtx = null;
  // snipCmd: the command a completion list's snippet row runs once picked
  // (bindKeys), to expand the name it inserted
  let snipCmd = null;
  let warmed = "";   // the connection completions were last warmed for
  let lastNote = ""; // the last completion note logged, so it is logged once
  // minis: the models of the small editors mini() makes (a pipeline
  // inspector's code fields), each with its options. The workspace's SQL
  // providers do not ask the tab's workspace for them: a pipeline tab has
  // no connection — its nodes name their own. Completion asks by that
  // connection instead (opts.conn, POST /api/v1/conn-complete); go to
  // definition and rename skip them.
  const minis = new WeakMap();

  // prompt is what an empty document says, the TUI's words for SQL.
  const prompt = (go) => go ? "func Run(s *sdb.S) error { … }" : "Type SQL here, then Ctrl+Enter (or ▶ Run) to run it…";

  // ── the API the rest of the page uses ─────────────────────────────────
  const api = {
    text: () => (ed ? ed.getValue() : ta.value),
    setText(s) {
      if (ed) ed.setValue(s);
      else ta.value = s;
      ta.value = s;
    },
    // caret is the UTF-16 offset of the caret (the selection's active end)
    caret() {
      if (!ed) return ta.selectionStart;
      return ed.getModel().getOffsetAt(ed.getPosition());
    },
    selection() {
      if (!ed) return ta.value.slice(ta.selectionStart, ta.selectionEnd);
      const sel = ed.getSelection();
      return sel ? ed.getModel().getValueInRange(sel) : "";
    },
    // goTo puts the caret at a UTF-16 offset, in view, with the keyboard
    goTo(at) {
      if (ed) {
        const pos = ed.getModel().getPositionAt(at);
        ed.setPosition(pos);
        ed.revealPositionInCenterIfOutsideViewport(pos);
        ed.focus();
        return;
      }
      ta.focus();
      ta.setSelectionRange(at, at);
    },
    // insert replaces the selection (or inserts at the caret) with s, and
    // takes the keyboard to the editor, or with stay leaves it where it is
    insert(s, stay) {
      if (ed) {
        ed.executeEdits("dbc", [{ range: ed.getSelection(), text: s, forceMoveMarkers: true }]);
        ed.pushUndoStop();
        if (!stay) ed.focus();
        return;
      }
      if (!stay) ta.focus();
      ta.setRangeText(s, ta.selectionStart, ta.selectionEnd, "end");
      ta.dispatchEvent(new Event("input"));
    },
    // appendStatement puts sql on a line of its own after the buffer, so it
    // neither lands inside the statement being tuned nor runs with it by
    // accident — the TUI's rule for a finding's suggested SQL.
    appendStatement(sql) {
      const text = api.text();
      let sep = "";
      if (text.trim() !== "") {
        sep = text.endsWith("\n") ? "\n" : "\n\n";
        if (!text.trim().endsWith(";")) sep = ";" + sep;
      }
      const at = text.length;
      if (ed) {
        const m = ed.getModel(), pos = m.getPositionAt(at);
        ed.executeEdits("dbc", [{ range: new monaco.Range(pos.lineNumber, pos.column, pos.lineNumber, pos.column), text: sep + sql }]);
        ed.pushUndoStop();
        const end = m.getPositionAt(api.text().length);
        ed.setPosition(end);
        ed.revealPositionInCenter(end);
        ed.focus();
        return;
      }
      ta.focus();
      ta.setRangeText(sep + sql, at, at, "end");
      ta.dispatchEvent(new Event("input"));
    },
    focus: () => (ed ? ed.focus() : ta.focus()),
    // showCaret brings the caret's line into view after the pane's height
    // changed. Monaco measures its box at the next frame, so it is told to now.
    showCaret() {
      if (!ed) return;
      ed.layout();
      ed.revealPositionInCenterIfOutsideViewport(ed.getPosition());
    },
    hasFocus: () => (ed ? ed.hasTextFocus() : document.activeElement === ta),
    onChange: (fn) => changeFns.push(fn),
    // ── the right-click menu ──
    // onMenu(fn): fn(x, y) opens the editor's menu at those client
    // coordinates — app.js editorMenu, dbc's own menu (ui.js), the TUI's
    // editor menu row for row. Monaco's built-in menu is off (contextmenu:
    // false in start) and this replaces it: Monaco's could neither say why
    // a row cannot run nor name what Run would run, and it looked like no
    // other menu on the page. The plain textarea keeps the browser's menu:
    // its Cut, Copy and Paste are the textarea's own, and nothing else
    // there could act on a statement any differently from the toolbar.
    onMenu: (fn) => menuFns.push(fn),
    // trigger runs one of Monaco's editor actions by id — the rows the
    // replaced menu offered (undo, rename, the command palette, …) — on
    // the editor, focused, as a pick from its own menu would.
    trigger(id) {
      if (!ed) return;
      ed.focus();
      ed.trigger("dbc", id, null);
    },
    // format formats the selection when there is one, as the TUI's ⌥⇧F
    // does (Monaco's Format Document ignores it), else the whole buffer.
    // Shift+Alt+F is Monaco's own key on Windows and macOS, but Linux's is
    // Ctrl+Shift+I: bound from the table, it is one key everywhere. Script
    // and pipeline tabs (Go, dbcjson) have no formatter, so there it does
    // nothing.
    format() {
      const s = ed && ed.getSelection();
      this.trigger(s && !s.isEmpty() ? "editor.action.formatSelection" : "editor.action.formatDocument");
    },
    // cut and paste are the menu's clipboard rows (copy is the selection
    // through dbc.clip.copyText). Monaco's own clipboard actions are not
    // used: run from outside a keystroke, their copy and cut go through
    // document.execCommand, which a browser may refuse silently. These go
    // through the async Clipboard API, and say so when it is refused.
    cut() {
      if (!ed) return;
      const sel = ed.getSelection();
      const text = sel ? ed.getModel().getValueInRange(sel) : "";
      if (!text) return;
      // the range is taken now: the write is async, and the selection
      // could move before it resolves. Removed only once the text is
      // safely on the clipboard — a refused write must not lose it.
      dbc.clip.copy({ text }, false).then(() => {
        ed.executeEdits("dbc", [{ range: sel, text: "", forceMoveMarkers: true }]);
        ed.pushUndoStop();
        ed.focus();
        dbc.log("ok", "cut the selection");
      }, (e) => dbc.tell("err", "cut failed: " + e.message));
    },
    // undoable: whether Undo and Redo would change anything, so the
    // menu's rows can say "nothing to undo" rather than do nothing
    undoable() {
      const m = ed && ed.getModel();
      return { undo: !!(m && m.canUndo()), redo: !!(m && m.canRedo()) };
    },
    paste() {
      if (!navigator.clipboard || !navigator.clipboard.readText) {
        dbc.log("warn", "this browser does not let a page read the clipboard — paste with Ctrl+V");
        return;
      }
      navigator.clipboard.readText().then((t) => { if (t) api.insert(t); else api.focus(); },
        () => dbc.log("warn", "the browser would not hand over the clipboard — paste with Ctrl+V"));
    },
    // setDriver picks the SQL dialect Monaco colors: pgsql and mysql know
    // their own keywords and quoting; everything else is generic sql.
    setDriver(driver) {
      lang = api.langOf(driver);
      if (ed && !fixed.has(docKey)) monaco.editor.setModelLanguage(ed.getModel(), lang);
    },
    // langOf is the Monaco SQL language for a driver: setDriver's, and a
    // pipeline node's sql field's (by the driver of the conn it names)
    langOf: (driver) => (/postgres|pgx|cockroach/.test(driver || "") ? "pgsql" : /mysql|maria/.test(driver || "") ? "mysql" : "sql"),
    setHeight(px) {
      wrap.style.height = px + "px";
    },
    height: () => wrap.getBoundingClientRect().height,
    isMonaco: () => !!ed,
    element: wrap,
    // useDoc shows query tab key's document, creating it with text the
    // first time. It fires no change: switching tabs edits nothing.
    // language fixes the document's language ("go" for a script tab); left
    // out, the document is SQL in the connection's dialect.
    useDoc(key, text, language) {
      if (language) fixed.set(key, language);
      if (key === docKey) return;
      const go = fixed.get(key) === "go";
      ta.placeholder = prompt(go);
      ta.setAttribute("aria-label", go ? "Go script editor" : "SQL editor");
      if (!ed) {
        ta.value = text;
        docKey = key;
        return;
      }
      const cur = docs.get(docKey);
      if (cur) cur.view = ed.saveViewState();
      let d = docs.get(key);
      if (!d) {
        d = { model: newModel(text, key), view: null };
        docs.set(key, d);
      }
      docKey = key;
      monaco.editor.setModelLanguage(d.model, fixed.get(key) || lang);
      ed.setModel(d.model);
      ed.updateOptions({ placeholder: prompt(go) });
      if (d.view) ed.restoreViewState(d.view);
      ta.value = ed.getValue();
      scriptCtx.set(go);
      updateSnipCtx();
      scheduleMark();
    },
    // isScript: the document on screen is a script's (Go)
    isScript: () => fixed.get(docKey) === "go",
    // snippetLang: the language of the snippets the document on screen
    // expands — "sql" or "go" — or "" for one that has none (see
    // snippetLang below)
    snippetLang: () => snippetLang(),
    // snippetSuggestions: the Go completion provider's snippet rows
    // (scripts.js), built here where the expand command lives
    snippetSuggestions: (model, pos) => snippetSuggestions(model, pos),
    // insertSnippet is the snippets dialog's pick (snippets.js): the
    // snippet called name in place of the selection — its $SELECTION$ —
    // or at the caret
    insertSnippet(name) {
      if (!ed) {
        expandPlain(name);
        return;
      }
      expandSnippet(name, ed.getSelection(), true);
    },
    // snippetsChanged re-reads whether Tab would expand the word at the
    // caret, after the list of snippets changed (snippets.js)
    snippetsChanged: () => updateSnipCtx(),
    // setMarkers puts a check's diagnostics (script.Diag: line, col,
    // severity, msg) on key's document as Monaco markers — squiggles, the
    // hover's message, F8 to walk them. A document not open (or the plain
    // textarea, which cannot draw them) is skipped; the next check after
    // it opens marks it.
    //
    // A squiggle alone is easy to miss, and its message waits behind a
    // hover. So, as ced draws a Go error, each diagnosed line also gets
    // decorations (diagDecos) that need no gesture:
    //
    //	 ● 	println("Hello, World!"[)]   × missing ',' before newline in argument list
    //	 │                         └┬┘   └── the message, after the line's end
    //	 └ a dot in the gutter      └ a box around where the error is
    //
    // Every diagnosed line shows its message, not just the caret's (ced's
    // rule, made for gopls's dozens of findings): a check here reports at
    // most ten syntax errors, or one compile error and a lint or two, so
    // the lines stay readable — and the point is to see an error without
    // first putting the caret on it.
    //
    // A failed statement's error (app.js drawSpot) is one too, but says where
    // by offsets, x.span: [from, to), rather than by line and col. With
    // x.whole the engine named no place in it: its lines get a bar in the
    // gutter, and nothing is boxed or underlined.
    setMarkers(key, diags) {
      const d = docs.get(key);
      if (!ed || !d) return;
      const m = d.model, S = monaco.MarkerSeverity;
      const at = (diags || []).map((x) => ({ x, r: diagRange(m, x) }));
      monaco.editor.setModelMarkers(m, "dbc", at.filter(({ x }) => !x.whole).map(({ x, r }) => ({
        severity: x.severity === "error" ? S.Error : S.Warning, message: x.msg, ...r,
      })));
      d.diagIds = m.deltaDecorations(d.diagIds || [], diagDecos(m, at));
    },
    // ready runs fn(monaco) once Monaco has loaded — at once if it has. A
    // page whose Monaco never loads never calls it (the textarea has no
    // completion to offer anyway).
    ready(fn) {
      if (ed) fn(window.monaco);
      else readyFns.push(fn);
    },
    // dropDoc forgets a document no tab will show again: a closed tab's
    // own, or a deleted console's. The one on screen is never dropped.
    dropDoc(key) {
      const d = docs.get(key);
      if (d && key !== docKey) { d.model.dispose(); docs.delete(key); }
      if (key !== docKey) fixed.delete(key);
    },
    // A document is a query tab's own, or — with consoles — a console's,
    // shared by every tab of the window showing that console (app.js
    // docOf). The three below let app.js reach one that is not on screen.
    //
    // docKey is the key of the document on screen.
    docKey: () => docKey,
    // docText is key's text: the editor's for the one on screen, the
    // model's for another; null for a document the textarea editor does
    // not keep (it has one text, swapped on useDoc) or never opened.
    docText(key) {
      if (key === docKey) return api.text();
      const d = docs.get(key);
      return d ? d.model.getValue() : null;
    },
    // replaceDoc puts text in key's document as ONE EDIT, so Ctrl+Z brings
    // back what it replaced: a console saved elsewhere lands this way, and
    // the user's own version is an undo away. A document not opened yet
    // is left alone; it will be opened with the new text. Firing the
    // change (on screen) lets the page save what the user undoes to.
    replaceDoc(key, text) {
      const d = docs.get(key);
      if (ed && d) {
        if (d.model.getValue() === text) return;
        d.model.pushEditOperations([], [{ range: d.model.getFullModelRange(), text }], () => null);
        d.model.pushStackElement();
        return;
      }
      if (key === docKey) { ta.value = text; }
    },
    // renameDoc moves key's document to a new key (a console renamed),
    // keeping its undo history, caret and scroll.
    renameDoc(from, to) {
      const d = docs.get(from);
      if (d && !docs.has(to)) { docs.delete(from); docs.set(to, d); }
      if (fixed.has(from) && !fixed.has(to)) { fixed.set(to, fixed.get(from)); fixed.delete(from); }
      if (docKey === from) docKey = to;
    },
    // warm asks for completions once when the active connection changes,
    // so its schema is read while the user is still looking at the page
    // rather than on their first keystroke. The answer is thrown away.
    warm(conn) {
      if (!conn || conn === warmed || !dbc.state.ws) return;
      warmed = conn;
      dbc.api("POST", dbc.wsPath("/complete"), { buffer: "", caret: 0 }).then(noteOnce, () => {});
    },
    // mini makes a small editor of its own in box, for one code field (the
    // pipeline inspector's sql and go fields, pipelines.js field). It is
    // Monaco on a model of its own: the language's colouring, and for Go
    // everything registered for "go" — scripts.js's sdb completion, hover,
    // F12 — since Monaco's providers are per language, not per editor.
    // null until Monaco has loaded; the caller keeps its textarea then.
    //
    //	opts  text, language ("go", "sql", "pgsql", "mysql"),
    //	      onChange(text), minLines, maxLines, conn() — the
    //	      connection a SQL field completes against, asked at each
    //	      completion ("" or none: no suggestions)
    //	→     { editor, setMarkers(diags), focus(), dispose() }
    //
    // HEIGHT follows the text, between minLines and maxLines: a field is
    // one of several in a scrolling pane, so it grows with what is typed
    // rather than scrolling inside a fixed box, and past maxLines it does
    // scroll, while the wheel at its top or bottom still moves the pane
    // (alwaysConsumeMouseWheel off).
    //
    // CHORDS. The workbench's (bindKeys) are addCommand bindings, and a
    // standalone Monaco keeps ONE keybinding service for every editor on
    // the page: they fire in this editor too, so Ctrl+S saves and
    // Ctrl+Enter runs as they do from the canvas. Their when-clauses read
    // context keys, though, and a key the main editor set is unset here:
    // "!dbcScript" would let Ctrl+X explain the tab's query instead of
    // cutting the line. So dbcScript is set true in every mini — read it
    // as "not the SQL tab's statement editor".
    //
    // The caller disposes it (the inspector does, before each redraw);
    // its model goes with it.
    mini(box, opts) {
      if (!ed) return null;
      const go = opts.language === "go";
      const m = monaco.editor.createModel(opts.text || "", opts.language || "sql");
      // a Go field indents with tabs, as gofmt and newModel do
      m.updateOptions(go ? { insertSpaces: false, tabSize: 4 } : { insertSpaces: true, tabSize: 4 });
      minis.set(m, { conn: opts.conn || null });
      const me = monaco.editor.create(box, {
        model: m,
        theme: "dbc",
        automaticLayout: true, // the inspector's width; the height is fit() below
        minimap: { enabled: false },
        fontSize: 12,
        fontFamily: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
        lineNumbersMinChars: 2,
        // room for diagDecos' gutter dot, which rides the line decorations
        lineDecorationsWidth: 8,
        glyphMargin: false,
        folding: false,
        scrollBeyondLastLine: false,
        renderLineHighlight: "none",
        overviewRulerLanes: 0,
        hideCursorInOverviewRuler: true,
        wordWrap: "off",
        // the suggest box and hovers escape the inspector's overflow clip
        fixedOverflowWidgets: true,
        padding: { top: 4, bottom: 4 },
        scrollbar: { alwaysConsumeMouseWheel: false, verticalScrollbarSize: 8, horizontalScrollbarSize: 8 },
        // as the main editor's (see start): no word-based noise
        quickSuggestions: { other: true, comments: false, strings: false },
        suggestOnTriggerCharacters: true,
        wordBasedSuggestions: "off",
        acceptSuggestionOnEnter: "smart",
        suggest: { showWords: false, showStatusBar: false, preview: false },
        occurrencesHighlight: "off",
        contextmenu: true,
      });
      me.createContextKey("dbcScript", true);
      const lh = me.getOption(monaco.editor.EditorOption.lineHeight);
      const lo = (opts.minLines || 3) * lh + 8, hi = (opts.maxLines || 20) * lh + 8;
      const fit = () => {
        const h = Math.min(hi, Math.max(lo, me.getContentHeight()));
        if (box.style.height !== h + "px") box.style.height = h + "px";
      };
      fit();
      me.onDidContentSizeChange(fit);
      // onChange runs after Monaco's change event is over, not inside it:
      // what it starts may redraw the inspector, disposing this editor,
      // and an editor disposed in its own event leaves Monaco mid-loop
      me.onDidChangeModelContent(() => queueMicrotask(() => { if (!m.isDisposed()) opts.onChange(m.getValue()); }));
      let ids = [];
      return {
        editor: me,
        // setMarkers is the main editor's setMarkers for this model: the
        // squiggles, plus the gutter dot, box and end-of-line note
        setMarkers(diags) {
          if (m.isDisposed()) return;
          const S = monaco.MarkerSeverity;
          const at = (diags || []).map((x) => ({ x, r: diagRange(m, x) }));
          monaco.editor.setModelMarkers(m, "dbc", at.map(({ x, r }) => ({
            severity: x.severity === "error" ? S.Error : S.Warning, message: x.msg, ...r,
          })));
          ids = m.deltaDecorations(ids, diagDecos(m, at));
        },
        focus: () => me.focus(),
        hasFocus: () => me.hasTextFocus() || me.hasWidgetFocus(),
        dispose() {
          me.dispose();
          m.dispose();
        },
      };
    },
    // retheme re-reads the palette after the page's light/dark switch.
    retheme() {
      if (ed) { defineTheme(); monaco.editor.setTheme("dbc"); }
    },
  };
  dbc.editor = api;

  function changed() {
    for (const fn of changeFns) fn();
    scheduleMark();
  }

  // newModel makes key's Monaco model in its language. A Go document
  // indents with tabs, as gofmt does; SQL keeps the editor's four spaces.
  function newModel(text, key) {
    const m = monaco.editor.createModel(text, fixed.get(key) || lang);
    if (fixed.get(key) === "go") m.updateOptions({ insertSpaces: false, tabSize: 4 });
    return m;
  }
  ta.addEventListener("input", changed);
  ta.addEventListener("keyup", scheduleMark);
  ta.addEventListener("click", scheduleMark);

  // Tab indents in the textarea instead of leaving it (Monaco does its own).
  ta.addEventListener("keydown", (e) => {
    if (e.key !== "Tab" || e.ctrlKey || e.metaKey || e.altKey) return;
    e.preventDefault();
    ta.setRangeText("    ", ta.selectionStart, ta.selectionEnd, "end");
    changed();
  });

  // ── the statement marker ───────────────────────────────────────────────
  // Debounced: a caret held down on an arrow key asks once it rests. The
  // textarea has no gutter, so the marker is Monaco's alone.
  //
  // A caret move inside the statement already marked, with the text and
  // the driver as they were, cannot change the marker: no request then
  // (N-284). Before, every caret move asked, the whole buffer in the body
  // — on a 3 MB migration, 3 MB per arrow key at rest.
  let markTimer = 0, markSeq = 0;
  let marked = null; // {text, driver, range}: the last answer, while it stands
  function scheduleMark() {
    if (!ed) return;
    clearTimeout(markTimer);
    markTimer = setTimeout(mark, 150);
  }
  async function mark() {
    const seq = ++markSeq;
    // a script is Go: there is no statement to mark
    if (api.isScript()) { decos.set([]); marked = null; return; }
    const text = ed.getValue(), caret = api.caret(), driver = dbc.state.driver;
    if (marked && marked.text === text && marked.driver === driver &&
        marked.range[1] > marked.range[0] && caret >= marked.range[0] && caret <= marked.range[1]) {
      return; // still inside the marked statement: the marker stands
    }
    let r;
    try {
      r = await dbc.api("POST", "/api/v1/stmt", { buffer: text, caret, driver });
    } catch (_) { return; }
    if (seq !== markSeq || !ed || ed.getValue() !== text) return; // stale
    marked = { text, driver, range: r };
    const m = ed.getModel();
    const list = [];
    if (r[1] > r[0]) {
      // trim the blank lines a statement's range can start with, so the
      // bar sits beside the statement's own text
      let start = r[0];
      while (start < r[1] && /\s/.test(text[start])) start++;
      const a = m.getPositionAt(start), b = m.getPositionAt(Math.max(start, r[1] - 1));
      list.push({
        range: new monaco.Range(a.lineNumber, 1, b.lineNumber, 1),
        options: { isWholeLine: true, linesDecorationsClassName: "stmt-mark" },
      });
    }
    decos.set(list);
  }

  // diagRange is where a diag is marked, as Monaco range fields. Col 0 is
  // a message about the line as a whole (yaegi does not always say where);
  // a col marks the word that starts there, or one character when nothing
  // word-like does. A col at or past the line's end — go/parser puts "missing
  // ','" at the newline — marks the line's last character instead, as ced
  // does: a mark on nothing would be drawn after the end-of-line message.
  function diagRange(m, x) {
    if (x.span) {
      const a = m.getPositionAt(x.span[0]), b = m.getPositionAt(x.span[1]);
      return { startLineNumber: a.lineNumber, startColumn: a.column, endLineNumber: b.lineNumber, endColumn: b.column };
    }
    const line = Math.min(Math.max(1, x.line || 1), m.getLineCount());
    let a = 1, b = m.getLineMaxColumn(line);
    if (x.col > 0) {
      a = Math.min(x.col, b);
      if (a === b && b > 1) a = b - 1;
      const w = m.getWordAtPosition({ lineNumber: line, column: a });
      b = w && w.startColumn === a ? w.endColumn : Math.min(a + 1, m.getLineMaxColumn(line));
    }
    return { startLineNumber: line, startColumn: a, endLineNumber: line, endColumn: Math.max(b, a + 1) };
  }

  // diagDecos is setMarkers' always-visible half: per diagnosed line, a
  // gutter dot and the worst diag's message after the line ("(+n more)"
  // when it has company — the hover and F8 have them all), and per diag a
  // box over its range. An error outranks a warning on the same line, and
  // colours the dot and the message.
  //
  // The message rides an "after" injected text on a range spanning the
  // whole line, with stickiness that grows as the user types at either
  // edge: typing at the end of the line pushes the note along rather than
  // splitting the new text from the old. The decorations are replaced by
  // the next check (~600 ms after typing stops), so a fixed line loses
  // its note almost as soon as it is fixed.
  const NOTE_MAX = 160; // a long yaegi message is cut; the hover has it whole
  function diagDecos(m, at) {
    const byLine = new Map();
    for (const it of at) {
      const l = it.r.startLineNumber;
      if (!byLine.has(l)) byLine.set(l, []);
      byLine.get(l).push(it.x);
    }
    const out = [];
    for (const [line, xs] of byLine) {
      const worst = xs.find((x) => x.severity === "error") || xs[0];
      const sev = worst.severity === "error" ? "err" : "warn";
      let msg = String(worst.msg || "").replace(/\s+/g, " ").trim();
      if (msg.length > NOTE_MAX) msg = msg.slice(0, NOTE_MAX - 1) + "…";
      if (xs.length > 1) msg += "  (+" + (xs.length - 1) + " more)";
      out.push({
        range: new monaco.Range(line, 1, line, m.getLineMaxColumn(line)),
        options: {
          linesDecorationsClassName: "diag-dot " + sev,
          stickiness: monaco.editor.TrackedRangeStickiness.AlwaysGrowsWhenTypingAtEdges,
          after: { content: "\u2003" + (sev === "err" ? "× " : "⚠ ") + msg, inlineClassName: "diag-note " + sev },
        },
      });
    }
    for (const { x, r } of at) {
      if (x.whole) {
        out.push({ range: new monaco.Range(r.startLineNumber, 1, r.endLineNumber, 1),
          options: { isWholeLine: true, linesDecorationsClassName: "diag-bar" } });
        continue;
      }
      out.push({ range: new monaco.Range(r.startLineNumber, r.startColumn, r.endLineNumber, r.endColumn),
        options: { inlineClassName: "diag-at " + (x.severity === "error" ? "err" : "warn") } });
    }
    return out;
  }

  // ── completions ────────────────────────────────────────────────────────
  // noteOnce logs a completion answer's note — the schema could not be
  // read, so only the vocabulary is offered — once, not on every keystroke.
  function noteOnce(r) {
    if (r && r.note && r.note !== lastNote) {
      lastNote = r.note;
      dbc.log("warn", r.note);
    }
  }

  // snippet turns an item's insert text and cursor into a Monaco snippet
  // with $0 where the caret should land (between a function's
  // parentheses). Snippet syntax gives $, } and \ meaning, so they are
  // escaped in the text around it.
  const esc = (t) => t.replace(/[\\$}]/g, "\\$&");
  function snippet(it) {
    if (it.cursor < 0) return { text: it.insert, rules: undefined };
    return {
      text: esc(it.insert.slice(0, it.cursor)) + "$0" + esc(it.insert.slice(it.cursor)),
      rules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
    };
  }

  // the server's kinds as Monaco's, for the icons
  function kindOf(k) {
    const K = monaco.languages.CompletionItemKind;
    return ({
      column: K.Field, table: K.Struct, view: K.Interface, schema: K.Module, alias: K.Variable,
      join: K.Reference, keyword: K.Keyword, function: K.Function, type: K.TypeParameter,
      procedure: K.Method, // a stored procedure, which CALL runs
      snippet: K.Snippet, // a live snippet (N-228); picking it expands it
    })[k] ?? K.Text;
  }

  // a table's or a column's documentation is DDL, shown as SQL; a
  // function's is a sentence, shown as text
  const SQL_DOC = new Set(["table", "view", "column", "join", "snippet"]);
  const docOf = (kind, doc) => !doc ? undefined : SQL_DOC.has(kind) ? { value: "```sql\n" + doc + "\n```" } : doc;

  function registerCompletion() {
    const provider = {
      triggerCharacters: [".", ":"],
      async provideCompletionItems(model, position, _ctx, token) {
        // a pipeline field completes against its node's connection, a
        // statement editor against its tab's workspace
        const mini = minis.get(model);
        const conn = mini ? (mini.conn && mini.conn()) || "" : "";
        if (mini ? !conn : !dbc.state.ws) return { suggestions: [] };
        if (token.isCancellationRequested) return { suggestions: [] };
        // Monaco cancels the token when it no longer wants this answer:
        // a newer ask has replaced it (each keystroke while the list is
        // incomplete), or the list was closed. Aborting the fetch then
        // gives its connection back to the browser at once. Otherwise a
        // run of superseded asks, each waiting on a slow schema read,
        // could hold most of the browser's six connections to the server,
        // and Run and saves would queue behind them (N-275).
        const ac = new AbortController();
        const sub = token.onCancellationRequested(() => ac.abort());
        let r;
        // the request again, for a docLater item's doc (resolveCompletionItem)
        const ask = { buffer: model.getValue(), caret: model.getOffsetAt(position) };
        const send = (body, signal) => mini
          ? dbc.api("POST", "/api/v1/conn-complete", Object.assign({ conn }, body), signal)
          : dbc.api("POST", dbc.wsPath("/complete"), body, signal);
        try {
          r = await send(ask, ac.signal);
        } catch (_) {
          // an abort lands here too; a lost server is the status bar's to report
          return { suggestions: [] };
        } finally {
          sub.dispose();
        }
        if (token.isCancellationRequested) return { suggestions: [] };
        noteOnce(r);
        const a = model.getPositionAt(r.from), b = model.getPositionAt(r.to);
        const range = new monaco.Range(a.lineNumber, a.column, b.lineNumber, b.column);
        return {
          incomplete: !!r.incomplete,
          suggestions: (r.items || []).map((it, index) => {
            const sn = snippet(it);
            // A snippet row inserts its name, then its command expands the
            // name as Tab would (expandSnippet): the expansion is the
            // server's, so it cannot be the item's own insert text,
            // which Monaco needs before the pick.
            const cmd = it.kind === "snippet" && snipCmd
              ? { id: snipCmd, title: "expand snippet", arguments: [it.label] } : undefined;
            return {
              command: cmd,
              label: { label: it.label, description: it.detail || undefined },
              kind: kindOf(it.kind),
              detail: it.detail || undefined,
              documentation: docOf(it.kind, it.doc),
              // a doc the answer held back (past the first 20, web/complete.go's
              // DOCS ON DEMAND): how to ask for it, once Monaco focuses this row
              _later: it.docLater
                ? { kind: it.kind, ask: () => send(Object.assign({ docOf: { index, label: it.label, kind: it.kind } }, ask)) }
                : undefined,
              insertText: sn.text,
              insertTextRules: sn.rules,
              filterText: it.filter || undefined,
              // the server's order is the context's: keep it
              sortText: it.sort,
              range,
            };
          }),
        };
      },
      // Monaco asks this for the focused suggestion before it draws the
      // details pane: a row whose doc was held back gets it now — one small
      // request per row focused, where every keystroke used to carry all
      // 400 (N-328). Asked once per row: the request is kept on the row
      // (a focus that comes back while it is out waits on the same one),
      // and its doc is kept even when Monaco no longer wants this answer —
      // the next focus of the row shows it. A failed ask is not repeated.
      async resolveCompletionItem(item) {
        const later = item._later;
        if (!later) return item;
        later.p = later.p || later.ask();
        try {
          item.documentation = docOf(later.kind, (await later.p).doc);
        } catch (_) { /* no doc: the row shows without one */ }
        item._later = undefined;
        return item;
      },
    };
    // a provider is per language, and setDriver moves models between these
    for (const l of ["sql", "pgsql", "mysql"]) monaco.languages.registerCompletionItemProvider(l, provider);
  }

  // ── go to definition, usages, rename ───────────────────────────────────
  // The server's resolver (POST …/symbol and …/rename, sqlcomplete's
  // resolve.go) knows a table's alias, a CTE's name, and the columns the
  // statement names itself (a CTE's or derived table's output columns, a
  // select alias in ORDER BY): where each is declared and every use of it
  // in the caret's statement, a subquery's own alias kept apart from the
  // outer one of the same name. Monaco's keys and right-click menu reach
  // it: F12 or Ctrl/⌘+click goes to the declaration, Shift+F12 lists the
  // uses, F2 renames. A catalog table, or a catalog column a CTE passes on,
  // is found but not renamed (renaming the text would only stop the query
  // finding it), and any other catalog column is not resolved at all; the
  // rename box says so rather than opening.
  async function symbolAt(model, position) {
    if (!dbc.state.ws || minis.has(model)) return null;
    try {
      const s = await dbc.api("POST", dbc.wsPath("/symbol"), {
        buffer: model.getValue(), caret: model.getOffsetAt(position),
      });
      return s && s.kind ? s : null;
    } catch (_) {
      return null; // a lost server is the status bar's to report
    }
  }

  // a {from, to} of UTF-16 offsets as a Monaco range
  function rangeOf(model, sp) {
    const a = model.getPositionAt(sp.from), b = model.getPositionAt(sp.to);
    return new monaco.Range(a.lineNumber, a.column, b.lineNumber, b.column);
  }

  function registerSymbols() {
    const definition = {
      async provideDefinition(model, position) {
        const s = await symbolAt(model, position);
        return s ? { uri: model.uri, range: rangeOf(model, s.def) } : null;
      },
    };
    const references = {
      async provideReferences(model, position, ctx) {
        const s = await symbolAt(model, position);
        if (!s) return [];
        return s.uses
          .filter((u) => ctx.includeDeclaration || u.from !== s.def.from)
          .map((u) => ({ uri: model.uri, range: rangeOf(model, u) }));
      },
    };
    const rename = {
      // where the rename box opens and what it holds — or why it does not
      // open, said beside the caret
      async resolveRenameLocation(model, position) {
        const s = await symbolAt(model, position);
        const here = new monaco.Range(position.lineNumber, position.column, position.lineNumber, position.column);
        if (!s) return { range: here, text: "", rejectReason: "Rename works on a table alias, a CTE name, or a column the query names itself." };
        if (s.fixed) return { range: here, text: "", rejectReason: s.fixed };
        return { range: rangeOf(model, s.at), text: s.name };
      },
      // The edits come from the server, which quotes the new name as the
      // connection's dialect needs. versionId makes Monaco refuse them if
      // the text changed while the request was out, rather than apply
      // offsets that no longer point at the name.
      async provideRenameEdits(model, position, newName) {
        const versionId = model.getVersionId();
        let r;
        try {
          r = await dbc.api("POST", dbc.wsPath("/rename"), {
            buffer: model.getValue(), caret: model.getOffsetAt(position), name: newName,
          });
        } catch (err) {
          return { edits: [], rejectReason: err.message };
        }
        return {
          edits: (r.edits || []).map((e) => ({
            resource: model.uri, versionId, textEdit: { range: rangeOf(model, e), text: e.text },
          })),
        };
      },
    };
    for (const l of ["sql", "pgsql", "mysql"]) {
      monaco.languages.registerDefinitionProvider(l, definition);
      monaco.languages.registerReferenceProvider(l, references);
      monaco.languages.registerRenameProvider(l, rename);
    }
  }

  // ── folding ────────────────────────────────────────────────────────────
  // The fold ranges of a SQL model, from the server (see FOLDING above).
  // They arrive as [header, last] UTF-16 offsets and become lines here, by
  // the model's own count, so a "\r\n" buffer folds where Monaco draws its
  // lines. Monaco asks again after each edit, debounced, and cancels a
  // request the text has moved past (token) — its answer is dropped.
  //
  // A failed request answers null, not []: Monaco then falls back to its
  // indentation folds for the moment rather than unfolding everything the
  // user had folded because one request was lost. The minis (pipeline
  // fields) have folding off and are never asked; the check is for safety.
  function registerFolding() {
    const provider = {
      async provideFoldingRanges(model, _ctx, token) {
        if (minis.has(model)) return [];
        let r;
        try {
          r = await dbc.api("POST", "/api/v1/folds", { buffer: model.getValue(), driver: dbc.state.driver });
        } catch (_) {
          return null;
        }
        if (token.isCancellationRequested || model.isDisposed()) return null;
        const out = [];
        for (const [a, b] of r || []) {
          const start = model.getPositionAt(a).lineNumber, end = model.getPositionAt(b).lineNumber;
          // a "\r\n" can put a one-line span's last byte on its header
          // line: nothing to hide there
          if (end > start) out.push({ start, end });
        }
        return out;
      },
    };
    for (const l of ["sql", "pgsql", "mysql"]) monaco.languages.registerFoldingRangeProvider(l, provider);
  }

  // ── formatting ─────────────────────────────────────────────────────────
  // Monaco's Format Document (Shift+Alt+F) and Format Selection, over the
  // server's layout (/api/v1/format, sqlsplit.FormatSpan) — the TUI's ⌥⇧F,
  // so a query formats the same in both, and a query pasted from a log line
  // (quoted, its newlines as \n) unwraps on the way.
  //
  // The answer replaces the whole range it was asked about; Monaco then
  // diffs it down to the lines that changed, so the caret and the undo step
  // stay as tight as the change. Unchanged, no edit — the undo stack is left
  // alone. A failed request is no edit either, and says why in the log.
  function registerFormatting() {
    const format = async (model, range) => {
      if (minis.has(model)) return [];
      let r;
      try {
        r = await dbc.api("POST", "/api/v1/format", { buffer: model.getValueInRange(range), driver: dbc.state.driver });
      } catch (err) {
        dbc.log("err", "format failed: " + err.message);
        return [];
      }
      return r && r.changed ? [{ range, text: r.text }] : [];
    };
    const doc = { provideDocumentFormattingEdits: (model) => format(model, model.getFullModelRange()) };
    const sel = { provideDocumentRangeFormattingEdits: (model, range) => format(model, range) };
    for (const l of ["sql", "pgsql", "mysql"]) {
      monaco.languages.registerDocumentFormattingEditProvider(l, doc);
      monaco.languages.registerDocumentRangeFormattingEditProvider(l, sel);
    }
  }

  // ── live snippets ──────────────────────────────────────────────────────
  // A snippet's name then Tab expands it, in a document of the snippet's
  // language: a query tab's SQL (the TUI's rule, tui/snippets.go) or a
  // script tab's Go (N-229). A SQL "sel" typed into a script, or a Go
  // "iferr" into a query, is just a word. The server expands it (POST …/expand, package
  // snippet: the indentation, a multi-line selection's layout, the stops)
  // and answers in Monaco's snippet syntax, which Monaco's own snippet
  // controller inserts: it selects each stop's default, steps the stops on
  // Tab / Shift+Tab, mirrors a stop used twice, and leaves on Esc. So the
  // two UIs agree on the text, and Monaco does what Monaco already does.
  //
  // Tab is claimed only through the dbcSnippetWord context key, set as the
  // caret moves: when it is false Tab is Monaco's (indent, the suggestion
  // pick, the next stop of a snippet already in progress). When it is true
  // it beats the suggestion widget's Tab, as in the TUI: a word that is a
  // snippet's name is the word meant.
  const wordCh = /[\p{L}\p{N}_]/u;

  // snippetWord is the word the caret ends, when Tab could expand it: no
  // selection, the caret at the word's end, and no "." before it (o.sel
  // is a column, not a snippet). Its range is what the snippet replaces.
  function snippetWord() {
    const sel = ed.getSelection();
    if (!sel || !sel.isEmpty()) return null;
    const p = sel.getPosition();
    const line = ed.getModel().getLineContent(p.lineNumber);
    const end = p.column - 1;
    let start = end;
    while (start > 0 && wordCh.test(line[start - 1])) start--;
    if (start === end || (end < line.length && wordCh.test(line[end])) || (start > 0 && line[start - 1] === ".")) return null;
    return { word: line.slice(start, end), range: new monaco.Range(p.lineNumber, start + 1, p.lineNumber, end + 1) };
  }

  // snippetLang is the language of the snippets the document on screen
  // expands: "sql" for a query tab (no fixed language: SQL in the
  // connection's dialect), "go" for a script tab, and "" for any other
  // fixed language — a pipeline's or a job's JSON — which has none.
  function snippetLang() {
    const l = fixed.get(docKey);
    return !l ? "sql" : l === "go" ? "go" : "";
  }

  function updateSnipCtx() {
    if (!snipCtx) return;
    const lang = snippetLang();
    const w = lang && dbc.snippets ? snippetWord() : null;
    snipCtx.set(!!(w && dbc.snippets.has(w.word, lang)));
  }

  // snippetSuggestions are the Go completion list's snippet rows: one per
  // Go snippet whose name begins the word before the caret — SQL's rule
  // (sqlcomplete.AddSnippets) done here, as the Go provider is the page's
  // own (scripts.js), not the server's. Picking one runs snipCmd, which
  // expands the name as Tab would. Only for the main editor's model: the
  // command acts on that editor, so a pipeline inspector's Go field (a
  // mini() editor) gets none rather than an expansion somewhere else.
  function snippetSuggestions(model, pos) {
    if (!ed || model !== ed.getModel() || !snipCmd || !dbc.snippets) return [];
    const line = model.getLineContent(pos.lineNumber).slice(0, pos.column - 1);
    const m = /[\p{L}\p{N}_]+$/u.exec(line);
    // nothing typed, or after a "." (res.Ro is a field): not a snippet's name
    if (!m || (m.index > 0 && line[m.index - 1] === ".")) return [];
    const word = m[0].toLowerCase();
    const range = new monaco.Range(pos.lineNumber, pos.column - m[0].length, pos.lineNumber, pos.column);
    return dbc.snippets.list("go")
      .filter((s) => !s.err && s.name.toLowerCase().startsWith(word))
      .map((s) => ({
        label: { label: s.name, description: s.desc ? "snippet · " + s.desc : "snippet" },
        kind: monaco.languages.CompletionItemKind.Snippet,
        detail: s.desc ? "snippet · " + s.desc : "snippet",
        documentation: { value: "```go\n" + s.body + "\n```" },
        insertText: s.name,
        range,
        command: { id: snipCmd, title: "expand snippet", arguments: [s.name] },
      }));
  }

  // expandSnippet asks the server for the snippet's expansion at range and
  // inserts it there. wrap: the range is a selection for $SELECTION$ (the
  // dialog's pick); a typed name is replaced, never wrapped.
  //
  // The answer is awaited, so the buffer may have moved on meanwhile (a
  // fast typist, a tab switch): then nothing is inserted rather than
  // something in the wrong place, and the log says so.
  async function expandSnippet(name, range, wrap) {
    const model = ed.getModel();
    const ver = model.getAlternativeVersionId();
    const line = model.getLineContent(range.startLineNumber);
    const req = {
      selection: wrap ? model.getValueInRange(range) : "",
      selPrefix: line.slice(0, range.startColumn - 1),
      indent: /^[ \t]*/.exec(line)[0],
      // the server refuses a snippet of another language (the dialog lists
      // them all); "" — a JSON document — is refused for every snippet
      lang: snippetLang() || "none",
    };
    let r;
    try {
      r = await dbc.api("POST", "/api/v1/snippets/" + encodeURIComponent(name) + "/expand", req);
    } catch (err) {
      dbc.log("err", "snippet " + name + ": " + err.message);
      return;
    }
    if (ed.getModel() !== model || model.getAlternativeVersionId() !== ver) {
      dbc.log("warn", "snippet " + name + ": the text changed while it was being expanded — try again");
      return;
    }
    ed.focus();
    ed.setSelection(range);
    // adjustWhitespace off: the server indented it already (snippet.Context)
    ed.getContribution("snippetController2").insert(r.snippet,
      { adjustWhitespace: false, undoStopBefore: true, undoStopAfter: true });
    dbc.log("info", r.stops
      ? "snippet " + name + " · Tab next field · Shift+Tab back · Esc done"
      : "snippet " + name + " inserted · Ctrl+Z takes it back");
  }

  // expandPlain is the plain textarea's insert, before Monaco is up (or
  // without it): the expansion's text, with no stops to step through.
  async function expandPlain(name) {
    const v = ta.value, a = ta.selectionStart, b = ta.selectionEnd;
    const ls = v.lastIndexOf("\n", a - 1) + 1;
    const line = v.slice(ls, (v.indexOf("\n", a) + 1 || v.length + 1) - 1);
    try {
      const r = await dbc.api("POST", "/api/v1/snippets/" + encodeURIComponent(name) + "/expand",
        { selection: v.slice(a, b), selPrefix: v.slice(ls, a), indent: /^[ \t]*/.exec(line)[0],
          lang: snippetLang() || "none" });
      api.insert(r.text);
    } catch (err) {
      dbc.log("err", "snippet " + name + ": " + err.message);
    }
  }

  // ── loading Monaco ─────────────────────────────────────────────────────
  // The AMD build: loader.js, then vs/editor/editor.main. Its web worker is
  // a same-origin file (static/js/monaco-worker.js) that points the worker
  // at the vendored copy — a data: URI shim, the usual trick, would need
  // worker-src data: in the CSP.
  function load() {
    return new Promise((resolve, reject) => {
      const ver = document.body.dataset.ver || MONACO_VERSION;
      window.MonacoEnvironment = { getWorkerUrl: () => "/static/js/monaco-worker.js?v=" + ver };
      const s = document.createElement("script");
      s.src = BASE + "/vs/loader.js?v=" + ver;
      s.onload = () => {
        // 'require' here is Monaco's AMD loader. urlArgs versions every
        // module URL, so the long cache on /static is safe across builds.
        window.require.config({ paths: { vs: BASE + "/vs" }, urlArgs: "v=" + ver });
        window.require(["vs/editor/editor.main"], () => resolve(), reject);
      };
      s.onerror = () => reject(new Error("could not load " + s.src));
      document.head.append(s);
    });
  }

  // cssVar reads a palette color from /theme.css, so Monaco wears the
  // TUI's colors like everything else on the page.
  const cssVar = (n) => getComputedStyle(document.documentElement).getPropertyValue("--" + n).trim();
  const hex = (n) => cssVar(n).replace("#", "");

  // defineJSON gives Monaco a JSON colouring for a pipeline tab's JSON
  // view (pipelines.js), as the language "dbcjson". The vendored Monaco
  // carries only the Go and SQL grammars: its bundle still registers a
  // "json" language, but one whose module — the JSON language service — is
  // not shipped, so a model in "json" fails loading it. Hence a language of
  // our own: a Monarch grammar of five rules (keys, strings, numbers, the
  // three words, punctuation); what is wrong with the text comes from the
  // pipeline check, as markers. Defined before the first model is made, so
  // a pipeline tab on screen at boot is coloured too.
  function defineJSON() {
    monaco.languages.register({ id: "dbcjson" });
    monaco.languages.setMonarchTokensProvider("dbcjson", {
      tokenizer: {
        root: [
          [/"(?:[^"\\]|\\.)*"(?=\s*:)/, "predefined"],
          [/"(?:[^"\\]|\\.)*"/, "string"],
          [/-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/, "number"],
          [/\b(?:true|false|null)\b/, "keyword"],
          [/[{}[\],:]/, "delimiter"],
        ],
      },
    });
    monaco.languages.setLanguageConfiguration("dbcjson", {
      brackets: [["{", "}"], ["[", "]"]],
      autoClosingPairs: [{ open: "{", close: "}" }, { open: "[", close: "]" }, { open: '"', close: '"' }],
    });
  }

  // wordOperators colours JOIN, AND, LIKE, IN, IS, NULL as the keywords they
  // are to a reader, like FROM and like the plan view's SQL (codehl). In
  // Monaco's SQL grammars they are "operator", the same token as = and *,
  // so no theme rule can tell them apart. The grammars are the vendored
  // ones, with that one case changed: they are loaded here and handed back,
  // which takes the place of Monaco's own lazy loading of them. Should a
  // later Monaco lay a grammar out differently, it is left as it is.
  function wordOperators() {
    for (const id of ["sql", "pgsql", "mysql"]) {
      const lang = monaco.languages.getLanguages().find((l) => l.id === id && l.loader);
      if (!lang) continue;
      lang.loader().then(({ language }) => {
        for (const rule of (language.tokenizer && language.tokenizer.root) || []) {
          const cases = Array.isArray(rule) && rule[1] && rule[1].cases;
          if (cases && cases["@operators"]) cases["@operators"] = "keyword";
        }
        monaco.languages.setMonarchTokensProvider(id, language);
      }, () => {}); // not loaded: the editor falls back on Monaco's own try
    }
  }

  function defineTheme() {
    // the base follows the page's light/dark, so Monaco's own widgets
    // (the find box, hovers) match the palette laid over them
    const light = document.documentElement.dataset.theme === "light";
    monaco.editor.defineTheme("dbc", {
      base: light ? "vs" : "vs-dark", inherit: true,
      rules: [
        { token: "keyword", foreground: hex("accent"), fontStyle: "bold" },
        { token: "operator", foreground: hex("accent") },
        { token: "string", foreground: hex("warn") },
        { token: "number", foreground: hex("warn") },
        { token: "comment", foreground: hex("muted"), fontStyle: "italic" },
        { token: "predefined", foreground: hex("fg") },
        // Monaco's base themes have rules for SQL's own tokens (red strings,
        // magenta functions, grey operators), and the longer name wins
        // whoever wrote it, so ours are said again for them (N-351)
        { token: "operator.sql", foreground: hex("accent") },
        { token: "string.sql", foreground: hex("warn") },
        { token: "predefined.sql", foreground: hex("fg") },
      ],
      colors: {
        "editor.background": cssVar("bg"),
        "editor.foreground": cssVar("fg"),
        "editorLineNumber.foreground": cssVar("muted"),
        "editorLineNumber.activeForeground": cssVar("accent"),
        "editorCursor.foreground": cssVar("accent"),
        "editor.selectionBackground": cssVar("sel"),
        "editor.lineHighlightBackground": cssVar("panel"),
        "editorGutter.background": cssVar("bg"),
        "editorWidget.background": cssVar("panel2"),
        "editorWidget.border": cssVar("line"),
      },
    });
  }

  // bindKeys gives Monaco the workbench's chords. Monaco eats a key it has
  // a binding for (Ctrl+Enter inserts a line, Ctrl+K starts a chord), so
  // these must be Monaco commands, not a document listener.
  //
  // BOTH MODIFIERS ON A MAC. Monaco's CtrlCmd is ⌘ there, and the real
  // Ctrl keys carry macOS's emacs-style editing — Ctrl+P is cursor up,
  // Ctrl+K deletes to the end of the line, Ctrl+E jumps to it. Someone
  // coming from the TUI presses Ctrl, so each chord is bound to Ctrl
  // (WinCtrl, in Monaco's names) as well as ⌘. Elsewhere WinCtrl is the
  // Windows key, so it is left alone.
  //
  // THE ASSISTANT IS Ctrl+I, not the TUI's Ctrl+A: in a browser Ctrl+A
  // selects all, in the editor and out of it, and taking it would break
  // the one chord every text field shares. Ctrl+I is the assistant's key in
  // the editors that have one (VS Code's inline chat). Scripts keep Ctrl+O.
  //
  // Ctrl+X explains only with NOTHING selected: with a selection it is
  // cut, as everywhere else in a browser — the TUI's chord bent to fit,
  // not the browser's.
  const isMac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);
  function bindKeys() {
    const K = monaco.KeyMod, C = monaco.KeyCode;
    // The table's page-wide chords (commands.js), in Monaco too: it would
    // otherwise type "†" for Alt+T on a Mac, or open its own command
    // palette on F1 (still in the editor's right-click menu). A plain
    // character ("?") stays one here. The editor commands' keys (F12, F2,
    // Ctrl+Space, …) are Monaco's own.
    //
    // A when is where a chord steps aside. Explain is SQL's: in a script tab
    // (dbcScript), and with something selected, Ctrl+X cuts as Monaco does.
    // Save is bound in every tab: a query tab's console saves itself, and
    // this only flushes it, but the browser's "save the page" dialog must
    // stay out of it.
    const WHEN = { explain: "!editorHasSelection && !dbcScript", analyze: "!dbcScript" };
    for (const { id, chord } of dbc.commands.everywhere) {
      const parts = chord.split("+"), key = parts.pop();
      if (!parts.length && key.length === 1) continue;
      const code = key.length === 1 ? C["Key" + key.toUpperCase()] : C[key[0].toUpperCase() + key.slice(1)];
      const mods = (parts.includes("shift") ? K.Shift : 0) | (parts.includes("alt") ? K.Alt : 0) | code;
      const give = () => dbc.commands.give(id);
      if (!parts.includes("ctrl")) { ed.addCommand(mods, give, WHEN[id]); continue; }
      ed.addCommand(K.CtrlCmd | mods, give, WHEN[id]);
      if (isMac) ed.addCommand(K.WinCtrl | mods, give, WHEN[id]);
    }
    for (let n = 1; n <= 9; n++) ed.addCommand(K.Alt | C["Digit" + n], () => dbc.cmd.pickTab(n - 1));
    // snippets: the name before the caret then Tab (see "live snippets").
    // Not in a snippet already being filled: there Tab is Monaco's, to the
    // next stop.
    ed.addCommand(C.Tab, () => {
      const w = snippetWord();
      if (w) expandSnippet(w.word, w.range, false);
    }, "dbcSnippetWord && !inSnippetMode");
    // A snippet row picked in the suggestion list (N-228) has just put its
    // name before the caret; this expands it there. The name is found by
    // its length back from the caret rather than by snippetWord, so a pick
    // made inside a word (text after the caret) expands as well.
    snipCmd = ed.addCommand(0, (_accessor, name) => {
      const p = ed.getPosition();
      if (!p || p.column <= name.length) return;
      const range = new monaco.Range(p.lineNumber, p.column - name.length, p.lineNumber, p.column);
      if (ed.getModel().getValueInRange(range) !== name) return;
      expandSnippet(name, range, false);
    });
    // Fold and unfold at the caret: Monaco's Ctrl+Shift+[ and ] elsewhere,
    // but ⌘⌥[ and ] on a Mac — so Ctrl+Shift+[ and ] are added there, and
    // the menu's Fold rows can name one key for every platform. Not
    // through bind(): its ⌘+Shift+[ and ] are Chrome's own tab switches.
    if (isMac) {
      ed.addCommand(K.WinCtrl | K.Shift | C.BracketLeft, () => ed.trigger("dbc", "editor.fold", null));
      ed.addCommand(K.WinCtrl | K.Shift | C.BracketRight, () => ed.trigger("dbc", "editor.unfold", null));
    }
    // the TUI's editor menu row, once in Monaco's own right-click menu —
    // which is now off (bindMenu): the rows live on in app.js editorMenu,
    // and these stay as commands, in the command palette
    // Two actions, one per kind of tab: a menu item's precondition is its
    // "when", so each shows only where it applies, and a script tab's says
    // what the assistant is actually handed (the script, as Go — see
    // chat.js request) instead of calling a Go program "this query".
    ed.addAction({
      id: "dbc.ask", label: "✦ Ask the assistant about this query", contextMenuGroupId: "navigation",
      contextMenuOrder: 0, precondition: "!dbcScript", run: () => dbc.cmd.askAbout("Explain this query."),
    });
    ed.addAction({
      id: "dbc.askScript", label: "✦ Ask the assistant about this script", contextMenuGroupId: "navigation",
      contextMenuOrder: 0, precondition: "dbcScript", run: () => dbc.cmd.askAbout("Explain this script."),
    });
    // Go to Usages: Shift+F12 and the right-click menu, beside Monaco's own
    // Go to Definition, in every tab. It always opens the usages list (the
    // peek), where Monaco's Go to References — Shift+F12's default —
    // second-guesses a short answer: with just the declaration and one use
    // it jumps between them instead of listing, and from the use it does
    // nothing at all. A name used once is the commonest case in both
    // editors (a script's local, a query's alias: SELECT c.name FROM cats
    // c), so the list is asked for outright. The answer is the language's
    // reference provider — registerSymbols for SQL, scripts.js for Go.
    ed.addAction({
      id: "dbc.goToUsages", label: "Go to Usages", contextMenuGroupId: "navigation", contextMenuOrder: 1.5,
      keybindings: [K.Shift | C.F12], precondition: "editorHasReferenceProvider",
      run: () => ed.trigger("dbc", "editor.action.referenceSearch.trigger", {}),
    });
  }

  // bindMenu opens the onMenu menu on a right-click and from the keyboard.
  //
  // RIGHT-CLICK. Monaco reports it as onContextMenu whether or not its own
  // menu is on. With the option off, its ContextMenuController (registered
  // first, so it has run by the time this does) has already focused the
  // editor and moved the caret to the click — unless the click landed
  // inside the selection, which stays so the menu can act on it. The same
  // rule is applied here again rather than trusted: the menu's Run picks
  // its statement from the caret, so the caret must be where the click
  // was. The browser's own menu is not stopped by Monaco with the option
  // off, so it is here.
  //
  // KEYBOARD. Shift+F10 and the ContextMenu key are Monaco's showContextMenu
  // action, which does nothing with the option off: they open the menu at
  // the caret instead, below its line, as a right-click there would.
  function bindMenu() {
    const open = (x, y) => { for (const fn of menuFns) fn(x, y); };
    const T = monaco.editor.MouseTargetType;
    ed.onContextMenu((e) => {
      // on Monaco's own widgets — the find box's inputs, the suggestions —
      // the browser's menu stays, as Monaco's own menu leaves them alone
      if (e.target.type === T.CONTENT_WIDGET || e.target.type === T.OVERLAY_WIDGET) return;
      e.event.preventDefault();
      const pos = e.target.position, sel = ed.getSelection();
      if (pos && sel && !sel.containsPosition(pos)) ed.setPosition(pos);
      open(e.event.browserEvent.clientX, e.event.browserEvent.clientY);
    });
    const atCaret = () => {
      const p = ed.getScrolledVisiblePosition(ed.getPosition());
      const r = ed.getDomNode().getBoundingClientRect();
      // scrolled out of view, p is null: the editor's top-left corner then
      if (!p) { open(r.left + 8, r.top + 8); return; }
      open(r.left + p.left, r.top + p.top + p.height);
    };
    const K = monaco.KeyMod, C = monaco.KeyCode;
    ed.addCommand(K.Shift | C.F10, atCaret);
    ed.addCommand(C.ContextMenu, atCaret);
  }

  function start() {
    defineTheme();
    defineJSON();
    wordOperators();
    registerCompletion();
    registerSymbols();
    registerFolding();
    registerFormatting();
    ed = monaco.editor.create(host, {
      // The model is made here, not by the editor from a value: a model
      // the editor made itself is disposed when it switches to another
      // (see useDoc), which would lose the first query tab's document —
      // undo history, cursor and all — on the first tab switch.
      model: newModel(ta.value, docKey),
      theme: "dbc",
      automaticLayout: true, // the splitter resizes the pane; Monaco follows
      minimap: { enabled: false },
      fontSize: 13,
      fontFamily: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
      lineNumbersMinChars: 3,
      scrollBeyondLastLine: false,
      renderLineHighlight: "line",
      tabSize: 4,
      wordWrap: "off",
      placeholder: prompt(fixed.get(docKey) === "go"),
      glyphMargin: false,
      // Folds come from registerFolding for SQL and from indentation for a
      // script's Go or a pipeline's JSON. The arrows show on hovering the
      // gutter only ("mouseover", Monaco's default): a column of them on
      // every statement would crowd the statement marker beside them.
      folding: true,
      showFoldingControls: "mouseover",
      lineDecorationsWidth: 8,
      fixedOverflowWidgets: true,
      padding: { top: 8 },
      // Suggestions as you type, from the schema (see registerCompletion)
      // — but never Monaco's word-based ones: words already in the buffer,
      // offered on every letter, were the noise that once kept this popup
      // off altogether. Not in strings or comments. Enter accepts only a
      // pick that changes the text ("smart"), so Enter at the end of a
      // fully typed word still starts a new line. Ctrl+Space asks anywhere.
      quickSuggestions: { other: true, comments: false, strings: false },
      suggestOnTriggerCharacters: true,
      wordBasedSuggestions: "off",
      acceptSuggestionOnEnter: "smart",
      suggest: { showWords: false, showStatusBar: false, preview: false },
      // Off, and not for looks: Monaco's word highlighter (the same word
      // marked elsewhere as the caret rests) disposes a pending delay when
      // the editor switches models — every query tab switch — and rejects
      // a promise nobody holds, an "Uncaught (in promise) Canceled" in the
      // console each time. The TUI has no such highlight to match anyway.
      occurrencesHighlight: "off",
      // dbc's own menu instead (api.onMenu, wired in bindMenu)
      contextmenu: false,
    });
    decos = ed.createDecorationsCollection();
    scriptCtx = ed.createContextKey("dbcScript", api.isScript());
    snipCtx = ed.createContextKey("dbcSnippetWord", false);
    if (docKey) docs.set(docKey, { model: ed.getModel(), view: null });
    // keep the caret where it was in the textarea
    const pos = ed.getModel().getPositionAt(ta.selectionStart);
    ed.setPosition(pos);
    ed.onDidChangeModelContent(() => {
      ta.value = ed.getValue();
      changed();
    });
    ed.onDidChangeCursorPosition(scheduleMark);
    ed.onDidChangeCursorPosition(updateSnipCtx);
    bindKeys();
    bindMenu();
    const hadFocus = document.activeElement === ta;
    wrap.classList.add("monaco-on");
    if (hadFocus) ed.focus();
    scheduleMark();
    for (const fn of readyFns.splice(0)) fn(window.monaco);
  }

  load().then(start).catch((err) => {
    console.error("Monaco did not load; the plain editor stays:", err);
    dbc.log("warn", "the rich editor did not load — using the plain one (" + (err.message || err) + ")");
  });
})();
