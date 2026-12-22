// dbc web — the palette (F1, ?, or the ⌨ button; N-358): type what you want
// done and press Enter. With nothing typed it is the keys list, every key
// the page answers grouped by where it works. The TUI's is the same
// (tui/help.go), over the same table (commands.js).
//
//   .keysbox   the dialog's body
//     .hfilter   what is typed; the focus stays here
//     .keyhelp   the window over the rest — it alone scrolls, up and down
//       .pfound    what Enter can do, best first: commands, tables,
//                  connections, consoles, scripts
//       .keycols   the keys whose row holds the text, in two columns where
//                  there is room
//
// Two boxes for the keys, because a height on a multi-column box makes the
// browser add columns to the side until they fit: with one box the list ran
// nine screens to the right. Here the columns are as tall as they need and
// the box around them scrolls.
(function () {
  "use strict";

  const dbc = window.dbc, el = dbc.el;

  // score says how well q finds something called name, and by also, other
  // words for it: 0 is not at all. The Go Score's rules (commands/match.go),
  // so that the same letters give the same first row in the terminal;
  // web/e2e compares the two.
  function score(name, also, q) {
    name = name.toLowerCase();
    also = (also || "").toLowerCase();
    q = q.trim().toLowerCase();
    let total = 0;
    for (const [i, w] of q.split(/\s+/).entries()) {
      if (!w) return 0;
      if (i === 0 && name.startsWith(w)) total += name === q ? 16 : 8;
      else if (startsWord(name, w)) total += 5;
      else if (name.includes(w)) total += 2;
      else if (startsWord(also, w)) total += 1;
      else return 0;
    }
    return total;
  }

  function startsWord(s, w) {
    for (let i = s.indexOf(w); i >= 0; i = s.indexOf(w, i + 1)) {
      if (i === 0 || " _.-/(:".includes(s[i - 1])) return true;
    }
    return false;
  }

  // matching is the items q finds, best first and of equals the one listed
  // first; those that cannot run now after those that can.
  function matching(items, q) {
    return items.map((it) => ({ it, n: score(it.name, it.also, q) })).filter((x) => x.n)
      .sort((a, b) => !!a.it.why - !!b.it.why || b.n - a.n).map((x) => x.it);
  }

  // rowsHolding is the keys list narrowed to the rows that hold q in their
  // key, their description or their section's name, any case, without those
  // about nothing but commands shown already.
  function rowsHolding(q, shown) {
    q = q.trim().toLowerCase();
    const has = (s) => s.toLowerCase().includes(q);
    const said = (r) => !!q && !!r.ids && r.ids.every((id) => shown.has(id));
    return dbc.commands.keys
      .map((s) => ({ name: s.name, rows: s.rows.filter((r) => (has(r.keys) || has(r.what) || has(s.name)) && !said(r)) }))
      .filter((s) => s.rows.length);
  }

  // items is everything Enter can do. The scripts are asked for on opening
  // and join the list when they arrive.
  function commandItems() {
    return dbc.commands.all.map((c) => ({ id: c.id, name: c.name, also: c.also, kind: c.in || "", key: c.key || "",
      why: dbc.commands.lacks(c), act: () => dbc.commands.perform(c) }));
  }

  function open() {
    const input = el("input", { type: "search", class: "hfilter",
      placeholder: "type what to do, or a table, a connection, a script…", "aria-label": "Find a command or a key",
      role: "combobox", "aria-expanded": "false", "aria-controls": "pfound", spellcheck: "false", autocomplete: "off" });
    const ul = el("ul", { class: "pfound", id: "pfound", role: "listbox", "aria-label": "What Enter can do" });
    const cols = el("div", "keycols");
    const list = el("div", { class: "keyhelp", tabindex: "0", role: "region", "aria-label": "Commands and keys" }, ul, cols);
    const none = el("p", { class: "hint", role: "status" });
    const foot = el("span", "hint");
    let items = commandItems().concat(dbc.cmd.places());
    let found = [], cur = 0;

    function draw() {
      const q = input.value;
      found = q.trim() ? matching(items, q) : [];
      cur = 0;
      ul.hidden = !found.length;
      ul.replaceChildren(...found.map((it, i) => el("li", { role: "option", id: "pf" + i, "data-i": String(i),
        class: it.why ? "off" : "", "aria-disabled": it.why ? "true" : "false" },
        el("span", "pfname", it.name), el("span", "pfnote", it.why || it.kind), el("kbd", null, it.key))));
      const rows = rowsHolding(q, new Set(found.map((it) => it.id)));
      cols.replaceChildren(...rows.map((s) => {
        const dl = el("dl");
        for (const r of s.rows) dl.append(el("dt", null, r.keys), el("dd", null, r.what));
        return el("section", null, el("h3", null, s.name), dl);
      }));
      none.textContent = found.length || rows.length ? "" : "nothing matches — Esc clears what you typed";
      foot.textContent = found.length ? "↑↓ choose · Enter runs it · Esc clears"
        : "Type to find a command. On a Mac, ⌘ works wherever Ctrl is listed.";
      input.setAttribute("aria-expanded", String(!!found.length));
      list.scrollTop = 0;
      light(0);
    }

    // light marks found[i] as the one Enter gives, and keeps it in view.
    function light(i) {
      cur = Math.max(0, Math.min(i, found.length - 1));
      for (const li of ul.children) li.classList.toggle("cur", +li.dataset.i === cur);
      const li = ul.children[cur];
      if (li) { input.setAttribute("aria-activedescendant", li.id); li.scrollIntoView({ block: "nearest" }); }
      else input.removeAttribute("aria-activedescendant");
    }

    // pick does found[i]. The dialog closes first, which puts the focus back
    // where it was: a command may be a key pressed in a pane, or open a
    // dialog of its own. One that cannot run now says why, and it stays.
    function pick(i) {
      const it = found[i];
      if (!it) return;
      if (it.why) { light(i); dbc.setStatus(it.name + ": " + it.why, "warn"); return; }
      dbc.modal.close();
      it.act();
    }

    input.addEventListener("input", draw);
    ul.addEventListener("click", (e) => { const li = e.target.closest("li"); if (li) pick(+li.dataset.i); });
    ul.addEventListener("pointermove", (e) => {
      const li = e.target.closest("li");
      if (li && +li.dataset.i !== cur) light(+li.dataset.i);
    });
    draw();
    dbc.modal.open({ title: "Commands and keys", cls: "wide keys", body: el("div", "keysbox", input, none, list), focus: input,
      onKey: (e) => {
        // Esc clears what was typed first and closes second; F1 closes, as
        // it opened. The arrows choose among what was found and go on to
        // scroll the keys below; from the empty box they only scroll, as
        // Page Up and Down do (Home and End stay the line's own).
        if (e.key === "Escape" && input.value) { input.value = ""; draw(); return true; }
        if (e.key === "F1") { dbc.modal.close(); return true; }
        if (e.key === "Enter" && e.target === input && !e.isComposing) { pick(cur); return true; }
        if (found.length && e.key === "ArrowUp") { light(cur - 1); return true; }
        if (found.length && e.key === "ArrowDown" && cur < found.length - 1) { light(cur + 1); return true; }
        const by = { ArrowDown: 40, ArrowUp: -40, PageDown: list.clientHeight - 40, PageUp: 40 - list.clientHeight }[e.key];
        if (by) list.scrollBy({ top: by });
        return !!by;
      },
      foot: el("div", "mfoot", foot) });

    // A script opens in its tab, as from the scripts browser's edit; it is
    // not run from here: running one writes files and databases, too much
    // for the first row of a list still being typed at.
    dbc.api("GET", "/api/v1/scripts").then((r) => {
      if (!input.isConnected) return;
      items = items.concat(r.scripts.map((s) => ({ name: s.name, also: s.desc, kind: "script", act: () => dbc.cmd.openScript(s.name) })));
      const at = found[cur];
      if (!input.value.trim()) return; // the empty box lists no items
      draw();
      light(found.indexOf(at)); // what was lit stays lit
    }, () => {}); // the scripts browser says what is wrong with its directory
  }

  dbc.palette = { open, score };
})();
