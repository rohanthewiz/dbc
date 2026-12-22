// dbc web — the Learn SQL pane: an interactive SQL course beside the editor.
//
// The course (lessons, exercises, the grading) is the server's (package
// learn, web/learn.go); this draws it and wires it to dbc's own editor:
//
//   ┌ ☰ Learn SQL ── 12 / 96 ✓ ✕ ┐     the pane takes the assistant's column
//   │ lesson HTML (server-escaped) │     (one of the two at a time)
//   │   ```sql ▶ Try ⤓ Insert ⧉   │──┐
//   │ Exercise 2.1.1               │  │ ▶ Try runs the example in the Learn SQL
//   │   ✎ Open ✓ Check Hint …      │  │ tab's session, with its text sent in the
//   │   verdict                    │  │ run's body — the editor is left alone
//   ├ ‹ Prev ⟲ Reset Next ›        ┤  │
//   └──────────────────────────────┘  ▼
//   query tab "Learn SQL" on learn-sql: the learner's editor, grid and log
//
// THE OPEN EXERCISE. One exercise at a time is "open": its text is in the
// Learn SQL tab's editor. ✎ Open makes another one open, keeping what the
// editor held as the old one's attempt (PUT /learn/attempt) and putting the
// new one's kept attempt — or its prompt, as a comment — in its place, as
// one undoable edit. ✓ Check on an exercise opens it first if it isn't,
// then grades what the editor holds. So a check always grades the text the
// learner sees, against the exercise it is for.
//
// Nothing here runs SQL by itself except ▶ Try, on a lesson's own example,
// which is the course's content, not text from anywhere else.
//
// Kept with the layout (PUT /api/v1/layout): learnOpen, learnWidth, learnAt
// (the lesson shown), learnEx (the open exercise).
(function () {
  "use strict";

  const dbc = window.dbc;
  const { api, el, log } = dbc;
  const $ = (id) => document.getElementById(id);

  const TITLE = "Learn SQL"; // the query tab's title

  const els = {
    app: document.querySelector(".app"), pane: $("learn"), split: $("learn-split"),
    toc: $("learn-toc"), prog: $("learn-prog"), close: $("learn-close"), body: $("learn-body"),
    prev: $("learn-prev"), reset: $("learn-reset"), next: $("learn-next"), toggle: $("learn-btn"),
  };

  const L = {
    open: false,
    conn: "learn-sql",
    started: null,   // the start request's promise, once made (one per page)
    outline: null,   // GET /api/v1/learn
    lesson: null,    // GET /api/v1/learn/lessons/:id, the one shown
    at: "",          // the lesson shown (learnAt)
    ex: "",          // the exercise open in the editor (learnEx)
    toc: false,      // the contents are shown instead of the lesson
    hints: {},       // exercise id → how many hints are shown
    verdicts: {},    // exercise id → its last verdict, while the page lives
    extra: {},       // exercise id → "expected" | "solution": what its card shows below
    checking: "",    // the exercise being checked
  };

  const saveLayout = (values) => dbc.putLayout(values).catch((e) => log("warn", "layout not saved: " + e.message));

  // ── opening and closing ────────────────────────────────────────────────
  async function show(focus) {
    if (dbc.chat.isOpen()) dbc.chat.hide();
    if (!L.open) {
      L.open = true;
      els.pane.hidden = false;
      els.app.classList.add("learn-on");
      els.toggle.classList.add("on");
      saveLayout({ learnOpen: "1" });
    }
    if (focus) els.body.focus();
    try {
      await start();
      if (!L.outline) await loadOutline();
      if (!L.lesson) await showLesson(L.at || firstLesson());
    } catch (e) {
      drawTrouble(e.message);
    }
  }

  function hide() {
    if (!L.open) return;
    L.open = false;
    els.pane.hidden = true;
    els.app.classList.remove("learn-on");
    els.toggle.classList.remove("on");
    saveLayout({ learnOpen: "" });
    if (els.pane.contains(document.activeElement)) dbc.editor.focus();
  }

  // toggle is Alt+L: open the pane with the keyboard in it, or — from
  // inside it — go back to the editor, the pane still beside it. The key
  // never closes the pane, since reading a lesson and typing its answer
  // means going back and forth. ✎ Learn and ✕ close it (see wiring).
  function toggle() {
    if (L.open && els.pane.contains(document.activeElement)) { dbc.editor.focus(); return; }
    show(true);
  }

  // start makes sure learn-sql is a connection (POST /learn/start), once
  // per page. When it was added just now, the sidebar is redrawn before
  // anything goes on: a tab can only connect to a connection the list has
  // (app.js activate), and the "conns" event that says so too may land
  // after the first ✎ Open.
  function start() {
    if (!L.started) {
      L.started = (async () => {
        const r = await api("POST", "/api/v1/learn/start");
        L.conn = r.conn;
        if (r.added) {
          const c = await api("GET", "/api/v1/conns");
          dbc.conns.draw(c.conns);
          log("ok", "Learn SQL: the course's shop is the " + r.conn + " connection");
        }
      })().catch((e) => { L.started = null; throw e; });
    }
    return L.started;
  }

  async function loadOutline() {
    L.outline = await api("GET", "/api/v1/learn");
    drawProgress();
  }

  function firstLesson() {
    const ch = L.outline && L.outline.chapters[0];
    return ch && ch.lessons[0] ? ch.lessons[0].id : "welcome";
  }

  function drawProgress() {
    const o = L.outline;
    els.prog.textContent = o ? o.done + " / " + o.total + " ✓" : "";
    els.prog.title = o ? o.done + " of the course's " + o.total + " exercises solved" : "";
  }

  function drawTrouble(msg) {
    els.body.replaceChildren(el("div", "lempty", el("p", null, "The course could not load: " + msg),
      el("p", "muted", "Close the pane and open it again (Alt+L) to retry.")));
  }

  // ── a lesson ───────────────────────────────────────────────────────────
  async function showLesson(id) {
    let l;
    try {
      l = await api("GET", "/api/v1/learn/lessons/" + encodeURIComponent(id));
    } catch (e) {
      // a lesson kept from an older course that no longer has it: start over
      if (e.status === 404 && id !== firstLesson()) return showLesson(firstLesson());
      throw e;
    }
    L.lesson = l;
    L.at = l.id;
    L.toc = false;
    els.toc.setAttribute("aria-pressed", "false");
    saveLayout({ learnAt: l.id });
    drawLesson();
    els.body.scrollTop = 0;
  }

  function drawLesson() {
    const l = L.lesson;
    const head = el("div", "learn-head",
      el("div", "lcrumb", "Chapter " + l.number.split(".")[0] + " · " + l.chapter),
      el("h2", null, el("span", "lnum", l.number), " " + l.title));
    const openNote = openExerciseNote();
    const text = el("div", "ltext");
    // the server rendered it with every piece of text escaped
    // (learn.RenderMarkdown), so it is markup the course wrote, not data
    text.innerHTML = l.html;
    decorate(text);
    const exs = el("div", "lexs");
    if (l.exercises.length) exs.append(el("h3", "lexs-h", l.exercises.length === 1 ? "Exercise" : "Exercises"));
    for (const x of l.exercises) exs.append(card(x));
    const nav = el("div", "lnav");
    if (l.next) {
      const nx = el("button", { type: "button", class: "primary" }, "Next lesson ›");
      nx.addEventListener("click", () => go(() => showLesson(l.next)));
      nav.append(nx);
    } else {
      nav.append(el("p", "muted", "That's the end of the course. ☰ shows what you have solved."));
    }
    els.body.replaceChildren(head, openNote || "", text, exs, nav);
    els.prev.disabled = !l.prev;
    els.next.disabled = !l.next;
  }

  // openExerciseNote is "In the editor: Exercise 2.1.3 ↗" when the open
  // exercise belongs to another lesson — so the learner knows what ✓ Check
  // would grade if they came back to it, and can go back.
  function openExerciseNote() {
    if (!L.ex || !L.lesson || L.lesson.exercises.some((x) => x.id === L.ex)) return null;
    const lessonID = L.ex.slice(0, L.ex.lastIndexOf("."));
    const b = el("button", { type: "button", class: "linkish" }, "back to it ↗");
    b.addEventListener("click", () => go(() => showLesson(lessonID)));
    return el("div", "lopen", "In the editor: exercise " + exNumber(L.ex) + " · ", b);
  }

  // exNumber is an exercise's "2.1.3" from the outline (its id is "where.3")
  function exNumber(id) {
    for (const ch of (L.outline ? L.outline.chapters : [])) {
      for (const l of ch.lessons) {
        const i = l.exercises.findIndex((x) => x.id === id);
        if (i >= 0) return l.number + "." + (i + 1);
      }
    }
    return id;
  }

  // go runs a step that may fail, saying so in the log rather than leaving
  // a rejected promise nobody hears.
  function go(fn) {
    Promise.resolve().then(fn).catch((e) => log("err", "Learn SQL: " + e.message));
  }

  // decorate gives each code block the server rendered its colours and its
  // buttons: ▶ Try and ⤓ Insert on a ```sql one (the only runnable kind),
  // ⧉ copy on every one.
  function decorate(root) {
    for (const pre of root.querySelectorAll("pre.lcode")) {
      const lang = pre.dataset.lang || "";
      const code = pre.textContent;
      pre.replaceChildren(dbc.hl(lang || "text", code, "sqlite"));
      const head = el("div", "lchead", el("span", "clang", lang || "code"));
      if (lang === "sql") {
        const tryB = el("button", { type: "button", class: "linkish", title: "Run this example in the Learn SQL tab — your editor is left as it is" }, "▶ Try");
        tryB.addEventListener("click", () => go(() => tryExample(code)));
        const ins = el("button", { type: "button", class: "linkish", title: "Put it in the Learn SQL tab's editor at the caret, to change and run" }, "⤓ Insert");
        ins.addEventListener("click", () => go(() => insertExample(code)));
        head.append(tryB, ins);
      }
      const cp = el("button", { type: "button", class: "linkish" }, "⧉ copy");
      cp.addEventListener("click", () => dbc.clip.copyText(code, "the example"));
      head.append(cp);
      const box = el("div", "lblock");
      pre.replaceWith(box);
      box.append(head, pre);
    }
  }

  // ── the Learn SQL tab ──────────────────────────────────────────────────
  // tab brings the course's query tab on screen (app.js learnTab), seeding
  // a new one with seed. It throws when that did not happen, which go()
  // turns into a log line.
  async function tab(seed) {
    await start();
    const r = await dbc.cmd.learnTab(L.conn, TITLE, seed);
    if (!r.ok) throw new Error("the " + TITLE + " tab did not come up on " + L.conn + " — click it in the sidebar, then try again");
    return r;
  }

  // seedText is what a Learn SQL tab made by ▶ Try or ⤓ Insert starts
  // with: the open exercise's text if there is one, else a word on what
  // the tab is.
  function seedText() {
    const x = exerciseByID(L.ex);
    if (x) return x.attempt || x.editor;
    return "-- Learn SQL: write and run your queries here (Ctrl+Enter runs the one under the caret)\n\n";
  }

  async function tryExample(code) {
    await tab(seedText());
    // the example's text goes in the run's body, not the editor: the server
    // runs whatever buffer it is sent (workspace.RunEditor), so the
    // learner's answer stays exactly as it was. all: every statement in
    // the example, each into a result tab.
    try {
      await api("POST", dbc.wsPath("/run"), { buffer: code, caret: 0, selection: "", all: true });
    } catch (e) {
      dbc.setStatus(e.message, e.status === 409 ? "warn" : "err");
    }
  }

  async function insertExample(code) {
    await tab(seedText());
    dbc.editor.insert(code.replace(/\n+$/, ""));
  }

  // ── exercises ──────────────────────────────────────────────────────────
  function exerciseByID(id) {
    return L.lesson ? L.lesson.exercises.find((x) => x.id === id) || null : null;
  }

  function card(x) {
    const box = el("div", { class: "lex" + (x.id === L.ex ? " open" : "") + (x.passed ? " passed" : ""), "data-ex": x.id });
    const state = el("span", "lexstate", x.passed ? "✓ solved" : x.id === L.ex ? "in the editor" : "");
    box.append(el("div", "lexhead", el("span", "lexnum", "Exercise " + x.number), state));
    const prompt = el("div", "lprompt");
    prompt.innerHTML = x.html; // server-escaped, as the lesson's body
    decorate(prompt);
    box.append(prompt);
    // what grades it, so a learner isn't caught out by a rule the prompt
    // only implies
    const rules = [];
    if (x.ordered) rules.push("the order of the rows counts");
    if (x.names) rules.push("the column names count");
    if (x.change) rules.push("graded by the change your SQL makes");
    if (x.require.length) rules.push("use " + x.require.join(", "));
    if (x.forbid.length) rules.push("without " + x.forbid.join(", "));
    if (rules.length) box.append(el("div", "lrules", rules.join(" · ")));

    const btns = el("div", "lexbtns");
    const openB = el("button", { type: "button", title: "Put this exercise in the Learn SQL tab's editor (what you wrote before comes back)" }, "✎ Open in editor");
    openB.addEventListener("click", () => go(() => openExercise(x)));
    const checkB = el("button", { type: "button", class: "primary", title: "Grade the Learn SQL tab's SQL against this exercise, on a fresh copy of the shop" },
      L.checking === x.id ? "checking…" : "✓ Check");
    checkB.disabled = L.checking === x.id;
    checkB.addEventListener("click", () => go(() => check(x)));
    btns.append(openB, checkB);
    const shown = L.hints[x.id] || 0;
    if (x.hints.length) {
      const hintB = el("button", { type: "button", title: "Show the next hint" },
        shown < x.hints.length ? "Hint " + (shown + 1) + "/" + x.hints.length : "No more hints");
      hintB.disabled = shown >= x.hints.length;
      hintB.addEventListener("click", () => { L.hints[x.id] = shown + 1; redraw(x); });
      btns.append(hintB);
    }
    const expB = el("button", { type: "button", "aria-pressed": String(L.extra[x.id] === "expected"),
      title: x.change ? "What the shop should look like after your SQL" : "The rows your query should return" }, "Expected result");
    expB.addEventListener("click", () => go(() => toggleExtra(x, "expected")));
    const solB = el("button", { type: "button", "aria-pressed": String(L.extra[x.id] === "solution"), title: "One way to write it" }, "Show solution");
    solB.addEventListener("click", () => go(() => toggleExtra(x, "solution")));
    btns.append(expB, solB);
    box.append(btns);

    if (shown) {
      const ul = el("ol", "lhints");
      for (const h of x.hints.slice(0, shown)) ul.append(el("li", null, inlineCode(h)));
      box.append(ul);
    }
    const v = L.verdicts[x.id];
    if (v) box.append(verdict(x, v));
    if (x.extraNode && L.extra[x.id]) box.append(x.extraNode);
    return box;
  }

  // redraw replaces exercise x's card in place (its hints, verdict, …).
  function redraw(x) {
    const old = els.body.querySelector('.lex[data-ex="' + CSS.escape(x.id) + '"]');
    if (old) old.replaceWith(card(x));
  }

  // inlineCode renders a hint's `code` spans (hints are plain text with
  // backticks, not the lessons' Markdown).
  function inlineCode(s) {
    const frag = document.createDocumentFragment();
    s.split(/(`[^`]+`)/).forEach((part) => {
      if (part.length > 2 && part.startsWith("`") && part.endsWith("`")) frag.append(el("code", null, part.slice(1, -1)));
      else if (part) frag.append(part);
    });
    return frag;
  }

  // openExercise makes x the open exercise: the editor's text so far is kept
  // as the previous one's attempt, and x's attempt (or prompt) takes its
  // place. Opening the one already open only brings its tab up — the
  // editor holds the learner's latest, which the kept attempt may be older
  // than.
  async function openExercise(x) {
    const text = x.attempt || x.editor;
    const r = await tab(text);
    if (!r.created && L.ex !== x.id) {
      const cur = dbc.editor.text();
      if (L.ex && cur.trim() !== "") {
        api("PUT", "/api/v1/learn/attempt/" + encodeURIComponent(L.ex), { sql: cur })
          .then((row) => rememberAttempt(row.exercise, row.sql), (e) => log("warn", "Learn SQL: your SQL for the last exercise was not kept: " + e.message));
      }
      if (cur !== text) dbc.editor.replaceDoc(dbc.editor.docKey(), text);
    }
    if (L.ex !== x.id) {
      L.ex = x.id;
      saveLayout({ learnEx: x.id });
      log("info", "Learn SQL: exercise " + x.number + " is in the editor — write your answer under its comment, Ctrl+Enter runs it, ✓ Check grades it");
    }
    drawLesson();
    dbc.editor.focus();
  }

  // rememberAttempt updates the lesson on screen's copy of an attempt.
  function rememberAttempt(id, sql) {
    const x = exerciseByID(id);
    if (x) x.attempt = sql;
  }

  async function check(x) {
    if (L.ex !== x.id) await openExercise(x);
    else await tab(x.attempt || x.editor);
    const sql = dbc.editor.text();
    L.checking = x.id;
    redraw(x);
    let v;
    try {
      v = await api("POST", "/api/v1/learn/check", { exercise: x.id, sql });
    } catch (e) {
      L.checking = "";
      redraw(x); // the button back from "checking…"
      throw e;
    }
    L.checking = "";
    L.verdicts[x.id] = v;
    x.attempt = sql;
    x.passed = v.passed;
    markOutline(x.id, v.passed);
    if (L.outline) { L.outline.done = v.done; L.outline.total = v.total; }
    drawProgress();
    dbc.setStatus(v.pass ? "✓ exercise " + x.number + ": correct" : "✗ exercise " + x.number + ": " + v.title, v.pass ? "" : "warn");
    redraw(x);
    const now = els.body.querySelector('.lex[data-ex="' + CSS.escape(x.id) + '"] .lverdict');
    if (now) now.scrollIntoView({ block: "nearest" });
  }

  function markOutline(id, passed) {
    for (const ch of (L.outline ? L.outline.chapters : [])) {
      for (const l of ch.lessons) {
        for (const e of l.exercises) if (e.id === id) { e.passed = passed; e.tried = true; }
      }
    }
  }

  // verdict draws a check's answer: what is wrong, the database's error,
  // and the two results to compare (folded, so a long one stays out of the
  // way until wanted).
  function verdict(x, v) {
    const box = el("div", { class: "lverdict " + (v.pass ? "pass" : "fail"), role: "status" });
    box.append(el("div", "lvtitle", (v.pass ? "✓ " : "✗ ") + v.title));
    if (v.details && v.details.length) {
      const ul = el("ul");
      for (const d of v.details) ul.append(el("li", null, d));
      box.append(ul);
    }
    if (v.error) box.append(el("pre", "lverr", v.error));
    if (v.pass) {
      const next = nextExercise(x);
      if (next) {
        const b = el("button", { type: "button", class: "linkish" }, "Next exercise ›");
        b.addEventListener("click", () => go(() => openExercise(next)));
        box.append(el("div", "lvnext", b));
      } else if (L.lesson.next) {
        const b = el("button", { type: "button", class: "linkish" }, "On to the next lesson ›");
        b.addEventListener("click", () => go(() => showLesson(L.lesson.next)));
        box.append(el("div", "lvnext", b));
      }
    } else {
      if (v.query) box.append(el("div", "lvq", "Checked with: ", el("code", null, v.query)));
      if (v.got) box.append(fold("Your result", v.got));
      if (v.want) box.append(fold("Expected", v.want));
    }
    return box;
  }

  function nextExercise(x) {
    const xs = L.lesson.exercises;
    const i = xs.indexOf(x);
    return i >= 0 && i + 1 < xs.length ? xs[i + 1] : null;
  }

  function fold(label, t) {
    const d = el("details", "lfold");
    d.append(el("summary", null, label + " · " + dbc.plural(t.total, "row")), table(t));
    return d;
  }

  // table draws a result {columns, rows, total, more} small: NULL marked as
  // such, the cut said in a last line.
  function table(t) {
    const tb = el("table", "lres");
    const hr = el("tr");
    for (const c of t.columns) hr.append(el("th", null, c));
    tb.append(el("thead", null, hr));
    const body = el("tbody");
    for (const row of t.rows) {
      const tr = el("tr");
      for (const v of row) {
        if (v === null) tr.append(el("td", "null", "NULL"));
        else tr.append(el("td", typeof v === "number" ? "num" : null, String(v)));
      }
      body.append(tr);
    }
    tb.append(body);
    const wrap = el("div", "lreswrap", tb);
    if (t.more) wrap.append(el("div", "muted", "… the first " + t.rows.length + " of " + t.total + " rows"));
    return wrap;
  }

  // toggleExtra shows (or folds away) x's expected result or solution
  // below its buttons. The solution is asked about first, once per
  // exercise: trying a little longer is how it sticks.
  async function toggleExtra(x, what) {
    if (L.extra[x.id] === what) {
      delete L.extra[x.id];
      redraw(x);
      return;
    }
    if (what === "solution" && !x.solutionSeen && !x.passed) {
      const ok = await confirmSolution();
      if (!ok) return;
    }
    let node;
    if (what === "expected") {
      const r = await api("GET", "/api/v1/learn/expected/" + encodeURIComponent(x.id));
      node = el("div", "lextra");
      for (const s of r.results) {
        if (s.query) node.append(el("div", "lvq", "After your SQL, ", el("code", null, s.query), " should return:"));
        node.append(table(s.table));
      }
    } else {
      const r = await api("GET", "/api/v1/learn/solution/" + encodeURIComponent(x.id));
      x.solutionSeen = true;
      const ins = el("button", { type: "button", class: "linkish", title: "Put it in the Learn SQL tab's editor at the caret" }, "⤓ Insert");
      ins.addEventListener("click", () => go(async () => { if (L.ex !== x.id) await openExercise(x); else await tab(x.editor); dbc.editor.insert(r.sql); }));
      node = el("div", "lextra lblock", el("div", "lchead", el("span", "clang", "a solution"), ins),
        el("pre", "lcode", dbc.hl("sql", r.sql, "sqlite")));
      if (x.ordered || x.change) node.append(el("div", "muted", "Other ways that give the same result pass too."));
    }
    L.extra[x.id] = what;
    x.extraNode = node;
    redraw(x);
  }

  function confirmSolution() {
    return new Promise((resolve) => {
      const yes = el("button", { type: "button", class: "primary" }, "Show it");
      const no = el("button", { type: "button" }, "Not yet");
      let answered = false;
      const done = (v) => { if (answered) return; answered = true; dbc.modal.close(); resolve(v); };
      yes.addEventListener("click", () => done(true));
      no.addEventListener("click", () => done(false));
      dbc.modal.open({
        title: "Show the solution?", focus: no,
        body: el("div", "confirm", el("p", null, "A hint or the expected result may be all you need — working it out is what makes it stick. " +
          "The solution is one way to write it; yours can differ and still pass.")),
        foot: el("div", "mfoot", yes, no),
        onClose: () => done(false),
      });
    });
  }

  // ── the contents ───────────────────────────────────────────────────────
  async function showToc() {
    if (L.toc) { if (L.lesson) { L.toc = false; els.toc.setAttribute("aria-pressed", "false"); drawLesson(); } return; }
    await loadOutline(); // fresh ticks, also from another window
    L.toc = true;
    els.toc.setAttribute("aria-pressed", "true");
    const box = el("div", "ltoc-list");
    box.append(el("p", "muted", "Each lesson explains one idea with examples you can run, then gives you exercises. " +
      "Your answers are checked against a fresh copy of the shop."));
    for (const ch of L.outline.chapters) {
      const sec = el("section", "ltoc-ch", el("h3", null, ch.n + ". " + ch.title));
      const ul = el("ul");
      for (const l of ch.lessons) {
        const done = l.exercises.filter((e) => e.passed).length;
        const ticks = el("span", "lticks");
        ticks.textContent = l.exercises.map((e) => (e.passed ? "✓" : e.tried ? "○" : "·")).join("");
        ticks.title = done + " of " + l.exercises.length + " solved";
        const b = el("button", { type: "button", class: "ltoc-l" + (l.id === L.at ? " here" : "") + (done === l.exercises.length && done > 0 ? " done" : ""), title: l.summary },
          el("span", "lnum", l.number), el("span", "ltitle", l.title), ticks);
        b.addEventListener("click", () => go(() => showLesson(l.id)));
        ul.append(el("li", null, b));
      }
      sec.append(ul);
      box.append(sec);
    }
    const forget = el("button", { type: "button", class: "linkish" }, "Forget my progress…");
    forget.addEventListener("click", () => go(confirmForget));
    box.append(el("div", "ltoc-foot", el("span", "muted", "✓ solved · ○ tried · · not yet"), forget));
    els.body.replaceChildren(box);
    els.body.scrollTop = 0;
  }

  function confirmForget() {
    const yes = el("button", { type: "button", class: "primary" }, "Forget it");
    const no = el("button", { type: "button" }, "Keep it");
    yes.addEventListener("click", () => {
      dbc.modal.close();
      go(async () => {
        await api("POST", "/api/v1/learn/forget");
        L.verdicts = {};
        L.lesson = null;
        L.toc = false;
        await loadOutline();
        showToc();
        log("info", "Learn SQL: progress forgotten — the course starts over");
      });
    });
    no.addEventListener("click", () => dbc.modal.close());
    dbc.modal.open({
      title: "Forget your progress?", focus: no,
      body: el("div", "confirm", el("p", null, "Every ✓ and every answer you kept is cleared. The shop's data is not touched (⟲ Reset the shop does that).")),
      foot: el("div", "mfoot", yes, no),
    });
  }

  // ── reset ──────────────────────────────────────────────────────────────
  async function reset() {
    await start();
    els.reset.disabled = true;
    try {
      await api("POST", "/api/v1/learn/reset");
      log("ok", "Learn SQL: the shop is back as the course found it");
      // the sidebar's tables, if the tab on screen is on the shop
      if (dbc.state.active === L.conn && dbc.cmd.refresh) dbc.cmd.refresh();
    } catch (e) {
      log(e.status === 409 ? "warn" : "err", "Learn SQL: " + e.message);
      dbc.setStatus(e.message, "warn");
    } finally {
      els.reset.disabled = false;
    }
  }

  // ── resizing ───────────────────────────────────────────────────────────
  function setWidth(px) {
    const w = Math.max(300, Math.min(px, innerWidth - 360));
    els.app.style.setProperty("--learn-w", w + "px");
  }
  els.split.addEventListener("pointerdown", (e) => {
    e.preventDefault();
    const startX = e.clientX, startW = els.pane.getBoundingClientRect().width;
    els.split.setPointerCapture(e.pointerId);
    els.split.classList.add("dragging");
    const move = (m) => setWidth(startW - (m.clientX - startX));
    const up = () => {
      els.split.removeEventListener("pointermove", move);
      els.split.removeEventListener("pointerup", up);
      els.split.classList.remove("dragging");
      saveLayout({ learnWidth: String(Math.round(els.pane.getBoundingClientRect().width)) });
    };
    els.split.addEventListener("pointermove", move);
    els.split.addEventListener("pointerup", up);
  });
  els.split.addEventListener("dblclick", () => {
    els.app.style.removeProperty("--learn-w");
    saveLayout({ learnWidth: "" });
  });

  // ── wiring ─────────────────────────────────────────────────────────────
  // The button is lit while the pane is open, so a click on it lit puts the
  // pane away. It can't share toggle(): the click moves the focus to the
  // button, so toggle() would never see the keyboard inside the pane.
  els.toggle.addEventListener("click", () => { if (L.open) hide(); else show(true); });
  els.close.addEventListener("click", hide);
  els.toc.addEventListener("click", () => go(showToc));
  els.prev.addEventListener("click", () => { if (L.lesson && L.lesson.prev) go(() => showLesson(L.lesson.prev)); });
  els.next.addEventListener("click", () => { if (L.lesson && L.lesson.next) go(() => showLesson(L.lesson.next)); });
  els.reset.addEventListener("click", () => go(reset));
  // Esc in the pane goes back to the editor, as a menu's Esc would
  els.pane.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && !dbc.modal.isOpen()) { e.preventDefault(); dbc.editor.focus(); }
  });

  dbc.learn = {
    // boot: the saved layout, before any tab is on screen
    boot(layout) {
      if (layout.learnWidth) setWidth(Number(layout.learnWidth));
      L.at = layout.learnAt || "";
      L.ex = layout.learnEx || "";
      if (layout.learnOpen === "1") show(false);
    },
    toggle,
    hide,
    isOpen: () => L.open,
  };
})();
