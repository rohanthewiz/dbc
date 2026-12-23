# dbc — Next list

The project's one living list of follow-ups. Sessions edit this file in place
rather than copying a Next list forward into each session doc; a session doc's
own `## Next` section only summarizes what it changed here
(`Closed: N-… · Raised: N-…`). Seeded 2026-09-24 by `/next-list seed` from all
ten session docs in `ai_docs/claude_sessions/`
(`2026-0728-1923` … `2026-0913-2158`).

## Conventions

- **IDs are permanent** (`N-001`, `N-002`, …) and never reused, even after an
  item is closed or declined.
- **`raised`** is the stem of the session doc the item first appeared in.
- **Age is computed, never stored**: the number of session docs since `raised`
  (an item raised in the newest doc has age 0). It counts sessions, not days.
- **Value** is the payoff of doing it, not the effort:
  - `high` — something is being worked around today, or a second independent
    consumer has arrived
  - `medium` — it blocks one named thing, or is a visible defect nobody has to
    route around yet
  - `low` — a gap nobody has bumped into, or contingent on something that does
    not exist yet
- **Open** is what we intend to pick up next. **Roadmap** is wanted, but not
  soon. **Non-goals** are what we are likely never to do, kept so they stay
  visibly declined.
- **Validate** sits directly below Open: items whose remaining work is purely
  testing (a hand check in a real terminal or app, a run on real data or
  hardware, or a test to write or repair), with no product change planned. A
  check that finds a defect raises it as a new Open item; an Open item whose
  fix has landed but is unchecked moves to Validate.
- **Nothing leaves Open, Validate or Roadmap without a line in another
  section** — moved to Closed (with what closed it) or to Non-goals (with the
  reason). Moving among Open, Validate and Roadmap is fine.
- Open, Validate and Roadmap stay in ID order. Never renumber, never delete.

**Next ID:** N-381

## Open

## Validate

Items whose remaining work is purely testing: hand checks in a real terminal
or app, runs on real data or hardware, and tests to write or repair. No
product change is planned unless a check finds a defect, which is then raised
as a new Open item. Split out of Open on 2026-10-07; each item kept its ID
and `raised`.

- **N-064** · raised `2026-0929-1619-macos-app-wrapper` · value low
  Click through `dbc.app` by hand; what the session could not drive from a
  shell. Checks: a grid export and each plan download land in `~/Downloads`;
  the plan's "open page" opens a second, signed-in window; the Copilot
  sign-in's GitHub link opens in the browser; copy (plain and "for Teams")
  reaches the clipboard from WKWebView; ⌘B/⌘R/⌘K reach the page, not the
  menu; View ▸ Open in Browser signs the browser in; the Tables schema
  filter's list opens, scrolls and takes typing in WKWebView (the native
  `<select>` it replaced did not scroll there). Launch, sign-in (the page
  opened a workspace), Quit, `kill -9` of the app, and the login-shell `PATH`
  were verified.
  Updated `2026-1006-2020-scripts-web-ui`: add script tabs in WKWebView. Check that ⌘S saves
  (not the app's menu), that an unsaved draft survives quitting the app
  (localStorage in WKWebView), and that the browser's Copy path reaches
  the clipboard.
  Updated `2026-1007-1054-web-tab-to-table-find`: add the sidebar's table
  find box. Check that Tab in the schema box lands in it, that typing a
  letter on a table row starts a find there (the page puts the character in
  by hand, since WKWebView may not deliver a keypress to the box focus moved
  to), and that ↑↓ and Enter in the box act on the list.
  Updated `2026-1009-1122-phase-2-pipeline-tab`: add pipeline tabs in WKWebView: the palette drag (pointer
  capture across the page), a wire dragged port to card, trackpad pinch to
  zoom (sent as Ctrl+wheel), and ⌘S / ⌘↩ from the canvas. Chrome is covered
  by the web e2e step "pipeline tabs".
  Updated `2026-1009-1349-phase-4-jobs-tab-runs-view`: add job tabs and the Runs view: the palette drag
  onto a card, a wire to a card, ⌥R for the Runs dialog (Option may type a
  character first), Backspace back from a run page, and the ⧉ curl copy.
  Chrome is covered by the web e2e step "job tabs and the runs view".
  Updated `2026-1009-1546-phase-6-plugin-sdk-builtins`: add plugin files in WKWebView: a plugin tab (◈) — ⌘S saves and loads it (the log line), the plugin check's markers — and the pipeline palette's Yours section (a drag of a user plugin, a broken file's ⚠ title). Chrome is covered by the web e2e step "plugin files and the palette".
  Updated `2026-1009-1632-n175-pipeline-code-editors` (N-175): add the pipeline inspector's code editors in WKWebView — a `go` field's suggest box and hover (they are fixed-position overflow widgets, escaping the inspector's scroll), ⌘S and ⌘X from inside one, and a trackpad scroll over a field that has no more to scroll moving the inspector. Chrome is covered by the e2e step "pipeline tabs" (`pipelineCodeField`).
  Updated 2026-10-10 (N-194): add the inspector's drag edge (`.pisplit`)
  in a pipeline and a job tab. Check that a drag sizes it (pointer
  capture), the width survives quitting the app, and a double-click resets
  it. Chrome is covered by the e2e step "pipeline tabs"
  (`pipelineInspectorWidth`).
- **N-087** · raised `2026-1001-1741-tui-navigator-disconnect-and-release-fixes` · value low
  Drive the TUI's new navigator by hand in a real terminal on a big
  Postgres: the picker rows, `d`/`s`, typing into a 150-schema list, the
  Disconnect confirm menu. Only the test harness's rendered frames and a
  live Postgres test have exercised them.
  Updated `2026-1001-1817-next-list-sweep`: the real binary was driven in a 140×45 pty through a VT
  emulator (charmbracelet/x/vt) against 150 schemas and three databases —
  40 checks, all passing: both rows, `d`/`s`, filtering, mouse clicks on
  the rows, a database switch and back, the recount after an INSERT, the
  Disconnect menu, and the saved pick on a restart. What is left needs a
  person: how `⛁ ◫ ▾` and the counts render in real emulators (iTerm2,
  Terminal.app, Ghostty, kitty, a cats pane), wheel scrolling and drags
  with real mouse hardware.
  Updated 2026-10-10 (`/next-list`): the pane has grown since that run.
  It gained a Routines mode (`85952ae`, 2026-10-08, a schema's routines
  and each one's DDL) and the `/` find line (N-141,
  `2026-1008-1844-tui-tables-find`, "not driven by hand"). Add both to the
  hand check: the routines rows and their DDL preview, and `/` typing,
  Enter and Esc in a real terminal.
  Updated `2026-1103-1604-sidebar-sections-views-routines`: the Routines mode is gone. The pane is now three
  foldable sections (Tables open; Views and Routines folded, `t`/`v`/`f`,
  Enter or one click on a ▾/▸ header) with `D` for a view's DDL. Check
  those in a real terminal in place of the old mode: the header glyphs and
  the indented rows, a single click folding, and `/` keeping only headers
  with a match.
- **N-104** · raised `2026-1005-1035-sql-consoles-per-database` · value low
  Check consoles by hand on real data. The first `dbc web` start moves the
  real `web.bytdb`'s tab buffers into consoles (`moveTabBuffers`, once,
  marker `consoles.moved`); the TUI's first start seeds from `buffer.sql`.
  Also check a live Postgres `<conn>/<database>` switch landing in
  `consoles/<host>_<port>/<database>/`, and the TUI and a browser tab
  editing one console at once (the TUI writes only a console it changed,
  last writer wins then; the web side is revision-checked).
- **N-106** · raised `2026-1005-1109-completion-big-catalog` · value high
  Confirm completion on the real ProdDr connection, where it failed with
  "the catalog is too big to read whole" (rows 250000). Note whether the
  partition filter alone fixed it, or the scoped fallback kicked in (the
  error now names the query, e.g. `query[columns]`). The diagnostic query
  in the session doc counts its column rows on partitions vs. not.
  2026-10-05: ProdDr's *sidebar* then failed too — no schema picker, "tables
  list unavailable … op[read the catalog], cause[timeout]". The schema
  summary (a pass over all of pg_class) ran out the shared 10s budget and
  the fallback read every table. Now each read has its own budget and a
  slow summary falls back to schema names (`db.SchemaNamesQuery`). Still to
  confirm on ProdDr: the picker shows up, a schema's tables load within
  `catalogTimeout` (that query scans pg_class too), and how big pg_class is
  (`SELECT relkind, relispartition, count(*) FROM pg_class GROUP BY 1, 2`).
  Updated 2026-10-10 (`/next-list`): the sidebar can now also list a
  schema's routines (`85952ae`, 2026-10-08), one more catalog read on a big
  catalog. While on ProdDr, check that a schema's Routines list loads too.
  Updated 2026-10-27 (`/next-list`): the budget is no longer a fixed 10s.
  Commit `5f4ad40` (2026-10-27, no session doc) made it the config's
  `catalog_timeout`, default 1m, with "0" for no limit (Ctrl+K still
  cancels). It bounds the table list, the routine list and the
  definitions. On ProdDr, note whether the default 1m is enough, or what
  value it takes.
- **N-115** · raised `2026-1005-1450-tui-web-parity` · value low
  Drive the TUI's parity pieces by hand in real terminals (iTerm2,
  Terminal.app, Ghostty, kitty, a cats pane): whether F12 / ⇧F12 / F2 and
  F1 reach dbc (macOS may take F12; some terminals send ⇧F12 as F24, which
  is accepted), Ctrl+click in the editor, ⌥T / ⌥W / ⌥1…9 (need Option as
  Meta), the tab strip's `● • ◆` and the list's `○`, the `‹ / ›` fold tab,
  typing in the connection form (masked password, TLS chips), and
  transposed-grid drags with real mouse hardware. The pty e2e suite
  (`tui/e2e`, xterm-256color through charmbracelet/x/vt) passes every new
  step; glyph rendering and OS key capture it cannot see.
  Updated `2026-1006-2224-scripts-tui-browser`: add the scripts browser's `e` with a real
  editor (vim, nvim, `code -w`). Check that the TUI comes back whole: alt
  screen, mouse and the kitty keys, also inside a cats pane. Check that Del
  reaches it (a Mac's ⌫ is Backspace, so `x` is the fallback). The e2e
  drives `e` only through a shell stand-in for `$EDITOR`.
  Updated `2026-1007-0229-next-list-sweep-3`: add the results title's "Result 1 · 2 · 3" switcher
  (N-136): that `[` and `]` reach dbc, and how `·` and `‹ ›` render. Also
  N-097's leftover: editor completion by hand on a real MySQL (backtick
  quoting, a `<conn>/<database>` pick, the first load), now covered
  headlessly by `TestLiveWorkspaceCompletionMySQL`.
  Updated `2026-1007-1245-result-tabs-per-connection`: add the result-tab strip on the results
  pane's bottom border (how `⚑`, `✦` and `‹ ›` render; that `{` `}` `P` `S`
  and `x` reach dbc in the grid and the plan view), and the log title's
  `⧉ copy` / `✕ clear` (a click there must not start a log-splitter drag).
  Updated `2026-1009-1449-phase-5-tui-pipelines-jobs`: add the pipelines & jobs browser and the runs. That
  `Ctrl+J` reaches dbc (a legacy terminal sends it as LF, decoded as
  `ctrl+j`) and `⌥J` does (Option as Meta); how `⇉ ◷ ○ ● ✓ ✗ ■ ↷ ⚠` and the
  monitor's `▾ ▸` render; a real mouse on the status bar's `● name 3m12s`;
  and `e` with a real editor on a JSON spec. The e2e step "Ctrl+J: …"
  covers the rest through the stand-in editor.
  Updated `2026-1009-1546-phase-6-plugin-sdk-builtins`: add the scripts browser's Plugins section: how the kind glyphs `⇥ ƒ ⇤ ▸` and `⚠` render, `Enter` on a plugin row opening a real editor, and the log's "loaded: …" line on return. The TUI e2e step "Ctrl+O plugins: …" covers the flow through the stand-in editor.
  Updated `2026-1010-2032-n171-n157-n145` (from N-157): add the completion popup's routine glyphs, `λ` for a procedure and `ƒ` for a function, on a real Postgres (`CALL ▮`); `tui.TestCompletionRoutineGlyphs` checks them in a rendered frame.
- **N-162** · raised `2026-1008-1331-postgres-in-docker` · value low
  Postgres in Docker is covered by unit tests over a fake docker CLI, a
  live test (`DBC_LIVE_DOCKER=1`, passed on 17 and 18), and a web e2e step
  that opens the dialog from + and the right-click menu but never presses
  Start. Not seen by hand: the TUI's version menu, the `+` menu and the
  Stop row in a real terminal; dbc web's Start (the waiting message, then
  connect) and the Stop row in a browser; the macOS app finding `docker`
  outside PATH (`binDirs`).
- **N-163** · raised `2026-1008-1450-rerun-button-on-result-tab` · value low
  The TUI's ↻ after the current result tab is covered by model-level tests
  over a rendered frame (`TestRerunByClick`, `TestResultTabPartsRerun`),
  not seen in a real terminal. Check: the glyph takes one cell and lines up
  with its click target, its colour reads under a cats theme as well as
  the built-in dark one, and the write confirm opened from the bottom
  border stays on screen.

- **N-168** · raised `2026-1008-1939-tui-tab-groups` · value low
  Hand-check the TUI's tab groups in a real terminal (and inside cats with a
  light host theme). The tests read the canvas, not a screen. Checks: a
  group's chip is filled in its colour with readable text; member titles are
  underlined and the border between them takes the group's colour; the
  hollow `[name]` chip and the `+` read as distinct from a member tab; the
  hover hint after the strip appears on `+` / a chip and goes when the mouse
  leaves; ⌥G opens under macOS Terminal + tmux, where right-click may not
  arrive.
- **N-169** · raised `2026-1009-0748-pg-dump-cli-tui-web` · value low
  Drive "Dump database…" by hand: in the TUI in a real terminal (a real dump
  to Downloads, Stop mid-run from the menu, quit mid-dump — stderr should say
  it was stopped and no `.partial` should stay), and in `dbc.app`'s
  WKWebView (the dialog, the log lines arriving, `~/Downloads`). The form and
  run path are unit-tested with a fake pg_dump, and the web dialog passed
  the e2e suite against a live Postgres 16 with Homebrew's pg_dump 16.
  Updated 2026-10-10 (`/next-list`): this machine's only pg_dump is
  postgresql@16's 16.6 (see N-170), so a hand check here needs a server of
  16 or older. A "Postgres in Docker…" 17 or 18 will refuse until libpq is
  installed or N-170 lands.
  Updated `2026-1010-2022-n184-n185-n170`: N-170 landed. A 17 or 18 server
  is now dumped with the server's own pg_dump in Docker (the web dialog's
  e2e step passed against postgres:17 that way). The hand check can use
  one, and should look at the log's "with pg_dump 17 (in Docker,
  postgres:17)" line and the restore hint's version note.

- **N-212** · raised `2026-1014-1547-failed-connects-groups-conn-clicks` · value low
  Hand-check a first connect that fails, with a real Postgres in Docker
  while Docker Desktop is stopped and then starting. The tests stand in a
  missing SQLite file and a listener that accepts and never answers. In
  the TUI and in dbc web: a tab opened from the group's idle chip or
  "New tab in" (and a restored one on its first look) stays behind the
  group's chip, says it is not connected, is saved there across a restart,
  and connects once Docker is up when it is looked at again (or Refresh /
  a click on the connection).
- **N-215** · raised `2026-1014-1603-encrypt-saved-passwords` · value medium
  Saved DSNs are encrypted now, and a plain `connections.toml` is
  rewritten encrypted by `LoadSaved` at the first start of a new build. It
  is tested on a throwaway HOME only; the real file has not been through
  it. Rebuild every dbc in use (the repo's `./dbc`, `dbc.app` via
  `mac-install.sh`: an older build would read `enc:v1:…` as the DSN), start
  one, and check that `~/.config/dbc/connections.toml` shows `enc:v1:` for
  each postgres/mysql entry, that `connections.key` is there and `0600`,
  and that each saved connection still connects. Check in the TUI and in
  dbc web, plus one edit that leaves the password empty (keep-password)
  and still connects.
- **N-217** · raised `2026-1014-1945-editor-context-menu` · value low
  The web editor's right-click menu replaces Monaco's (`editor.js
  bindMenu`, `contextmenu: false`). Its **Paste** reads through
  `navigator.clipboard.readText`, and **Cut** writes before deleting; both
  are checked only in headless Chrome with clipboard permission granted
  (e2e step "editor menu"). Check in a real Chrome (first-paste permission
  prompt), Safari (its "Paste" pop-up) and `dbc.app`'s WKWebView, where
  `readText` may be missing or refused — the row should then log "paste
  with Ctrl+V", never fail silently. Also try a right-click inside the find
  box (Ctrl+F): the browser's own menu should still open there.
- **N-221** · raised `2026-1019-1757-build-badge` · value low
  Release binaries (`.goreleaser.yml`) are built without
  `scripts/stamp.sh`, so dbc web's build badge on a released dbc shows the
  hash and commit time (from the toolchain's VCS info) but no commit
  subject. goreleaser has no template for the subject; release.yml could
  run `sh scripts/stamp.sh` into an env var and goreleaser's `ldflags` take
  it via `{{ .Env.… }}`. Only matters if the subject is wanted on releases,
  whose head commit is "Release vX.Y.Z" anyway.
  Updated 2026-12-02: done as sketched, and moved here from Open. A
  "Stamp build badge" step in release.yml, after the bump commit and just
  before GoReleaser, writes `DBC_STAMP=$(sh scripts/stamp.sh)` to
  `$GITHUB_ENV`; an empty stamp is a `::warning::`, not a failure.
  `.goreleaser.yml`'s ldflags gained `{{ index .Env "DBC_STAMP" }}`.
  `index` is needed because goreleaser templates run with
  `missingkey=error`, so `.Env.DBC_STAMP` would fail any build without the
  variable, and `tmpl.NonEmpty()` then drops the empty entry (read in
  goreleaser v2.20.3's source). Checked: the step's script, run under bash
  against a scratch `$GITHUB_ENV`, wrote one `DBC_STAMP=` line. A Go
  reproduction of goreleaser's template options gave `-s -w` with the
  variable unset, failed the dot form, and joined the stamp in when set.
  dbc built with that exact `-ldflags=` served `__buildInfo` with the
  subject. Not run: goreleaser itself (auto mode refused to run a
  downloaded binary). Check either `goreleaser build --snapshot --clean
  --single-target` with and without `DBC_STAMP` (then `rm -rf dist`), or
  the next release: its run log prints the stamp, and the released
  binary's badge card names "Release vX.Y.Z [skip ci]".
- **N-223** · raised `2026-1022-1450-auto-tab-groups-per-connection` · value low
  Hand-check automatic tab groups per connection in a real terminal (and
  inside cats) and in a real browser. Open a second tab, then move tabs
  across connections with long names (`reporting-mysql` → `repm`). Each
  connection's chip should appear at the second tab, and go when its last
  tab leaves or one tab is left. A renamed group should stay as an idle
  chip. Ungroup should keep a connection ungrouped across a TUI restart
  and a page reload, and *New connection group* should turn it back on.
  Also judge whether the abbreviations read well on real connection names.
- **N-224** · raised `2026-1024-1437-sql-format` · value medium
  Hand-check Format in a real terminal (and inside cats) and a real
  browser. In the TUI press ⌥⇧F with Option sending Meta (iTerm2,
  Terminal.app, Ghostty) and confirm it arrives as `alt+shift+f`; the unit
  test only drives the key message. Paste a real logged query (quoted, `\n`
  escapes, a label in front) and judge the layout on real queries — long
  SELECT lists, CASE, window functions, MySQL and SQLite dialect bits.
- **N-227** · raised `2026-1027-1934-live-snippets` · value medium
  Hand-check live snippets in a real terminal (and inside cats) and in a
  real browser and `dbc.app`. The unit tests, the TUI pty e2e step and the
  web e2e step "live snippets" pass. Not seen by a person:
  - The TUI's ⌥S arriving with Option as Meta (iTerm2, Terminal.app,
    Ghostty).
  - The stop marks reading clearly: the current stop lit and underlined,
    the later ones underlined, under a cats theme as well as the built-in
    dark one.
  - The dialog's preview and its ⇲ and ⚠ glyphs.
  - In Safari and WKWebView: Alt+S, and the dialog's Alt+N, Alt+E and
    Alt+D. These match on `e.code`, since a Mac's Option types a
    character.
  - Two dbc processes at once: a snippet saved in dbc web expanding in a
    running TUI, which re-reads `snippets.bytdb` when its stat changes.
  - Whether the five starters are worth keeping as they are.
- **N-234** · raised `2026-1028-1242-query-designer` · value medium
  Hand-check the query designer by a person. Only rod-driven Chrome has run
  it: the e2e step "query designer", and screenshots reviewed in the
  session. Checks:
  - Safari, Firefox and `dbc.app` (WKWebView): dragging cards and
    columns, panning with a trackpad, and Alt+D (Option types a character
    on a Mac).
  - The light and dark themes.
  - A real Postgres or MySQL database with large tables:
    - Do the index rules (10K "big", 100K "huge") help, or are they noise?
    - Do the plan badges and the full-scan count match EXPLAIN as run by
      hand?
    - Does the catalog read stay quick on a big catalog?
  - Whether the story and the guide's wording read well to someone who
    did not write them.
- **N-246** · raised `2026-1103-1915-n218-tui-editor-menu-parity` · value low
  The TUI editor menu's Paste (`tui/paste.go`) has only unit tests, with
  the clipboard reader stubbed. Check it in the real binary: locally (macOS
  pbpaste; on Linux wl-paste or xclip), and over SSH, where it falls back
  to an OSC 52 read. Note which terminals answer that read (kitty and
  Ghostty ask first; iTerm2 and tmux refuse by default and so never answer,
  which leaves only the log line).
- **N-308** · raised `2026-1110-1909-rpu-phase-1` · value low
  Three tests fail in a full run, none from a product change, found while
  running the live suites for N-251–N-253 (each also fails on `e62b012`,
  before that day's work, except the flake):
  - `tui.TestLiveNavigatorPostgres` wants 2 sidebar items for a schema of
    two tables and gets 5: the sidebar's foldable sections (`4d5600c`,
    2026-11-03) add header rows, and this opt-in test was not updated.
    Fixed 2026-11-12 in `8ffc279`
    (`2026-1112-1538-lazy-catalog-after-connect`): it counts the names
    (`tableNames`), and the whole test passes on postgres:17.
  - `workspace.TestLiveWorkspaceCompletionRoutines/postgres` wants an
    overloaded routine's detail to start with its one-argument form;
    Postgres 17 listed the two-argument one first. Either the catalog
    read should order overloads, or the test should not depend on it.
  - `jobs.TestJobFailurePolicies/stop` hung for 10 minutes once under
    `go test -race ./...` (passes alone, five times under -race): it
    waits on `cDone`, closed by pipeline c's action, but under the stop
    policy b can fail before c starts, and c is then canceled without
    running. Have b fail only once c has started. Fixed 2026-11-10 in its
    own commit after N-252: b waits (5 s at most) for c's action to
    start. Reproduced first: the old test hung at the same line within
    200 runs under `-race -cpu 1`; the fixed one passed 200.
  And `TestLiveDesigner/postgres` failed once when the live packages ran
  in parallel on the one database (passes alone): run the live suites
  with `-p 1`, as the live-db-tests note says for a full run.
  Both seen again 2026-11-12 (`2026-1112-1634-n289-rows-by-result`, on
  postgres:17): the routines test fails the same way on the tree before
  that session's change, and `TestLiveDesigner/postgres` failed once in
  a full `-race ./...` run with both servers (line 366, "the pattern
  index should find the prefix and not the range"), then passed five
  times, alone and in a `-race` run of the package.
  One more, unexplained: `go test ./userdata ./workspace ./web ./tui`
  failed once in `tui` on 2026-11-10 (after N-256), its only output a
  "pipeline slow … was stopped" line from a jobs test's cleanup; the
  failing test's name was cut off. Nine more runs of the package (five
  in a row, four in that combination) and ten `-race` runs of its job
  and run tests passed. Watch for it.
  And one in the web e2e suite: it failed once when run right after the
  full `-race` and live suites (end of RPU phase 1, 2026-11-10), in a step
  around a console switch ("connecting to lite… console-2" are its last
  log lines); the failure's own message was cut by a `| tail`. Three
  clean runs followed, one under concurrent load. Run it with its full
  output kept when it next fails.
  Updated 2026-11-18 (`2026-1118-0133-n294-n296-n297-low-color-empty-loads-dry-runs`): one more, on CI's Linux runner (run 44258040615, commit 2476452). `web.TestDumpOneAtATimeAndStop` failed after 10.03 s with "stream closed waiting for "dump"": the test client's 10 s timeout ended the event stream before the stopped dump's end event. It passed five times under `-race` here and in a `golang:1.26.1` Linux container, old and new. The fake pg_dump now `exec`s its sleep, so the stop signals the sleeping process as it would signal pg_dump. A non-interactive `sh` waiting on a foreground child holds a SIGINT until the child ends (measured: dash and macOS sh, 6 s for a 6 s sleep, 0.5 s with exec), so the old fake could leave the stop to `cmd.WaitDelay` (10 s). Watch the next CI runs.
  Updated 2026-11-18 (`2026-1118-0158-n313-n320-n322-picker-loading-select-into-brace-warnings`): the "pipeline slow … was stopped" failure in `tui` was seen again, in a full `go test ./...` after N-320's change (which touched `workspace/run.go`, not `tui`). Its output was cut by a `| tail` once more, so the failing test's name is still unknown. `./tui` alone then passed three times, and two full runs with the whole output kept (`> file`) passed. Next time, keep the whole log.
  Updated 2026-11-18 (`2026-1118-0219-n309-n310-n308-same-db-writer-script-abandon-overloads`, commit `2d9d4df`): the second bullet is fixed in the read. The Postgres routines query ordered by schema and name only, so overloads came in the server's storage order, the one-argument form first on one server and not on another. It now orders by `p.pronargs` and then the argument text (`db/routines.go`), so the form completion shows first is the one with the fewest arguments, everywhere. `TestLiveWorkspaceCompletionRoutines` passed six runs on postgres:17, which listed the one-argument form first even before the change. What is left in this item is unexplained: the `tui` "pipeline slow … was stopped" failure (seen again today, no name), the web e2e console-switch failure, and `TestLiveDesigner/postgres` failing once with the live packages run in parallel.
  Updated 2026-11-18 (`2026-1118-0349-n338-n166-n334-folds-lex-light-field-csv-options`): neither open flake was seen again. Every full `go test ./...` for N-300, N-307, N-327, N-328, N-338 and N-334 passed, each with its whole log kept, and there was no "pipeline slow … was stopped" failure in `tui`. Every one of the 14 full web e2e runs got past the console-switch steps; its failures that day were N-220, N-337, N-225 and N-245, all fixed. Still a watch item.
  Updated 2026-12-23 (`2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run`): none of the three left came up in the
  UI/UX run (N-347 to N-380), which ran the unit, browser and terminal suites
  in parallel parts after nearly every item with each part's whole log kept,
  the live suites with `-p 1` on postgres:17 and mysql:8.4, and at its end the
  unit suites under `-race`. That last one found a test of a finished export's
  download that looked for the removed file too soon (fixed, `28dab02`). Still
  a watch item.
- **N-312** · raised `2026-1112-1538-lazy-catalog-after-connect` · value low
  Hand checks of the gap between a connect landing and its catalog
  landing (`8ffc279`), which local databases close in milliseconds and no
  test holds open in a browser or on a real terminal. Wants a database
  whose catalog is slow to list (ProdDr, or a Postgres with another
  session holding `LOCK TABLE pg_catalog.pg_namespace`):
  - TUI: the Tables pane says `loading tables…`, the database and schema
    rows appear when the catalog lands without the cursor jumping, and a
    statement run meanwhile lands and keeps its status-bar summary.
  - dbc web: the same; and whether `■ Stop` / `Ctrl+K` can be reached to
    stop the read while no run is in flight (the workspace's `Cancel`
    stops it; whether the page offers the button then was not looked at).
  - dbc web: switch to a query tab whose catalog is still loading. The
    page leaves the pickers undrawn while `side.loading` (`showSide`), so
    for that moment they may show the tab before's database and schema.
    If they do, and it reads wrong, raise it.
  - A statement running on real Postgres while the catalog read is
    stalled: `TestLiveConnectLandsAheadOfABlockedCatalog` cannot show it
    (pgx prepares what it runs, and preparing even `SELECT 1` resolves
    `search_path` through the locked `pg_namespace`); SQLite's
    `TestConnectLandsBeforeItsCatalog` does. A catalog slow by size
    rather than by lock would.
- **N-315** · raised `2026-1112-1610-n311-introspection-levels` · value low
  Hand checks of the levels of introspection (N-311) on a database whose
  schema summary really is slow (ProdDr); the tests force the timeout
  with a 1ns budget. Checks:
  - At the default `full`: the first connect of a run pays the 5s once,
    after "connected", and logs the two notes (counts unavailable; read
    by schema names from here on). A second connect, a refresh, a relist
    after DDL and a second tab on the connection fill the sidebar with
    no wait and no note.
  - With `introspect = "names"` on the connection: no wait on the first
    connect either; the picker lists names without counts and has no
    "all schemas"; completion offers the open schema's tables, and
    another schema's once it is picked. Note how long the scoped
    completion read takes there.
  - With `introspect = "off"`, in a real terminal and in dbc web: the
    Tables pane's "not read" line, `r` / the refresh link listing the
    tables, and that nothing reaches the server before it (the server's
    log, or `pg_stat_activity`).
- **N-316** · raised `2026-1112-1634-n289-rows-by-result` · value low
  Hand checks of a statement's several result sets (N-289), which only
  the workspace's live test and the headless binary have exercised. On a
  MySQL connection, with a procedure that runs two or three SELECTs:
  - TUI, in a real terminal: `CALL` it; a tab per set, and whether the
    `· 2/3` survives the strip's shortening of a long title (the suffix
    is at the end, where the cut is); `{` / `}` across them; the done
    note; run it again and rerun one tab (`r` on a pinned one too) and
    see the same tabs refilled.
  - dbc web: the same, plus the tab's hover card and the grid view kept
    per tab.
  - Headless `-t html` and `-o file` with a lone `CALL` (text, JSON and
    CSV were looked at).
  - Postgres, in either UI: `BEGIN; DECLARE c CURSOR FOR …; FETCH 5 FROM
    c` shows rows, and a `CALL` of a procedure with an INOUT parameter
    its one row.
  - A script that runs such a `CALL` and `s.Show`s it (N-317), in either
    UI: a result per set behind the results bar's "Result 1 · 2 · 3".

- **N-341** · raised `2026-1129-2114-learn-sql-course` · value low
  Learn SQL (dbc web's ✎ Learn pane, `web/static/js/learn.js`). The light
  theme and windows under 1000px and 700px are done (2026-12-22): the e2e
  step "learn sql: the pane's button, narrow windows and themes" checks them.
  Still to look at:
  - a screen reader on a ✓ Check: the verdict is a `role=status` region,
    and the status bar says "✓ exercise 2.1.1: correct";
  - a person working through a chapter or two, for prompts that read
    unclearly or hints that give too little. Claude read all of it
    twice on 2026-12-22 and fixed what it found (the second time, wrong
    answers that passed), but no learner has yet. The 161 exercises are
    machine-checked (`go test ./learn/`).
  Done 2026-12-23 (`2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run`): the two new verdicts, "in the right order only
  by luck" and "never committed", drawn and looked at. Each says what is
  wrong, why, and what to add, without anything to open; the e2e step "learn
  sql: the course pane" earns both.

## Roadmap

Wanted, but deliberately not next. Empty at seeding: the session docs never
marked an item as deferred, so sorting Open items into here is the user's
call.

- **N-029** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` · value medium
  Verify the Windows rich clipboard (`clip/rich_windows.go`) on a real
  Windows machine. It cross-compiles and vets, and its CF_HTML envelope is
  unit-tested, but it has never pasted into Teams from Windows.
- **N-044** · raised `2026-0925-1353-x11-clipboard-owner` · value low
  Verify the X11 clipboard owner (`clip/x11owner.go`) on a real X11 desktop:
  a GNOME/KDE terminal paste after an HTML copy gets the markup, Teams or
  LibreOffice gets the table, and a clipboard manager (Klipper, GPaste) does
  not keep a helper alive. Only Xvfb + xclip has exercised it so far.

- **N-058** · raised `2026-0925-1902-explain-plan-sharing-pdf-jpeg-mermaid` · value low
  The plan's PDF is the picture on a page, so its text can't be selected or
  searched. A vector PDF would need the Go fonts embedded as CID fonts, and
  the layout drawn through a second backend. Only worth it if someone asks to
  search or copy from a shared PDF (`y` copies the plan as text today).
- **N-061** · raised `2026-0928-0050-sidebar-splitter-fold-and-section-splitters` · value low
  Check `dbc web`'s splitters and sidebar fold in Safari and Firefox. They were
  verified only in Chrome, and the fix that lets a press reach the editor and
  log bars depends on how Chrome hit-tests. (The bars were raised above
  Monaco's `.lines-content`, which is clipped on screen but 2^24px square with
  `contain:strict`.) The other checks: Ctrl+B / ⌘B must not open Firefox's
  bookmarks sidebar, and the › tab must be clickable in both browsers.
  Updated `2026-1001-1817-next-list-sweep`: Firefox (Developer Edition, headless via geckodriver,
  real pointer and key actions) passed 34 checks on 3 runs: a press lands
  on every bar (Monaco's `.lines-content` does not take it), each splitter
  drags, sizes and the fold survive a reload, ‹/› and the fold zone work,
  and Ctrl+B / ⌘B are `defaultPrevented`. It found Ctrl+B dead inside the
  editor on a Mac (Monaco's cursor-left; Chrome too), fixed in `editor.js`
  and covered by a `web/e2e` step. Left for a person: Safari (needs `sudo
  safaridriver --enable`), one real ⌘B in a normal Firefox window (WebDriver
  keys never reach Firefox's own menus), and the assistant pane's
  `#chat-split`.
  Updated `2026-1009-1122-phase-2-pipeline-tab`: add the pipeline canvas — the palette drag, wiring,
  panning, and the wheel (a plain wheel pans, Ctrl+wheel zooms; Firefox's
  line-mode wheel is scaled in `stage.js` but has not been seen).
  Updated `2026-1009-1349-phase-4-jobs-tab-runs-view`: add the job canvas (the same stage, drags and
  wires) and the Runs view's timeline bars (`width: max(2px, …%)`).
  Updated 2026-10-10 (N-194): add the canvas tabs' inspector edge
  (`.pisplit`, a 6px bar over the canvas's and the inspector's borders)
  and its flexbox clamp (`.pinsp` `flex-shrink` against `.pcanvas`'s
  `min-width`).

- **N-107** · raised `2026-1005-1132-assistant-code-highlighting` · value low
  Highlight TypeScript blocks in the assistant's answers. `ts`/`tsx` would
  map onto the JS spec in `codehl` and `hl.js` plus a TS keyword list
  (`interface type enum implements readonly declare namespace abstract
  keyof`…). Offered alongside JSON and shell; the user picked those two.
  Only worth it once answers about app code (calling the database from TS)
  show up.

- **N-109** · raised `2026-1005-1222-web-tab-groups` · value low
  Tab groups across browser windows: the server merges a window's
  `groups` layout write by saved-tab keys (`mergeTabGroups`,
  `web/groups.go`), so a group another window made after this one booted,
  and that holds none of that window's tabs (an empty connection group),
  is dropped by this window's next write. Likewise a rename in one window
  leaves another window's members under the old name. Only matters with
  two windows grouping at once; fix would be page-side deltas or a
  per-group stamp.
  Updated `2026-1022-1450-auto-tab-groups-per-connection`: automatic
  connection groups make this more frequent. A window drops every auto group
  none of its own tabs is on, so its next write removes the other window's
  auto groups from the store. That window writes them back on its own next
  save, and makes them again (same name) on a reload, so little is lost. The
  new `groupsOff` key (connections the user ungrouped) is written whole by
  each window and not merged, so the same limit applies to it.

- **N-117** · raised `2026-1005-1450-tui-web-parity` · value low
  A light/dark switch in the TUI. dbc web has one; the TUI takes the cats
  host's palette or its own dark one (`theme.Light()` exists, used for plan
  files). Would need a place to put it (no settings menu) and to decide how
  it interacts with a live cats theme.

- **N-133** · raised `2026-1006-1937-scripts-web-api` · value low
  rweb's radix router (v0.1.32) does not backtrack. Under one method, a
  path segment with a literal child (`examples/`) beside a param (`:name`)
  sends any value sharing the literal's first letters (`export_report.go`)
  into the literal's branch, where it fails as "no such endpoint" instead
  of matching `:name`. dbc routes around it (`web/scripts.go` keeps only
  `:name` under `/api/v1/scripts/`). Fix it upstream in rweb, which is the
  user's own library, if another route set ever needs literal and param
  siblings.

- **N-138** · raised `2026-1007-0229-next-list-sweep-3` · value low
  ETL values that MySQL cannot hold: a Postgres `timestamptz 'infinity'`
  into a DATETIME fails the load (cleanly, it rolls back; pinned in
  `etl/live_mysql_test.go`), and an unsigned BIGINT above 2^63 would
  overflow the signed BIGINT a created column gets. Mapping infinity to
  `9999-12-31` or NULL is a decision about the data, so it is left to a
  `Where` or a Transform. Neither has been seen in practice.

- **N-142** · raised `2026-1007-1156-pg-copy-hardening` · value low
  A Postgres→Postgres copy of a `money` column between servers whose
  `lc_monetary` differs is untested and unpinned. money's text follows the
  locale (`$1,234.56` vs `1.234,56 €`), and the destination parses it with
  its own, so the copy may fail or misread. `pgPinOutput` pins
  DateStyle/IntervalStyle/float digits but not this. Setting `lc_monetary`
  to `C` on both ends of a copy would fix it, but the test container had
  no second locale to prove it with.

- **N-143** · raised `2026-1007-1156-pg-copy-hardening` · value low
  The Go values a Transform or Writer may now hand Postgres (a slice → an
  array, a map/struct → JSON, a `time.Duration`, a pointer, a
  `driver.Valuer`) are encoded only by the Postgres writer
  (`etl/pgtext.go`). The INSERT path for MySQL, SQLite and bytdb passes
  them to the driver as they are, which refuses a `[]string` or a map. Do
  the same conversions there, or document the difference.

- **N-146** · raised `2026-1007-1245-result-tabs-per-connection` · value low
  Share more than one result with the assistant. One tab per connection is
  shared today (`workspace.ShareResultTab` moves the share), which covers
  "explain this result" but not "why do these two differ?". It would need
  `ai.Context` to carry several results, each with its own view, and a
  chip that names them all. Contingent on someone asking to compare.

- **N-151** · raised `2026-1007-1423-script-ddl-log` · value low
  `dbc copy` does not log its DDL. It runs through `sdb.S` like a script, but
  only `script.run` turns the DDL log on (`LogDDL`), so on a terminal a
  `--create` or `--truncate` copy shows no `DDL dst: CREATE TABLE …` line
  before its progress. It would be one `LogDDL()` call in `runCopy`, which
  prints to stderr only when stderr is a terminal. `TestRunCopy` asserts that
  output is empty for a `Create` copy, so that assertion would need to
  change. Left out because the ask named scripts.

- **N-152** · raised `2026-1007-1553-pg-copy-move-rows` · value low
  A write `Query` from MySQL (MariaDB), SQLite or bytdb commits as it runs,
  before the load, so a move whose load fails loses its rows there. Only
  Postgres reads in a transaction (`Read`) that Copy can hold until the load
  commits. SQLite and bytdb could read in one too; check what a held read
  transaction costs a file database (a writer locked out for the copy).
  Contingent on someone moving rows off a non-Postgres source.

- **N-161** · raised `2026-1008-1331-postgres-in-docker` · value low
  `pgdocker.Versions` lists 18 to 14 by hand, each with its end-of-life
  date (14 drops out on 2026-11-12 by itself). PostgreSQL 19 was still
  beta on Docker Hub on 2026-10-08 (`19beta1`, no `19`). Add it once
  `postgres:19` is published, with its EOL from
  postgresql.org/support/versioning. Check `dataDir` too, in case the
  image moves its data again, as 18 did.
  Updated 2026-10-10 (`/next-list`): still not time. Docker Hub's newest
  19 tag is `19beta4` (2026-10-07); there is no `19`.

- **N-172** · raised `2026-1009-0748-pg-dump-cli-tui-web` · value low
  A dump for MySQL connections with mysqldump, behind the same menu row and
  dialog (the row is dimmed on MySQL today). No one has asked; worth it only
  if a MySQL user does.

- **N-188** · raised `2026-1009-1546-phase-6-plugin-sdk-builtins` · value low
  Report the yaegi mis-store upstream (traefik/yaegi, v0.16.1): a binary or
  unary operator's result assigned straight into an element of a `[]any`
  that compiled code handed in (`b.Rows[i][c] = s + "!"`, also via
  `row := b.Rows[i]`) lands in the wrong frame slot — the element keeps its
  value and a local (the batch) is overwritten, so `Apply` returns nil and
  the rows are dropped. Calls, comparisons, variables and `any(…)` are
  fine; a slice the code made itself is fine. dbc routes around it
  (`script.lintStoreComputed` warns, the runner logs a transform's first
  dropped batch); `script.TestYaegiStoreComputedBug` is the minimal repro
  and fails once an upgrade fixes it — then drop the lint and the README's
  workaround paragraph.
  Updated 2026-10-10 (`/next-list`): yaegi's master still has it. The module
  cache holds an untagged master build,
  `v0.16.2-0.20260209085605-fcb76d1ece0c` (commit fcb76d1, 2026-02-09).
  The repro still passes against it, run through a scratch `-modfile` with
  the repo's go.mod unchanged. So a report upstream is still news there.
  Updated `2026-1010-2032-n171-n157-n145`: the report is drafted, ready to
  post, at `ai_docs/todo/yaegi-upstream-issue.md`, with a repro that has
  no dbc in it (yaegi alone, a compiled `*Batch` handed to an interpreted
  `Apply`). It reproduces on v0.16.1: Apply returns nil and the rows are
  unchanged, while a control storing through a variable works. Posting it
  is the user's: it goes out under their GitHub account.
  Updated 2026-10-11: filed as https://github.com/traefik/yaegi/issues/1736
  (from the user's account, at their request), in yaegi's bug-report
  layout. Before filing, the standalone repro was re-run on v0.16.1 and
  matched the draft, yaegi's tracker had no duplicate, and master was still
  fcb76d1. What remains is to watch #1736. Once a release has the fix, bump
  yaegi, and the failing `TestYaegiStoreComputedBug` is the cue to drop the
  lint and the README paragraph. Value is now low, since it waits on upstream.
  Updated 2026-10-27 (`/next-list`): #1736 is still open (last activity
  2026-10-11), and dbc is still on yaegi v0.16.1.
  Moved to Roadmap 2026-12-22 (the user's call): it only waits on #1736.

- **N-189** · raised `2026-1009-1546-phase-6-plugin-sdk-builtins` · value low
  `sql.write mode: upsert` on MySQL. It refuses today: MySQL's
  `ON DUPLICATE KEY UPDATE` matches any unique key, not the `key` columns
  named, so the semantics differ from Postgres and SQLite. Worth it only
  if a MySQL user asks (as N-172); then say the difference in the field's
  doc, or require that `key` be the table's only unique key.

- **N-214** · raised `2026-1014-1603-encrypt-saved-passwords` · value low
  The key that encrypts `connections.toml`'s DSNs sits beside it in
  `connections.key` (`0600`). That covers the file leaking alone, not
  anything running as the user. The user asked for "a simple encryption
  mechanism for now". The step up is the OS keychain: macOS Keychain
  (`security add-generic-password` / `find-generic-password`, or
  Security.framework), with the key file as the fallback elsewhere. Only
  `readKey` and `loadOrCreateKey` change; the `enc:v1:` format stays.
  Move an existing key file into the keychain on first use.

- **N-219** · raised `2026-1019-1305-query-folding-result-tab-rename` · value low
  Result tabs can be renamed in dbc web only (F2, double-click, the tab's
  menu → `Workspace.RenameResultTab`). The TUI's strip would show a name
  (`ResultTab.Title` is the name when `Named`) but has no way to set one.
  Add a key and a row on its result-tab menu (`tui/resulttabs.go`) if
  parity is wanted; no one has asked.

- **N-230** · raised `2026-1028-1242-query-designer` · value low
  The query designer is dbc web only. A TUI view would need its own way to
  show the canvas: cards and edges in cells, or a form with a list of
  tables and joins. The rules, SQL, story and plan painting are in the
  pure `designer` package, so only the drawing and editing are new.
  Nobody has asked.

- **N-241** · raised `2026-1031-0158-n238-dialect-aware-scan` · value low
  On MySQL, `"…"` is a string under the default `sql_mode` (no
  `ANSI_QUOTES`), and a backslash escapes in it as in `'…'`. sqlsplit
  reads every `"…"` as a quoted name (`backslashEscapes` answers no for
  any quote but `'`; `Lex` colors it `TokIdent`), so on MySQL
  `SELECT "a\"; b"` splits at the `;` inside the string, and a `"…"`
  string is drawn as a name. The fix would give the MySQL dialect
  backslash escapes in `"…"` too (and a string's color), but that is
  wrong under `ANSI_QUOTES`, which dbc cannot see from the text — a
  per-connection setting, or a probe of `@@sql_mode` at connect. Nobody
  has hit it; it takes a double-quoted MySQL string holding `\"`.

- **N-340** · raised `2026-1129-2114-learn-sql-course` · value low
  Learn SQL (the interactive SQL course, `learn/`, plan
  `ai_docs/plans/learn-sql.md`) is dbc web only: the user scoped it that
  way, with the TUI version left for later. Everything but the drawing is
  in the `learn` package: the course, `RenderMarkdown`, `Check` and
  `ExpectedResult`, `Seed` and `Reset`. So a TUI pane (the assistant's
  column, as in the web) needs only:
  - the lesson as text (Markdown to styled lines, not HTML);
  - keys for ✎ open (put the exercise in a query tab on `learn-sql`), ✓
    check (grade the editor), hint, expected and solution;
  - the learn-sql connection added in the TUI too (today `web/learn.go`
    does it, in memory only);
  - progress moved from web.bytdb to userdata, so the two share it as they
    share history.

- **N-345** · raised `2026-1222-1032-learn-sql-second-pass` · value low
  Decide whether Learn SQL gets a whole lesson on SQL run from a program.
  The capstone now ends with a short section on it (never paste a typed value
  into a statement, placeholders, SQL injection), without an exercise. A
  lesson could add prepared statements, a list of values for `IN`, a
  transaction held by the program, and reading errors. The snag is grading:
  ✓ Check runs SQL alone, with nothing to bind a parameter to, so the
  exercises would need `check.go` to take values, or a different kind of
  question.
  Moved to Roadmap 2026-12-22 (the user's call): not now.

## Non-goals

- **N-012** · declined `2026-0728-2000-stmt-under-cursor-and-query-cancel` —
  Highlighting the statement under the cursor in the editor: tview's `Select`
  would leave a destructive selection behind.
- **N-013** · declined `2026-0728-2022-multi-statement-headless` — modernc
  SQLite reports a stale `changes()` as `RowsAffected` for `BEGIN` (showed as
  "8 rows affected"). Pre-existing driver behavior, left alone.
- **N-014** · declined `2026-0913-2158-dbc-migrate-replaces-goose` — Running
  church's `db/migrate` on bytdb through `dbc migrate`: the files are
  Postgres-specific (`OWNER TO`, `BIGSERIAL`) and church's bytdb backend boots
  from `db/bytdb_schema.go`. Recorded so it is not attempted by accident.
- **N-015** · declined `2026-0913-2158-dbc-migrate-replaces-goose` — After
  `down-to 0`, a church migration's Down apparently leaves one table behind.
  A church concern, not a dbc one.
- **N-099** · declined 2026-10-03 (raised `2026-1002-1239-web-conn-marks`) —
  Neither UI notices a connection the server dropped (a restart, a network
  cut): the active mark — the web's bar, the TUI's `●` — stays until the
  next statement fails. A cheap check (the session guard's ping, or a
  periodic one while idle) could clear or warn on the mark. Declined by the
  user; the next statement's failure stays what reports the drop.

- **N-160** · declined 2026-10-08 (raised `2026-1008-1331-postgres-in-docker`) —
  **Stop container** disconnecting for the user instead of refusing while
  dbc is on the Docker connection. Declined by the user: it stays refused
  ("disconnect first", the same rule as **Remove…**), so a stop never
  silently rolls back an open transaction.
- **N-244** · declined 2026-11-03 · raised `2026-1103-1604-sidebar-sections-views-routines`
  — I we already get them in the first read, no need to filter out

## Closed

Newest first. Everything closed before the list existed (2026-09-24) is
written up in the session docs themselves.

- **N-213** · raised `2026-1014-1547-failed-connects-groups-conn-clicks` · value low
  In headless Chrome an overflowing query-tab strip lays its overlay
  scrollbar over the lower half of every tab and chip: a click there hits
  the strip, not the tab (`elementFromPoint` at a tab's centre returned
  `#qtabs`; the e2e `clickAt` now aims higher). Check a real Chrome, Safari
  and `dbc.app`'s WKWebView with enough tabs to scroll, with macOS's
  scrollbars on "When scrolling" and on "Always": does a click on a tab's
  lower half, or its ✕, still land? If not, raise it as a defect (room for
  the scrollbar below the tabs, or a strip that does not scroll that way).
  closed 2026-12-23, `2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run`: its cause is gone. The strip has had no scrollbar since the tabs became findable (`scrollbar-width: none`; the wheel scrolls it, and ▾ lists every tab), whatever macOS's setting. The browser step "many tabs stay findable" now asks what lies at the middle and 3 px above the bottom of every tab in sight, with the strip overflowing at 1400, 900 and 420 px: the tab. That is Chrome. Safari and `dbc.app` were not opened: Safari has the property since 18.2, and a `::-webkit-scrollbar` rule was added for those before it.

- **N-380** · raised `2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run` · value medium
  A statement put after the editor's text (a plan finding's **⤓ Insert**, the
  first-run sample) could join the one before it: after `SELECT 1 -- note` its
  separating `;` went into the comment. After nothing but comments it wrote a
  `;` that ended nothing. Both UIs. Found looking at N-341's verdicts.
  closed 2026-12-23, `2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run`: `sqlsplit.Dialect.Gap` decides from the code
  and not from the last character, and puts the `;` on a line of its own after
  a comment; dbc web's `dbc.sqlGap` is the same rule over its own lexer. One
  table of 22 cases (`sqlsplit/testdata/gap.json`) tests both, and that what
  is appended is always a statement of its own.

- **N-376** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Targets you can hit. In dbc web the sidebar's `+` and `‹` are 17×14 px,
  and the log's buttons 16 px tall. Make them at least 24×24. Offer
  "comfortable" and "compact" rows in the grid. Seen. (UI/UX plan U-32,
  phase 6)
  closed 2026-12-23, `2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run`: every button of dbc web's bars takes a click 24 px wide and tall: the two the item named, and what a measurement of the page found beside them (the result tabs with their ↻ and ×, the query tabs' × and group pills, Transpose, Copy, Export, the Run menu's ▾, the failure note's buttons, `rows`, `ERD`, `⌨ keys`). The bars stayed about as tall, since a target reaches over its bar's padding. The grid's rows are compact (22 px, as before) or comfortable (28 px), from its right-click menu or the palette, kept with the layout; the row at the top stays there. Web only: a terminal's row is one cell. Checked by a browser step that asks the page, 11 px each way from every target's middle, what a click there would hit, at 1400, 900 and 420 px and in the drawer (it fails on the old stylesheet), and that switches the rows, clicks one by its place and reloads.

- **N-379** · raised `2026-1223-1052-n363-n364-n365-rest-filter-totals` · value low
  A downloaded dump no longer has to fit in memory. dbc web's "Dump
  database…" ⤓ Download reads the file whole to send it, so one over 512 MB
  stays on the server (`MaxDumpDownload`, N-171). `sendFile`
  (`web/download.go`, N-363) sends a file straight from the disk: the dump's
  route can use it, and the limit can go.
  closed 2026-12-23, `2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run`: the dump's ⤓ Download uses the route finished exports use (`GET /api/v1/download/:token`, `sendFile`), so a dump of any size goes from the disk to the browser, and `MaxDumpDownload` and the route of its own are gone. `TestDumpDownloadBig` sends a sparse 600 MB file and checks that doing so allocates next to nothing; the browser step "dump database" downloads a real one.

- **N-372** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  A history worth searching. Record outcome, duration and row count (new
  optional fields on `userdata.Entry`, so old files still read). Show the
  full statement beside the list, mark failures, star a statement to keep
  it, and add "run again" in a new tab. Show the database's name, not its
  key (`shop.db-938973a1`). (UI/UX plan U-28, phase 5)
  closed 2026-12-23, `2026-1223-1221-n371-n372-parameters-history`: each entry now says how its last run ended (ok, failed with the error, stopped, or not run), how long it took and how many rows; the lines that say so are appended after the entry and have no SQL, so an older dbc skips them, and the start-up trim folds them in. `Ctrl+P` in both UIs has the whole statement, coloured and wrapped, beside the list (below it in a narrow window), with `✖`, `■` and `–` marks, a star that the 500-entry trim passes over, and "Run again" into a result tab of its own, with the values it had. Every word typed has to match, and `failed` finds what failed. The database is called `shop.db`, not `shop.db-938973a1`. My calls: Run again refuses a statement of another database (Enter still inserts it) and one the history has only the start of; it asks what the editor's run asks. Looked at at 100×30, 80×24, 1400 and 420 px.

- **N-371** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Parameters. A statement with `:name` or `$1` asks for values before it
  runs, remembers the last ones per console, and binds them rather than
  pasting text. The scanner has to tell `:name` from `::type`, strings and a
  slice, so `sqlsplit` finds them. (UI/UX plan U-27, phase 5)
  closed 2026-12-23, `2026-1223-1221-n371-n372-parameters-history`: a statement with `:name`, `$1` or, on MySQL and SQLite, `?` asks for its values before it runs or is explained, in one form in both UIs with the last ones filled in; Enter goes on, and a blank is not sent (`''` is the empty text). `sqlsplit.Params` finds them and leaves casts, slices, strings, `:=`, function bodies and `EXPLAIN (GENERIC_PLAN)` alone; `Bind` writes each engine's own placeholders and the driver binds the values. Values come before the `confirm_writes` question, which shows them and whose yes is to them. The tab keeps its own for a rerun, "Get more" and "Export all rows", and an error's place is mapped back to the SQL as typed. Kept beside the console in `<console>.values.json` (0600), moved and deleted with it. Checked on all four engines (numbers, decimals, dates, booleans, NULL, `LIMIT`, `IN`, a quote in a value, and MySQL's prepared cells against its plain ones), at 100×30, 80×24, 1400, 900 and 420 px. `:naïve` is one name here, though the editor still colours only `:na`.

- **N-370** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Point at the error. Postgres sends the character position; mark it in both
  editors and put the caret there on click. Where an engine names only a
  token (`near "x"`), mark it when it occurs once in the statement, and
  otherwise mark the statement. Needs the live Postgres suite. (UI/UX plan
  U-26, phase 5)
  closed 2026-12-23, `2026-1223-1152-n369-n370-sidebar-columns-error-marks`: a failed statement is marked in the editor where it went wrong, in both UIs: the word in red, or the statement's lines when the engine names no place, or a name the statement has twice. The note over the results has `→ line 3`, and `F8` ("Go to the error") does the same from anywhere. `workspace.Spot` finds the place: Postgres's character position, bytdb's `pos`, `column` and `table` fields, the rest of the statement that MySQL quotes, SQLite's token or name; comments and strings with the same word are passed over. The mark follows the statement through edits around it, goes with an edit in it, and comes back with an undo or a reload. bytdb's short messages now say which word ("syntax error at "form""). Not for an EXPLAIN, which has no note over the results. Tests: `workspace/errspot_test.go` on all four engines (Postgres 17 and MySQL 8.4 among them), `tui/errspot_test.go` (140×45, 100×30, 80×24), the browser step "where the error is" (1400, 900 and 420 px, a reload), and all the suites.

- **N-369** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Columns in the sidebar. A `▸` on a table opens its columns with types and
  keys, from the schema completion already reads. Click inserts a name.
  "Show columns" stays for the full listing. (UI/UX plan U-25, phase 5)
  closed 2026-12-23, `2026-1223-1152-n369-n370-sidebar-columns-error-marks`: a table or a view in the sidebar opens to its columns, by a click on its `▸`, `→`, or "Open its columns" in its menu, with their types, `PK` and `↗` (`workspace.OpenTables`). Enter or a click on a column puts its name in the editor, quoted where it must be, and one right after another makes a list. The columns are of the schema completion keeps, read off the loop when it is not there; the ones last seen stay on screen while it is read again after a run that changes the schema. Which tables are open is the tab's workspace's, so in dbc web a reload keeps them. `→` and `←` walk the list as a tree, sections included. A find is of tables' names, and brings an open match's columns. "Show columns" stays. Tests: `workspace/tablecols_test.go` on every engine (Postgres 17 and MySQL 8.4 among them), `tui/tablecols_test.go` (100×30 and 80×24), `web/tablecols_test.go`, the browser step "columns in the sidebar" (1400, 900 and 420 px, a reload), and all the suites.

- **N-368** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Zoom the results in the web: `z`, as in the TUI, and a double-click on the
  results bar. (UI/UX plan U-24, phase 4)
  closed 2026-12-23, `2026-1223-1126-n367-n366-n368-column-types-copy-as-sql-zoom`: `z` in the results of dbc web, or a double-click on their bar, gives them the whole column and gives it back; also "Give the results the whole column" in the palette. Three lines of the editor stay, scrolled to the caret, and the log goes; the status bar says how to go back. The heights from drags and the log's fold are as they were afterwards. Dragging the bar under the editor ends it, as does `Alt+M`, which shows the log; in the TUI `Alt+M` does so too, where it used to change a log that was out of sight. Tests: the browser step "the results with the whole column" (1400, 900 and 420 px), `tui/logfold_test.go`, the palette step that runs every command, and all the suites.

- **N-366** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Copy as SQL: `IN ('a','b')` from a column, and `INSERT` statements from
  rows, quoted by the connection's dialect. (UI/UX plan U-22, phase 4)
  closed 2026-12-23, `2026-1223-1126-n367-n366-n368-column-types-copy-as-sql-zoom`: "SQL INSERTs" and "SQL IN (…)" are in the copy menus of both UIs (`workspace.CopySQL`). An INSERT a row, into the result's one table by its own column names, or into `table_name` for a join; the IN is of the cursor's column, or of the picked cells of one, each value once, NULLs left out and said so. Names and values are quoted by the engine (`export.SQLLiteral`, from N-367); bytdb finds nothing for a bare string in an `IN` against a date, timestamp or uuid, so there the type is named (`'2026-01-02'::date`). The TUI's grid menu had grown past a 24-line screen, and rows past the edge could not be seen: a menu now scrolls with its cursor and the wheel, and says how many rows are past each edge. Tests: on every engine each value is found by its IN, and a row deleted is made again by its INSERT (`workspace/describe_test.go`, Postgres 17 and MySQL 8.4 among them), `workspace/sqlcopy_test.go`, `tui/describe_test.go` (100×30 and 80×24), `tui/menu_test.go`, `web/describe_test.go`, the browser step "columns that explain", and all the suites.

- **N-367** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Columns that explain themselves. `model.Result` carries no types; add
  them. Show the type under or beside the name, and mark keys when the
  result is one table's preview. On a foreign key's value, "go to customers
  42" opens that row in a new result tab. (UI/UX plan U-23, phase 4)
  closed 2026-12-23, `2026-1223-1126-n367-n366-n368-column-types-copy-as-sql-zoom`: a result has its columns' types (`model.Result.Types`, from the driver), and `workspace.Describe` adds the keys when it is one table's. Which table column each result column shows is read from the statement (`sqlcomplete.SourceOf`), which answers only for a plain SELECT from one table; the keys come from the schema completion keeps, read off the loop if it is not there yet. dbc web has the type under the name (`PK int4`, `↗ int4`), the TUI beside it where there is room and in the strip for the cursor's column. `d`, or "Go to owners 7" in the grid's menu, opens a foreign key's row in a result tab of its own, a key of several columns included; a NULL says why it leads nowhere. The value is written as SQL by `export.SQLLiteral`. Digits in a column of text no longer count in a range's totals. Tests: every engine reads each kind of value back by its literal and follows both kinds of key (`workspace/describe_test.go`, Postgres 17 and MySQL 8.4 among them), `sqlcomplete/source_test.go`, `export/sql_test.go`, `tui/describe_test.go` (100×30 and 80×24), `web/describe_test.go`, the browser step "columns that explain" (1400 and 420 px), and all the suites.

- **N-365** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Selection totals. Selecting numbers shows `12 cells · sum 1,204.50 · avg
  100.38 · min · max` in the results bar, in both UIs. Keep the frame
  budgets in the tests. (UI/UX plan U-21, phase 4)
  closed 2026-12-23, `2026-1223-1052-n363-n364-n365-rest-filter-totals`: a range with numbers in it reads `12 cells · sum 1,204.50 · avg 100.38 · min 3.00 · max 240.00`, in the web's results bar and in the strip under the TUI's rows, which leaves out the last ones where there is no room (`workspace/totals.go`, both UIs). A number is told by its text, since Postgres sends NUMERIC as text and MySQL everything, and is added as a decimal, so money stays exact. NULLs, texts and codes like `007` are left out, and then it says how many numbers there were. The TUI adds up to 100,000 cells in the frame (about 1.4 ms) and more of them off the event loop, one range at a time. The page asks the server (`GET …/totals`), which has the rows it never loaded, once a range has stood still for 60 ms. Tests: `workspace/totals_test.go`, `tui/totals_test.go` (100×30 and 80×24), `web/filter_test.go`, the browser step "a range's totals" (1400 and 420 px), and all the suites but the live ones.

- **N-364** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Filter the rows in hand. Type to keep matching rows, or right-click a cell
  for "only this value" and "not this value". It works on rows already
  fetched and says so when the result was cut. Both grids already draw
  through a display order, so a filter is a shorter order. Copy and export
  follow the view. Keep the frame budgets in the tests. (UI/UX plan U-20,
  phase 4)
  closed 2026-12-23, `2026-1223-1052-n363-n364-n365-rest-filter-totals`: `f` in the results opens a line under the rows, and typing keeps those with the text in one of the columns shown. "Only this value" and "Not this value" are in the grid's menu and the palette, and add up. The line says what is kept for as long as the filter is on; Esc clears it, with the cursor still on its row. The rows kept are a shorter order over the sorted one (`workspace/filter.go`, both UIs), so the cursor, a sort, a find, copies, exports and the assistant follow it. Counts say it ("12 of 1000 rows", "12 of the first 1,000 rows · more on the server"), and so do the words of a copy or an export. A rerun and a fetch of more rows keep the filter, and each result tab has its own. The TUI filters a large result off the event loop, with the sort. The page sends its filter with each request that names a row, so a value past 500 characters cannot be picked there. The assistant is told of the filter only where rows are sent, and never of a test on a hidden column. Tests: `workspace/filter_test.go` (50,000 rows in about 6 ms), `tui/filter_test.go` (also at 100×30 and 80×24), `web/filter_test.go`, `ai/prompt_test.go`, the browser step "filter the rows in hand" (1400, 900, 600 and 420 px), and all the suites but the live ones.

- **N-363** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Get the rest of a cut result. Next to N-346's notice: `fetch 10,000`,
  `fetch all` and `export all`. Each reruns the statement with another cap,
  and only when it is a plain read. "Export all" streams to the file, so
  memory doesn't grow with the result. After N-346. (UI/UX plan U-19, phase
  4)
  Updated `2026-1222-1244-n346-cut-result-says-so`: N-346 is done. The web grid's
  payload carries `truncated` and `more`. A pipeline preview is cut too, by
  its preview sink, and has no statement to rerun.
  closed 2026-12-23, `2026-1223-1052-n363-n364-n365-rest-filter-totals`: a cut result has "Get more" beside its notice, in the grid's menu and in the palette (`fetch-more`, `fetch-all`, `export-all`), with the same rows and words in both UIs (`workspace/rest.go`). A fetch runs the statement again under a cap of its own (`db.CapRows`), into the same tab, keeping what a rerun keeps, and the cap stays for a rerun of that tab. The steps are 10,000 and 100,000, and "all" stops at 500,000 rows, since a tab holds them in memory and a page cannot scroll many more. All rows fetched this way are shown, whatever `max_display_rows` says. "Export all rows" writes each row to the file as the driver reads it (`export.RowStream`, which was the shell's), as CSV, TSV or JSON, with the grid's columns and in the statement's own order. dbc web writes a temp file and sends it straight from the disk (`web/download.go`). Not offered, with the reason, for a statement that may change data or a result with no statement. Tests: `workspace/rest_test.go`, `tui/rest_test.go`, `web/rest_test.go`, `TestLiveCapRows` (Postgres 17 and MySQL 8.4), the browser step "the rest of a cut result" (1400, 900, 600 and 420 px), and all the suites, live ones included. Raised N-379.

- **N-362** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Keyboard reach in the web. No key moves from the editor to the grid, and
  the grid has no find (`/` does nothing). `F6` and `Shift+F6` cycle
  sidebar, editor, results and log, with a visible focus ring. `/` in the
  grid finds, as in the TUI, with `n` and `N`. Seen; read. (UI/UX plan U-18,
  phase 3)
  closed 2026-12-22, `2026-1222-1605-n360-n361-n362-quiet-line-first-run-panes-by-key`: in dbc web `F6` and `Shift+F6` go round the sidebar, the editor, the results and the log, from inside Monaco too. A folded pane is passed over, and the one reached is ringed until the next key or click. `/` in the grid (or "Find…" in its menu) opens the TUI's find line under it: typing goes to the first match, `Enter` and `Shift+Enter` step, `Esc` closes, and `n` and `N` repeat it from the grid. The search is the server's (`GET …/find`), over every row, the whole of long values and only the shown columns, since the page holds a few hundred rows. The matching moved from the TUI to `workspace/find.go`, and both use it. The TUI has `Tab` for the panes and was left as it was. Checked: `web/find_test.go`, the TUI's find tests, the browser step "F6 round the panes, and / in the grid" (find also at 420 px), screenshots at 1400 px (dark theme), and all the suites but the live ones.

- **N-361** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  A first run that leads somewhere. Today it is an empty editor and one line
  of grey text, and the web's Monaco has no prompt where the TUI's editor
  does. With no saved history, the results pane offers four actions: run a
  sample on the demo, add a connection, start Postgres in Docker, open Learn
  SQL (dbc web only until N-340). The web editor gets the TUI's prompt text.
  Empty states elsewhere name the next step. Seen. (UI/UX plan U-17, phase
  3)
  closed 2026-12-22, `2026-1222-1605-n360-n361-n362-quiet-line-first-run-panes-by-key`: until something has been run, the empty results pane of both UIs offers ways to start: run a sample query (only on a demo connection), add a connection, Postgres in Docker, and in dbc web Learn SQL, which the TUI's list gets by itself once N-340 gives it the command. The list and its words are the engine's (`workspace/firstrun.go`); it is gone with the first entry in the history, a failed run's too. The sample goes into the editor, after any draft, and runs from there. The TUI takes a click, or `↑` `↓` `Enter` in the pane; the web's are buttons. An empty SQL editor in dbc web says what the TUI's does (Monaco's `placeholder`). In the TUI's sidebar the empty connections and tables lists name the next step; the other empty lists looked at already did. Checked: `workspace/firstrun_test.go`, `tui/firstrun_test.go` (also at 80×24), the browser steps "boot" and "a first run's ways to start", screenshots at 1400 and 420 px (dark theme), and all the suites but the live ones.

- **N-360** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value low
  Short messages near the action. In dbc web, "copied…" and "downloaded…"
  appear only in the log. One quiet line at the bottom right for "copied 3×4
  cells" and "downloaded x.csv"; errors stay until dismissed. The TUI uses
  its status bar. The log still gets every line. Seen. (UI/UX plan U-16,
  phase 3)
  closed 2026-12-22, `2026-1222-1605-n360-n361-n362-quiet-line-first-run-panes-by-key`: what a copy, a download or a saved file came to is said next to the action as well as in the log. In dbc web it is one line at the right end of the status bar (`dbc.tell` in `core.js`), in place of the key hints, so it covers nothing; it shows above a dialog's shade, since Inspect copies too, and is read out. Good news goes after five seconds; an error stays until its `✕` or the next such line. In the TUI it is the status bar's text (`tell` in `tui/app.go`), but not while a query runs, whose status it would replace. A cut result's export says "incomplete" there too. It covers copies, exports, plan and diagram files and a dump's download; server news and changes that show on the page stay the log's. Checked: `tui/app_test.go`, `tui/cut_test.go`, the browser step "a quiet line for copies and downloads", screenshots at 1400 and 420 px (dark theme), and all the suites but the live ones.

- **N-375** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  The plan starts at the plan. In dbc web the title, buttons, facts and
  statement take about 250 px before the graph, which had about 90 px at
  1440×900. Use one header row and fold the statement. Seen. (UI/UX plan
  U-31, phase 6)
  closed 2026-12-22, `2026-1222-1544-n374-n373-n375-small-windows-log-fold-plan-header`: the Plan tab's header is one row in dbc web: the headline, the comparison with the last plan, `◈ Again`, `▶ Analyze`, `⧉ Copy / save ▾`, `✦ Send to chat` and `▸ SQL`, which opens the engine, the connection, the `EXPLAIN` dbc sent and the statement, and stays as it was left for the next plan. The copies as text and as the engine's output and the page, once buttons, are rows of the menu, with their keys. Before, the header took 222 px of the pane's 336 at 1440×900, and the graph had 68; now the header is one row there and at 900 px, two at 420 px, and the graph has over 55% of the pane at each. The standalone page keeps its header in rows: it has a window to itself. Checked: the browser step "the plan starts at the plan", screenshots at the three widths and of the standalone page (dark theme), and all the suites but the live ones, the web shards after a fix to the harness.

- **N-373** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  The log folds to one line. At 80×24 the log takes 7 of 24 rows and the
  grid shows 6 rows of data. Its last message stays visible, and it opens by
  itself on an error. Seen. (UI/UX plan U-29, phase 6)
  closed 2026-12-22, `2026-1222-1544-n374-n373-n375-small-windows-log-fold-plan-header`: the log folds to one line with its newest message, in both UIs: `Alt+M` (a command of the table, so F1 has it), the `▾` on its title, or a click on the line. A tall window starts with it open, a short one folded (under 30 rows in the TUI, 600 px and under in dbc web), and each choice is saved for windows of that height. An error opens a folded log until a run on its connection succeeds, changing neither choice; in a short terminal it then takes a quarter of the column, not its full height. A folded log is out of Tab's round, and its commands from the palette open it while they are used. At 80×24 the grid has 10 rows of data where it had 6. Also: a long unbroken word in the web log (a file path) is broken onto the next line instead of running past the edge. Checked: `tui/logfold_test.go`, the browser step "the log folds to one line" (1400×900, 1400×560, 420×560), screenshots in the dark theme, and all the suites but the live ones.

- **N-374** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Small windows get a layout, not a squeeze. Web below 700 px: the sidebar
  becomes a drawer, and the toolbar is one row (three today). TUI below 100
  columns: the sidebar starts folded unless the user chose otherwise, and
  the assistant takes the work column instead of leaving a 22-column editor.
  After N-359. Seen. (UI/UX plan U-30, phase 6)
  closed 2026-12-22, `2026-1222-1544-n374-n373-n375-small-windows-log-fold-plan-header`: small windows have layouts of their own. The TUI under 100 columns: the sidebar starts folded, and the choice made there is kept apart from the wide window's, both in the saved layout; the assistant and the work column take turns, the one with the keyboard on screen, and a run, an explain or a tab switch brings the work forward. The sidebar can now be asked for down to 52 columns (72 before), and under that `^L` says why not instead of putting the keyboard on a list that is not drawn. dbc web under 700 px: the sidebar is a drawer behind `☰` (`Ctrl+B`), closed by a run, `Esc`, a press beside it or the keyboard going to the work; the top bar is one row, words folding to glyphs under 560 px (their names kept for a screen reader), with a line of its own for an open transaction. The results bar wraps there rather than break its buttons' words. Checked: `tui/narrow_test.go`, the terminal suite at 100×30 and 80×24, the browser steps "a drawer for the sidebar in a phone's window" and "the top bar in groups, and its menus" (700, 561 and 420 px, a script tab's bar too), screenshots at 420 px in the dark theme, and all the suites but the live ones.

- **N-359** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  A toolbar in groups. Web: eleven controls of equal weight become `Run ▾`
  (run, run all, explain, analyze) with Stop, then `New ▾` (query, design,
  script, pipeline, job), then History and Runs, then the Assistant and
  Learn toggles at the right; below 1100 px the last groups fold into `⋯`
  instead of wrapping. TUI: at 100 columns and below the bar is nine bare
  glyphs, and hovering one doesn't name it (`toolbarSpecs`,
  `tui/layout.go:116`); when labels don't fit, keep them on Run, Stop, Copy
  and Ask, and move the rest behind `⋯ More`. Hovering any button names it
  in the status bar. After N-358. Seen. (UI/UX plan U-15, phase 3)
  closed 2026-12-22, `2026-1222-1518-n358-n378-n359-command-table-palette-toolbar`: both bars are in groups, and every row and button is one of the command table's. dbc web: `▶ Run` with a `▾` (run, run all, explain, analyze) and Stop; `+ New ▾` (query tab, design, Go script, pipeline, job, and opening saved ones); History and Runs; the Assistant, Learn and light or dark. At 1100 px and below the last two groups are rows of `⋯`; `+ New ▾`'s script, pipeline and job are commands too, so F1 finds them. The TUI: where the words do not all fit, Run, Stop, Copy and Ask keep theirs and the rest are in `⋯ More`, with their keys and why one is dim; bare glyphs are left only under about 66 columns. The status bar names the button under the mouse, with its key or why it does nothing now. Checked: `tui/toolbar_test.go` at 180, 120, 100, 80 and 50 columns, the browser step "the top bar in groups, and its menus" at 1400, 1101, 1100, 900, 760 and 420 px (one line, nothing off the edge, each menu's rows, and picks from them doing their work), screenshots in both themes, and all the suites but the live ones.

- **N-378** · raised `2026-1222-1421-n355-n356-n357-read-only-ask-first-real-transaction` · value low
  The web e2e step "go to and rename an alias and a column" failed once on
  2026-12-22, and passed on the rerun. The error was Monaco's own unhandled
  `Canceled` rejection: an editor or its rename box was disposed with a request still out, and the
  harness counts every unhandled rejection as an error. `editor.js` already
  catches one such promise. Find which dispose it is, and either wait for
  the request in the step or catch it there; do not have the harness ignore
  every `Canceled`.
  closed 2026-12-22, `2026-1222-1518-n358-n378-n359-command-table-palette-toolbar`: the dispose is the usages list's (Monaco's peek): its tree debounces a changed selection by 0 ms, and closed inside that moment it rejects a promise nobody holds. Shown by closing it in the same tick as a selection change (rejects every time) and a turn later (never). For a user it is one line on the console, so the steps wait: all three that close a usages list go through `closeUsages`. 49 runs of the step under load passed; before, 1 of 14 failed.

- **N-358** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  One command table, one palette. The same keys are written by hand in
  `tui/help.go`, `KEYS` in `web/static/js/app.js:5283`, the README and the
  menus. Put them in one Go package: id, name, keys per UI, where it
  applies, and why it can't run now. **Decided 2026-12-22: F1 becomes the
  palette** in both UIs, and an empty box shows the keys list, so nothing is
  lost. Type "transp", press Enter, it runs. Tables, connections, consoles
  and scripts are findable in the same box. A test fails when a command has
  no entry. Keep the keystroke budgets in the tests. Large: several commits.
  N-359 builds on it. (UI/UX plan U-14, phase 3)
  closed 2026-12-22, `2026-1222-1518-n358-n378-n359-command-table-palette-toolbar`: package `commands` is the one table: 100 commands (89 the TUI has, 69 dbc web has) with their name, other words for them, keys in each UI, pane and needs. Both UIs take their keys, their menus' key hints, the web's button titles and the keys list from it. F1 is the palette in both: type, Enter; tables, connections, consoles and scripts are in the same box; what cannot run now is dim and says why; with nothing typed it is the keys list. A script opens rather than runs. A pane's own command is given by pressing its key in the pane. Tests hold the table, the two UIs' key switches, the page's acts and both README tables to each other (the README had never listed 30 keys), each UI has a test that gives every command and looks for a change, and the two scorers share one file of cases. Found on the way and fixed: in dbc web a transposed grid carried over to a tab with no result.

- **N-357** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Show the real transaction. The "session state" badge appears after any
  statement that isn't a plain read (`db/manager.go:894`, `db/effect.go`),
  so an autocommitted `INSERT` later triggers "may hold a transaction"
  prompts. Replace it with `transaction open`, carrying **Commit** and
  **Rollback**. Postgres reports the true state (`pgconn.TxStatus`). For
  SQLite, MySQL and bytdb, find out what the drivers expose, and keep
  today's cautious guess where they expose nothing. The close, switch,
  disconnect and quit prompts then fire only when something would be lost.
  Needs the live Postgres and MySQL suites. Stands alone. Badge seen,
  prompts read. (UI/UX plan U-13, phase 2)
  closed 2026-12-22, `2026-1222-1421-n355-n356-n357-read-only-ask-first-real-transaction`: "transaction open" (or "transaction failed") shows in the TUI's status bar (a click or ⌥E opens Commit / Rollback) and in the browser's top bar with the two buttons. It is the engine's own answer after each statement (`db/txstate.go`): Postgres's `TxStatus`; MySQL's in-transaction flag and bytdb's session, both read by reflection from unexported fields, with the old guess as the fallback if a driver version moves them; on SQLite a `BEGIN` that is refused inside a transaction, tried only when the answer may have changed. Close, switch, disconnect and quit ask only when a transaction, settings, locks or temp tables would be lost, and say which; the browser now asks before a switch too, which it never did. A `CALL` or a `DO`, whose text does not say what it left, no longer raises a question, though a lost connection still counts it. Commit and Rollback land no result, so the rows on screen stay and pinned result tabs don't refuse them. Tests: all four engines (Postgres and MySQL live, a MySQL deadlock included), both UIs, a browser step at 1400 and 420 px.

- **N-356** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Ask before the statement you'd regret. Today a `DELETE` with no `WHERE`
  runs on any connection with no question (seen). **Decided 2026-12-22:
  "risky" is the default, on every connection**, labelled production or not.
  `UPDATE` or `DELETE` with no `WHERE`, `DROP` and `TRUNCATE` ask once,
  naming the connection and the statement, with Cancel focused.
  `confirm_writes = "risky" | "all" | "off"` sets it per connection.
  Headless runs never ask. Needs a "has a top-level WHERE" test in
  `sqlsplit`, with fuzz cases, because a wrong "yes" is the dangerous
  answer. The plan doesn't say what a script, pipeline or job started from a
  UI does; settle that when building. Needs the live Postgres and MySQL
  suites. After N-355. (UI/UX plan U-12, phase 2)
  closed 2026-12-22, `2026-1222-1421-n355-n356-n357-read-only-ask-first-real-transaction`: `confirm_writes = "risky" | "all" | "off"` on a connection (`config.Care`), risky unless set. A run from the editor that covers an `UPDATE` or `DELETE` with no `WHERE` (a CTE's too), `DROP`, `TRUNCATE`, an `ALTER TABLE` that drops a column or a partition, or an `EXPLAIN ANALYZE` of one of these is not started: the workspace returns the question (`workspace/ask.go`), and both UIs draw it with Cancel focused. A run of several asks once and lists at most five. The yes carries a key taken over the connection and the exact statements, so a buffer or connection changed under the dialog is a new question. A no leaves nothing in the history. `sqlsplit.NoWhere` finds the statement's own `WHERE`, settling every doubt as "no WHERE"; `FuzzNoWhere` holds it to that. Settled while building: a script, a pipeline and a job never ask, since what a Go script runs is not known beforehand, a question in mid-run would hold its transaction open, and a file that empties a table was written to; `read_only` covers those. A write on a read-only connection is refused, not asked about. Both connection forms have **Ask before**. Tests: `TestNoWhere`, `TestAskFirst`, `workspace/ask_test.go`, `tui/ask_test.go`, `TestRiskyRunIsAsked`, and the web e2e step "a risky run asks first" at 1400 and 420 px.

- **N-355** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Read-only connections: `read_only = true`. Where the engine can enforce
  it, it does (Postgres `default_transaction_read_only`, SQLite
  `query_only`, MySQL `SET SESSION TRANSACTION READ ONLY`). dbc also refuses
  writes by its own classifier (`db/effect.go`), so the message is clear. It
  covers scripts, pipelines and `dbc copy` too, or it isn't a promise. Needs
  the live Postgres and MySQL suites. After N-354. (UI/UX plan U-11, phase
  2)
  closed 2026-12-22, `2026-1222-1421-n355-n356-n357-read-only-ask-first-real-transaction`: `read_only = true` on a connection, in the config file, the saved file and both forms (`config.Care`). The engine enforces it where it can: Postgres by a startup parameter, checked on each new session so a pooler that drops it fails the open; MySQL and SQLite on each new connection. bytdb has no such setting, so its driver connection is wrapped and every statement checked. dbc's own look at the statement (`db/readonly.go`) comes first, for the message, and refuses what would switch the engine's setting off; what the text does not say (CALL, DO, EXECUTE) is the engine's to decide, and refused on bytdb. A refusal leaves an open transaction alone, does not mark the session, and does not relist. `etl.Conn.ReadOnly` refuses copies, writers and pipeline sinks before the source is read; `migrate up`/`down`/`redo` are refused, and `status`/`version` look without making the version table. `pending` and those two now report a failure to read that table instead of calling everything pending. A change of the setting reconnects, so it is refused while a tab is on the connection. Marked `ro` on the row and `read-only` in the header and the status bar, and listed by `dbc conns`. Not covered, and said in the README: a script that takes `s.DB` and switches the engine's setting off itself. Tests: `db/readonly_test.go` (a table of statements, SQLite and bytdb end to end, live Postgres and MySQL), `TestReadOnlyDestination`, `TestReadOnlyLooks`, `TestReadOnlyReconnects`, `TestReadOnlyRunRelistsNothing`, `TestReadOnlyIsDrawn`, the web e2e step "a connection's label and colour", and the built binary by hand on all four engines.

- **N-354** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  A connection has a colour and a role. Nothing marks which connection is
  production (`config.Connection` has no such field). Two optional keys,
  `label = "prod"` and `color = "red"`, in the config and both connection
  forms. The colour marks the connection's row, its tabs, the topbar name
  and a thin line over the editor. The label is always written out, so
  nothing rests on colour alone. First of the write-safety three: then
  N-355, then N-356. (UI/UX plan U-10, phase 2)
  closed 2026-12-22, `2026-1222-1337-n350-n377-n354-tabs-info-line-connection-mark`: `label` and `color` on a connection (`config/care.go`), in the config file, the saved file and both forms. One struct, `config.Care`, is embedded in the five types a connection's settings pass through, so the next keys (N-355, N-356) reach them all. Six named colours, the tab groups' hues, since a free hex value would read on one theme only. The colour is on the row, the tabs, the name (web header, TUI status bar) and a line over the editor; the label is in words beside it, and in `dbc conns`. A connection's tab group takes its colour, and no other group is drawn in a colour a connection uses. A value that cannot stand warns and falls back in the files and is refused in the forms. On a short terminal the TUI's form now scrolls to the focus. Tests: `config/care_test.go`, `tui/care_test.go`, `TestCareRidesTheForm`, and the web e2e step "a connection's label and colour" at 1400 and 420 px.

- **N-377** · raised `2026-1222-1244-n346-cut-result-says-so` · value medium
  The web results bar's info line gives way to the result tabs. With two tabs
  at 900 px, or one at 420, it has no width at all, and with four at 1400 it
  has about 50 px, so a whole result's row count, its sort, the hidden
  columns and the selection's size go unseen. N-346 fixed this for a cut
  result alone: the bar takes a second line, which the info shares with the
  actions (`.rbar:has(.cut)`, `web/static/css/app.css`). Decide whether every
  result gets that, at the cost of a grid row on narrow windows, or only one
  with a sort, hidden columns or a selection. The bar must not change height
  while cells are being selected. Measured in headless Chrome.
  closed 2026-12-22, `2026-1222-1337-n350-n377-n354-tabs-info-line-connection-mark`: every result gets it. The bar's right side asks for a fixed 235 px whenever the info line has something to say, and takes a second line, with the actions, when the tabs leave less (`.rbar:has(.grid-info:not(:empty))`, `app.css`). Giving it only to a result with a sort or a selection was turned down: the bar would grow as the first cell is selected and move the grid under the drag. Test: the web e2e step "a cut result says so" now also checks a whole result's line and the bar's height across a selection, at 1400, 900 and 420 px.

- **N-350** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Tabs stay findable. Web: with 15 tabs the active tab and the **+** are
  both outside the strip, and nothing scrolls them into view (`renderTabs`,
  `web/static/js/app.js:4706`). TUI: with nine tabs at 100 columns and
  below, every "Query N" reads "Que…" (`tui/tabs.go:836`). Fix: web scrolls
  the active tab into view on every redraw and keeps **+** fixed at the
  right with a `▾` list of all tabs; the TUI shortens from the middle
  (`Qu…9`) or shows the number alone, never nine equal labels. It is the
  first item about layout, so it also gives the e2e suites their narrow
  sizes: 100×30 and 80×24 in `tui/e2e` (140×45 only today), 900 and 420 px
  in `web/e2e`. Seen. (UI/UX plan U-5, phase 1)
  closed 2026-12-22, `2026-1222-1337-n350-n377-n354-tabs-info-line-connection-mark`: web: `+` and a new `▾` sit beside the strip (`.qbar`), so they stay at its right end once the tabs outrun it; `▾` is there only while a tab is scrolled away or folded, and lists them all. The strip follows the tab on screen when that tab, its place or the width changes, but not on a redraw another tab caused, which would pull it back from where the user scrolled it (`fitStrip`, `app.js`). Its scrollbar, which was drawn across the titles, is gone; the wheel scrolls it. TUI: a title is cut from the middle and keeps its number (`Qu…9`), or is the number alone (`shortTitle`, `tabWidths` in `tui/tabs.go`); where group chips leave no room even for those, the strip shows the part around the active tab between `‹` and `›`. Narrow sizes: `tui/e2e/narrow_test.go` runs at 100×30 and 80×24 beside the 140×45 suite, and the web steps for layout run at 1400, 900 and 420 px. Tests: `TestNineTabsReadApart`, `TestShortTitle`, `TestStripAroundTheActiveTab`, `TestNarrow`, and the web e2e step "many tabs stay findable".

- **N-352** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Small inconsistencies. **Decided 2026-12-22: `s` sorts and only `S`
  shares.** In the TUI's grid both share the result tab with the assistant
  (`resultTabKey`, `tui/resulttabs.go:436`), while in dbc web `s` sorts, so
  a missed Shift can send rows out. Make `s` the same as `o` in the TUI's
  grid (`sortByCursor`, `tui/app.go:952`). The plan view goes through
  `resultTabKey` too (`tui/explain.go:146`) and has nothing to sort, so
  there `s` does nothing. Update the README's key table ("`s` too") and both
  keys lists. Also: "1 row", not "1 rows", wherever a count is still glued
  to "rows" (`workspace/run.go:754`, `workspace/events.go:366`,
  `web/grid.go:363`, `tui/grid.go:591`, `export/export.go:403,405`, "rows
  affected" at `web/static/js/grid.js:200`), and a new tab stops logging two
  lines about its console. The Learn button's toggle, the other part of U-8,
  is done. (UI/UX plan U-8, phase 1)
  closed 2026-12-22, `2026-1222-1315-n347-n349-n351-n353-uiux-phase-1`: `s` sorts in the TUI's grid, as `o` does, and only `S` shares; in the plan view `s` does nothing. Every row count goes through `model.CountRows` (`dbc.rows` in the page), including pipelines', jobs' and copies' lines, which had the same "1 rows". A new tab in dbc web no longer logs its console (the tab's tooltip has it); a connection switch that swaps the console on screen still does. The TUI's new tab logged no such line. Tests: `TestShareResultTab`, `TestShareRefusedWithoutAIRows`, `TestCountRows`, and the web e2e step above.

- **N-351** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  SQL colours are dbc's. In dbc web's editor, strings are pure red,
  functions magenta, and `JOIN`, `LIKE` and `AND` grey, in both themes:
  Monaco's own `string.sql` rules win over dbc's `string` (`defineTheme`,
  `web/static/js/editor.js:1076`). Fix: add `string.sql`, `operator.sql` and
  `predefined.sql` rules. `JOIN`, `AND` and `LIKE` should look like `FROM`,
  as they do in the plan view. Seen. (UI/UX plan U-7, phase 1)
  closed 2026-12-22, `2026-1222-1315-n347-n349-n351-n353-uiux-phase-1`: rules for `string.sql`, `operator.sql` and `predefined.sql` in `defineTheme`. A rule alone could not make `JOIN` look like `FROM`: Monaco's SQL grammars give `JOIN`, `AND` and `LIKE` the same token as `=`, so `wordOperators` (`editor.js`) changes that one case in the three vendored grammars. Test: the web e2e step "SQL colours are dbc's, and one row is a row", in SQLite, Postgres and MySQL, light and dark.

- **N-349** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  The web keys dialog reads top to bottom. F1's content is 7,722 px wide in
  an 858 px box, 115 rows, no filter: `max-height` on a multi-column box
  (`.keyhelp`, `web/static/css/app.css:1177`) forces sideways columns. Fix:
  scroll an outer box and put the columns on an inner one, and add the
  filter box the TUI's keys dialog has. N-358 later turns the dialog into
  the palette, so keep the filter easy to reuse. Seen. (UI/UX plan U-4,
  phase 1)
  closed 2026-12-22, `2026-1222-1315-n347-n349-n351-n353-uiux-phase-1`: the list scrolls down in a box of its own (`.keyhelp`), with the columns on a box inside it (`.keycols`), and a filter line above it has the TUI's rule: a row stays when its key, its words or its group's heading hold the text. Esc clears the filter, then closes; ↑↓ and PgUp/PgDn scroll from the filter line. `keysMatching` (`app.js`) is the filter alone, for N-358 to reuse. Test: the web e2e step "keys dialog: scrolls down, filters", at 1400, 900 and 420 px.

- **N-348** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Plain errors in the UI. An error in the log ends in Go internals
  (`location[db/manager.go:1078], function[dbc/db.wrapRunErr]`), and at
  80×24 those are the only lines left in view. Headless output was already
  cleaned up (`errline.go`). Fix: move that wording into a shared package
  and use it for the log in `workspace`; print Postgres's repeated dial
  error once. `DBC_LOG_ERRORS=1` keeps the internals. Seen in both UIs.
  (UI/UX plan U-3, phase 1)
  closed 2026-12-22, `2026-1222-1315-n347-n349-n351-n353-uiux-phase-1`: the headless wording moved to a package of its own, `errtext` (`Line`, `Cause`, `ForLog`); main's `errLine` only adds "dbc: ". Every log line in `workspace`, `tui` and `web` that printed serr's string now goes through `errtext.ForLog`, and the assistant is handed the plain line too. `errtext.Cause` puts a failed Postgres connect on one line with each address once, which also gives the status bar its reason (it showed the first line, "failed to connect to …: …", and stopped there). `DBC_LOG_ERRORS=1` brings the call locations back in the UIs' logs. Tests: `errtext/errtext_test.go` (pgx's own texts), `TestLoggedErrorsArePlain`, and the web e2e step "a run going or failed says so over the grid".

- **N-353** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Run and Stop tell the truth. Run stays enabled during a run, and the
  results pane keeps showing the old result with no sign of the new one.
  Fix: while a run is going, Run is disabled and Stop is lit, and the
  results pane shows `running… 3.2s · Stop` over the dimmed old result (the
  same dimming as N-347). Seen. (UI/UX plan U-9, phase 1)
  closed 2026-12-22, `2026-1222-1315-n347-n349-n351-n353-uiux-phase-1`, with N-347: the same line shows a run's time so far with a Stop of its own, over the dimmed rows, once the run has lasted 300 ms (250 ms on the web), so a quick run does not make the grid jump. Run and Run all step back while a run is going (`aria-disabled` on the web, so the keyboard focus stays put) and Stop is lit. Tests: `TestPendingAndStopped`, `TestRunningOverTheGrid`, and the web e2e step above.

- **N-347** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  Failures reach the eye. A failed connect leaves "ready on shop" (web) or
  the last result's summary (TUI) in the status bar, with the reason in the
  log only. After a failed run the grid still shows the previous result,
  unmarked. Fix: a failed connect sets the status bar to the error and marks
  the connection's row until the next try; a failed run puts the error above
  the grid, with the old result dimmed under "previous result". This
  revisits N-291, which chose the status bar alone: the bar stays, and the
  grid stops looking current. Seen. (UI/UX plan U-2, phase 1)
  closed 2026-12-22, `2026-1222-1315-n347-n349-n351-n353-uiux-phase-1`: the workspace keeps one record of how the last run went (`workspace/outcome.go`: `Failure`, `Pending`), and both UIs draw it as a line over the grid (`tui/runnote.go`; `drawNote` in `app.js`): the error in plain words, "the previous result is below", and the rows dimmed. A stopped run gets the line too. It is not shown for an EXPLAIN, and the rows are not called previous when the failed run landed some of its own. Esc in the grid, the line's ✕, a run that works or picking a result tab takes it down. A failed connect says `error: connect to X failed: …` in the status bar, and its row wears a red ✖ until the next try, from a background tab too. Tests: `workspace/outcome_test.go`, `TestFailedRunOverTheGrid` (140×45, 100×30, 80×24), `TestFailedConnectMarked`, `TestFailureTravelsWithTheTabs`, `TestFailedConnectEvent`, and the web e2e steps "a run going or failed says so over the grid" (1400, 900 and 420 px) and "connection clicks and failed connects".

- **N-346** · raised `2026-1222-1227-n343-uiux-plan-accepted` · value medium
  A cut result says so everywhere. dbc web's results bar shows "1000 rows"
  for a result cut at `max_rows` (`drawInfo`, `web/static/js/grid.js:606`);
  only the log and the status bar say "truncated", and the next status
  replaces the latter. An export or a whole-result copy logs "the result
  (1000 rows)" with no word that rows are missing (`web/grid.go:363`,
  `tui/grid.go:591`, `tui/modals.go:323`). The TUI's title and the text
  banner (`export.truncNote`) do say it. Fix: send `Truncated` with the web
  grid's payload; draw `first 1,000 rows · more on the server` in the
  warning colour in both results bars; "incomplete: the first 1,000 rows" in
  the export and copy messages, and in the export dialog before the file is
  written. Done when no path takes a cut result out of dbc without the
  words. N-363 builds on it. Seen. (UI/UX plan U-1, phase 1)
  closed 2026-12-22, `2026-1222-1244-n346-cut-result-says-so`, commit `df702b6`: the words are in `export/cut.go` (`CutRows`, `CutNote`, `CutRest`), mirrored in `core.js` (`dbc.firstRows`, `dbc.cutNote`). Both results bars, the TUI's export dialog, the web's Export menu, and the log lines of exports and copies say it; a range over every row shown says it too, a smaller one doesn't. `workspace.Project` had dropped `Truncated`; it now keeps it for a piece of every row, so an exported HTML page says "(truncated)". Also: a script's `s.Export` notes it in the script output, a pipeline preview says "more in the source", and the web bar takes a second line when a cut result's notice would not fit. Tests: `TestCutWords`, `TestProjectCarriesTheCut`, `TestGridSaysCut`, `TestExportSaysCut` (sdb and tui), `TestResultsTitleSaysCut` (140×45, 100×30, 80×24), `TestCopySaysCut`, and the web e2e step "a cut result says so" at 1400, 900, 600 and 420 px. Raised N-377.

- **N-343** · raised `2026-1222-0505-uiux-improvement-plan` · value medium
  Decide on the UI/UX plan, `ai_docs/plans/opus5.6-uiux-improv.md`: 32 items
  (U-1 … U-32) in six phases. Only U-6 (side panes clear the topbar) and the
  Learn button's part of U-8 are built. It needs the author's answers to
  its four questions: which writes ask first, F1 as a command palette, `s`
  in the TUI's grid sorting instead of sharing, and cell editing left to a
  plan of its own. On acceptance, raise each accepted item here under its own
  N-number and close this one. Phase 1 (U-1 … U-9) holds the defects seen on
  screen and needs only the `s` answer (U-8), so it can start first: a
  result cut at `max_rows` that dbc web shows and exports as if whole, a
  failed connect that reads "ready", the sideways-scrolling F1 dialog, and the
  active tab out of sight.
  Updated `2026-1222-1011-learn-sql-update-json-design-triggers`: U-6 and the
  Learn button done.
  closed 2026-12-22, `2026-1222-1227-n343-uiux-plan-accepted`: accepted by the author, all six phases, each question answered as the plan recommended. "Risky" writes ask on every connection (N-356). F1 becomes the palette (N-358). `s` sorts in the TUI's grid and only `S` shares (N-352). Cell editing stays out, for a plan of its own to be considered after phase 2. The 31 items not yet built are N-346 … N-376 in U order (U-6 was done already); the plan holds the map, the order and the decisions.

- **N-344** · raised `2026-1222-1011-learn-sql-update-json-design-triggers` · value low
  `TRIGGER`, `AFTER`, `BEFORE`, `INSTEAD`, `EACH` and `RAISE` aren't in the
  SQL keyword list (`sqlsplit/lex.go`, mirrored in `web/static/js/hl.js`), so
  in `CREATE TRIGGER t AFTER DELETE ON …` a code block colours `CREATE`,
  `DELETE` and `ON` and leaves the rest plain. Seen in Learn SQL's new
  triggers lesson. The list is short on purpose (a word missing is only
  uncoloured, one too many colours a column's name), so perhaps add `trigger`
  and `instead` alone. `codehl` takes its list from there, and a test holds
  hl.js to it.
  closed 2026-12-22, `2026-1222-1111-n344-trigger-instead-keywords`, commit `dec7de1`. `trigger` and `instead` joined the list and hl.js's copy; the other four stay out as likelier column names (the comment above the list says why). Format SQL re-cases by the same list, so it now writes `CREATE TRIGGER t INSTEAD OF …`, and upper-cases a bare `trigger` column as it already did `key`. `TestLexTriggerWords`.

- **N-342** · raised `2026-1220-2353-n098-close-left-configured-pools` · value low
  `go test -race ./tui` fails locally in `TestBigSortThroughUpdate` and
  `TestHintsFollowFocus`. The cats subscription's callback
  (`tui/cats.go` `catsSubscribe` → `m.send`, i.e. the harness's `sent`
  append, `harness_test.go:118`) runs on the stream's goroutine, and
  `drive` reads the same `sent` (`harness_test.go:161`). It fails on
  HEAD before N-098 too. CI's `go test -race ./...` passes, so the
  subscription must start only where a cats host is reachable, even with
  the `CATS_*` variables cleared (`newTestModel`). The harness should keep
  the model from subscribing, or lock `sent`.
  closed 2026-12-21, `2026-1221-0013-n342-test-builders-clear-cats-env`, commit `447b179`. The variables were never cleared for these two tests: only `newTestModel` cleared them, and both tests call `newTestModelCfg` directly. The developer's terminal is a cats pane, so they probed the live host, got Tier 1 and subscribed. (`format_test.go` and `jobs_test.go` had cleared them by hand.) Now `newTestModel` and `newTestModelCfg` both call `clearCatsEnv`, and only `newTestModelInHost` (fake-host tests) keeps the environment. The build moved to `buildTestModel`, and the two hand-written clears were removed. `sent` stays unlocked: a lock would hide tests talking to a real host. `go test -race ./...` passes from a cats pane.

- **N-098** · raised `2026-1002-1239-web-conn-marks` · value medium
  Close a configured connection's pool when a tab switches away from it and
  no other tab is on it, as is already done for a derived `<conn>/<database>`
  (`web/hub.go` closeLeft, the TUI's releaseThenClose). Today a switch keeps
  the pool, and its idle connection lingers on the server for up to
  `conn_idle_timeout` (1h) with nothing in either UI showing it. Then
  "focused" means "connected", and the web's in-use mark covers the rest.
  The cost is a fresh dial on switching back. Deferred by the user ("for now"
  the in-use mark alone).
  closed 2026-12-20, `2026-1220-2353-n098-close-left-configured-pools`, commit `4479a4e`. One rule for both UIs, `workspace.PoolsLeft(left, inUse)`. When a tab leaves `left`, it closes `left` if it is a derived `<conn>/<db>` no tab is on. Then it closes the configured connection (`left`, or its base) once no tab is on it or on any of its databases. `db.Manager.Disconnect` takes the derived pools with their base, so the base waits for the whole family: pg → pg/analytics keeps pg. The derived pool closes first, so each close gets its own log line.
  - **Where.** Every way a tab leaves a connection. A switch: web `closeLeft`, TUI `releaseThenCloseOn`. A Disconnect: web `handleDisconnect` → `closeUnused`, TUI `disconnectNow`. A closed tab: web `hub.close` gained a `then` callback → `closeUnused`, where before it closed nothing, not even a derived pool; TUI `closeTab`. After the release, the TUI re-checks with the new `Workspace.Holds` (back on it, dialing it, or on one of its databases).
  - **What shows.** dbc web logs "closed the connection to X: no tab is on it" for each pool that was open. An in-memory SQLite pool stays open (`Manager.Disconnect` keeps it). The README's TUI query-tabs and dbc web connection paragraphs say when a connection closes.
  - **Tests.** `TestPoolsLeft` and `TestHolds` (workspace). `TestPoolClosedWhenTheLastTabLeaves` in web and tui covers switch, switch back, Disconnect and tab close over SQLite files, and both fail with configured pools kept. `TestLiveDerivedPoolClosedWhenLeft` now also awaits the base's line. The new read-only `db.Manager.IsOpen` lets tests check a pool without closing it. Live suites (web, tui, workspace, db) passed on a throwaway postgres:16, and the web e2e suite passed.

- **N-335** · raised `2026-1118-0111-n284-n290-n295-web-small-events-columns-load-errors` · value low
  Drop a dbc web tab's result sets at the idle release? This is the part
  of N-284 not done, because it changes what a returning user sees. A
  window with no stream keeps every tab's result sets until it is
  forgotten (`forgetAfter`, 24 h; `web/hub.go` `reap`). Cells have no
  size cap, so `max_rows` bounds the rows held, not the bytes. N-284's
  fix was to drop them at the idle release, which is `conn_idle_timeout`,
  1 h by default. A browser tab closed for good would then free its
  results after an hour, not a day. But a laptop asleep over lunch would
  come back to empty result tabs: a rerun (`r`) refills each one, but
  the rows are gone. The question for the user: drop them at the
  release, drop only past some size, or keep the day? If they go, the
  page needs telling, as `sayReleased` tells it of a session: a note,
  and result tabs that show "released — r reruns" rather than a grid
  whose pages 404.
  closed 2026-11-25, `2026-1125-1407-n335-release-rows-after-goodbye`, commit `8214352`. The user chose to drop the rows only for a window whose page said goodbye. `hub.release` (the page's pagehide → `POST /win/:id/release`) sets `window.goodbye`. A stream attaching clears it (`hub.attached` in both stream handlers, and the reaper's tick while a stream lasts), so a reload, or a goodbye that lands late, counts for nothing. At the idle release (`conn_idle_timeout`), `reap` carries the flag with each tab (`idleRelease`). `releaseIdle` then calls `workspace.ReleaseResults` and empties the grid's cache (`t.rv`), which held the same rows. A laptop asleep, a tab Chrome discarded or a lost network sends no goodbye, so it keeps its rows for the day, as before.
  - **The workspace side.** `ReleaseResults` drops every tab's `res` and `shows` on every connection and keeps the tab: title, name, statement, pin, share, group and seq. `resultTab.released` marks it, and `ResultTab.Released` exposes it. Whatever fills the tab again clears it (`placeRunLocked`, `showIntoLocked`). A rerun's `rerunOf` names the released seq. `LastResultRerun` answers 0 for a released tab. The assistant reads a shared tab through `sharedRows`, which is nil while released, so an empty share does not take the question's place. `ShowScriptResult` refuses with "run the script again". The dropped shows count into `cut`.
  - **The page side.** The strip's `released` flag italicises the tab (`.rt.rel`). Its tooltip and hover card say "released". In place of a grid, `showResultOf` and `applyState` show the note "Released — … r (or ↻) reruns its query into this tab" (`releasedNote`, `grid.clear(note)`). `#grid-msg` now takes focus on a click (`tabindex -1`), so `r` works from the message.
  - **A gap closed on the way.** The page's own stream (`/win/:id/events`) never called `sayReleased`; only the per-tab `/ws/:id/events` did. So N-261's "session released" note never reached a real page. Both handlers now say it, along with the new "results were released" note.
  - **Tests.** `web.TestIdleReleaseDropsRowsAfterGoodbye`: goodbye, then detach, then reap. The rows and the grid cache are gone, and the pinned tab is kept, released, with its statement. `/result` answers no data. The window stream hears the note. The rerun refills the same tab, still pinned, with `rerunOf` = the old seq. `TestIdleReleaseKeepsRowsWithoutGoodbye` has two cases: the stream lost, and a goodbye followed by a reload's stream and then a detach. `workspace.TestReleaseResults` covers the share, the rerun, `LastResultSeq`, and the shows/cut/next show. A throwaway headless-Chrome run (not committed: it waits out the reaper's 1-minute tick) checked the real page: navigate away, then come back in the same tab after the release. The tab was italic, the grid showed the note, the log had the line, and `r` brought back 3 rows. The full web e2e passes.
  - README: the browser workbench section says when sessions and result rows are released.

- **N-339** · raised `2026-1125-1133-n336-copy-flags-tables-progress` · value low
  Resume a failed job run from the step that failed, rather than from the
  root (the part of N-336 not done). Today a re-run of a job runs every
  step again. Steps hand each other nothing in memory: each pipeline
  reads and writes databases and files. So a step that succeeded has
  usually left its output in place, and a later step could reuse it.
  A sketch: `dbc job run <job> --resume <run-id|last>` (and a Resume on a
  failed run in the TUI's and dbc web's Runs views) starts a new run in
  which the earlier run's succeeded steps are marked reused, not run. The
  readiness walk in `executeJob` then starts from the steps whose afters
  are all succeeded or reused. Questions to settle before building it:
  - **Run values.** A step whose table name holds `${run.date}` or
    `${run.id}` wrote under the earlier run's values. A resume the next
    day would look for another table. Take over the earlier run's
    `run.*` values (all but `id`?), or refuse a job that uses them?
  - **Params.** Reuse is sound only with the earlier run's params:
    refuse overrides, or reuse only the steps whose substituted params
    are equal?
  - **Edits since.** The job or a pipeline may have changed since the
    run. Reuse a step only if its id, pipeline and params match, and
    store a hash of each step's pipeline spec in the record to tell
    whether it was edited?
  - **Outputs that do not last.** A preview or `show` sink, a temp
    table, or a file under a per-run directory is gone by the time a
    resume comes. A pipeline could declare its outputs reusable, or not.
    Or the resume could trust the user, who named the run.
  - **The record.** A new status (`reused`, ↻) or Succeeded with a
    `ReusedFrom` run id. Also how `runs` lists it, and what
    `stepSummary` says.
  Not N-151 (copy's DDL log).
  closed 2026-11-25, `2026-1125-1301-n339-job-resume`, commits `9b9bc5c` (engine and CLI), `6c524a0` (TUI) and `b18af86` (dbc web). The user settled the questions: **run values** — all of the first run's (`id`, `date`, `time`, `started`, down a chain of resumes; kept in the resume's `run_values`), `trigger` the resume's own; **reuse** — only if unchanged: the earlier run finished the step (or reused it), same pipeline, same `spec_hash` (new in every job step's record: the first 16 hex digits of the SHA-256 of the pipeline's JSON), same substituted params, and every after reused, so a step that runs again runs everything after it, and a record without a hash re-runs; **outputs** — trusted, plus `--rerun STEPS`; **record** — new status `reused` ↻ (`pipeline.Reused`) with `reused_from`, no rows counted, the run's `resumes` and `by` "resumes ID". New `jobs/resume.go` (`earlierRun`, `earlierValues`, `resumeParams`, `SpecHash`, `substStepParams` factored out of `runStep`, `resumePlan`, `readinessOrder`, `markReused`). `StartJob`'s pre-flight is `prepareJob` now, and `Engine.CheckStart` runs it alone: `dbc job run --wait=false` asks it in the parent, so the detached child never refuses unheard. `executeJob`: `waiting[s]` counts only afters that run; `ready` is every running step whose afters are all reused (for a fresh run, the root, as before); `resumeLines` logs what is reused and why a finished step runs again. A resume of any ended run (a succeeded one re-runs what was edited); one with nothing to run, of another job's run, or of one still going is refused before anything starts. Params: the earlier run's under any `-p`. `RunHead.Resumes` (read off the record); `dbc runs` shows a resume's trigger as `cli (resumes ID)` (no other row's cell changes). **TUI** (`6c524a0`): `r` in the Runs list and the monitor (`resumeRun`: the job from `jobs_dir` by the record's file name), `↻ resumes ID` in the list, reused rows without time or rows. **Web** (`b18af86`): the run route takes `resume`/`rerun`; a run page's ↻ Resume on an ended job run (the job's open tab is the origin), dashed reused cards, `reused: run ID ran it` and `resumes run ID` as links, ↻ by the list's trigger. Found while building: a step whose params hold `${run.trigger}` differs whenever the trigger does, so it re-runs (logged with the param; documented). Real binary: a 3-step job failing at its middle step, resumed (`load` read `stage`'s rows by the first run's `${run.id}`), an edited `report` re-run, `--rerun stage` detached, the refusals. Not done: `--rerun` in the TUI and the page (CLI and API only), a resume dry run, `s.RunJob` resumes. Tests: jobs `TestResumeRunsFromTheFailure`, `TestResumeCarriesRunValues`, `TestResumePlan`, `TestResumeRefusals`, `TestResumeParams`; `TestResumeFlags`; tui `TestRunMonitorResumesAJob`; web `TestJobResume`; e2e step "job resume on the run page". README (Resuming a run, Jobs headless, the TUI, the Runs view), the dbc skill.

- **N-336** · raised `2026-1118-0133-n294-n296-n297-low-color-empty-loads-dry-runs` · value low
  What N-297 listed besides the dry runs (it closed with `copy --dry-run`
  and `migrate pending`):
  - `dbc copy` has no `--columns`, `--query` or `--batch`, though
    `etl.CopyOptions` takes all three (Columns, Query with To, BatchSize).
  - It takes one table per call.
  - It prints a bare row count, with no rate and no estimate before it
    starts. The dry run's count could feed a progress percentage.
  - A job re-run always starts at the root; there is no "from the failed
    step" (`jobs` would need to know which pipelines' outputs a later
    step can reuse).
  Each part is independent. The flags are small, a multi-table copy is a
  loop with one summary line each, and the job resume is a design
  question of its own. Neighbour: N-151.
  closed 2026-11-25, `2026-1125-1133-n336-copy-flags-tables-progress`, commits `f3c5f51`, `6f98055` and `93a3bd0`, one for each copy part; the job resume is raised as N-339. **Flags** (`f3c5f51`): `--columns a,b` (trimmed; empty or repeated names refused), `--query SQL <dest-table>` (with `--where`/`--columns`, no argument, two, or an empty `--query` refused; an empty `$Q` would otherwise take the destination's name for the source table), `--batch N` (below 0 refused; into Postgres refused in `checkCopyConns`, as COPY has no batches; `HideDefault` keeps "(default: 0)" out of the help). `--query` let the dry run see a write with RETURNING for the first time: `PlanCopy` ran it wrapped in a subquery, a syntax error off Postgres ("copy plan failed"). Now a write is neither counted nor, off Postgres, described (`ColumnsNote`, `Writes`, a `moves:` line), and Postgres still describes it through Parse. **Several tables** (`6f98055`): `--tables T1,T2` (a flag, as a second argument already means the destination's name) builds one `copyRequest` per table. `copyMany` runs them one after another, each in its own transaction, printing each summary line as it ends, then a total that names what failed, was canceled and was not tried. Without `-k` it stops at the first failure; `-k`, refused before, tries the rest. A connection error stops it either way. Exit 1, 4 for a connect error first, 130 on Ctrl+C. `planMany` plans every table. Refused: a table argument too, `--query`, a table twice, `--from` = `--to`. **Rate and progress** (`93a3bd0`): `CopyStats.String` carries `at N rows/s` from 0.1 s on (`etl.RateText`, the TUI run monitor's grain rule), and so does the `--tables` total. On a terminal, `copyMeter` prints each 100,000-row line with the rate and, once counted, `of N rows (P%)` and `~T left`. The count (`etl.CountCopy`, which never counts a write) runs beside the copy, not before it, so the copy does not wait up to 30 s; it is canceled and waited for when the copy returns. It is said up front (`N rows to copy`) when progress lines will follow. Past its count the line drops the percentage rather than read 104%. Off a terminal there is no count, and the source is read once. Real binary on a pty: 2M rows by direct COPY (the first line came before the count, the rest had percentages), 300k rows Postgres to SQLite row by row, and off a tty only the summary. Not done: table patterns in `--tables` (a schema), per-table renames in it, `--query` from a file. Tests: `TestCopyCLIParsingN336`, `TestCopyRequestN336`, `TestRunCopyN336`, `TestCopyRequestsTables`, `TestCopyMany`, `TestPlanMany`, `TestCopyMeterLine`, `TestCopyMeterCounted`, `TestCopyMeterCountBeside`, `TestRunCopyProgress`; etl `TestPlanCopy` (a write), `TestCountCopy`, `TestCopyStatsRate`. README (Copy headless), the dbc skill, cats completions.

- **N-324** · raised `2026-1113-1804-n276-cut-reads-stop-on-server` · value low
  A read cut at `max_rows` inside a Postgres transaction the user opened
  still streams the rest of its result. N-276 stops a cut read with a
  cancel, which would abort the transaction, so `readSets` passes
  `keepTx` and such a read is read to its end as before (MySQL's
  `KILL QUERY` ends only the statement and is used everywhere). Scenario:
  `BEGIN; UPDATE …; SELECT * FROM events;` over 100M rows keeps 1,000 and
  runs for minutes. Fix options: inside a transaction ('T' at the
  statement's start, which the tracer already reads), wrap the read in
  `SAVEPOINT` and, on a cut, cancel and `ROLLBACK TO SAVEPOINT` (two more
  round trips per read in a transaction, and an error there would then
  no longer abort the transaction, a change of its own); or fetch through a
  portal with a row limit (pgconn has no Execute with maxRows; `DECLARE
  … CURSOR` + `FETCH`). Read here. Raised while closing N-276.
  Updated 2026-11-18 (`2026-1118-0242-n319-n220-n324-lock-probe-e2e-shots-cut-read-question`, `/work-next-list`): left open, because each fix changes behaviour in a way the user should weigh.
  - **SAVEPOINT around a read in a transaction.** On a cut, the read is stopped and `ROLLBACK TO SAVEPOINT` runs. A cut read then costs nothing more, but any error inside such a read (a typo'd SELECT) no longer aborts the user's transaction. Today it aborts it, as psql's does.
  - **A cursor (`DECLARE … CURSOR` + `FETCH max_rows+1`).** It keeps the error semantics, but Postgres plans a cursor for fast start (`cursor_tuple_fraction` 0.1), so the plan, and the time, can differ from the statement run plain. It also works only for what a cursor takes (a SELECT or VALUES, not a write with RETURNING), so writes still read to the end.
  - **Leave it.** A cut read inside a transaction reads to the end, as now: slow on a huge table, but correct.

  The question for the user: which, if any? A cursor seems the least surprising, if a different plan inside a transaction is acceptable.
  closed 2026-11-23, `2026-1123-0930-n324-cut-read-in-tx-savepoint`, commit `0cd476d`: the user picked SAVEPOINT. Two findings first: the error-semantics cost the item named can be avoided (the savepoint is rolled back to only after a cut of dbc's), and a cursor is worse than the item said, since Postgres never runs a `DECLARE CURSOR` query in parallel, so a large aggregate inside a transaction would lose its workers. New `db/readsavepoint.go`. `query` calls `saveRead` for a cut read: on a pinned `*sql.Conn` whose pgconn status is 'T', it sends `SAVEPOINT dbc_read`, unless the read takes row locks (`locksRows`: FOR UPDATE/NO KEY UPDATE/SHARE/KEY SHARE at any depth, or a `pg_*advisory_xact_lock*` call), which is read to its end as before, or has a LIMIT / FETCH FIRST ≤ max_rows at depth 0 (`readBound`). `readSets`/`sinkStop` take `keepTx`, false under a savepoint, so the cut's cancel is allowed. After the rows close, `readSavepoint.end` reads the status: 'T' → RELEASE; 'E' with the rows left by dbc (new `stmtcut.Point.Left`) and the caller's ctx alive → ROLLBACK TO + RELEASE (the transaction carries on; an error in the rows not read is rolled back too, as outside a transaction); 'E' otherwise (the read's own error, the user's Stop) → ROLLBACK TO + RELEASE + a failing `DO … RAISE` (`reabortStmt`). Found live: without that last step, an error inside the savepoint aborts only the subtransaction, so the block refused statements but kept the transaction's work and row locks until ROLLBACK; `workspace` `TestLiveWorkspaceCancel` (in a transaction) caught it. The undo runs under `WithoutCancel` + 10 s, like explain's. New `sqlsplit.Dialect.Words` (code words with paren depth). `Session.pgTxStatus` now calls the shared `pgTxStatusOf`. Tests: `db/live_cut_test.go` `TestLiveCutInTransaction` now uses the 10M-row read on both engines, and checks that dbc's savepoint is gone and the user's `SAVEPOINT mine` from before the read still works; new `TestLiveReadSavepoint` (own error aborts and frees an UPDATE's row lock; an error past the cut is rolled back with Grace 1 h; a cut FOR UPDATE read keeps all 5,000 row locks). Unit: `TestLocksRows`, `TestReadBound`, `sqlsplit` `TestWords`, `stmtcut` `TestLeft`. Each guard was disabled in turn, and each time a test failed: no savepoint (2.26 s, over budget; 25P02), no rollback after a cut (25P02), rollback after any error (no abort), no RELEASE (savepoint left), locking reads wrapped (5000 of 5000 unlocked), no reabort (lock held, no 25P02, no ErrTxAborted). Full `./...` green; live suites green on throwaway Postgres 16 and MySQL 8.4 containers (db, etl, workspace, sdb, migrate, pipeline, tui, web, root). Real binary, headless `BEGIN; UPDATE …; SELECT * FROM` 3M rows: 949 ms before, 213 ms after, the UPDATE kept. README (`max_rows` paragraph) updated.

- **N-318** · raised `2026-1112-1634-n289-rows-by-result` · value low
  Calls N-289 made without the user's word, each easy to flip:
  - A statement's result sets are capped at 51 (`db.maxMoreSets` = 50
    past the first), for the procedure that SELECTs in a loop; the rest
    are dropped with a warning. Not a config key.
  - Headless, a lone statement with several sets renders as a
    multi-result document: banners `1/1`, `1/1` in text and markdown,
    and in `-t json` an array of envelopes where a lone statement
    otherwise gives a bare array of rows. A consumer that runs one
    `CALL` and expects rows gets another shape once the procedure
    returns a second set (before N-289 it got `rows_affected`).
  - A verb in neither list (`queryVerbs`, `execVerbs`) runs as a Query
    on Postgres and MySQL, which costs a round trip when it returns no
    rows (a describe on Postgres, `SELECT ROW_COUNT()` on MySQL). The
    other way round was a list of row-returning verbs, with a silent
    "0 affected" for any verb missing from it.
  - A different statement run with one of a `CALL`'s set tabs on screen
    replaces that tab alone and leaves its siblings, as a single
    statement does to a run-all's group.
  closed 2026-11-20, `2026-1120-1618-n318-max-result-sets-named-sets`, commit `f0caa34`: the user's answer, call by call. (1) The cap became a config key: `max_result_sets` (global, default 51 = `config.DefaultResultSets`, the first set included; unset, 0 or less is the default as `max_rows`' is; 1 keeps the first set alone; no ceiling, since each set is already cut at `max_rows`). `db.maxMoreSets` is gone; `readSets` reads `m.cfg.ResultSetLimit()` (which also covers a Config built in code). The headless note and the workspace's warning now name `max_result_sets`. (2) Kept the shapes, and named the set: `export.SetPositions` reads a run of equal positions in `at` as one statement's sets (no caller of `RenderRun`/`WriteRun` changed), so text and markdown banners read `1/1 · set 2/3` (`2/5 · set 1/3` amid other statements), HTML headings `Query Result · set 2 of 3`, and a JSON envelope of one of several sets gets `"set"` and `"sets"`. A statement with one set is never named, so every other document is byte-identical. The block stream gets the set from `runStatements`' `onResult` (now `(i, r, export.SetPos)`), and `export.WriteSetBlockWith` writes it; a script's shows stay `#i`. Truncation notes name the set (`statement 2/2 · set 2/2: result truncated …`, `set 2/2: …` for a lone statement, streamed CSV included), while the dropped-sets note names the statement. (3) Unknown verbs stay a Query, and (4) a different statement over a set tab still replaces that tab alone: both kept as built, by the user's word. Tests: `config.TestLoadMaxResultSets`; `db.TestReadSets` (default, 3, 1); `export.TestRenderRunSetsOfOneStatement` (every format), `TestRenderRunSetsAmidStatements`, `TestSetPositions`; main `TestBlockStreamNamesSets` (streamed = collected, both notes), a `TestWarnTruncated` case. Real binary against mysql:8.4: a three-SELECT `CALL` in text, markdown, JSON, CSV and HTML; two statements streamed; `--max-rows 2` cutting set 2 (lone CSV and text); `max_result_sets = 2` (two sets kept, the note). README (config block, result sets, headless formats), `dbc.example.toml`, the dbc skill and `sdb/sdbapi/api.json` updated.
- **N-317** · raised `2026-1112-1634-n289-rows-by-result` · value low
  A script sees only the first of a statement's result sets unless it
  asks. `s.Query("my", "CALL monthly_report()")` returns a Result whose
  further sets are in `More` (N-289), but `s.Show(r)` shows `r` alone,
  and nothing in the examples or the built-in scripts ranges over
  `r.Sets()`. Either `Show` shows every set (each a result of its own,
  as the workspace lands them), or it stays as it is and the scripting
  docs carry the loop (the dbc skill's `scripting.md` does; the README's
  script section does not). Same neighbourhood: `s.Exec` of a statement
  that returned rows hands back 0, where on Postgres a `FETCH` used to
  give its row count.
  closed 2026-11-20, `2026-1120-1553-n317-show-every-set-exec-counts-fetch`, commit `b20e263`: the item's first option — the user's "next list item N-317" named neither, so the choice was the session's. `s.Show(r)` ranges `r.Sets()` and hands each set to the host as a result of its own, evened on its own (`sdb.Show`): the TUI and dbc web get "Result 1 · 2 · 3", headless `#1`…`#3` (one JSON element each), a pipeline's Go node a kept result each. The hosts are unchanged; the first set handed on is `r` itself, `More` and `MoreCut` and all, so headless still notes dropped sets. The cost of the choice: the loop the dbc skill's `scripting.md` gave for N-289 (`for _, set := range r.Sets() { s.Show(set) }`) now shows sets 2…n twice; the docs now say not to write it, and `s.Show(r.More[i])` shows one set. `s.Export` still writes the one set it is given (a CSV holds one table), and its doc, the README and the skill say to range `r.Sets()` for it. Exec: on Postgres a kindMaybe statement that returned rows now keeps its command tag's count in `Affected` beside them (`db.runMaybe`), which `s.Exec` hands back, so `FETCH 3` gives 3, past `max_rows` too (the statement is drained, not cut), and an `EXECUTE` of a prepared SELECT its rows, as both did as an Exec before N-289. Every UI reads `Affected` only when `IsExec`, so nothing on screen changed. A SELECT through `s.Exec` stays 0, and so does anything on MySQL (no count after a result set). Tests: `sdb.TestShowEverySet`; live `sdb.TestLiveShowEverySetMySQL`, `sdb.TestLiveExecCountsFetch` (a one-connection pool, a WITH HOLD cursor: FETCH, MOVE, FETCH past the end, EXECUTE, SELECT) and `db.TestLiveFetchCountPastMaxRows`; `db.TestLiveStmtKindPostgres` now checks the counts (`· counted n`), and the MySQL one that none come. Each new test fails on the old code. Real binary against mysql:8.4 and postgres:17: a script showing a three-SELECT `CALL` (text `#1`–`#3`, JSON three envelopes), exporting each set, and `s.Exec` of a FETCH. README (the `sdb.S` table, a result-sets paragraph with the loop for exports, Exec's counts, scripts headless), the dbc skill's `scripting.md`, and `sdb/sdbapi/api.json`; the summary's budget (6 bytes free before) was kept by shortening `Export`'s first sentence. The TUI and dbc web on screen: added to N-316.
- **N-314** · raised `2026-1112-1610-n311-introspection-levels` · value low
  Two calls inside N-311's adaptive default were the session's, made
  without the user's word, and stand until the user says otherwise: a
  Refresh does not try a remembered-slow schema summary again, and the
  memory lasts the process (not written down). The cost: one transient
  timeout on a small database takes its picker's counts and "all schemas"
  away until dbc restarts or the connection's DSN is edited, which for a
  long-running `dbc web` is a long time. Options if that bites: let the
  user's Refresh retry (one flag at `connectLocked`'s `names`), expire
  the memory after some minutes (as `complRetry` does a failed load), or
  drop it on a Disconnect.
  closed 2026-11-19, `2026-1119-1937-n314-slow-summary-expiry`, commit `0191e1f`: the user chose the expiry, of the three options. The slow-summary memory (`db.Manager.slowSummary`, now a `map[string]time.Time`) lapses `slowSummaryTTL` (15 min) after it was marked. `SummarySlow` deletes a lapsed entry and reports false, so the next read tries the summary again: counts come back when it finishes in time, and a timeout marks the connection again for a fresh window. A database that is really too big pays one 5 s wait per 15 minutes, not one per read. Within the window a Refresh still does not retry, and a Disconnect still keeps the memory; Drop and a restart end the window early, as before. The note now says "… is read by schema names for the next 15 minutes …" (`db.SlowSummaryTTL()`). 15 min, not `complRetry`'s 5, because a lapse on a big catalog is a wait the user sits through (connect or Refresh), where a retried completion load runs behind the editor. Tests: `db.TestSummarySlowLapses` (inside the window, lapsed and removed, a second mark restarting the window, with backdated timestamps and no sleep) and the live `TestLiveWorkspaceSlowSummaryRemembered` with its new note text. Full suite green against Postgres 17. README ("`full` adapts") and `dbc.example.toml` updated.
- **N-334** · raised `2026-1118-0042-n321-n286-n288-n291-plain-errors-value-text-status-error` · value low
  CSV has no formula guard and no BOM option, the two parts of N-288's
  audit it did not do (its "Fix:" named neither). A text cell starting
  with `=`, `+`, `-`, `@` (or a tab or CR) is read as a formula by Excel
  and Sheets when the file is opened, which matters for an export of
  user-entered text sent to someone else; Excel also reads a UTF-8 CSV
  with no BOM as the system code page, so `é` shows as `Ã©`. Both change
  the bytes written, so options rather than defaults: a `csv_bom` config
  key or a `--bom` flag, and a guard that prefixes `'` to a text cell
  (raw a string, not a number: `-5` from an int column must stay `-5`)
  behind its own option. They touch `export.delimited`, `rowStream`, the
  TUI's and web's export dialogs. Split out of N-288 while closing it.
  closed 2026-11-18, `2026-1118-0349-n338-n166-n334-folds-lex-light-field-csv-options`, commit `fedd3f0`: both options, off by default, as the item asked.
- **The keys.** `csv_bom` and `csv_formula_guard` (`config.CSVOptions` → `export.CSVOptions`) apply to every CSV or TSV export to a file or stdout: the CLI's `-t csv` on all three of its paths (a lone statement's streamed rows, a run collected into `-o`, a run's blocks streamed to stdout), the TUI's export dialog, dbc web's download, and a script's `s.Export` (a host-only `S.WithCSV`, so the script API and its budget are unchanged). They never apply to a clipboard copy.
- **The BOM** is written once, at the document's start (`WriteBOM`; the run, block and open-document writers pass BOM off after it).
- **The guard** (`GuardFormula`) puts a `'` before a cell starting with `=`, `+`, `-`, `@`, a tab or a CR, unless the cell is a number: a raw Go number, or text that parses as one. MySQL's text protocol sends an INT's -5 as text, so "raw is a string" alone would have guarded it. The header row is never guarded.
- **Dialogs.** I decided against a per-export checkbox: who the files are for is the same from one export to the next, so a config key fits better. The dialogs honour the keys.
- **Docs.** README's "Export formats", `dbc.example.toml` and the dbc skill.

Tests:
- `TestGuardFormula` and `TestCSVOptions` (the zero options unchanged; one BOM in a run; other formats unaffected).
- `TestHeadlessCSVOptions`: every CLI path matches the collected export, and stdout equals `-o`.
- `TestLoadCSVOptions`.
- `TestGridExportCSVOptions`: the download takes them, a copy doesn't.

The full suite, vet, staticcheck and `-race` on export, sdb and main pass.

- **N-166** · raised `2026-1008-1518-script-goto-def-usages-inline-diags` · value low
  The script tab's inline error notes (gutter dot, box, end-of-line
  message: `editor.js` `diagDecos`, `.diag-*` in `app.css`) were seen in
  headless Chrome on the dark theme only. Check them on the light theme
  (does `--warn` read on a light background?), and with a long yaegi
  message on a narrow editor (cut at 160 characters, then scrolls
  horizontally).
  Updated 2026-10-10 (`/next-list`): the same marks (`diagDecos`,
  `NOTE_MAX`) are now drawn in the pipeline inspector's small editors too
  (N-175). The inspector is 280px by default (its edge widens it since
  N-194), so a Go field there at the default width is the natural
  narrow-editor case for the long-message check, on both themes.
  Updated 2026-11-18 (`2026-1118-0304-n166-n300-n307-light-notes-web-a11y-kept-bodies`): looked at in headless Chrome through a temporary probe in the web e2e "script tabs" step (not committed). The error note (`.diag-note.err`, "× undefined: nope") is 5.28:1 against the dark editor background and 4.79:1 on light: it reads, and the screenshot shows it plainly. A warning note uses `--warn`, which on the light theme is 3.41:1 against the editor background (#b7791f on #f6f8f6; 3.64:1 on the white panel), below the 4.5:1 small text needs. That is N-300's light-theme warn colour, measured here for the notes. A 211-character message is cut at 160 characters with an ellipsis (Monaco draws it as 50-character spans); a 200-letter name's box is drawn in Monaco's 50-character segments too, which is cosmetic. Still to look at: the same in the pipeline inspector's narrow Go field (280 px by default), on both themes, and its horizontal scroll.
  closed 2026-11-18, `2026-1118-0349-n338-n166-n334-folds-lex-light-field-csv-options`: every check is done. The last one, the pipeline inspector's Go field at its default width, was looked at through a temporary probe in the web e2e pipeline step (not committed).
- **Width.** The field is 259 px wide in the 280 px inspector.
- **Contrast.** The error note reads at 5.28:1 on dark and 4.79:1 on light, against the field's own background (the editor's: #1f2420 dark, #f6f8f6 light). The light theme's warning colour is now #946219, about 4.9:1 on that background, since N-300 (`fca15d7`); it was 3.41:1.
- **A long message.** An undefined 200-letter name gives a note cut at 160 characters plus "…". The field scrolls horizontally (scroll width 1,727 px against 235 px of content; the horizontal scrollbar is shown), and scrolled to the end the note's tail and ellipsis show. Screenshots were taken on both themes, at rest and scrolled.

No defect found.

- **N-338** · raised `2026-1118-0337-n245-n225-n303-e2e-waits-scan-budgets` · value low
  `Folds` does a whole Split and a whole Lex of its own on every call
  (`sqlsplit/folds.go:53`), and dbc web asks for folds after each edit,
  debounced, with the whole buffer (`editor.js` `provideFoldingRanges`
  → `web/grid.go:682`). On the 3.5 MB migration that's 47 ms, 78 MB and
  174k allocs a request (`BenchmarkFoldsBig`), where Split alone is
  16 ms / 21 MB and Lex 19 ms / 45 MB. The Lex is only there to find the
  string, identifier and comment spans no bracket can be in, yet it
  builds all 349k tokens. Fix: take those spans from one scan, the
  split's own if it can report them or a scanner that keeps only them,
  and reuse one `open` stack across statements. Then tighten Folds'
  budget in `TestScanCostsWhatItHolds` (6 allocs a statement; 4.0 now).
  Raised while closing N-303.
  closed 2026-11-18, `2026-1118-0349-n338-n166-n334-folds-lex-light-field-csv-options`, commit `88fed13`: Folds no longer builds every token.
- **Folds.** It takes its opaque spans from `lexEach`, the lexer's scan with a callback (`LexRange` now collects through it), keeping only strings, quoted names and comments as they come. It reuses one bracket stack across statements.
- **Lex itself.** Its one allocation per capitalized word was `strings.ToLower` in the keyword lookup; `isKeyword` now lowers into a stack buffer and indexes the map without a copy.

| Benchmark | Before | After |
|---|---|---|
| `BenchmarkLexBig` | 19.5 ms, 109k allocs | 14.2 ms, 34 allocs |
| `BenchmarkFoldsBig` | 47 ms, 78 MB, 174k allocs | 40 ms, 32 MB, 21.9k (its Split's) |

`TestScanCostsWhatItHolds` is tightened to Lex 0.01 allocs a token and Folds 0.8 a statement; `TestKeywordsFitTheLookup` checks every keyword fits the buffer. Folds' remaining time is its Split (16 ms) and the scan; an incremental split for the folds endpoint would be the next step if it matters. The full suite, vet, staticcheck and the web "statement folding" e2e step pass.

- **N-303** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Benchmarks with budgets. There are three benchmarks in the repo, all
  in `script/plugins_bench_test.go`. Add ones for Split, Lex and Folds
  on a 3.5 MB buffer (measured 2026-11-10 at 11, 20 and 45 ms), Complete
  on a 5,000-table schema (32–34 ms before N-280), Format on a nested
  expression (N-281), one TUI `View()` frame with a large buffer and a
  2,000-line log (N-278), a grid frame over long cells (N-277), and the
  fetch loop's allocations per cell (N-282). Record the numbers before
  and after each phase-3 item. (RPU plan, phase 5)
  So far, without budgets: the grid frame and arrival over long cells
  (`tui/gridcell_test.go`, N-277); TUI frames over a large buffer, a full
  log, a long transcript and Inspect, and a printing script in a real
  program (`tui/frame_test.go`, `BenchmarkScriptPrints`, N-278); a key
  typed into a 3.5 MB buffer with its frame (`BenchmarkKeyBigBuffer`,
  `BenchmarkKeyBigBufferNewStep`), and a whole split of it against
  `Splitting.Edit` after one typed byte (`sqlsplit/resplit_test.go`,
  N-279); completion on a 5,000-table catalog, one schema and three
  (`BenchmarkCompleteBig`, `sqlcomplete/cost_test.go`, N-280); deep
  generated SQL through the formatter (`BenchmarkFormatDeep`,
  `sqlsplit/formatcost_test.go`, N-281).
  The first budget: `TestCompleteCostsWhatItKeeps` (same file, N-280)
  bounds a completion's allocations per table in the catalog — counted,
  not timed, so it runs in the ordinary suite and under -race.
  The second: `TestFormatCostsWhatItHolds` (N-281) bounds the formatter's
  bytes allocated per input byte on 8,000-deep nestings.
  The third: `TestFetchCostsWhatItHolds` (N-282) bounds the fetch loop's
  allocations per cell beyond the driver's (at most 2.5; 2.0 now, 5.2 on
  HEAD), with `BenchmarkFetch`/`BenchmarkFetchDriver`
  (`db/fetchcost_test.go`). N-282 also added `BenchmarkExport`
  (`export/write_test.go`) and `BenchmarkSortRows`
  (`workspace/sortcost_test.go`), without budgets.
  closed 2026-11-18, `2026-1118-0337-n245-n225-n303-e2e-waits-scan-budgets`, commit `a80fdb4`: every benchmark the item lists now exists.
- **New benchmarks.** The last two, `BenchmarkLexBig` and `BenchmarkFoldsBig` (`sqlsplit/bigcost_test.go`), run on the 3.5 MB migration `BenchmarkSplitBig` splits. They measured 19.5 ms / 45 MB and 47 ms / 78 MB; Split is 16 ms / 21 MB.
- **A fourth budget.** `TestScanCostsWhatItHolds` counts allocations rather than timing, joining Complete's, Format's and the fetch loop's. It allows Split 0.75 allocs a statement, Lex 0.45 a token and Folds 6 a statement, against 0.50, 0.31 and 4.0 measured (flat from 50 KB to 800 KB). It passes under -race.
- **Before and after numbers** for each phase-3 item are in those items' closed entries (N-277–N-282).

Folds finding no folds at 47 ms, a Split and a Lex of its own per debounced edit in dbc web, is raised as N-338.

- **N-225** · raised `2026-1024-1437-sql-format` · value low
  The full web e2e (`DBC_E2E=1`) flaked twice in five runs this session,
  each time in a step that passes alone: once "editor menu" (output lost)
  and once a nil-pointer panic in "tabs survive a reload"
  (`web_test.go:107`, 0.14 s in). Find the race in the test and repair it.
  Not yet checked against the commit before this session.
  Updated `2026-1027-1934-live-snippets` (`/next-list`): one full run that
  session (with the new "live snippets" step) passed every step, "editor
  menu" and "tabs survive a reload" included. One clean run says little
  about a flake that hit two times in five.
  closed 2026-11-18, `2026-1118-0337-n245-n225-n303-e2e-waits-scan-budgets`, commit `39292bc`: three races in the tests, repaired.
- **"editor menu".** N-245's `waitResult` substring match (fixed there).
- **The nil-pointer panic in "tabs survive a reload", 0.14 s in.** The rename's double-click was aimed through an element held from before the typing. The typing redraws the tab strip (its dirty mark), so that element could be the detached old one, whose `MustShape().Box()` is nil. It's now aimed by `moveAt`, which measures the tab in the page. No other `MustShape().Box()` is left.
- **Found in the next full run:** "copy out of the columns grid" failed with "copied 1 lines, want 4: sentinel". Its wait took the step before's "copied" log line, so it read the clipboard before `y`'s write landed. It now waits for a new "copied" line and for the clipboard to change. The two other copy waits in the result-tabs step ("copied the log", "copied the query") also wait for the clipboard.

Two full web e2e runs passed after all three.

- **N-245** · raised `2026-1103-1604-sidebar-sections-views-routines` · value low
  The full web e2e suite flakes early on: `editor_menu` ("grid info = 3
  rows, want the count's 1 row") failed twice in a row on the branch and
  `build_badge` timed out once on a clean `main`; both pass alone
  (`DBC_E2E_STEPS`) and a third full run passed. Likely a startup race
  (the grid's result from `run a query` read as the menu run's). Repair
  the wait in `editormenu_test.go` / `buildbadge_test.go`.
  closed 2026-11-18, `2026-1118-0337-n245-n225-n303-e2e-waits-scan-budgets`, commit `efe02cd`: the editor-menu half is repaired.
- **The cause.** `waitResult` matched column names as substrings. The count's `n` matched the step before's `name`, so any 3-row result with a new seq passed as the menu run's ("grid info = 3 rows, want the count's 1 row"), for example a restored tab's result landing after `gridSeq` was read.
- **The fix.** `waitResult` now matches each header's name whole (its `.hn`, less a sort arrow). Every caller passes whole names.
- **Build badge.** Its waits were read through and no race was found. It passed in all 12 full web e2e runs this session; reopen with its output if it times out again.

Four full runs passed after the change.

- **N-337** · raised `2026-1118-0304-n166-n300-n307-light-notes-web-a11y-kept-bodies` · value low
  The web e2e step "a stale completion request is aborted"
  (`web/e2e/complabort_test.go:66`) failed once in a full run while
  N-300 was checked: it timed out waiting for a completion request
  because the active tab was the Go script `e2e_pipe.go` (status
  "e2e_pipe.go — Ctrl+Enter saves and runs it"), where no SQL completion
  is asked. The rerun passed, as had every full run earlier that day. The
  step assumes a SQL console is active and doesn't make sure of it. The
  steps before it (`saveTrouble`, `logJournal`) open and reload a second
  page on the shared tabs, so either one of them sometimes leaves `p` on
  the script tab, or `p` switches tabs on its own after a tab event. Find
  which. If it's the test's assumption, pick a SQL console at the step's
  start; if the page switched by itself, that is a product bug.
  closed 2026-11-18, `2026-1118-0327-n327-n328-n337-snippet-splice-docs-on-demand-e2e-tab`, commit `3238920`: it was the test's assumption.
- **What was happening.** I logged the active tab after every step over two full runs (both failing; 4 of 5 runs failed that day once the a11y and docs steps were added). In both, `p` was on `e2e_pipe.go` from the "query designer" step on. That step opens a query tab of its own and closes it at the end, leaving its neighbour, the pipeline step's Go script, active.
- **Why the step failed.** It typed SQL into that Go editor, where no SQL completion is asked. Why earlier runs had a SQL tab there wasn't found. Nothing showed the page switching tabs by itself.
- **The fix.** The step now opens a query tab of its own on `lite` (Alt+T, then a click on `lite`), as `queryDesigner` already does for the same reason. Two full web e2e runs passed after it.

- **N-328** · raised `2026-1116-1446-n280-completion-costs-what-it-keeps` · value low
  Completion still builds, and dbc web still sends, a doc for every item
  it keeps — up to `MaxItems` (400) — though each UI shows one at a time.
  After N-280 it is the part of a request that still grows with the
  catalog: on 5,000 tables `SELECT * FROM ▮` carries 177 KB of DDL
  (`BenchmarkCompleteBig`, its `docB` metric), sent as JSON again on each
  keystroke while the result is Incomplete; the TUI builds the 400 and
  reads one (`Items[cur].Doc`, `tui/complete.go:382`). Fix: docs on
  demand — dbc web through Monaco's `resolveCompletionItem` and a doc
  request (or docs for the first few dozen items only), the TUI by asking
  for the focused item's. Neighbour: N-284. Measured in Go; the browser's
  share (encode, parse) not timed. Raised while closing N-280.
  closed 2026-11-18, `2026-1118-0327-n327-n328-n337-snippet-splice-docs-on-demand-e2e-tab`, commit `0199a3b`: docs on demand, as the item's Fix put it.
- **sqlcomplete.** A kept item with a catalog object's doc (table DDL, column declaration, routine overloads) carries a `heldDoc` on its result's `docBook` instead of the text. `Item.Documentation()` builds it on first read (once, shared by copies), and the book indexes the relationships on the first doc read, not before. `DocPending` says a doc is held. `BenchmarkCompleteBig/from-empty`: 2.8 → 2.3 ms, docs carried 177 KB → 0, allocs 27k → 15k.
- **TUI.** The popup reads only the focused row's doc.
- **dbc web.** An answer carries the docs of its first 20 items (`docsAhead`) and marks the rest `docLater`. Monaco's `resolveCompletionItem` asks for a focused one with `docOf {index, label, kind}` on the same request. The server keeps no list: it runs the request again and reads the item at the index, or finds it by label and kind if the list moved. `conn-complete` answers `docOf` the same way.

Tests:
- `TestDocsHeldBack`: nothing carried, the doc built on read, shared by a copy, safe under -race.
- `TestCompleteDocsOnDemand`: 30 tables; the first 20 carry docs, the rest are later; `docOf` by index, by label, and on conn-complete.
- A new web e2e step, "completion docs on demand": zz25's DDL shows in Monaco's details pane after a focus. It fails with the old `editor.js`.

The full suite, vet, staticcheck, `-race` on sqlcomplete and web, the TUI e2e and two full web e2e runs pass.

- **N-327** · raised `2026-1116-1423-n279-a-keystroke-costs-what-it-changes` · value low
  A key typed into a snippet's stop still costs the whole buffer, which
  N-279 made every other keystroke stop doing. While a snippet session is
  live, each edit is absorbed from the whole text (`snipAbsorb`,
  `tui/snippets.go:171`: the old text's head compared with the new one's,
  then `snipSession.rebuild` lays the whole text out again with the
  mirrors), and when a mirror changed the buffer is set afresh with
  `splitLines(r.text)` (`:205`), every row a new slice. The caches then
  find the unchanged rows by comparing their runes instead of their
  identity (`rowsDiff`), and the undo step's diff does too. Scenario: a
  snippet expanded into a 3.5 MB migration lags per letter typed into its
  stop. Fix: rebuild only the rows the current stop's spans are on (the
  spans are byte offsets; `editorBuf.starts` maps them to rows) and splice
  those into `lines`, and compare the head as rows. Read, not timed.
  Raised while closing N-279.
  closed 2026-11-18, `2026-1118-0327-n327-n328-n337-snippet-splice-docs-on-demand-e2e-tab`, commit `f8a04fd`: a key typed into a mirrored stop now rewrites only the rows the mirrors are on.
- **`spliceMirrors`** builds the stretch from the first mirror to the last with every use holding the value, re-splits only the buffer rows that stretch is on, and splices them into `lines`. Every other row keeps its slice, so the text cache, the undo diff and the highlighter find them by identity.
- **`relay`** (was `rebuild`) counts the spans' offsets and builds the whole text only for the undo-shape test.
- **`mirrorsDiffer`** tests the mirrors by their values, not by comparing whole texts.

New `BenchmarkKeySnippetStop` (`cnt` expanded mid-way through the 3.5 MB buffer, typing into its column stop) went from 11.6 ms, 41 MB and 69k allocs a key to about 2.0 ms, 19 MB and 3.3k. Plain typing is 1.25 ms. The rest is a second text patch for the mirrors' own version, which the item's "compare the head as rows" would also save; left, as the path is now near plain typing.

New `TestSnippetMirrorsSplice` covers a letter, a multi-line paste and undo. It checks that rows outside the snippet keep their slice, which fails on the old code. The full suite, vet, staticcheck and the TUI pty e2e (its snippet step) pass.

- **N-307** · raised `2026-1110-1909-rpu-phase-1` · value low
  The formatter lays out a compound body as separate statements: it cuts
  its tree on every `;` (`fmtStatements`) and reads the trigger head's
  `AFTER DELETE` as a DELETE clause, so `create trigger t after delete on
  o begin delete from i …; update s …; end;` comes out as `CREATE trigger
  t after⏎DELETE ON o BEGIN⏎DELETE FROM i …;⏎⏎UPDATE s …;⏎⏎END;`. The
  meaning is kept (`TestBodyFormat` re-splits it to the one statement),
  only the layout is poor; it was the same before N-248. Fix: have
  `fmtStatements` take its statements from the scan (`body`), and lay a
  body's statements out indented under its BEGIN, or keep the statement
  as written. Raised while closing N-248.
  closed 2026-11-18, `2026-1118-0304-n166-n300-n307-light-notes-web-a11y-kept-bodies`, commit `2a5dac7`: took the item's second option. A statement with a body is now kept as written, as `formatAroundDelimiters` already keeps a MySQL routine under DELIMITER. A procedural layout of the body would be a different formatter.
- **How spans are found.** `keptBodies` takes the scan's chunks, the same authority Split uses. A chunk with a `;` token before its own terminator is a kept span.
- **How it's written.** `keptStatement` merges the pieces `fmtStatements` cut that statement into, and writes it from its first token (a comment heading it included) through the remark after its `;`, via `fmtWriter.raw`.
- **The fallback.** If a piece runs past the span (a bracket left open in a body swallows what follows), the statement is laid out as before, so nothing is dropped.
- **The fast path.** A buffer whose only `;` is its last token skips the scan. BenchmarkFormatDeep stays within noise; it was 3–5% slower without the fast path.

`TestBodyFormat` now asserts the exact output for:
- a SQLite trigger between laid-out statements, with its comment and its remark;
- BEGIN ATOMIC;
- a rule's action list;
- a MySQL routine with no DELIMITER;
- an unterminated trigger;
- and that the open-bracket case loses no word.

The full suite, vet, staticcheck and the web "format SQL" e2e step pass.

- **N-300** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  dbc web usability basics. Modals have no focus trap, so Tab reaches the
  page behind the shade (`web/static/js/ui.js:90-111`). The grid is a
  `tabindex` div with no grid/row/cell roles or `aria-activedescendant`
  (`web/pages/workbench.go:134`). `#status` is not a live region
  (`:164`), so "disconnected" and errors are not announced. Light-theme
  warn and accent text compute to about 3.6–3.8:1
  (`theme/palette.go:52-53`). The topbar's ten `nowrap` buttons do not
  wrap until 700 px (`web/static/css/app.css:50-59,101,696`), so widths
  of roughly 700–1100 px probably overflow (from the CSS, not rendered):
  wrap, or an overflow menu. A failed grid page fetch leaves "…" cells
  with no retry and logs an error per scroll frame while the server is
  down (`web/static/js/grid.js:272-287`). Audit, traced.
  (RPU plan, phase 4)
  Updated 2026-11-18 (`2026-1118-0304-n166-n300-n307-light-notes-web-a11y-kept-bodies`, from N-166's check): the light theme's `--warn` (#b7791f) is 3.41:1 against the editor background (#f6f8f6) and 3.64:1 on the white panel. A script's or pipeline field's warning notes are drawn in it, below the 4.5:1 small text needs. `--err` (#c53d3d) is 4.79:1 and reads.
  closed 2026-11-18, `2026-1118-0304-n166-n300-n307-light-notes-web-a11y-kept-bodies`, commit `fca15d7`: all six parts done.
- **Focus trap** (`ui.js` `trapTab`): Tab off a dialog's last control wraps to its first, Shift+Tab the other way. Focus outside the box is brought back. A control that uses Tab itself (Monaco, a code textarea) keeps it, because the wrap listens on the box in the bubble phase and skips a cancelled Tab.
- **Grid roles:** the grid is `role=grid` with `aria-rowcount`/`aria-colcount` for the whole result; the rows and cells drawn carry `aria-rowindex`/`aria-colindex`, `aria-selected` and `aria-sort`. `aria-activedescendant` follows the cursor through a position-named id. The transposed grid gets the same.
- **Status spoken:** `#announce` is a visually hidden `role=status` copy of the status line. `setStatus` takes a `quiet` flag that the per-tick and pipeline-progress writers pass, so a run is heard as its first and last lines, and an error always.
- **Contrast:** light `--accent` #2e8f5f → #277a51 and `--warn` #b7791f → #946219 (palette.go and plan.css), the same hue darkened to `--muted`'s level, about 4.9:1 on the background and 4.6:1 on panel2.
- **Topbar:** it and `.actions` wrap at every width.
- **Retry:** a failed grid page backs off 1 s doubling to 16 s, redraws itself when the wait is up, and logs the outage once and its end once ("rows load again").

New web e2e step `a11y…` (`web/e2e/a11y_test.go`) checks each part. It fails on the old code for each:
- Tab left the dialog at press 15;
- light accent and warn 3.2–3.8:1;
- the topbar's ◐ off screen at 900 px, and three buttons at 760 px;
- 26 fetches and 26 log lines in ~3 s against 2 and 1.

The full web e2e passed (one run hit the N-337 flake, the rerun passed); the full suite, vet and staticcheck are clean.

- **N-220** · raised `2026-1019-1305-query-folding-result-tab-rename` · value low
  The web e2e step "pipeline tabs" fails whenever `DBC_E2E_SHOTS` is set:
  `pipelines_test.go:775` times out waiting for "the stage panned to the
  pipeline's end, 12px above the canvas's". It passes without screenshots,
  and fails the same way on the commit before this session's, so it is the
  test's, not a product change. Likely a screenshot (`shot`) taken while
  the lane auto-pan runs stalls its animation frames. Repair the test (no
  shot mid-drag, or wait out the pan before one) so a screenshot run is
  usable for visual checks.
  closed 2026-11-18, `2026-1118-0242-n319-n220-n324-lock-probe-e2e-shots-cut-read-question`, commit `ac9234d`: the guess (a shot stalling the auto-pan's animation frames) was not it. Skipping one shot at a time found the culprit: `pipeline-lane-drag`, taken while `b` is held near the canvas's bottom edge. For as long as `b` is held there, the edge auto-pans the three-lane stage, and the screenshot made the hold long enough to pan it 17 px more (ty -21.95 against -4.51). The view keeps its pan across a new spec, so in the twelve-lane section `l00`'s header sat above the canvas's top. The press missed it, no drag began (`lifted` false, the transform frozen), and the wait for the pan timed out. The test now clicks ⊡ Fit after loading the twelve lanes and waits for `l00`'s header to be inside the canvas before the drags. Fit puts the pipeline's top 12 px below the canvas's, and twelve lanes still overflow at the zoom it keeps. The step passed twice with `DBC_E2E_SHOTS` set and once without; the full web e2e passed. A test fix: the product's behaviour was right.

- **N-319** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  A dead process's run record reads `running` for up to `StaleAfter`
  (30 s) after its process died, though since N-269 its lock already says
  so: the OS drops `runs_dir/.held/job-<name>` (or `pipeline-<name>`,
  `queue-<name>`) at once. Seen while closing N-269: after `kill -9` of a
  `dbc job run`, the queued run behind it started within a second while
  `dbc runs` still listed the dead one as running. `liveElsewhere` and
  `stale` (`jobs/records.go`) could ask the lock: a running job record
  whose job lock is free has lost its writer. The catch is that testing a
  flock means taking it, which races a real starter for that instant, so
  the probe must let go at once and never refuse a start; and a record
  from an engine without a runs dir has no lock to ask. Raised while
  closing N-269.
  closed 2026-11-18, `2026-1118-0242-n319-n220-n324-lock-probe-e2e-shots-cut-read-question`, commit `26f17df`: `stale` and `liveElsewhere` (`jobs/records.go`) also ask `lockSaysDead` (`jobs/held.go`). For a running or queued record that is not this engine's own live run, it takes the lock such a run holds (`job-<name>` or `pipeline-<name>` while running, `queue-<name>` while queued) and lets go at once. If the lock was free, the run's process is gone, and the record reads interrupted (`Recover` rewrites it) without waiting out StaleAfter. It gives no word, and the heartbeat decides, when there is no runs dir, when the `.lock` sidecar was never made (it never creates one), when this engine holds the lock, or when the lock is held (by the run, or by a newer run of the same name). The race the item named, a probe taking the lock for an instant, is met on the starting side: `holdFileLocked` tries a lock it found taken again, `heldRetries` × `heldRetryGap` (3 × 2 ms), before counting it as another holder's, so a start is never refused for a probe. Tests: `TestLockSaysDead`, with real flocks: a fresh record with no lock file reads running; with its lock held by a second open, still running; once released, interrupted, and Recover rewrites it. `TestStartOutlastsAProbe`: a lock released within the retry window does not refuse a start. jobs passes three times under `-race`; full suite and staticcheck clean. Not repeated with a `kill -9` of a real `dbc job run`.

- **N-332** · raised `2026-1116-1629-n282-a-result-costs-what-it-holds` · value low
  No streaming JSON export. A lone CSV/TSV statement streams its rows
  from the driver (N-282), but `-t json` holds the result once (704 MB
  RSS for 1M rows × 6 columns, against CSV's 42 MB): one result set is a
  bare array of rows and several (a MySQL CALL) an array of envelopes,
  and which it is is known only after the first set's rows have gone.
  N-282 named JSON-lines as the streaming form. A `jsonl` format (one
  object per row; a set's change a new header object, or each row
  tagged with its set) would stream, as the pipelines' `jsonl.write`
  sink already does; it touches the format list, the TUI's and web's
  pickers and the completions. Or stream `-t json` when the statement
  cannot return several sets (kindRows), and collect otherwise.
  closed 2026-11-18, `2026-1118-0229-n305-n304-n332-live-ci-staticcheck-json-stream`, commit `12fc134`, by the item's second way, with no new format. A lone `-t json` statement known to return one set of rows (new `db.OneRowSet`, i.e. kindRows: a SELECT, WITH or VALUES, not a CALL or a statement whose kind only its result tells) streams through `rowStream` as CSV does (`jsonStreams`). Its document is a bare array whatever comes. New `export.JSONRows` writes that array a row at a time; `jsonArr` is now built on it, so the streamed and collected bytes cannot differ (`TestWriteMatchesRender` unchanged and passing). A statement that fails part way closes the array on stdout before exiting 1, so what went out parses. `TestRowStreamMatchesCollected` covers JSON: the rows, an empty result, a cut one (its notes), and an UPDATE, which is collected. Real binary, 1M rows × 6 columns on SQLite, `-t json --max-rows 0`: 688 MB RSS and 2.43 s before, 43 MB and 1.78 s now, byte-identical output (110 MB). README's export paragraph updated. A `jsonl` format was not added, since streaming `-t json` covers the memory case; a CALL's several sets are still held.

- **N-304** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  A linter in CI. `test.yml` runs build, vet and the race tests and no
  static analysis. The local `staticcheck` was built with Go 1.24 and
  refuses the Go 1.26 module, and on 2026-11-10 running a current one
  was not permitted in the review session, so the code has had nothing
  past `go vet`. Add a step that builds staticcheck (or golangci-lint)
  with the module's Go, run it once, and triage what it reports into
  fixes or a recorded ignore list. (RPU plan, phase 5)
  closed 2026-11-18, `2026-1118-0229-n305-n304-n332-live-ci-staticcheck-json-stream`, commit `e576f44`: staticcheck 2026.2.2, built with the module's Go 1.26, found 14 things, all dealt with. **Fixed:** the never-used values (SA4006: `grid.dragTo`'s and `flipDragTo`'s first row/col, and `TestHeaderClickSorts`'s first y), `strings.Index(…) < 0` written as `!strings.Contains` (S1003), a literal zero-width joiner written as `‍` (ST1018), and a test helper's error moved last (ST1008). **Removed:** unexported code nothing referenced (U1000): `Model.copyResult`, `grid.sub` and `Model.gridView`, left behind when N-282 moved copies and exports to `piece`; `FragmentBuilder.seq`; and the test helper `levelValues`. **Kept, with a `//lint:ignore SA1019 <reason>` beside each:** the legacy PEM decryption in `db/tlskey.go`, which reads a key the user already has, and `driver.Conn.Begin` in `db/mysqlkill.go`, which the interface still requires. CI's test job runs a "Staticcheck" step on Linux after Vet, pinned to that version, so a new release's checks arrive as a change of their own. Clean here; full suite green; gofmt run on five files this session had left unformatted.

- **N-305** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  The live Postgres and MySQL suites in CI. `db/live_*`,
  `workspace/live_test.go`, `etl/live_*` and the TUI navigator's live
  tests skip without `DBC_LIVE_PG_DSN`/`DBC_LIVE_MYSQL_DSN`, so they run
  only when someone starts the containers by hand. Add a Linux job to
  `test.yml` with `postgres:17` and `mysql:8.4` service containers and
  the two DSNs set (the TLS and Docker suites can stay opt-in). Phase 1
  and 2 of the RPU plan change sessions, cancel and transactions
  (N-251, N-253, N-270, N-271, N-276); this is what keeps those pinned.
  (RPU plan, phase 5)
  closed 2026-11-18, `2026-1118-0229-n305-n304-n332-live-ci-staticcheck-json-stream`, commit `cdf2a1d`: `test.yml` gains a `live` job on ubuntu-24.04. It runs postgres:17 and mysql:8.4 service containers (password `pw`, database `dbc`, health-checked), sets `DBC_LIVE_PG_DSN` and `DBC_LIVE_MYSQL_DSN`, and runs `go test -p 1 -count=1 -run Live ./...`. All 112 live tests are named `TestLive*`. The run is sequential because the packages share one database of each kind. Run here first with the same shape against Docker: every package passed once the MySQL database was named `dbc`. With a database named `t`, `tui.TestLiveNavigatorMySQL`'s picker filter "t" matched `dbc_tui_nav_other` first, so the job uses `dbc`, as the live tests' docs do. The TLS and Docker suites stay opt-in. CI result: see this session's doc.

- **N-310** · raised `2026-1110-2001-rpu-phase-2-n265-n268` · value low
  A script run in the TUI or dbc web that ignores Stop has no backstop.
  N-268 gave the jobs engine one (a run still going a minute after its
  stop is abandoned) and headless a second Ctrl+C, but a workspace's
  script run (`workspace` Job, `script.Run` on the tab's session) waits
  on the interpreted `Run` for as long as it spins: the tab stays busy,
  Stop does nothing more, and only closing the tab (dbc web) or quitting
  frees it. A script gets a fresh interpreter per run, so stopping it is
  possible in principle (yaegi's run id, `EvalWithContext`'s `stop()`),
  but only through `EvalWithContext`/`ExecuteWithContext`, which swap
  `interp.done` under the running frames (a race). Options: call the
  script's `Run` through `ExecuteWithContext` of a compiled call, or have
  the workspace abandon a run a minute after Stop as the engine does
  (free the slot, say the session stays busy). Raised while closing N-268.
  closed 2026-11-18, `2026-1118-0219-n309-n310-n308-same-db-writer-script-abandon-overloads`, commit `3970e79`. Of the item's two options, abandoning the run was taken: the jobs engine does the same, and the other, `ExecuteWithContext`, races yaegi's `done` under the running frames. `Workspace.RunScript` now runs the script's `Run` through `scriptStopped`, on an inner goroutine. When the run is stopped (its context ends) and `Run` has not returned `scriptAbandonAfter` later (a minute, as the engine's `AbandonAfter`), the run lands as stopped (`db.ErrCanceled`). A Warn note says the script is not heeding the stop and runs on, and that its connection, lock or transaction stays busy until it returns or dbc exits. The tab is free for the next run. An `abandoned` flag drops the script's later shows and prints. Scripts run on the pool, not the tab's session, so no session is held. `TestScriptIgnoringStopIsAbandoned`: a script that sleeps 3 s without asking `s.Ctx()`, stopped at 100 ms with a 300 ms window, lands as stopped with the note; the next run goes through at once; and the script's late show, once it wakes, lands nowhere. The README's `s.Ctx()` row says it. Full suite green.

- **N-309** · raised `2026-1110-1909-rpu-phase-1` · value low
  A script that reads a table with `s.Reader` and loads it back with
  `s.Writer(…, WriteOpts{Truncate: true})` on the same Postgres database
  should hang as N-253's pipeline did: the Reader's transaction holds
  ACCESS SHARE until its rows run out, and the Writer's TRUNCATE, opened
  before the loop, waits on it forever, on the script's own goroutine
  (`sdb/etl.go:112,129`: plain `etl.Read`, plain `etl.NewWriter`). N-253
  gave pipelines the same-database rules through
  `etl.NewSameDatabaseWriter`; scripts have no held read and no such
  writer. Fix: in `s.Writer`, when an open Reader of the script shares
  the Writer's database, take the same-database rules — or document
  `s.Copy` for a same-table rewrite (it handles it). Traced, not run.
  Raised while working N-251–N-253.
  closed 2026-11-18, `2026-1118-0219-n309-n310-n308-same-db-writer-script-abandon-overloads`, commit `7863ecb`: reproduced first. New live `sdb.TestLiveReaderWriterSameTable` (postgres:17): `s.Reader` on a table, then `s.Writer(…, Truncate)` on it, rewriting each row. On the old code the Writer's TRUNCATE waited until the test's 20 s context ended ("context deadline exceeded"). Now `s.Writer` asks `heldOn`: whether a Reader this script opened still holds its transaction (`etl.ReadHeld`: not closed, not run out, or held for a load) on the Writer's Postgres database (`etl.SameDatabase`: one pool, or two names for one database). If one does, it opens through `etl.NewSameDatabaseWriter`, so the truncate is a DELETE, and with `fromQuery` when such a Reader's query may write, so lock waits are bounded. `sdb` keeps each open Reader's connection beside it (`openSet.readerConns`, trimmed with the readers on release). `ReadHeld` is a package function, not Reader methods: Reader is a script type, its methods go into the assistant's API summary, and two methods pushed that past its 14 KB budget (`sdbapi.TestSummary`). The test passes with the Writer on the Reader's pool and on a second connection name to the same database. Full suite, `sdbapi`, and etl's live suite pass.

- **N-209** · raised `2026-1011-0054-n179-n203-n208` · value low
  `tui.TestCatsReportsRunTransitions` failed once in a full `go test
  ./...` ("timed out waiting for working then idle"; it got idle, idle,
  working) and passed alone three times and in a `./tui/` run. Its 5 s
  wait looks too tight for the full suite's parallel load. Make the wait
  follow the reports it expects rather than a fixed window, or lengthen
  it, and run the full suite a few times to see it hold.
  Updated `2026-1031-0204-n239-summary-no-columns-stars`: failed again the
  same way in a full `go test ./...` (5.17 s; idle, idle, working), with
  `tui` untouched by the session, and passed in three runs alone.
  closed 2026-11-18, `2026-1118-0211-n323-n333-n209-completion-panic-fake-sessions-cats-order`, commit `9574162`: the window was not the cause; the order was. `cats.Reporter.ReportState` sends each report on a goroutine of its own, so a run's "idle" can reach the socket before its "working". The failure's "idle, idle, working" was exactly that, and no wait long enough could see "working then idle" in arrival order. The cats server orders reports by their `seq` token, and the test's recorder now does too: `sockRecorder.states` sorts by `params.seq`. The recorder decodes with `UseNumber`, since a seq is a clock-seeded uint64 past what a float64 holds exactly, so consecutive seqs would compare equal; `TestCatsAgentPickerStagesTheStatement` reads its pane number as a `json.Number` to match. The cats tests passed 10 runs (the transitions test 20), and two full `go test ./...` runs with the whole log kept passed.

- **N-333** · raised `2026-1118-0042-n321-n286-n288-n291-plain-errors-value-text-status-error` · value low
  `aitest.Fake` races when one Fake serves a restarted chat. Every chat a
  web test server starts shares one Fake (`chatEnv`,
  `web/chat_test.go:29`), and `aitest.Start` overwrites its `out` and
  `cancel` (`ai/aitest/fake.go:55`) while the previous session's `serve`
  goroutine still reads them (`:123`), so the old session can write into
  the new chat's pipe. `-race` reports it under
  `TestChatArchiveNewOpenDelete` (seen with N-281). Not the cause of
  N-321's flake (no restart there). Fix: give each Start its own state
  (pipe, cancel channel, model and effort) that its `serve` goroutine
  keeps, with the Fake's accessors reading the newest. Split out of N-321
  while closing it.
  closed 2026-11-18, `2026-1118-0211-n323-n333-n209-completion-panic-fake-sessions-cats-order`, commit `3471953`: each `aitest.Start` now makes a `session` of its own (its pipe, write lock, cancel channel, model and effort). Its serve goroutine and the turns it runs keep that session, and `Fake.cur` names the newest one for the accessors (`Effort`). model and effort stay under the Fake's mu; prompts, cancels and sign-ins stay the Fake's. New `ai.TestOneFakeManyChats`: six chats start on one Fake at once, and each must get its own echo on its own pipe. Under `-race` it passes. Run in a scratch worktree at HEAD against the old fake, it reported 5 DATA RACEs and hung until its 90 s timeout, the sessions' answers crossing pipes. The web chat tests under `-race` (20 runs) and the full suite pass.

- **N-323** · raised `2026-1113-1657-n274-n275-api-origin-completion-aborts` · value low
  A panic inside a completion schema read leaves the cache "loading" for
  good. `Workspace.LoadCompletions` (`workspace/complete.go`) and
  `ConnCompletions.load` (`workspace/conncomplete.go`) close the `loading`
  channel and store the outcome only on a normal return. dbc web runs
  the read under `goSafe` since N-275, so the process survives, but
  until a reconnect bumps the generation `Complete` stays not ready (the
  vocabulary only), and each later ask leaves a goroutine waiting on the
  channel forever. Before N-275 the handler waited on it, so every later
  completion request hung. No such panic is known; this is N-260's
  backstop applied to the cache. Fix: a deferred recover in both loads
  that records the panic as the read's error (logged with its stack) and
  closes the channel. Read here. Raised while closing N-275.
  closed 2026-11-18, `2026-1118-0211-n323-n333-n209-completion-panic-fake-sessions-cats-order`, commit `8cdfaab`: both loaders now read through `readCompletionsSafely`, which is readCompletions then readRoutines with a deferred recover. It turns a panic into the read's error: `internal error reading the schema for completion: <value>`, with `conn` and the `stack` as serr fields for whoever logs it. The panic is caught in the read rather than in each loader's own defers, so each loader's normal path still stores the outcome and closes its `loading` channel. `readCompletionsFn` is the seam. `TestCompletionReadPanics`: with the read made to panic, `LoadCompletions` returns the panic as its error and a second load returns rather than waiting on the first's channel; the same holds for `ConnCompletions.Tables`, twice. Full suite green.

- **N-322** · raised `2026-1113-1541-n273-unknown-keys-dollar-escape` · value low
  `os.Expand` (behind `config.expandEnv`) drops an unterminated `${` and an
  empty `${}` without calling the lookup, so no warning is given: a
  password `ab${cd` connects as `abcd`. `$$` now writes a literal `$`
  (`ab$${cd`), but nothing tells the user it was needed. Fix: before
  expanding, scan as os.Expand does (after `$$` pairs) for a `${` with no
  `}` or a `${}`, and warn with `unsetWarning`'s hint. Raised while
  closing N-273.
  closed 2026-11-18, `2026-1118-0158-n313-n320-n322-picker-loading-select-into-brace-warnings`, commit `27fc834`: `config.braceWarnings` scans a value as os.Expand does, skipping a `$$` pair first, and warns about what os.Expand drops without a lookup: an unterminated `${` (one warning; `ab${cd` connects as `abcd`) and an empty `${}`. Each warning names the `$${` escape. `ExpandDSN`, `ExpandTLS` and `resolvePath` (the `*_dir` and `pg_bin` paths) add it beside `unsetWarning`'s. Real binary: a config with `scripts_dir = "/tmp/a${b"` and a DSN password `ab${cd` prints `warning: scripts_dir has a "${" with no "}" — it is dropped and the text after it kept; write $${ for a literal ${` and the same for `connection "pgx": DSN`. `TestBraceWarnings` covers the escape, a reference, several empties, an open one after `$$`, and `$$$${` (two literal `$`, no warning). Full suite green.

- **N-320** · raised `2026-1113-1510-n272-reads-that-leave-state` · value low
  `sqlsplit.ChangesCatalog` goes by the first keyword alone, so Postgres
  `SELECT … INTO newtable` (and `INTO TEMP`) leaves the sidebar and
  completion without the table it made until a refresh; `countless`
  (`workspace/run.go:352`) reads its rows-affected line by the same rule.
  N-272 made it count for the session (stateful) and for row counts
  (`db.ChangesRows`), not for the catalog. Fix: count a SELECT whose main
  statement holds INTO, past the CTE list (`Verbs().MainAt`, as
  `db.effectOf` does); on MySQL that costs a relist after `INTO @v`,
  unless the dialect is passed in. Raised while closing N-272.
  closed 2026-11-18, `2026-1118-0158-n313-n320-n322-picker-loading-select-into-brace-warnings`, commit `015a755`: `sqlsplit.Dialect.ChangesCatalog` is the verb rule plus, on Postgres, bytdb and Generic, a SELECT whose main statement (past the CTE list, `Verbs().MainAt`) holds INTO, which makes a table (`INTO newtable`, `INTO TEMP t`). On MySQL and SQLite a SELECT … INTO makes no table, so the verb decides alone and `INTO @v` costs no relist. The workspace's run reads its connection's dialect (`dialectLocked`) into `runEffects.d` (the relist) and `writeLog.d` (`countless`: a SELECT INTO's line is "done", as a CREATE TABLE … AS's is), and `sdb.S.logDDL` uses the split's dialect. The package-level `ChangesCatalog` stays for callers without one. Tests: `sqlsplit.TestChangesCatalogSelectInto` (INTO in a string or comment, INSERT INTO, MySQL `INTO @v` and `INTO OUTFILE`); live `TestLiveSelectIntoRelists` on postgres:17 (the run ends with a Relist that lists the new table; on the old code it fails, "want a Relist"). Full suite green.

- **N-313** · raised `2026-1112-1610-n311-introspection-levels` · value low
  The TUI's database and schema pickers give the wrong reason while a
  connect's catalog is still loading (`CatalogLoading`, since `8ffc279`).
  `d` then logs "the server's databases could not be listed" and `s`
  "this database has one schema — its tables are all listed"
  (`tui/navigator.go` `pickWhy`): neither is true, the lists are on their
  way. Add a loading case beside the unread one N-311 added ("still
  reading <conn>'s catalog"). Seen while wording the unread case; not run.
  closed 2026-11-18, `2026-1118-0158-n313-n320-n322-picker-loading-select-into-brace-warnings`, commit `e724248`: `pickWhy` (`tui/navigator.go`) has a loading case, after the driver's own rule (a SQLite or MySQL connection truly has no schemas to pick) and before the unread one: "still reading <conn>'s catalog — its databases are on their way" (or schemas). `TestLivePickersWhileTheCatalogLoads` (opt-in, postgres:17) lands a connect with its catalog read held back, as the running program has it in flight, and both pickers say so; after the read lands the catalog is no longer loading. `TestLiveNavigatorPostgres`, the SQLite mid-load test and the full suite pass.

- **N-301** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  A wide plan draws as an unreadable strip
  (`explain/picture.go:406-456`): siblings are laid out in one row and
  folding is by depth only, so an `Append` over 200 partitions gives a
  20000×199 px image and over 1,000 a 20000×40 one. Fix: collapse or
  wrap a run of siblings past N. Audit, run. (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0144-n298-n299-n301-quoted-completion-reserved-words-wide-plans`, commit `ba58f74`: the picture (`explain/picture.go`) caps a step's children at `picMaxKids` (8). A step with more draws its `picShowKids` (6) heaviest by the picture's metric (`capKids`; inclusive, the earlier on a tie), in plan order, and one dashed-border "+N more" box after them: "of the 200 steps under Append", with their rows and their share together, so a heavy tail is not hidden. `shownKids` drives the layout and the walk; the box takes a card's slot (`morePos`), and the parent centres over its children and the box. Folding by depth (`picFoldAt`/`picFoldDepth`) is unchanged; the text tree and the HTML view (plan.js) are untouched. `TestPictureCapsSiblings`: an Append over 200 or 1,000 partitions is now about eight cards wide at full scale and full height (it was a 20000×199 or 20000×40 strip); the kept scans are the heaviest; at 8 children nothing is capped. A 200-partition sample was rendered and looked at.

- **N-298** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Completion gaps. Nothing is offered inside an open quoted name:
  `FROM "User▮`, `WHERE "Em▮` and MySQL ``FROM `ord▮`` return no items
  (`insideLiteral`, `sqlcomplete/complete.go:272`), which hits
  mixed-case Postgres schemas. `ALTER TABLE orders DROP COLUMN ▮` offers
  clause keywords (AND, ASC…), not the table's columns.
  `CREATE INDEX ON orders (▮` offers every catalog column, qualified.
  Audit, run. (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0144-n298-n299-n301-quoted-completion-reserved-words-wide-plans`, commit `1e66ac0`. **Inside a quoted name being typed** (`FROM "User▮`, `WHERE "Em▮`, MySQL ``FROM `ord▮``), `openQuotedName` finds the open quote, since the caret is inside a quoted identifier not closed before it. The word then starts at the quote (`Result.From`) and the name after it is what is matched; `completer.from` replaced the `caret-len(prefix)` arithmetic, so `sales."Inv▮` works after a dot too. Only names are kept: keywords, types, joins, snippets and routines are dropped. Each item replaces the quote with the name as it needs writing, and its `Filter` gets the quote in front, because Monaco filters against the typed range, quote included. The scope is tokenized with the name closed at the caret: an open quote otherwise ran on to the next quote (`SELECT i."Am▮ FROM sales."Invoices" i` lost its FROM). An escaped quote inside the typed name is left alone. **`ALTER TABLE t DROP COLUMN ▮`** (and ALTER, RENAME, MODIFY, CHANGE COLUMN; IF EXISTS, ONLY and a schema allowed) offers t's columns (`alterTableTarget`). **`CREATE [UNIQUE] INDEX [name] ON t (▮`** and **`REFERENCES t (▮`** offer t's columns, bare, like `INSERT INTO t (▮` (`insertTarget`). A join's `ON (` is unchanged. Tests: `TestCompleteInsideQuotedName`, `TestCompleteDDLColumnLists`; `TestNothingInLiterals` no longer lists `SELECT "ord▮`. `FuzzComplete` ran 60 s, 1.47M execs, clean; the sqlcomplete, designer, web and tui suites pass.

- **N-299** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Reserved-word quoting is one small list for all engines
  (`designer/catalog.go:454-493`, `sqlcomplete/vocab.go:53-84`). The
  designer writes `FROM rank r` on MySQL, and completion inserts
  `groups`, `rank`, `condition`, `range` and `interval` bare, all
  reserved in MySQL 8. On a real SQLite the designer's
  `SELECT r.transaction`, `r.foreign` and `r.commit` each fail with
  `near "transaction": syntax error`. Fix: per-dialect reserved sets, or
  quote on any keyword hit. SQLite audit, run; MySQL by its reserved
  list, no server run. (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0144-n298-n299-n301-quoted-completion-reserved-words-wide-plans`, commit `9dabfbd`: new `sqlsplit/reserved.go`, `IsReserved(engine, word)`, holds each engine's own list: MySQL 8.4's reserved words (8.0's kept), SQLite's keywords (all of them, since which ones a fallback lets stand bare depends on where they stand), and Postgres's reserved and "reserved (can be function or type)" words, which bytdb shares. Completion's `dialect.quote` and the designer's `dialect.ident` both consult it on top of their shared lists. Over-quoting is harmless, so the lists err long. Checked on mysql:8.4: `SELECT 1 AS rank` (and groups, condition, range, interval, qualify) is a syntax error bare and fine quoted. On SQLite, `SELECT 1 AS transaction` (and foreign, commit) is a syntax error. Tests: `sqlcomplete.TestQuoteEngineReserved` and `designer.TestIdentEngineReserved` (MySQL rank/groups/condition backticked, Postgres rank bare, SQLite transaction/commit quoted, bytdb foreign quoted).

- **N-297** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  No dry run on the headless movers. `dbc copy` (`copycmd.go:72-81`) has
  no `--dry-run`, `--columns`, `--query` or `--batch`, takes one table a
  call, and shows a bare row count with no rate or estimate.
  `dbc migrate` (`migrate.go:40-52`) cannot print the pending SQL.
  `dbc dump --dry-run` and `pipeline`/`job check` exist already. A job
  re-run always starts at the root; there is no "from the failed step".
  Neighbour: N-151. Audit, traced. (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0133-n294-n296-n297-low-color-empty-loads-dry-runs`, commit `3f1d690`, the dry runs it is titled for. The rest is raised as N-336. **`dbc copy --dry-run`**: new `etl.PlanCopy` (`etl/plan.go`; `copycmd.go` `planCopy` calls it on the script's connections, and it is not a script method, since `sdb.S.PlanCopy` pushed the assistant's API summary past its 14 KB budget, `sdbapi.TestSummary`) reads what Copy would read and writes nothing. It gives the source SELECT (`copySource`); its columns and types (Postgres's Parse via `describe`, elsewhere the query wrapped `WHERE 1 = 0`); its rows counted within 30 s; whether the destination exists; the `CREATE TABLE` `--create` would run (`createDDL`, Copy's own); the statement `--truncate` would empty it with (`loadSetup`, so a same-database copy shows its DELETE); and the path, direct COPY or row by row. A missing table without `--create` is reported as the problem and exits 1. **`dbc migrate pending`**: `Migrator.Pending` is up's selection (`toApply`, factored out of `upTo`, refusal included), read with no lock and without creating goose's version table. It prints each pending file's statements under a comment (a NO TRANSACTION one marked) and a count on stderr; `-t json` lists each migration's statements. Real binary: SQLite to SQLite (exists, create, truncate, missing → exit 1); postgres:17 to itself with `--where`, `--create` and `--truncate` (90 rows, direct, `numeric(10,2) NOT NULL` from the catalog); Postgres to SQLite (mapped types); `migrate pending` before and after `up-by-one`, and no `goose_db_version` left behind. Tests: `etl.TestPlanCopy`, `migrate.TestPending`. README (copy's flag table, Migrations) and the dbc skill.

- **N-296** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  `truncate` is skipped when a transform sits before the sink and no
  rows arrive (`pipeline/run.go:539-551`): a nightly reload whose source
  is empty or fully filtered keeps yesterday's rows and reports success
  with 0 rows, with only a log line to say so. `pipelines.md:851`
  covers the no-transform case only. Fix: open the sink with the last
  known columns, or fail, or warn in the run's status. Audit, traced.
  (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0133-n294-n296-n297-low-color-empty-loads-dry-runs`, commit `89d5090`. Of the item's three options, "open the sink with the last known columns" was taken, in the form that needs no columns. A sink no batch reached, whose columns are unknown because a transform stands above it, gets the runner's new `EmptyLoader` hook in place of Open and Commit. `sql.write` implements it (`LoadEmpty`): with `truncate` it empties the table through new `etl.Empty`/`EmptySameDatabase`, which is NewWriter's setup and truncate with no rows, in one transaction. `loadSetup` was factored out of NewWriter, so both use the same statements: Setup first, and a DELETE under the same-database rules. Without truncate it does nothing, as before. A table that does not exist yet is left so (a probe on the pool; with no columns `create` has nothing to make it from), and that is no error. The log says `no rows reached it; the table was emptied (truncate)` or, as before, `nothing written`. Tests: `TestRunEmptyThroughTransformStillTruncates` (a filter that drops every row: the truncating sink's table is emptied, the one without truncate keeps its row, the not-yet-created one is no error, and each logs its line) and `etl.TestEmpty` (SQLite and bytdb: setup ran, rows gone, a missing table false). The etl, pipeline, jobs and sdb suites and etl's live suite on postgres:17 pass. The README's `sql.write` row says it.

- **N-294** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Colour-only signals in the TUI. The editor's selection
  (`tui/editor.go:921`) and the grid's range and hover
  (`tui/grid.go:959-964`) are background-only; log levels differ by
  colour alone, and `ok` equals `accent` (`tui/theme.go`); `AttrReverse`
  exists and is never set (`tui/canvas.go:67`). Bubble Tea's colour
  profile strips colour under `NO_COLOR` and downsamples on 16-colour
  terminals, so selections disappear. Fix: reverse video for selections
  below ANSI256 (`ColorProfileMsg`), and a glyph before warn and error
  log lines. Not N-117 (the light/dark switch). Audit, traced.
  (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0133-n294-n296-n297-low-color-empty-loads-dry-runs`, commit `19740e2`. Selections: `tea.ColorProfileMsg` sets `Model.lowColor` when the profile is below ANSI256 (`Ascii` is NO_COLOR's). It is copied into `styles.lowColor`, and again at both places the styles are rebuilt for a theme. `styles.picked` then draws a selected cell in reverse video (`Style.Reverse`, the first use of `AttrReverse`) instead of the selection background, for the grid's cursor cell and range and the editor's selection (and its end-of-line cell). At 256 colours and above nothing changes. Log: `logGlyph` puts `⚠ ` before a warning and `✗ ` before an error. It is drawn, not stored (wrapped at draw time), so a copy of the log and a find see the message as logged. Not done: `ok` still equals `accent` in the palette, and the grid's hover and cursor-row tint stay background-only; both are faint aids, not states. Tests: `TestLowColorSelections` (TrueColor and ANSI256 keep the background; ANSI and Ascii reverse the grid's cursor cell and the editor's selection), `TestLogGlyphs`, and `TestLogWrapCacheMatchesAFullWrap`, whose reference wrap now carries the glyph. The TUI suite and the pty e2e pass. `go mod tidy` made `colorprofile` a direct dependency.

- **N-293** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Keys are hard to find. F1 is about 130 rows with no filter
  (`tui/help.go`), there is no command palette, and the status bar's
  hints are fixed, not per focused pane (`tui/layout.go:595`), so the
  grid's keys (`t - + < > P S z`) are learnable only from F1 or the
  startup log line. Fix: a filterable palette built from `keyGroups`
  (the history modal's filter and list fit), and hints that follow
  focus. Audit, traced. (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0120-n285-n287-n293-run-records-cli-keys`, commit `2476452`. Both parts:
- **The F1 dialog filters.** A filter line sits on its first row. Typing narrows it to the rows whose key or description holds the text (`containsFold`), each under its group's heading; a group with no match goes, and "no key matches" says so. Esc clears the filter, then closes. The letters now belong to the filter, so the dialog scrolls with ↑↓, PgUp/PgDn and Home/End only (j/k, g/G, space and q no longer scroll or close), and `?` types. A paste goes into the filter.
- **The status bar's hints follow focus** (`focusHints`): one list each for the editor, the grid (and the plan view), the log, the connections, the tables and the assistant. Each leads with that pane's own keys and ends with `F1 keys`, and the bar still drops hints from the end to fit.
A command palette that runs the action was not built: the filterable dialog is the item's "palette built from keyGroups". Tests: `TestHelpFilter`, `TestHintsFollowFocus`, the existing `TestHelpDialog`, and the TUI pty e2e (F1 and Esc) all pass. The README's F1 row says it filters.

- **N-287** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  CLI discoverability. There is no `dbc conns` to list connections; no
  shell completion (`EnableShellCompletion` is not set); no `DBC_CONFIG`
  or `DBC_CONN`; connect failures and SQL errors both exit 1, so a script
  cannot tell "could not reach the database" from "the statement failed".
  Each is small with urfave/cli v3. Audit, grep. (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0120-n285-n287-n293-run-records-cli-keys`, commit `e85bd30`. All four parts:
- **`dbc conns`** (alias `connections`, `conncmd.go`) lists name, driver, default and source: config, "added in dbc web/TUI", `--dsn`, or built-in demo. It takes `--format`, shows no DSN, and connects to nothing.
- **Shell completion.** `EnableShellCompletion` makes `dbc completion bash|zsh|fish|pwsh` print the script.
- **Environment variables.** `$DBC_CONFIG` is `--config`'s env source. `$DBC_CONN` is read by `pickConn`, after `-c` and `--dsn` and before `default_connection`. It is deliberately not `-c`'s source: as one it would read as a `-c` given, which `copy` and `script --check` refuse.
- **Exit 4 for a connect failure** (`exitConnect`), against 1 for a statement that failed. `db` marks an open's failure with `connectErr`: `openPool`'s error, a bytdb file in use, or a ping that failed without the caller's cancel. The marker is put around the driver's error inside the serr wrap, because serr and the logger find an `*SErr` by type assertion on the outermost error; around the SErr it would hide the fields. `db.IsConnectErr` tells it, and `fail` exits 4 for it. 4 because 3 is explain's `--fail-on`.
Real binary: `dbc conns` (text, JSON, CSV); `DBC_CONN=other dbc "select …"` runs on other; a refused Postgres port exits 4 with `[conn=dsn op=ping]` intact, while a syntax error exits 1; `DBC_CONN=other dbc copy …` is not refused. Tests: `db.TestConnectErrMarked` (an unreachable server is marked with its fields kept; a syntax error is not), `TestDBCConnEnv` (env between `-c` and the config, default marked in conns). The cats manifest's completions gain `conns`. README and the dbc skill document the command, the variables, completion and exit 4.

- **N-285** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Every headless job or pipeline run parses every run record.
  `newHeadlessEngine` → `Recover` (`jobscmd.go:156`,
  `jobs/records.go:158`) → `parseHead` reads each file whole
  (`userdata/runs.go:249`): up to 200 records a name, each with up to
  2,000 log lines, and a one-shot process has an empty head cache.
  `dbc runs --sql` skips `--limit` (`jobscmd.go:439-443`), globs per id
  (`runs.go:359`) and inserts row by row in autocommit
  (`jobscmd.go:723-777`). Fix: a small head sidecar or live-marker file;
  one transaction for the load. Path audit, traced; the cost is not
  measured. (RPU plan, phase 3)
  closed 2026-11-18, `2026-1118-0120-n285-n287-n293-run-records-cli-keys`, commit `57686dd`: `Engine.Recover` now reads each record's status alone (`userdata.RunStatuses`, new `userdata/runstatus.go`). It decodes the file's top-level keys in order through a 2 KB buffered reader and stops at `"status"`, which jobs writes before the pipelines and their logs. A record without it among its first 32 keys is read whole. Only running or queued records are read whole (`ReadRunAt`). `BenchmarkRecoverRead`, 200 records of 2,000 log lines, no head cache (a one-shot process): 115 ms and 30 MB before, 3.3 ms and 1.2 MB now. No sidecar was needed. `dbc runs --sql`: the load runs in one transaction on one session (`loadAndQuery`); the records come through `Engine.Records`, which uses one `userdata.RunIndex` of the runs directory, not `ReadRun`'s glob per id (`Get` is now `inMemory`, then `fromDisk`); and a `--limit` given on the command line bounds it (`cmd.IsSet`). The default 50 does not, since that would change what an existing query answers. Tests: `TestRunStatuses` (agrees with `ListRuns`' heads; a late status read whole; a non-record skipped; `RunIndex`, `ReadRunAt`), `Engine.Records` in the job record test, and the existing `runs --sql` test, now in one transaction.

- **N-295** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Load errors drop Postgres's detail. The etl path never appends
  `PgError.Detail`/`Where`; only `db.withPgDetail` does
  (`db/manager.go:1017`). A load fails with "duplicate key … (SQLSTATE
  23505)" and no "Key (id)=(42)" or "COPY t, line N, column c". The
  `row` field (`etl/writer.go:146`) is the flush position, not the
  failing row, and the inserter gives only `batch_rows` (`:607`). Fix:
  append Detail and Where in etl; report a row range for an INSERT
  batch. Audit, traced. (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0111-n284-n290-n295-web-small-events-columns-load-errors`, commit `963b6c3`: `db.withPgDetail`/`pgContext` moved, word for word, into a new leaf package `pgerr` (`WithDetail`, `Context`, `ContextFrames`, `ContextRunes`). `db` keeps thin wrappers, so its callers and tests are unchanged, and `etl` uses it without importing `db`. In etl the server's DETAIL/HINT/CONTEXT are added where the driver's error first appears: the COPY goroutine's result (every path that reports the COPY's failure), the upsert merge, and the INSERT flush. A batched INSERT's failure names its rows (`rows=4-6`, beside `batch_rows`). `Writer.Write`'s `row` field, the row that filled the batch rather than the one that failed, is now `sent`; a wrong-length row still names its `row`. Tests: `TestInsertFailureNamesTheBatchRows` (SQLite, batches of 3, a duplicate at row 5 → `rows=4-6`, no `row` field). Live `TestLiveCopyFailureCarriesDetail` on postgres:17 gives `… (SQLSTATE 23505) — DETAIL: Key (id)=(42) already exists. — CONTEXT: COPY dbc_live_loaderr, line 51`, and a CHECK failure names `line 2`.

- **N-284** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  dbc web does whole-buffer work on small events. A typing pause PUTs the
  tab and the console (`web/static/js/app.js:3896`), the tab row
  duplicates the console's text in bytdb, and the console's full text is
  broadcast to every window, the saver included (`web/consoles.go:183`);
  `/stmt` runs 150 ms after every caret move
  (`web/static/js/editor.js:507-520`) and `/folds` on each change.
  `assetVersion()` re-hashes about 4.7 MB of embedded assets on every
  sign-in or error page, reachable unauthenticated (`web/server.go:534`,
  `web/auth.go:219-228`). A window with no stream keeps every tab's
  result sets for 24 h (`web/hub.go:63,265-276`); cells have no size cap,
  so `max_rows` bounds rows, not bytes. Fix: no buffer on console-backed
  tab rows, the revision alone in the event, skip `/stmt` when the text
  is unchanged and the caret is inside the last range, use the cached
  `s.ver`, drop results at the idle release. Audit, traced.
  (RPU plan, phase 3)
  closed 2026-11-18, `2026-1118-0111-n284-n290-n295-web-small-events-columns-load-errors`, commit `b6f5d49`, all of it but dropping results at the idle release, which is raised as N-335. Done:
- **The asset hash.** `assetVersion` is a `sync.OnceValue` over `hashAssets`, so the 4.7 MB is hashed once per process, not on each sign-in or error page.
- **The statement marker.** The editor skips `/stmt` (`marked`) when the text and the driver are unchanged and the caret is still inside the statement already marked.
- **The console event.** It carries the revision, not the text. `onConsoleSaved` reads the text with a GET only in a window that will take it (the console open there, no unsaved edits), and takes it only if that still holds when the answer lands.
- **The tab row.** A console-backed tab row saves an empty buffer (`tabBody`), so the console's text is sent and stored once. A console that cannot be read at load now logs where the text is.
`/folds` was left alone: Monaco already debounces it and cancels a request the text has moved past. Tests: `TestConsoleSaveBroadcast` (the event holds no text; the GET at its revision does), the `web` suite, and the full web e2e. Its step "tabs survive a reload" now wants the row to name its console with an empty buffer; it failed first because it checked the old copy, and passes now.

- **N-290** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  `Manager.Columns` is the one catalog read still cut at `max_rows`
  (`db/catalog.go:601` uses `RunContext` and ignores `Truncated`). When
  the tables mentioned have more columns than `max_rows`, or it was
  lowered, later tables reach the assistant with some or none of their
  columns. Fix: use `stringRows`. Audit, traced. (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0111-n284-n290-n295-web-small-events-columns-load-errors`, commit `719431f`: `Manager.Columns` reads through `stringRows` on the pool (`DBContext`), which is bounded by `maxSchemaRows` and fails past it rather than answering short, instead of `RunContext`, which cut at `max_rows`. Errors are wrapped with `op=read columns`. `TestColumnsIgnoreMaxRows` (SQLite, max_rows 2, two 3-column tables) fails on the old code with `[[a1 a2] []]` and passes now. `TestLiveColumnsPostgres` and `TestLiveColumnsMySQL` pass on postgres:17 and mysql:8.4.

- **N-283** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Postgres row counts are all-or-nothing (`db/rowcount.go:506-516,
  434-456`). One huge table pushes `PgCountsQuery` past `countBudget`
  (2 min); the result is an empty map with a nil error, cached as
  covering every table for `rowCountTTL`, with no note. The per-table
  path (30 s each, 4 workers) would have counted the rest. Fix: chunk
  the statement, or fall back to per-table on a budget timeout, and say
  so when cut. Audit, traced. (RPU plan, phase 3)
  closed 2026-11-18, `2026-1118-0103-n292-n243-n302-n283-tui-find-live-view-ddl-fuzz-row-counts`, commit `3c62857`: Postgres's one counting statement now runs under its own share of the budget, `pgStatementShare` (half of `countBudget`, 1 min). When that share runs out, or the statement fails for any other reason, the counting falls back to the per-table path with the rest of the budget. There a huge table runs out its own `countTimeout` (30 s) while the other workers count the rest. Before, it waited out the whole 2 min and returned an empty map with a nil error, cached as covering every table. Chunking was not needed once the fallback is bounded. `countTimeout` and `pgStatementShare` are vars so a test can shorten them (`db.CountTimeout()` names the limit). "Say so when cut": the workspace's counts job notes, muted, `row counts: N of M tables left without a number — a count(*) ran past its 30s, or the table cannot be read`, counting only the tables asked for, never views (`uncounted`, `countable`; `TestUncounted`). Live test `TestLiveRowCountsOneSlowTable` on postgres:17: another session holds `ACCESS EXCLUSIVE` on one table, with a 500 ms share and a 1 s count timeout. The other table's 42 rows come back, the locked one has no count, in 1.7 s. With the old path it would have been no counts at all after the whole budget.

- **N-302** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Fuzz targets for the hand-written parsers. The repo has no `func Fuzz`
  at all (1,380 tests), and on 2026-11-10 an ad-hoc fuzz of completion
  found N-250 within minutes. Write native Go fuzz targets with seed
  corpora for: `sqlsplit` Split per dialect (no panic; the pieces'
  spans cover the input; no statement text inside a comment or string),
  the formatter (no panic; formatting twice is a no-op; the formatted
  text lexes to the same code tokens, which would have caught N-262),
  `sqlcomplete.Complete`/`Resolve` at every caret, `designer.Import`
  (including a depth bound, N-259), the explain parsers, and
  `jobs/cron.go`. Run each briefly in CI (`-fuzztime`) and at length by
  hand. Best written alongside N-247 and N-248, whose repro inputs are
  the first corpus entries. (RPU plan, phase 5)
  Updated `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): the first two targets are in, written with the N-247/N-248 fixes as planned. `sqlsplit.FuzzSplit` (every dialect): no panic in Split, Lex, Folds, Verbs, HasKeyword, Format; statements ordered and non-overlapping, each Text the trimmed slice at its offsets, IndexAt mapping a statement back to itself; Lex tokens ordered and in bounds; and no statement's code starting inside a string, quoted name or comment Lex draws (skipped for a buffer with a DELIMITER command, whose delimiter may be any text). `sqlcomplete.FuzzComplete`: Complete, Resolve and Rename at a fuzzed caret on all four drivers, no panic, at most MaxItems. Seeds are the repro inputs of N-238, N-247, N-248, N-249, N-250 and N-306. They found three bugs, fixed in the same commit, with the failing inputs kept in `testdata/fuzz` as seeds: Split trimmed Text with TrimSpace but counted its offset with ` \t\r\n`, so a statement led by `\v`, `\f` or a pasted no-break space lost its last bytes (old; now both by `unicode.IsSpace`, `TestSplitBlanks`); `0$$$;0` was one word to the scan and a number, a `$` and a dollar quote to Lex (N-306's rule looked back one byte, not over the `$` run; hl.js mirrored); and completion panicked in `matchQuality` on an empty column name, from a quoted name left open in a CTE's column list (`WITH A(A.x "`). After the fixes: 17.8M FuzzSplit and 5.4M FuzzComplete executions (5 min each) found nothing. Still to do: the formatter target (its token-preservation property waits on N-262), `designer.Import` (its depth bound is N-259), the explain parsers, `jobs/cron.go`, and a brief `-fuzztime` run in CI (`go test` already runs the seeds and `testdata/fuzz`).
  Updated `2026-1110-1909-rpu-phase-1`, after N-262: `sqlsplit.FuzzFormat`, per dialect — no panic; the output splits into as many statements as the input; and the output holds the input's characters with whitespace, case and `;` aside. Those two are independent of the formatter's own lexer, which a token-for-token comparison through `fmtLex` would not be (it read `<= >` the same on both sides). Inputs Unwrap rewrites, and MySQL ones naming DELIMITER (a statement starting with that word is none, and spaced out it reads as the client's command), are checked for panics only. It found three bugs, fixed in the same commit: a sign glued to a following comment (`- --c` → `---c`, all comment; `tok` now spaces a sign before a comment as before an operator); a dollar quote after a byte past ASCII (`é$$` is one Postgres name, as the formatter read it, but the scanner opened a quote — `dollarTag` now counts such bytes as a name's, hl.js too — and the formatter's number-turned-word `0$$` now runs through `$`); and a statement left with no code once Unicode blanks are trimmed (U+2000 before a `#` comment on MySQL: the scan counted the blank as code, Split now drops it). After them: 11.9M FuzzFormat and 49.6M FuzzSplit executions clean. Still to do: `designer.Import` (N-259's depth cap is in), the explain parsers, `jobs/cron.go`, CI.
  Updated `2026-1116-1423-n279-a-keystroke-costs-what-it-changes`, with N-279: `sqlsplit.FuzzSplitEdit` holds `Splitting.Edit` — the split resumed around an edit — to a fresh split of the edited buffer, for any buffer, edit and dialect. 90 s clean.
  closed 2026-11-18, `2026-1118-0103-n292-n243-n302-n283-tui-find-live-view-ddl-fuzz-row-counts`, commit `fe34747`: the remaining targets. `designer.FuzzImport` covers the four drivers on the shop schema. It wants no panic; a refusal that is an `*ImportError` positioned inside the SQL; and an accepted design whose `Analyze` statement imports again and writes the same statement (TestImportRoundTrip's property, for any SQL that got in, with a fixed `now`). `explain.FuzzParsePostgresJSON`, `FuzzParsePostgresText` (Postgres and bytdb), `FuzzParseMySQLTree` and `FuzzParseTabular` (MySQL's table and SQLite's EQP from one fuzzed TSV) are seeded with every `testdata` fixture. Each runs what reads a plan after its parser (`Finalize`, `Text` at two widths, with insights and colour, `Mermaid`, `Findings`, `JSON`, `ResolveAliases`) under a 10 s `watchdog`. The watchdog panics so the fuzzer keeps a hanging input, since Go's fuzzer has no per-input timeout: a hang shows only as the rate falling to 0/sec. `jobs.FuzzParseCron` runs in America/New_York for its DST gaps and repeats, from 1970–2100. An accepted expression's next four fire times must be later each time, on a whole minute, and each either a wall time the fields match or the instant the clocks jumped over one (`fires`). Each new target ran 60 s clean: designer 3.1M execs, PG JSON 2.4M, PG text 0.6M (90 s, then 120 s under a 1 s watchdog to rule out a slow input behind its 0/sec stretches), MySQL tree 0.28M, tabular 1.25M, cron 0.35M. CI (`test.yml`) gains "Fuzz (brief)" on Linux: every one of the ten targets for 10 s.

- **N-243** · raised `2026-1103-1604-sidebar-sections-views-routines` · value medium
  Check the new sidebar sections on live servers (Docker was down, so
  only the unit tests on the SQL text ran): a view's DDL on Postgres (a
  plain view, a materialized one — `CREATE MATERIALIZED VIEW`, no OR
  REPLACE — and a mixed-case or spaced name quoted by `pgIdent`) and on
  MySQL (`SHOW CREATE VIEW`, column 2; a user without SHOW VIEW gets the
  server's error). Run `db/viewddl_test.go`-style checks under the
  `live_*` recipe, the rewritten web e2e step `pgRoutines` (Routines
  header folded, opened by a click, folded again) and
  `tui.TestLiveRoutinesPanePostgres` with `DBC_LIVE_PG_DSN`.
  closed 2026-11-18, `2026-1118-0103-n292-n243-n302-n283-tui-find-live-view-ddl-fuzz-row-counts`, commit `3183822`: run on postgres:17 and mysql:8.4 in Docker. New `db/live_viewddl_test.go`. `TestLiveViewDDLPostgres` reads a plain view (`CREATE OR REPLACE VIEW dbc_live_v.big_orders AS` then pg_get_viewdef's pretty query), a materialized view (`CREATE MATERIALIZED VIEW …`, no OR REPLACE) and a spaced, mixed-case name (`CREATE OR REPLACE VIEW "DbcLive V"."Big Orders" AS`). Each statement is run again under another name to prove the server takes it, and a missing view says "no such view". `TestLiveViewDDLMySQL` reads SHOW CREATE VIEW's second column (`CREATE ALGORITHM=UNDEFINED DEFINER=… VIEW \`dbc_live_v_big\` AS select …;`). A user granted SELECT on the view without SHOW VIEW gets the server's own `Error 1142 (42000): SHOW VIEW command denied to user …`. Also passing: `tui.TestLiveRoutinesPanePostgres` and `TestLiveNavigatorPostgres` with `DBC_LIVE_PG_DSN`, and the web e2e step "postgres routines" (`DBC_E2E_STEPS='postgres routines'`), which folds, opens and folds the Routines header.

- **N-292** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  The TUI has no find. Editor: no Ctrl+F and no go-to-line
  (`tui/editor.go:651-749`). Grid: no search, filter or jump to row
  (`tui/grid.go:652-700`). Log: no search. Sort has no key, only a
  header click or a menu row (`tui/mouse.go:273`, `tui/menu.go:229`).
  Fix: `/` in the grid and the log reusing the `tableFind` line, with
  n/N; Ctrl+F in the editor; a sort key. Absent by grep 2026-11-10.
  (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0103-n292-n243-n302-n283-tui-find-live-view-ddl-fuzz-row-counts`, commit `af8737f`: one find line (`tui/find.go`) serves the editor, the grid and the log. `/` (grid, log) or `Ctrl+F` (those and the editor) opens it on the pane's last row; the pane gives that row up (`withFind`), so nothing is hidden under it. Typing jumps to the first match from the cursor, case-insensitive: a cell's display text in reading order over the shown columns (`grid.find`), a log line's message (`logPane.find`, the line lit with the selection colour via `mark`, scrolled a third of the way down), or the buffer (`editorFind`, the match selected, so typing replaces it). `Enter`/`↓`/`Ctrl+F` step to the next match and `⇧Enter`/`↑` to the previous one, wrapping with a "wrapped to the top" note; a miss turns the line the error colour and says "no match". `Esc` closes the line and leaves the cursor on the match. `Tab` leaves the line with the find kept, and `n`/`N` then repeat it from the grid or log. In the editor, `:42` goes to line 42 (Ctrl+G is the cats agents' key). Chords the line has no use for pass through (`findLineKey`), so Ctrl+R still runs with it open. `o` in the grid sorts by the cursor's column, the header click's cycle (`sortByCursor`, with a log line). Matching is `indexFold`, a byte scan with no allocation for ASCII, which matters for a large result tested per keystroke. Finds drop on every tab load (`dropFinds` in `load`). F1 and the README's keys table list the new keys; `^F` sits in F1's "Anywhere" group so the dialog's first screen still shows `^J`. Tests: `TestGridFind`, `TestEditorFind` (selection, wrap both ways, typing over the match, `:2`), `TestLogFind` (mark, scroll, Esc), `TestGridSortKey`, `TestFindLinePassesChords`, `TestTabSwitchDropsFinds`, `TestIndexFold`. The `tui` suite and the TUI pty e2e pass. Not done: a hand check in a real terminal, and the editor's search is a forward scan over the buffer (`lastIndexFold` scans from the start for a step back), untimed on a 3.5 MB buffer.

- **N-291** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  A failed query's message is only in the log. The grid keeps the
  previous result and its title, and the status bar says "error after
  12ms — ✦ ask the assistant why" (`workspace/run.go:800-802`); the log
  is hidden under 18 terminal rows (`tui/layout.go:179`) and under `z`
  zoom (`:188`). In a short split pane the user sees stale rows and no
  error text. Fix: an error banner in the results pane, or the error's
  first line in the status bar. Audit, traced; check in `tui/e2e`.
  (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0042-n321-n286-n288-n291-plain-errors-value-text-status-error`, commit `fbc420c`: the status line a failure leaves (`workspace.failedLocked`, both UIs) now carries the error: `error after 12ms: near "SELEC": syntax error (1) — ✦ ask the assistant why`. `statusErr` takes the first line of the error's own text (no serr fields; a Postgres error's DETAIL/CONTEXT lines and a quoted statement after the first newline become ` …`), clipped to 160 runes. The status bar was chosen over a banner in the results pane: the bar is drawn at every size and under `z` zoom, and it needs no new pane state. The `error after` prefix is kept, so the TUI's colouring (`strings.HasPrefix(m.status, "error")`) and the tests that read it still hold. Tests: `workspace.TestStatusErr`; `tui.TestShortTerminalShowsTheError`, a 120×14 frame (the log hidden), where the bottom line holds the error and none of its fields. Unit, workspace, tui and web suites pass. Not run in `tui/e2e` or a real terminal: on an 80-column bar a long error now pushes the `✦ ask the assistant why` hint off the right edge, since the bar clips. That trade (the error over the hint) is deliberate.

- **N-288** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Values lose detail on the way out (`db/manager.go:1098-1120`, feeding
  `export/export.go:337,388,446`). `time.Time` is formatted `RFC3339` in
  both `renderVal` and `rawVal`, so fractional seconds are dropped in the
  grid, CSV and JSON, and a Postgres `date` shows as
  `2026-11-10T00:00:00Z`. `float64` goes through `fmt.Sprint`, so
  `1234567.0` shows as `1.234567e+06`, and pgx widens `float4`, so
  `0.1::real` shows as `0.10000000149011612`. `bytea` becomes a raw-byte
  string: invalid UTF-8 in CSV, U+FFFD in JSON. NULL is the text `NULL`
  in CSV and TSV, the same as the string 'NULL'. A float `NaN` or
  `Infinity` fails `json.MarshalIndent` for the whole `-t json` render
  after the query ran. There is no CSV formula guard and no BOM option.
  Fix: `RFC3339Nano`, date-only for a date column,
  `strconv.FormatFloat(v, 'f', -1, bits)`, hex for bytes that are not
  UTF-8, a typed NULL (empty in CSV), NaN and Inf as null or a string.
  Read here (`renderVal`, `rawVal`); the export paths audit, traced.
  (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0042-n321-n286-n288-n291-plain-errors-value-text-status-error`, commit `965b705`: in `db/cell.go`, each column's database type (`rows.ColumnTypes`, once per set: `columnKinds`, `colKindOf`) now sets how a DATE or a single-precision float reads, and `cellValueAs` writes: a time as `RFC3339Nano` (a whole second reads as before), and a DATE column's midnight as `2026-11-10`; a float through `FloatText`, which gives plain decimal with the shortest round-trip digits between 1e-7 and 1e21 (JavaScript's and encoding/json's rule, so 1e300 is not 300 digits) and an exponent outside that, with `NaN`/`Infinity`/`-Infinity` in Postgres's spelling; a float4 widened by pgx narrowed back to float32, raw too, so JSON writes `0.1` (only when it fits 32 bits exactly). Bytes that are not UTF-8 are `\x…` hex, as psql shows a bytea; UTF-8 bytes (every MySQL text-protocol value) stay text. `export.DelimitedRecord` makes a NULL an empty CSV/TSV field, in the collected writer and the streamed `rowStream` alike; the display text stays `NULL`. JSON writes a non-finite float as its string (`jsonValue`, lone result and envelopes) and leaves `Raw` alone, so the grid and sort still see floats. Real binary: Postgres 17 `1234567.0::float8, 0.1::real, 'NaN', '-Infinity', date, timestamp …12:00:00.25, '\xff00'::bytea, NULL, 'NULL'` gives `1234567,0.1,NaN,-Infinity,2026-11-10,2026-11-10T12:00:00.25Z,\xff00,,NULL` in CSV, and in JSON `0.1`, `"NaN"`, `null`, `"NULL"`; MySQL 8.4 FLOAT 0.1, a DATE with and without `parseTime`, `unhex('ff00')` in a BLOB, NULL; SQLite DATE, REAL 1234567, `x'ff00'`, `1e300` gives `1e+300`. Tests: `TestCellValueText`, `checkFloatText` (round trip and exponent rule over the 2,000 floats of `TestCellValueMatchesSprint`, which still holds every other type to fmt.Sprint), `TestWriteJSONNonFinite` (was `TestWriteJSONRefusesNaN`), `TestDelimitedNull`; `TestWriteMatchesRender`'s reference and web `TestGridCopyRangeAndHidden` take the empty NULL. README "Export formats" says how values are written. The formula guard and BOM option are raised as N-334.

- **N-286** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Headless errors print as raw log lines. `main.go:1116-1120` → `fail` →
  `logger.LogErr` → logrus's text formatter, so `dbc "selec 1"` prints
  `time="…" level=error msg="SQL logic error: near \"selec\": syntax
  error (1)" conn=dsn error="…" fields.msg="query failed" function="main.fail
  -> dbc/db.wrapRunErr" location="dbc/main.go:1117 -> db/manager.go:996"`
  (run 2026-11-10), with newlines escaped. Fix: plain
  `dbc: <message>: <error>` on stderr, the structured line behind a flag
  or env var. An unknown `-c NAME` says "unknown connection" and lists
  none of the configured names (`main.go:697` likewise). A mistyped
  subcommand (`dbc wbe`) is sent to the default connection as SQL: refuse
  a single bare word that is not SQL, and suggest the nearest command.
  (RPU plan, phase 4)
  closed 2026-11-18, `2026-1118-0042-n321-n286-n288-n291-plain-errors-value-text-status-error`, commit `db870f0`: a headless failure is one plain line on stderr, `dbc: <msg>: <wraps>: <error> [k=v …]` (`errline.go` `errLine`): the wrap messages outermost first, then the error's own fields from serr's `UserFields` (the frame `location`/`function` fields dropped, a repeated pair said once, a value with a space or quote Go-quoted), in brackets at the end since an error's text often ends in a parenthesis. `DBC_LOG_ERRORS=1` brings back the logrus line through `logger.LogErr` (`reportErr`, which `fail`, `reportFailed` and the rollback note share). An unknown `-c` is now a usage error (exit 2) from `pickConn`, before anything opens, listing the configured names (`unknownConn`, which `dbc copy`'s check now uses too). A lone bare word that is neither a command nor a one-word statement (`begin`, `commit`, `vacuum`, `analyze`, …) is refused before the config is read, with the nearest command by `config.EditDistance` (`dbc wbe` → `did you mean "dbc web"?`) and the hint that a trailing `;` runs it as SQL. Real binary on a scratch SQLite: `dbc "selec 1"` → `dbc: query failed: SQL logic error: near "selec": syntax error (1) [conn=lite]`; `-k` gives `[conn=lite statement=2/3]`; a copy's duplicate key `[op=insert batch_rows=1 conn=other table=t op=commit from=lite:t to=other:t]`. Tests: `TestErrLine`, `TestCheckBareWord`, `TestUnknownConn`, `TestStructuredErrorsEnv`; `tutorial.lastLine` reads the plain line too (its test extended). README, the dbc skill and the ETL tutorial's sample line updated. Split out to N-287 as listed there: exit codes that tell a connect failure from a statement's.

- **N-321** · raised `2026-1113-1541-n273-unknown-keys-dollar-escape` · value medium
  `web` `TestChatEffort` is flaky (`web/chat_test.go:406`): after
  `/chat/model` switches to "smart", the view and the fake agent are
  sometimes back at "medium" where the test wants the chosen "high" kept.
  Alone it failed 6 of 30 runs, then 1 of 30; it failed the same on a
  clean tree, so it is not N-273's. A red `go test ./...` hides a real
  failure beside it. Likely a race between the model switch re-applying
  the preferred effort (`ai_effort`) and the effort chosen before it. The
  test came in with `34909b9` (ai_effort, 2026-11-12). Raised while
  closing N-273.
  Updated `2026-1116-1525-n281-formatting-costs-what-it-holds`, with N-281: a full
  `-race` run reported a data race in the test fake, under
  `TestChatArchiveNewOpenDelete`. Every chat a test server starts shares
  one `aitest.Fake` (`chatEnv`, `web/chat_test.go:29`), and `aitest.Start`
  overwrites its `out` and `cancel` (`ai/aitest/fake.go:55`) while the
  previous session's `serve` goroutine still reads them (`:123`). A
  restarted chat's predecessor can so write into the new chat's pipe; a
  model switch restarts the chat, so this is a likely cause of the flake.
  Fix: a Fake state per Start that the old goroutine keeps. Not fixed.
  closed 2026-11-17, `2026-1118-0042-n321-n286-n288-n291-plain-errors-value-text-status-error`, commit `2d839c7`: the race was the test's, not the product's. Reproduced at 4 of 40 runs, always `view "medium", agent "high"`: the agent kept the choice, the view was read mid-switch. `assistant.setModel` sends a state as soon as `Chat.SetModel` returns, while the agent's two effort reports (the switch's reset to medium with smart's four levels, then the re-applied high) reach `a.effort` through the event pump, which can lag it; so one state read `{smart, 4 levels, medium}` and the test took it. The page settles on high either way. The test now checks the agent right after the request (settled by then: SetModel re-applies before it returns) and waits for the view to reach `{smart, 4 levels, high}`, logging the last view seen if it never does. 200 runs clean; with `reapplyEffort` removed from `SetModel` it fails (agent at medium, last view medium). Upstream's update above (the fake's shared `out`/`cancel`) was not this flake's cause: `setModel` only calls `SetModel` and never restarts the chat, and the test opens one chat. That race is real and is raised on its own as N-333.

- **N-282** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  A result is held twice and an export about four times.
  `db/manager.go:707-715` builds `Rows` and `Raw` with two to three
  allocations a cell (a MySQL `[]byte` cloned by Scan, then stringed for
  each; strings through `fmt.Sprint`); a headless or `-o` export adds a
  `strings.Builder` (`export/export.go:337`) and a `[]byte(out)` copy
  (`main.go:956`). Nothing at 1,000 rows; it multiplies when `max_rows`
  is raised for an export. Fix: convert once and share the string, with
  strconv fast paths; a streaming row writer for a single-statement
  csv/tsv/JSON-lines export (N-267's `--max-rows` needs it). Same cause
  in the TUI: `export.ToFile` (`tui/modals.go:269`), `renderCopy`
  (`tui/copy.go:112`) and sort with `ToLower` per compare
  (`workspace/view.go:63`) run inside `Update` and freeze it once
  `max_rows` is raised; run them as a `tea.Cmd` with an "exporting…"
  status. Read here (the loop); the rest audit, traced.
  (RPU plan, phase 3)
  Updated `2026-1110-2001-rpu-phase-2-n265-n268`: `--max-rows` landed without the streaming
  writer (N-267). `--max-rows 0` holds the whole result before writing
  it, so this item is now what makes a large export cheap, not what
  makes it possible.
  closed 2026-11-16, `2026-1116-1629-n282-a-result-costs-what-it-holds` (RPU plan, phase 3), commit `02c3aa0`: measured first, HEAD → now. **Fetch loop** (`db/cell.go`, `readSet`): the Scan destination is a `cell`, a `sql.Scanner`, so database/sql hands it the driver's value without the clone it makes for `*any`; it converts once (`cellValue`) and Rows and Raw share the string; strconv for int64/float64/bool/int32/uint64/float32, byte-identical to `fmt.Sprint` (`TestCellValueMatchesSprint`, 2,000 floats by bits and the edges); rows' slices cut from slabs (`rowSlab`, capacity capped per row). `BenchmarkFetch` (`db/fetchcost_test.go`, a fake driver in MySQL's shape — `[]byte` into a reused buffer — and pgx's typed shape), 10,000 rows × 14 columns: MySQL-shaped 19 → 10.5 ms, 740k → 360k allocations (the driver's own boxing is 120k: dbc's part 5.2 → 2.0 a non-NULL cell), 20.8 → 13.5 MB; typed 14 → 8 ms. `TestFetchMatchesOldLoop` holds the new Rows/Raw to the old loop's cell for cell. Budget: `TestFetchCostsWhatItHolds`, at most 2.5 allocations a cell beyond the driver's (2.00 now), same under -race. `rawVal` folded into `cellValue`; `renderVal` (EXPLAIN's rows) calls it. **Streaming**: `db.StreamRows(ctx, sink)` hands a statement's rows to a `RowSink` as read and leaves the Result its columns (`Set` per set with columns or rows, so runMaybe's "it wrote" set never reaches it); a sink error stops a plain read on the server through its stmtcut Point rather than draining it (`sinkStop`). **Export** (`export.Write`, `WriteRun`, `WriteBlock`; `Render*` are those into a strings.Builder): one buffer per write; CSV/TSV/Markdown row by row; JSON a row at a time with one reused map and an Encoder (MarshalIndent's bytes, keys sorted as before); the text table measures then writes, clipping twice with a no-allocation path (`textClip`) instead of holding a clipped copy of every cell; HTML still built whole. Byte-identical to the old renderers over awkward results and a multi-result run (`TestWriteMatchesRender`). `BenchmarkExport`, 100k rows to a file: CSV 39.8 MB → 71 KB allocated, text 67.8 MB → 71 KB (64 → 30 ms), Markdown 49 MB → 71 KB, JSON 164 → 37 MB. `export.File` (`Create`/`Commit`/`Abort`, `WriteFile`): beside the path, fsync, the old file's mode (or 0644), rename; a symlink stays one; `ToFile`, every headless `-o` and `writeOutTo` go through it, so a failed export keeps the old file (`TestWriteFile`). **Headless**: a lone CSV/TSV statement streams (`rowStreams`, `rowStream` in `main.go`) into a 64 KB buffer over stdout or the `-o` twin; JSON, Markdown and text are collected (one set vs several decides JSON's shape, a banner or a width needs every row). Notes follow the document now. A statement failing part way flushes the rows read to stdout and drops the `-o` twin; a render or write failure drops the buffer. Real binary, a 1M-row × 6-column SQLite table, `--max-rows 0`: CSV 1,158 MB → 42 MB RSS (3.6 → 2.6 s; `-o` 45 MB), JSON 1,869 → 704 MB (4.2 → 2.6 s), text 1,398 → 528 MB (2.3 → 1.2 s), each byte-identical to HEAD's output. Tests: `TestRowStreamMatchesCollected` (CSV and TSV, NULLs, quotes, tabs, line breaks, an empty result, a cut one with its note, an UPDATE's count), `TestRowStreamFailures` (children: a statement failing at row 500 keeps the old `-o` file, no `.partial` left, exit 1; a read-only stdout exits 1, write failed). **TUI**: `workspace.SortRows` makes each row's key once (lower-cased text, or a float) and sorts with pdqsort, the row index the last tie-break — the stable sort's order exactly (`TestSortRowsMatchesOld`, 40 random results with ties, NULLs, NaN, short Raw rows, both ways). `BenchmarkSortRows` (`workspace/sortcost_test.go`): 100k rows text 389 → 30 ms, numeric 55 → 18 ms; 1M text 6.1 s → 0.74 s (53M → 1M allocations), numeric 555 → 218 ms. Past `asyncSortRows` (50,000) a grid sorts off the loop: `applySort` leaves a command (`sortCmd`) that Update's tail starts (`gridCmds`; a grid parked first leaves it in `parkedSorts`), the strip says "sorting by … …", and `sortDoneMsg` lands only while its `sortGen` is current (a re-sort or a new result drops it). Copies and file exports take a `piece` (the rows and columns copied, the result immutable) and project, turn, render and write it in a command (`renderCopyCmd`, `exportCmd`); the export opens its file in the dialog, so a bad path still keeps the dialog open. `selFirst` went into `piece.first`. Tests: `TestBigSortRunsOffTheLoop`, `TestBigSortThroughUpdate`, `TestExportRunsAsACommand`. TUI e2e step "a 300,000-row result sorts and exports without freezing the screen (N-282)" (e2e config `max_rows = 300000`): the strip answers the click in 32 ms and the rows move in 115 ms; HEAD answers in 1.185 s and fails the step (labels like `Customer 123 of Region 4`; short half-lower-case labels sorted in 0.1 s even on HEAD, so the first draft of the step passed there). The export writes 300,001 lines in sorted order. Full `./...` -race green. Not done: dbc web's export still renders a string (a render error must be known before the headers; with N-284), a run of several statements holds each result, and HTML is built whole. Raised N-332.

- **N-331** · raised `2026-1116-1525-n281-formatting-costs-what-it-holds` · value low
  The formatter split `$name` parameters. `fmtLex` took only digits after
  a `$` that is not a dollar quote, so SQLite's `$end` was a `$` and an
  END keyword written apart (`$ END`): another token, and in a trigger an
  END that closed the body early (`CreAte trigger Begin 0 $end;0`,
  SQLite: 1 statement in, 2 out). `$1abc` came out `$1 abc`. The
  splitter reads the name as the `$`'s. Found by FuzzFormat while closing
  N-281; HEAD the same.
  closed 2026-11-16, `2026-1116-1525-n281-formatting-costs-what-it-holds`, commit `a82ff06`: a `$` parameter takes the word bytes after it, and `:name` takes a `$` as any word does (`:a$$`). The `$` parameter stops at the next `$`: the splitter refuses a dollar quote there only for what is glued on before, and the formatter may write the token after a space, where `$$` or `$a$` opens one. FuzzFormat found that against two first versions of this fix (`0:A$$;0` and `$$0$$$$;0`, 2 statements in, 1 out); both are seeds (`99d704028ebaf9a7`, `628baf3746e8daba`) beside the trigger (`a7b93633102fc473`). Test: a `TestFormatOperators` case (`$end`, `$1abc`). FuzzFormat then ran 180 s (36 M executions) clean.

- **N-330** · raised `2026-1116-1525-n281-formatting-costs-what-it-holds` · value low
  The formatter turned a comment into code after an exponent with no
  digit. `fmtLex` took the sign after `e`/`E` whether or not a digit
  followed (`sqlsplit/format.go`, the number case), so `1e--note` lexed
  as `1e-` and a `-`, written `1e- -note`: the comment became code, and a
  `;` in it a statement of its own (`select 1e--note; still the comment`
  became `SELECT 1e- - note;` and `still the comment …`). The splitter
  reads `1e` and a comment. Found by FuzzFormat (`0E--;0`: 1 statement
  in, 2 out) while closing N-281; HEAD the same.
  closed 2026-11-16, `2026-1116-1525-n281-formatting-costs-what-it-holds`, commit `e36291f`: the sign is the exponent's only before a digit. Tests: two `TestFormatOperators` cases (the comment kept whole, `;` and all; `2e-3, 4E+5, 6e7` unchanged), seed `6d888e367eca7e4a`. Over N-281's corpus, N-330 and N-331 together change only the outputs of inputs holding a digitless exponent sign or a `$`/`:` parameter, and take the fuzz invariants' violations from 45 to 30; the 30 left are inputs starting with a BOM, which Format strips on purpose.

- **N-329** · raised `2026-1116-1525-n281-formatting-costs-what-it-holds` · value low
  FuzzFormat's "layout only" check read a layout-only change as an edit.
  `squeeze` (`sqlsplit/fuzz_test.go`) took out the blanks and the `;`s
  before lower-casing. In `";#\xd1\n;\xb0"` (MySQL) the formatter drops
  the empty statement's `;` (on purpose), and the two invalid UTF-8
  bytes it and the line break kept apart came together as a valid rune
  (`\xd1\xb0` is Ѱ), which ToLower changed. A red fuzz run on no defect.
  Found by FuzzFormat while closing N-281; HEAD the same.
  closed 2026-11-16, `2026-1116-1525-n281-formatting-costs-what-it-holds`, commit `4c7ae14`: squeeze lower-cases first, while the bytes are where the text has them, so an invalid byte is U+FFFD before anything is moved. The input is seed `5871c2d2f713d20e`.

- **N-281** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  The formatter is O(tokens × nesting depth)
  (`sqlsplit/format.go:987-1004`: `try` lays out the whole subtree at
  every level, with no early exit past column 80). Left-nested
  `((a=0 OR a=1) OR …)`: depth 5,000 (69 KB) 1.4 s, 10,000 (139 KB)
  5.9 s, 20,000 (289 KB) 27 s; 100k bare parens 2 m 43 s. A generated
  query pasted and formatted freezes the editor. Fix: stop the flat
  measurement once it is over the width, or memoise flat widths per
  node. Audit, run. (RPU plan, phase 3)
  closed 2026-11-16, `2026-1116-1525-n281-formatting-costs-what-it-holds` (RPU plan, phase 3), commit `3eb44d3`: measured first. New `BenchmarkFormatDeep` (`sqlsplit/formatcost_test.go`) over generated nestings. HEAD → now: a left-nested OR chain 1,000 deep 58 ms → 1.6 ms, 5,000 deep 1.7 s and 774 MB → 10 ms and 24 MB, 20,000 deep (the item's 27 s) → 44 ms; right-nested 5,000 deep 1.4 s → 10 ms; 10,000 bare parens 1.7 s → 7.4 ms, 100,000 (the item's 2 m 43 s) → 77–93 ms; two-argument calls nested 1,000 deep 47 ms → 4.3 ms. Linear now, about 2 µs a level. How: a flat measurement (`try`) stops as soon as its answer is known (`fmtWriter.done`: past `limit`, the width left on the line, or broken). In flat mode col only grows — `nl` does nothing there, and the one thing that moves col back, a token holding a line break, sets broken — so once past the limit the answer cannot change. `tok` writes nothing once done, and `inline` and `seq` stop walking, so the walk ends with the writing. Also `nl` writes the indent into the buffer from a 64-level run (`fmtIndents`) instead of a `strings.Repeat` per line (calls 1,000 deep: 25.9 → 22.7 MB; appending one indent per level was slower, 10 ms, and was dropped). Output unchanged: every Format and FormatSpan result over 27,633 inputs × 5 dialects × 3 keyword cases (414,510 calls) is byte-identical to HEAD's — the repo's SQL-looking Go string literals, the committed and cached FuzzFormat/FuzzSplit corpora, 20,000 random statements with names sized to land around column 80, and the deep shapes up to 300 deep (a throwaway test, not committed). Tests: `TestFormatCostsWhatItHolds`, a budget in bytes allocated per input byte at 8,000 deep (at most 2,000; now 351 for the OR chains and 723 for bare parens, HEAD about 18,000), which fails on HEAD and counts the same under -race. TUI e2e step "formatting a deeply nested generated query keeps the editor (N-281)": a 20,000-deep OR chain (282 KB) pasted and formatted with Alt+Shift+F in 105 ms; with HEAD's formatter it times out at 15 s. Full `./...` -race green but for `web` (TestChatEffort, N-321, and a race report in TestChatArchiveNewOpenDelete, recorded on N-321); both passed 5 reruns. FuzzFormat, run for this item, turned up three older problems, closed as N-329, N-330 and N-331 in commits of their own.

- **N-280** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Completion builds every doc before filtering
  (`sqlcomplete/complete.go:733-747,842-845`; `scope.go:521,568,623`):
  `ddl()` and `colDoc()` each call `outgoing()`, which scans all Rels and
  allocates a map, for every table or column before `add` checks the
  prefix. Measured: 5,000 tables × 20 columns, 32–34 ms a request even
  for `SELECT col▮` returning 5 items; 2,000 tables, 7–9 ms; up to 183 KB
  of doc text out per keystroke. Fix: match the prefix first, build a doc
  only for the items kept (≤400), and index rels by child once.
  Neighbour: N-106. Audit, run. (RPU plan, phase 3)
  closed 2026-11-16, `2026-1116-1446-n280-completion-costs-what-it-keeps` (RPU plan, phase 3), commit `627e510`: measured first. New `BenchmarkCompleteBig` (`sqlcomplete/cost_test.go`): 5,000 tables × 20 columns, each table with a foreign key to the one before. HEAD → now: `SELECT col▮` (5 items) 31–34 ms → 0.73 ms; `SELECT * FROM ▮` (400 of 5,000) 32 ms → 3.1 ms; `FROM t_012▮` 31 → 1.6 ms; after `JOIN` 33–52 → 3.1 ms; two tables in scope 0.94 → 0.75 ms. Found while measuring: with a reported search path and the tables over three schemas, `bare()` scanned every table of each earlier schema for each table offered (quadratic), 67 ms → 3.5 ms with nothing typed and 65 → 0.73 ms with a prefix; `routineBare` scanned routines the same way. How: the loops over the catalog ask `matches(name)` before building an item (`table`, `columnsOf`, `refColumns`, `joinClauses`, `routineSuggestions`). An item carries a `docSrc` (table, column or routine group) instead of its Doc, and `finish` builds the docs after the sort and the cap, for at most 400 items. `indexRels` collects the foreign keys of just those tables in one pass over Rels. Indexing every child table instead was slower than the old per-column scans when the scope's two tables were all the docs needed (0.93 → 1.11 ms), so the index was narrowed. `ddl`, `colDoc` and `outgoing` take the table's rels instead of the schema. `bare` looks among the tables of the same name (byName); `routineBare` looks up the exact (schema, name) map indexRoutines already built, now kept as `rbyKey`. `add` matches before it builds the seen key, the sort key is written without fmt, the prefix is lower-cased once, and `refColumns` uses the column it iterates instead of `Table.Col` (a scan per column). Output unchanged: every Result (docs, inserts, sort keys) compared byte for byte, HEAD against now, over 218,160 requests — 37 buffers at every caret × 4 drivers × 3 focus schemas × 5 search paths × 4 catalogs, shadowed tables and routines included (a throwaway test, not committed). Tests: `TestDocsOfKeptItems` (foreign keys in a table's DDL, a join clause's doc) and `TestCompleteCostsWhatItKeeps`, the first budget under N-303: allocations on 2,000 tables, at most 4 a table for `SELECT col▮` (HEAD 21.4, now 1.3) and 12 for `SELECT * FROM ▮` (HEAD 23.1, now 7.1). It fails on HEAD and counts the same under -race. FuzzComplete 60 s clean; full `./...` -race green but for TestChatEffort once (N-321, passed 3 reruns); e2e completion steps green. What remains per request is `index()` (byName and bySchema over every table, ~0.7 ms at 5,000), left as it is. Raised N-328.

- **N-279** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Each keystroke costs the whole buffer. `highlight` re-lexes everything
  and allocates a `Style` per rune on each edit
  (`tui/editor.go:961-987`, about 42 MB of allocations on a 3.5 MB
  buffer); `checkpoint` copies the buffer (`:298-302`) and `undoCap` is
  200 snapshots by count, not bytes, with parked `consoleViews` keeping
  theirs; completion calls `Text()`/`Caret()` and a synchronous
  `ws.Complete` per character (`tui/complete.go:85,235,255`). "Cheap at
  scratchpad sizes" stops being true for a pasted multi-MB migration.
  Fix: a per-line lex cache (or highlight the visible rows only), a
  byte-capped undo. Neighbour: N-106. Audit, traced and timed.
  (RPU plan, phase 3)
  closed 2026-11-16, `2026-1116-1423-n279-a-keystroke-costs-what-it-changes` (RPU plan, phase 3), commit `67716dc`: measured first. New `BenchmarkKeyBigBuffer` and `BenchmarkKeyBigBufferNewStep` (`tui/frame_test.go`): a letter typed mid-buffer into a 3.5 MB migration, opening the completion popup, and its 200×50 frame. HEAD → now: 111 ms and 139 MB → 1.7 ms and 9.8 MB; 114 ms and 153 MB → 1.7 ms when the letter begins an undo step. What is left is O(statements) copying at memmove speed (the split's lists, the patched text, the rows' outer slice). Rows were already never changed in place; that is now documented on `editor.lines` and relied on: every cache keeps the rows it was made from (one outer-slice copy per edit version, shared: `snap`) and finds what an edit changed by row identity, falling back to content (`rowsDiff`). Text: patched, the unchanged head and tail copied whole and only the rows between encoded (`editorBuf.patch`). Split: `sqlsplit.Splitting` keeps scan's chunks with the terminator each starts under (`scanFrom` resumes at any chunk start); `Edit` rescans from the chunk before the edit until a chunk start past the edit lines up with an old one under the same terminator, moves the rest by the edit's delta, and slices every `Text` from the new buffer, so no old buffer stays alive (`byteEdit` turns the row diff into the byte range). A whole split of 3.5 MB ~18 ms → `Edit` ~0.6 ms. The terminator is kept as an index into a per-split table (`delimTable`), which fits the chunk's padding: as a string it made every chunk 16 bytes bigger and a whole `Split` 8% slower and 18% bigger (17.7 → 19.1 ms, 21.3 → 25.2 MB); with the index it is back to HEAD's 21.3 MB. `Edit` appends a new terminator to a clipped copy of the table, so two edits of one split cannot write into each other's (`TestSplittingEditsBranch`). Completion: `sqlcomplete.Request.Split` and `workspace.CompleteIn` take the editor's split (stmtWindow re-split the buffer per letter); `complAutoHere` and `complInWord` read the caret's line. Highlight (`tui/highlight.go`): per row, its tokens as rune columns and where the lexer stands at its start (between tokens, or inside one begun n rows up at byte c). An edit drops the rows from the one above it and keeps the rows below as tentative; a frame lexes from there down to its last drawn row only (`sqlsplit.LexRange` resumes at a line start or a token's start, in doubling batches), and a tentative row reached between tokens with the state it was lexed from stands, with the run after it. Styles are looked up as each rune is drawn, so a theme needs no cache key. Undo: a step keeps only the rows it replaced (at, old, n), found when it closes by diffing the snapshot it opened with; capped at 200 steps and 32 MB, the newest kept whatever its size. 200 one-word steps into the 3.5 MB buffer hold under 1 MB (each was a 14 MB copy). Typing right after `SetText` is now a step of its own (it merged into nothing and could not be undone). New TUI e2e step: 60 letters in one burst into a pasted 3.5 MB buffer, 6.2 s on HEAD's binary → 0.1 s (bound 2 s). Tests: `TestEditorCachesFollowEveryEdit` now runs 60 seeds × 300 steps over four dialects, with pieces that open or close a token alone, and adds a highlight oracle (the rows known for certain after random partial lexes, against a whole lex) and an undo oracle (each undo or redo gives back the text recorded when its step opened); stress-run at 3,000 seeds. `TestByteEditDescribesTheEdit`, `TestUndoStepsHoldTheRowsTheyChanged`, `TestUndoByteCapDropsTheOldest`, `TestUndoKeepsANewestStepPastTheCap`, `TestTypingAfterSetTextCanBeUndone`, `TestViewClosesTheOpenStep`; `sqlsplit.TestSplittingEditMatchesSplit` (60 seeds × 300 edits, every dialect, DELIMITER, bodies, BOM), `TestSplittingEditOfAnotherBuffer`, `TestSplittingEditSlicesTheNewBuffer`, `FuzzSplitEdit` (90 s clean). Breaking each rule fails a test: the split's resume one chunk back, terminator check, re-slice and moved tail; the highlight's back-off row, kept entry state, between-tokens-only confirmation and end-of-buffer rule; the patch's moved starts, `byteEdit`'s ends, an in-place Backspace, both caps, View closing the step. Found on the way and fixed before landing: a string left open to the buffer's end left an empty last row "between tokens", so text typed there was lexed as code. Full `./...`, `-race` on tui/workspace/sqlsplit/sqlcomplete/web, TUI e2e green. Raised N-327.

- **N-278** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  The TUI's `View()` redoes buffer-sized work on every message, and
  `MouseModeAllMotion` (`tui/layout.go:273`) makes every pointer cell a
  message. Editor: `Text()` about four times and two full dialect
  `Split`s per frame (`tui/editor.go:846`, `tui/run.go:53-55,247`,
  `tui/layout.go:443`); `offset()` allocates a string per line
  (`tui/editor.go:237-246`). Log: re-wraps all 2,000 lines and formats
  each timestamp (`tui/logpane.go:128-137`). Chat: `layoutRows` re-wraps
  the transcript and re-lexes every code block on each streamed delta
  (`tui/chat.go:1011,1163`). Inspect: `size()` and `draw()` each split
  and wrap the whole value (`tui/modals.go:513-524,539-542`). Each
  `s.Print` is a blocking `p.Send` and one frame, so render time
  throttles scripts; and a background tab's pending queue
  (`tui/tabs.go:228`, replayed whole at `:288-292`) grows without bound
  under a printing script. Fix: cache on `editor.version` (as
  `highlight` does), on (log generation, width) and on (transcript
  length, width); coalesce prints; send a background tab's `ScriptPrint`
  straight to its log and keep only the last `ScriptShow`. Sites audit,
  traced; a 3.5 MB buffer measured at Split 11 ms and Lex 20 ms.
  (RPU plan, phase 3)
  closed 2026-11-16, `2026-1116-1248-n278-frames-cost-what-they-draw` (RPU plan, phase 3), commit `e3ecbc1`: measured first. New `tui/frame_test.go`: a pointer motion and its 200×50 frame, HEAD → now: a 3.5 MB buffer with a full log 96 ms → 0.27 ms; the full log alone 6.7 → 0.26 ms; the assistant open on 60 answers 8.1 → 0.41 ms, a streamed chunk 8.1 → 0.95 ms; the assistant over the 3.5 MB buffer 129 → 0.39 ms (its context chip's `ChatContext` split the buffer too); Inspect on a 1 MB value 40 → 0.35 ms. What is left of a frame is drawing the canvas and `Canvas.String`. Editor: `Text()` is kept per edit version with each line's byte start (`editor.buffer`), so `offset` is a lookup plus the row's head and `posAt` a binary search, neither making a string per line (an offset inside a rune now goes to its end; the old conversion could put the column past the line). `Stmts(d)` keeps the split per version and dialect. `workspace.Editor` gained `Split` (the UI's own split, used by `Pick`, `RunEditor`'s run-all and so `ChatContext`) and `StmtRangeIn`; the title keeps a selection's pick (`selPick`). The highlight is also kept per palette, so a theme from cats recolors the editor at once (it waited for the next keystroke). Log: rows kept per width and extended as lines arrive (`logPane.wrapped`; `trim` drops the oldest lines' rows; `take` folds the holding log in). Chat: each message's rows kept (`laidMsg`: text, width, palette, dialect, the blank before a question, the copy chip), so a streamed chunk lays out only its answer. Inspect: N-325. Prints: `s.Print` lines go to a queue (`tui/prints.go`) that Update drains before any message, so a run's lines are above its "completed". The wake-up is posted from a goroutine: a Send from the script's own would block until after the frame and batch nothing (tried first: 372 ms, about a frame a line). Past 2,000 waiting lines a push sends and waits, which bounds the queue. A background tab's prints go straight to its connection's log; a show right behind another of the same connection replaces it on the pending list, and a nil show is not queued. A script printing 2,000 lines in a real `tea.Program` over a full log (`BenchmarkScriptPrints`): 4.4 s → 6.5 ms; 10,000 lines in the real binary (TUI e2e): 7.2 s → 42 ms. Tests: `TestEditorCachesFollowEveryEdit` (40 seeds × 300 random edits: keys, pastes, undo/redo, `Replace`, `ApplyEdits`, `SetText`, View/Restore; cached text, offsets, `posAt` and `Stmts` against the uncached code), `TestEditorPosAtMidRuneStaysOnTheLine`, `TestEditorHighlightFollowsTheTheme`, `TestLogWrapCacheMatchesAFullWrap`, `TestChatRowsCacheMatchesAFreshLayout`, `TestInspectWrapsOncePerWidth`, `TestScriptPrintsAreBatched`, `TestScriptPrintsBackpressure`, `TestScriptPrintsLandBeforeItsEnd`, `TestBackgroundScriptPrintsSkipThePendingList`, `TestBackgroundScriptShowsKeepTheLast`; breaking each cache's key fails its test. New TUI e2e step "a script printing 10,000 lines finishes in a moment" (bound 3 s). Full `./...`, `-race` on tui/workspace/web, TUI e2e green. The random test found N-326.

- **N-325** · raised `2026-1116-1153-n277-grid-cells-cost-what-they-show` · value low
  The TUI's Inspect dialog re-wraps its whole value on every frame.
  `inspectModal.size` (`tui/modals.go:513`) splits the value and wraps
  every line, and `modalRect` calls it on each draw, each click and each
  wheel step (`tui/mouse.go:125,456`). `draw` (`:526`) then wraps it all
  again. Scenario: Inspect on a large JSON document lags as you scroll it.
  Timed here: about 3.8 ms a frame for a 95 KB pretty-printed value and
  38 ms for 1 MB. Fix: wrap once per body width and keep the lines (and
  the size) on the modal, since the value cannot change while the dialog
  is open. Raised while closing N-277.
  closed 2026-11-16, `2026-1116-1248-n278-frames-cost-what-they-draw`, with N-278 (commit `e3ecbc1`), whose Inspect part it was: the wrapped lines are kept per body width (`linesW`) and the size per screen (`inspectSize`), so a frame, click or wheel step wraps nothing. `BenchmarkFrameInspect`, a 1 MB value: 40 ms → 0.35 ms a frame. Test: `TestInspectWrapsOncePerWidth`.

- **N-326** · raised `2026-1116-1248-n278-frames-cost-what-they-draw` · value medium
  Alt+Left, Ctrl+Left, Alt+B, Ctrl+W, Alt+Backspace or Ctrl+Backspace with
  the caret at the start of a line below a non-empty one ended dbc.
  `editor.wordLeft` (`tui/editor.go:658`) stepped back over the line break
  with `left1`, which lands on the line above at its length, then read the
  rune at that column: one past the line's end. Bubble Tea recovers the
  panic and exits. There since the TUI's first commit (`ecd044b`). Found by
  N-278's random edit test.
  closed 2026-11-16, `2026-1116-1248-n278-frames-cost-what-they-draw`, commit `a5730ac`: the first loop takes a column at the line's end as the newline it is, a non-word, so the step crosses the break to the start of the last word above (trailing blanks skipped like any non-word; an empty line above is a stop of its own), and Ctrl+W / Alt+Backspace delete back to there, joining the lines. Tests: `TestEditorWordLeftCrossesALineBreak` (Alt+Left, Ctrl+Left, Alt+B, Alt+Backspace, Ctrl+W, an empty line above). New TUI e2e step "Alt+Left at a line start steps back over the line break": on HEAD dbc exits and the step times out on a frozen screen.

- **N-277** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Cell cost follows the value's length in both grids. TUI:
  `tui/grid.go:968` calls `truncate(flatten(val))` per visible cell per
  frame; `flatten` builds a `NewReplacer` and copies any value with a
  newline (`:255-260`), `truncate` measures the whole string before
  cutting (`tui/canvas.go:416`), and `valuesWidth` does the same for 500
  rows on arrival (`:236-240`). Web: `web/grid.go:177-186` sends every
  value whole, and `web/static/js/grid.js:398-420` runs `flat()` and
  `esc()` over each visible cell's full string and rebuilds `innerHTML`
  per scroll frame. Scenario: 100 KB JSON or TEXT columns make hover and
  scroll sluggish in the TUI and give about 20 MB pages in the browser.
  Fix: clip to a few hundred bytes before flatten and width, make
  `truncate` exit early, clip cells server-side (about 500 runes plus a
  flag) and fetch the full value for Inspect and copy. Audit, traced.
  (RPU plan, phase 3)
  closed 2026-11-16, `2026-1116-1153-n277-grid-cells-cost-what-they-show` (RPU plan, phase 3), commit `5536adb`: measured first, then built as the item said. New benchmarks (`tui/gridcell_test.go`) over a grid of ~100 KB multi-line documents: one frame went from 217 ms to 0.35 ms, and sizing a 500-row result on arrival from 4.9 s to 1.5 ms (the arrival cost was the larger one, and the item had only suspected it). TUI: `truncate` is one pass that stops at the first grapheme past w (`cutAt`, same results as measuring first). Grid cells go through `cellText`, which reads only the value's head (`cellBytes(w)`, 16 bytes a cell, cut on a rune start by `valueHead`). It finds the cut by counting each grapheme as flatten draws it (`flatWidth`: LF, CR, CRLF and tab are one cell each), then flattens only the part drawn; a cut head always ends in "…". `valuesWidth`/`contentWidth` take the cap their caller clamps to (maxColWidth on arrival, maxUserWidth for a fit) and measure no further (`cellTextWidth`). flatten's Replacer is built once. Web: a page carries a value's first 500 runes (`cellClip`, past the page's 400-character MAX_CH) and lists the cut cells in `resultPage.Cut` as [row in the page, result column]. Uncut cells still point into the result (no copy), and a short row's missing cell is sent blank, as the TUI draws it. `colWidths` counts runes only to cellClip. New `GET …/cell?seq=&sort=&desc=&row=&col=` returns one value whole: 409 on a replaced result, as a copy is, and 400 out of range. grid.js keeps each page as `{cells, cut}` (`pageOf`) and draws a cut cell with a closing "…" (the CSS ellipsis covers the usual case; this one covers a head that happens to fit). `inspect` fetches a cut value whole before it opens. Copy and export were already rendered on the server, from the result. For a 3-row result with documents of 100,000 and 300,000 characters, the first page is now under 8 KB (about 800 KB before, computed from the JSON). Tests, tui: `TestTruncateOnePassMatchesMeasureFirst` (3,000 random strings against the old truncate), `TestCellTextMatchesTheWholeValue` (values of up to ~8,000 pieces of ASCII, CJK, emoji, a flag, a ZWJ family, a combining accent, LF/CRLF/CR/tab; cellText and cellTextWidth equal the whole-value versions at widths up to maxUserWidth), `TestCutAtMoreAlwaysEllipsizes`, `TestCellTextPathologicalHeadStillMarksTheCut`, `TestValueHeadCutsOnARuneStart`, `TestGridLongCellsDrawFlattenedAndCut`. Tests, web: `TestGridPageClipsLongValues`, `TestGridCellIsTheWholeValue`, `TestClipRunes`. New e2e step "long values: heads in the grid, whole in Inspect" (`web/e2e/longcells_test.go`): the first page's decoded size is under 8 KB; a cut cell shows 500 characters and "…"; Inspect shows all 100,000 characters after a `/cell` request; under a descending sort it shows id 3's 300,000, and its y copies them whole; a NULL makes no request. Full `./...` green (TestChatEffort failed once, N-321, and passed on 2 reruns); full e2e green. Raised N-325.

- **N-276** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  A result cut at `max_rows` still streams the whole result.
  `db/manager.go:700-702` breaks out of the fetch loop, then the deferred
  `rows.Close()` (`:684`) drains: pgx's `ResultReader.Close` reads until
  the command concludes, and mysql's `Rows.Close` skips rows to EOF.
  Scenario: `SELECT * FROM events` over 100M rows keeps 1,000 and stays
  "running" while the server ships the rest; `Duration` is taken before
  the drain, so the status shows milliseconds for a run of minutes.
  `limitedRows` (`db/schema.go:589`) has the same shape at 250k rows, and
  so does an early `Reader.Close`/`rollback` (`etl/reader.go:211-240`): a
  50-row pipeline Preview or `rows.limit` over a huge table reads all of
  it, though `copyRows` adds a private cancel for exactly this
  (`etl/copy.go:244-256`). Fix: on truncation cancel a statement-scoped
  child context before Close on Postgres, `KILL QUERY` on MySQL (a
  context cancel there closes the connection); give `Reader` its own
  cancel for Abort and early Close. Also `doneNote`
  (`workspace/run.go:641`) logs "1000 rows" without "truncated". The loop
  read here; the drain is from driver source, not run: measure it on the
  live suites first. Neighbour: N-271. (RPU plan, phase 3)
  Updated `2026-1113-1449-n271-pg-stop-keeps-session`: N-271 landed, so
  on Postgres a canceled statement now keeps its connection (a cancel
  request, `db.pgCancelHandler`): the child-context cancel on truncation
  costs the session nothing there, pool or pinned.
  closed 2026-11-13, `2026-1113-1804-n276-cut-reads-stop-on-server` (RPU plan, phase 3), commit `8cab8a1`: measured first, then built close to the item's fix. Live, before the change: 1,000 rows of a 3M-row `SELECT` took 1.85 s on Postgres 17 and 3.4 s on MySQL 8.4, pool and session alike; 10M rows took 6.5 s and 10.8 s. `Duration` already included the drain (`stamp` runs after the rows close), so that part of the item was stale. New package `stmtcut` holds a per-statement `Point`, carried in the statement's own context (`Watch`). The driver side fills it in. db's pgx tracer (`pgTagTracer.TraceQueryStart`) calls `SetCancels` with whether the statement started inside a transaction. db's MySQL connector (`mysqlKillConn.QueryContext`/`PrepareContext`) calls `SetKill`, a `KILL QUERY <id>` sent over a fresh connection (`mysqlKillConnector.killQuery`; `kill` now shares `send`). A plain context cancel could not work on MySQL: go-sql-driver stops watching the context as soon as `Rows.Close` begins, and before that a cancel closes the connection. `Point.Close(rows, keepTx)` waits `Grace` (100 ms) before stopping. A rest that arrives within it is read as before, because a stop costs a second connection and, on Postgres, pgx's 100 ms hold. Close then waits for the stop to finish, so a KILL in flight cannot land on the next statement. `run` gives a `Point` to plain reads only (`isRead`). `readSets` closes a set cut at max_rows through it and skips the further sets and `rows.Err`, but still returns the caller's own cancel. `keepTx` keeps a Postgres read inside the user's transaction reading to the end, because a cancel would abort the transaction. `limitedRows` cuts at its bound the same way. `etl.Reader` runs only its query under a `Point` (the transaction and pins keep the caller's context, so the stop is followed by a ROLLBACK on a live connection, not a discarded one). It marks Postgres cancelable itself. An early `Close` stops a `plainRead` (lexical: read verb, no writing CTE, no INTO) and commits only if the rest had already arrived; a query that writes is read to the end and committed, as before. `rollback`/`Abort` and a failed read always stop. `copyRows`'s own immediate cancel stays. `doneNote` says `1000 rows (truncated at max_rows)`. Found live: Postgres does not act on a cancel while it sends a `DELETE … RETURNING`'s rows, because it has run the delete to the end first. A cancel during a plain read's send does stop it. On MySQL 8.4, a `KILL QUERY` that reaches an idle connection does not stop its next statement. Tests: `db/live_cut_test.go`: `TestLiveCut` (pool, and a session that keeps its id and SET; nothing left running), `TestLiveCutInTransaction` (Grace 0; the transaction keeps its insert until ROLLBACK), `TestLiveCutOnlyPlainReads` (`set_config` per row / `@n := @n + 1` read to the end; a `DELETE … RETURNING` deletes all), `TestLiveCutMySQLLateKill`, `TestLiveCutCatalogRead`. `etl/live_cut_test.go`: `TestLiveReaderCut` (Close, held Close and Abort on dbc's pools, both engines), `TestLiveReaderCutKeepsAWrite`, `TestLiveReaderCutLeavesNoTransaction` (same backend after the stop, the pinned `extra_float_digits` gone). Unit: `stmtcut` (fake driver: no stop within Grace; a stop after it that Close waits for; the cancel is the statement's own; the stopper table), `etl` `TestPlainRead`, `workspace` `TestDoneNoteSaysTruncated`. Each guard was disabled in turn, and each time a test failed: no stop (6.5–10.8 s), keepTx ignored (25P02), writes and stateful reads cut (setting empty, `@n` 3197), the Reader's stop or its plain check removed. The cut reads now return in ~0.2 s (the Reader's on MySQL in ~0.1 s). README: the `max_rows` paragraph (the cut, the two cases still read to the end) and the Reader section (early Close/Abort stop the query). `sdb/sdbapi/api.json` regenerated (the Reader.Close doc). Raised N-324.

- **N-275** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Completion requests can fill the browser's six connections.
  `web/complete.go:62-69` blocks each `/complete` on the schema load in
  flight (30 s a read, `workspace/complete.go:91`);
  `web/static/js/editor.js:640-653` never aborts a superseded request and
  `dbc.api` (`web/static/js/core.js:43`) has no timeout. On a slow
  catalog (N-106's database) five pending completions plus the event
  stream leave Run, Ctrl+K and saves queued for a minute or more. Fix:
  answer at once with vocabulary and `incomplete: true` while loading, or
  abort superseded requests with an `AbortController`. Audit, traced.
  (RPU plan, phase 2)
  closed 2026-11-13, `2026-1113-1657-n274-n275-api-origin-completion-aborts` (RPU plan, phase 2), commit `e0b90cf`: both halves of the fix. Server: `Workspace.Complete`'s not-ready answer is now the dialect's vocabulary marked `Incomplete` (it was empty; the TUI ignores it and waits for its load as before). `handleComplete` starts the read on a `goSafe` goroutine (`awaitLoad`) and waits at most `completeWait` (500 ms: a quick catalog still answers in full on the first ask). After that it answers with the vocabulary marked incomplete, so Monaco asks again on the next keystroke, and the read carries on into the cache. New `Workspace.CompletionErr` puts a failed read's error on every answer while the failure is remembered, because a read that fails after the answer would otherwise never reach the page (`noteOnce` logs it once). The pipeline fields' `conn-complete` does the same through new `ConnCompletions.Ask` (Complete without a read) and `Load`, with `load`'s checks moved into `peekLocked`. `conn-tables` still waits for a whole read: it is one request per connection, kept 30 s by the page. Page: `dbc.api` takes an optional AbortSignal (still no timeout of its own, since a run, explain or dump may take minutes), and the completion provider ties Monaco's cancellation token to it. Found in Chrome: Ctrl+Space replacing a held ask cancels it, and so does Escape on a "Loading…" list. Escape right after an auto-triggered ask cancels nothing, because Monaco's Escape needs a visible list, and typing while an ask is held asks nothing new, because Monaco filters the answer when it arrives. Tests: `web` `TestCompleteDoesNotWaitOutASlowRead`, `TestCompleteWaitsForAQuickRead`, `TestConnCompleteDoesNotWaitOutASlowRead` (the reads held by swapping `loadCompletions`/`loadConnCompletions`; with the wait unbounded the first one times out); `workspace` `TestCompletionNotReadyIsVocabulary`, `TestCompletionErr`, `TestConnCompletionsAsk`. New e2e step "a stale completion request is aborted" (`web/e2e/complabort_test.go`): `/complete` is held in the page for 30 s; `c.` then Ctrl+Space aborts the first ask, and Escape the second; it fails with the signal removed. Full `./...` green, and the full e2e suite green in 2 of 3 runs. The other run failed once in "share a result with the assistant" (a 20 s wait, message not captured); that step passed 4 of 4 runs alone, and its only completion request is the warm-up ask its connect sends. README (Completion) says a slow read offers the dialect's words until it lands. Raised N-323.

- **N-274** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  dbc web checks Origin on non-GET requests only (`web/auth.go:116`), and
  SameSite does not tell ports apart, so a page on another
  `127.0.0.1` port can send credentialed GETs. The one id-less GET with a
  side effect that was found is `/api/v1/conn-tables?conn=`
  (`web/complete.go:127`), which dials the named connection; the response
  stays opaque to the caller. Fix inside the existing checks: on `/api/*`
  refuse a present `Origin` or `Sec-Fetch-Site` that is not same-origin
  for GET as well. No new auth machinery. Read here.
  (RPU plan, phase 2)
  closed 2026-11-13, `2026-1113-1657-n274-n275-api-origin-completion-aborts` (RPU plan, phase 2), commit `4ac63f0`: built as the item said. `guard`'s Origin line is now `sameOrigin(method, path, Origin, Sec-Fetch-Site, Host)` (`web/auth.go`): every non-GET/HEAD as before, plus every `/api/` request whatever its method, must have an Origin that is this server (when present; `null` is refused) and a Sec-Fetch-Site of `same-origin` or `none` (when present). `none` is a navigation only the user starts (typed, reloaded, bookmarked), so a reopened plan tab or export URL still works; absent is curl, scripts and browsers too old to send it. Pages and assets stay unchecked on GET: a link from elsewhere may open dbc, and frame-ancestors already keeps it out of frames. Both headers are needed: a no-cors GET (`<img>`, `<script>`, `fetch` with `mode: "no-cors"`) carries no Origin, and an older browser no Sec-Fetch-Site; a script cannot set either. Sec-Fetch-Site also applies to non-GET now, which changes nothing for a browser (it always sends Origin there). Tests: `web` `TestCrossSiteAPIGetIs403` (with the session cookie: other-port/other-site/`null` Origin, `same-site`/`cross-site` fetch site, HEAD, the event stream, a POST with only a cross-site fetch site → 403; same-origin, `none`, neither header, and a page or asset from elsewhere → 200) and `TestSameOriginTable`; both fail with the old GET exemption put back. Browser: new e2e step "a page on another port is refused" (`web/e2e/crossport_test.go`): a page from an httptest server on another 127.0.0.1 port makes an `<img>`, a no-cors fetch and a cors fetch to conn-tables, read off CDP — Chrome sends the session cookie with `Sec-Fetch-Site: same-site` (Origin only on the cors one), dbc answers 403 to all three, and the workbench's own request is 200. With the old guard put back the step fails with 200s, so it confirms the premise in a real browser. Full `./...` and the full e2e suite green. README (dbc web, Access) says other pages are refused.

- **N-273** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Unknown TOML keys are ignored. `config/config.go:374` and
  `config/saved.go:138` discard the decoder's metadata; nothing calls
  `Undecoded`. Scenario: `ssl = "verify-full"` or `tls_mode = …` in place
  of `tls` connects without verification, while a bad `tls` value fails
  the load on purpose; `max_row = 50000` is ignored too. Fix: turn
  `md.Undecoded()` into warnings, and into errors for keys under
  `[[connection]]`. Same file: a literal `$` in a password cannot be
  written (`config/config.go:779-801`, `os.Expand`; `db/dsn.go:144`
  leaves the form's `$` as typed), so `S3cr$t9` loses `$t9` to an "unset
  env var" warning and authentication fails; make `$$` a literal `$` and
  say so in the warning. Read here (the discarded metadata); the `$` path
  audit, traced. (RPU plan, phase 2)
  closed 2026-11-13, `2026-1113-1541-n273-unknown-keys-dollar-escape` (RPU plan, phase 2), commit `df16005`: built as the item said, with a skip in place of an error for `connections.toml`. New `config/strict.go`: `strayKeys(md)` walks `md.Keys()` in document order, counting `[[connection]]` headers, so each undecoded key is placed at the top level or in its entry (Undecoded alone has no entry index: every entry's key is `connection.ssl`); a key under one already listed (`[ai]`'s own keys, `sub.x`) is left out; an inline `connection = [{…}]` has one header for all, so its entry is unnamed. `config.toml`: a top-level stray is a warning ("unknown key max_row (did you mean max_rows?) is ignored"); any inside a `[[connection]]` fails the load, all named in one error with the list of a connection's keys (`demo = true` included: `Demo` is `toml:"-"`). `added` is accepted there and ignored, since savedDoc promises an entry copies across and every saved one has it. `connections.toml`: an entry with a stray key is skipped with a warning (MergeSaved's reasoning for a bad tls), a top-level one warns, `migrations` counts as stray there (SavedConn has no such field), and `SavedStore.edit` refuses to rewrite while any stray key is in the file: the encoder would drop it and the skipped entry would come back without it (so LoadSaved's plain-DSN encrypt rewrite is refused too, with a warning). Suggestions: key lists from the struct tags (`tomlKeys` by reflection), optimal-string-alignment distance (at most 1 edit for keys of up to 4 chars, else 2: "ssl" is 2 from "dsn"), and `keyAliases` for libpq/MySQL TLS names (`ssl`, `sslmode`, `tls_mode`, `sslrootcert`, … → `tls*`). `$`: new `config/envref.go` `expandEnv` is os.Expand with `$$` → `$` (os.Expand reads `$$` as the shell's PID variable, which only ever expanded to ""), used by ExpandDSN (a `$$` is DSN text in the marked pass, so fillRefs leaves it alone), ExpandTLS and resolvePath; `unsetWarning` adds "write $$ for a literal $". The form keeps `$` as typed (a `$VAR` there is a reference by design); its hints and password placeholders (web, TUI) say "$$ for a literal $", and Test/Save show the warning. `db.IsEnvRef("$${X}")` is false, so such a password stays withheld. Tests: `config/strict_test.go`, `config/envref_test.go` (each DSN shape read back by pgconn / go-sql-driver), `db` `TestBuildDSNLiteralDollar`, round-trip and IsEnvRef cases; full `./...` green (no live DSNs: nothing here touches a server). Real binary: `ssl = "verify-full"` fails the load naming `connection "prod": ssl (did you mean tls?)`; `max_row` warns and runs; a sqlite `dsn = "file:${DIR}/a$$b.db"` made `a$b.db`; a saved entry with `sslmode` is skipped, and `-c` on it says unknown connection after the warning. README (Configure connections, saved connections, the form), `dbc.example.toml`, the saved file's header, the dbc skill. Raised N-321, N-322.

- **N-272** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  `Session.stateful` misses state a "read" sets
  (`db/manager.go:554-565,811`): `SELECT set_config(…, false)`,
  `SELECT pg_advisory_lock()`, MySQL `SELECT GET_LOCK()` and `@v := …`,
  SQLite `PRAGMA foreign_keys = ON` (`pragma` is in `queryVerbs`). After
  an idle cut `ready()` returns `ErrBadConn`, `Classify` gives FaultRetry,
  and the statement reruns on a fresh session without the state, which is
  the case `ErrSessionLost` exists to stop. `SELECT … INTO newtable` is
  classed as a read too, so no recount; and EXPLAIN ANALYZE of such a
  "read" may run outside the rollback wrapper on Postgres
  (`workspace/explain.go:77-87`, suspected). Fix: treat a SELECT that
  calls a known state-setting function, and any PRAGMA with `=`, as
  stateful; always wrap an analyze on Postgres. Classification audit,
  traced; how often it bites is unknown. (RPU plan, phase 2)
  closed 2026-11-13, `2026-1113-1510-n272-reads-that-leave-state` (RPU plan, phase 2), commit `18d775e`: built as the item said, plus EXPLAIN ANALYZE typed into a run. New `db/effect.go`: `effectOf(stmt, dialect)` → `effectNone` / `effectSession` / `effectAny`; `isRead` is `effectOf == effectNone`, so `Session.Run` marks stateful on anything else. A read verb is not plain when: it calls a `sessionFuncs` function anywhere in the statement (`set_config`, `setseed`, `pg_advisory_lock[_shared]`, `pg_try_advisory_lock[_shared]`, `dblink_connect[_u]`, `get_lock`; schema-qualified calls count; xact locks, unlocks and `nextval` left out on purpose — see the comment); MySQL only, a `:=` (Postgres uses it for named arguments); `INTO` in the main statement of a SELECT/VALUES/TABLE (`effectAny`: a Postgres table, a MySQL variable or OUTFILE; `DESCRIBE INSERT INTO …` stays a read); a PRAGMA with `=`, or `name(value)` for any pragma but the read-with-argument ones (`table_info`, `index_list`, `integrity_check`, …); an `EXPLAIN ANALYZE` (Strip from the verb, so a MySQL `#` comment is behind) is its inner statement's effect, a bare EXPLAIN plain. Lexical helpers in `sqlsplit/calls.go`: `Dialect.Calls` (names called, last part of a qualified name) and `Dialect.HasOp`, skipping comments/strings/quoted names/dollar bodies per dialect. `ChangesRows` recounts on `effectAny` only, so `SELECT … INTO` and an analyzed DELETE recount while `SELECT set_config(…)` does not. `IsRead` takes the connection's dialect now (one caller, `workspace.analyzeWarning`). Explain: every Postgres analyze runs inside `rolledBack` (BEGIN…ROLLBACK, or the savepoint in an open tx) — a SELECT can write through a function it calls — with the rollback note only for non-reads; a stopped read in the user's transaction now leaves it usable rather than aborted. An analyze of an `effectSession` statement on Postgres marks the session stateful (a session advisory lock outlives the rollback; checked live in pg_locks). MySQL/SQLite/bytdb refuse to analyze anything but a plain read, with "not analyzed: that would run a statement that leaves a lock or a setting on the session …" for `effectSession`. Tests: `sqlsplit/calls_test.go`, `db/effect_test.go` (`TestEffectOf`, `TestSessionStatefulPragma`), `TestChangesRows` cases; live `workspace` `TestLiveWorkspaceSessionLostToRead` (3 reads per engine → ErrSessionLost after a kill; all six fail on the old classifier, stateful false), `db` `TestLiveExplainPostgresReadThatWrites` (old code kept a function's 100-row UPDATE), a read case in `TestLiveExplainPostgresStopWrite` (old: ErrTxAborted, status E), GET_LOCK refused in `TestLiveExplainMySQL`. Full `./...` with both live DSNs green; db, workspace, sqlsplit under -race. Real binary: `dbc explain -a "SELECT f()"` on postgres:17 with f an UPDATE of 50 rows analyzed it and changed none. README: session lost, the analyze table, stopped analyze. Raised N-320.

- **N-271** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Stop on Postgres always destroys the pinned session. `openPool`
  (`db/manager.go:364-377`) leaves pgx's default
  `DeadlineContextWatcherHandler`, which closes the connection on cancel.
  Scenario: `BEGIN; UPDATE …;` then Stop on a slow SELECT loses the
  transaction, the SETs and the temp tables.
  `workspace/live_test.go:407` pins this as what both drivers do, but on
  Postgres it is a configuration choice: set
  `pcfg.BuildContextWatcherHandler` to pgx's
  `CancelRequestContextWatcherHandler` and the session survives, as in
  psql. Related (`db/explain.go:215-224`): Stop during EXPLAIN ANALYZE of
  a write finds the connection closed, the undo `ROLLBACK` returns
  `ErrBadConn`, `rolledBack` drops the cancel error, and the run lands as
  a failure with "may not have been undone" and session lost, though the
  server rolled back on disconnect. If the first error is a cancel and the
  session is dead, return the cancel. Audit, traced in pgx v5.10.0's
  source; run the live suites. (RPU plan, phase 2)
  closed 2026-11-13, `2026-1113-1449-n271-pg-stop-keeps-session` (RPU plan, phase 2), commit `56c0b27`: built as the item said. `openPool` sets `pcfg.BuildContextWatcherHandler = pgCancelHandler` (`db/manager.go`): pgx's `CancelRequestContextWatcherHandler` with `DeadlineDelay: pgCancelGrace` (2 s; a var so tests can force 0). The delay matters: with the default 0 the socket times out at once and pgconn closes the connection (sending a cancel request on its way out — why the old live tests saw the server stop). Now a Stop sends the cancel request first, the server ends the statement with 57014 and the connection carries on; if nothing lands within the grace (a pooler that drops cancel requests), the old close is the fallback. Applies to every Postgres pool (sessions, catalog, row counts, scripts, ETL). Inside a transaction Postgres aborts it: checked live, its work is undone and its locks freed at the error, only the block stays open until ROLLBACK (the item's "loses the transaction" stays true; the SETs, temp tables and the session do not go). `Session.guard` → `markAborted` wraps such a stop as `ErrTxAborted` (pg status 'E', connection alive), and `failedLocked` adds the note "the open transaction was aborted with it — every statement fails until ROLLBACK; SET values and temp tables are kept". Explain (`rolledBack`): an undo that fails on a dead connection now returns f's error (the stop) instead of "the analyzed write may not have been undone", since the server rolls back an open transaction when its connection ends; stateful is set only in the savepoint case (the user's transaction went too → session lost). With the new handler the normal case never gets there: the savepoint/ROLLBACK runs after the cancel and the user's transaction is intact. MySQL unchanged (the driver closes its socket; KILL as before). Tests: `workspace/live_test.go` `TestLiveWorkspaceCancel` rewritten per engine (stateless / after a SET / in a transaction): Postgres keeps the connection (same backend pid), the SET survives, the tx case gets `ErrTxAborted` + note, 25P02 until ROLLBACK, row lock free; MySQL loses a stateful session as before. All three Postgres cases fail with the old handler. `db/live_explain_test.go` `TestLiveExplainPostgresStopWrite` (cancel lands / grace 0, no tx / user tx); the grace-0 cases fail on the old explain.go ("driver: bad connection"). `workspace_test.go` `TestStopNotesSayWhatTheSessionKept`. Real binary: `dbc web` over its API on postgres:17 — SET, BEGIN, UPDATE, `SELECT pg_sleep(60)`, Stop: "query stopped after 1.694s" and the aborted-transaction note; the next SELECT got 25P02; after ROLLBACK, `SHOW application_name` still read the SET's value. README: "Stopping a long query".

- **N-270** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Migrations take no runner lock (`migrate/run.go:262-315`; no advisory
  lock or `GET_LOCK` anywhere in `migrate/`). Two deploys both read
  `applied` and both run a data migration; the version table has no
  unique key. On MySQL the dialect (`run.go:51`) is not `noTx`, so
  `runOne` (`:445-462`) "rolls back" DDL that MySQL committed as it ran:
  re-running `up` fails on statement 1 and the error never says "partly
  applied". Fix: `pg_advisory_lock` / `GET_LOCK` / `BEGIN IMMEDIATE`
  around a run; on MySQL report statement k of n as applied. Read here
  (no lock); the MySQL path audit, traced. (RPU plan, phase 2)
  closed 2026-11-13, `2026-1113-1433-n270-migrate-run-lock` (RPU plan, phase 2), commit `1d691f3`: every writing command (`up`, `up-by-one`, `up-to`, `down`, `down-to`, `redo` — redo under one lock for both halves) runs on one held `*sql.Conn` under a lock for the database (`migrate/lock.go`, `Migrator.locked`); `status` and `version` take none. Postgres: `pg_try_advisory_lock` with goose's key (5887940537704921958, the CRC-64/ECMA of "goose"), so goose's session locker and dbc exclude each other. It is polled every second, not waited on in `pg_advisory_lock`: a blocked waiter holds a snapshot, and a `CREATE INDEX CONCURRENTLY` in the holder's run waits on it — reproduced, swapping in the blocking wait gave `deadlock detected (40P01)`. MySQL: `GET_LOCK(LEFT(CONCAT('goose_db_version:', DATABASE()), 64), 0)`, polled likewise (lock names are server-wide). The first miss logs the holder ("waiting for the migration lock: another run holds it (pid 164)"; MySQL: connection id). The release runs on a fresh context; a failed release discards the connection rather than pooling it. SQLite (no lock outlives a transaction): each transactional migration is `BEGIN IMMEDIATE` on the held connection, re-reads its version row (`stillToDo`) and skips with `SKIP … (another run applied it)`; a `NO TRANSACTION` one re-reads just before running, unlocked. bytdb needs nothing (its file is flock'd while open). `ensureTable` tolerates a CREATE that lost a race (re-probes). MySQL partly applied (`migrate/commit.go`): checked on 8.4 first — a DDL commits what came before it even when it fails at execution, and afterwards the session is in autocommit so every later statement commits too; a syntax error (1064/1149) or `CREATE/DROP TEMPORARY` commits nothing. `keptAfterFailure` applies that rule (lexical verbs via `sqlsplit.MySQL.Verbs`), and the error gets a `partly_applied` field plus a plain `PARTIAL` log line: "statements 1-2 of 3 stay applied (MySQL commits DDL as it runs, so the rollback could not undo them); the version table still lists the migration as pending, so undo or finish them by hand before migrating up again". A failing `NO TRANSACTION` migration reports the same on any engine. No unique key was added to the version table: goose's log-shaped history keeps several rows per version. Tests: `migrate/lock_test.go` (stale SQLite runner skips up and down; 8 concurrent SQLite runners, fresh and with the table already there — both fail on the old code; a failed `BEGIN IMMEDIATE` frees the lock; a fake session lock for wait/log/release, cancel, and discard on a failed release; the MySQL verb rule and `keptAfterFailure`; the NO TRANSACTION note), `migrate/live_test.go` (opt-in, `DBC_LIVE_PG_DSN`/`DBC_LIVE_MYSQL_DSN`: 6 concurrent runners per engine, a lock held by hand from another session, CIC while a second run waits, partly applied checked against what stayed). `go test -race -count=3 ./migrate` with both DSNs green. Real binary: two `dbc migrate up` 0.3 s apart on Postgres, one waited naming the other's pid, the seed row and each version row landed once; a failing MySQL migration printed the PARTIAL line and `status` showed it pending with its table kept. README: Migrations.

- **N-269** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  Overlap rules are per process. `holdLocked` (`jobs/engine.go:471`) and
  `jobLast` (`jobs/job.go:103`) are in memory, and only scheduled fires
  are claimed across processes (`jobs/scheduler.go:353`), while the README
  says the rule "holds everywhere". Scenario: OS cron running
  `dbc job run X` every 5 minutes with a 7-minute run, or cron beside dbc
  web, gives two loads into one table. Fix: consult the live on-disk
  records (heartbeat and PID are already there) or take an `O_EXCL` lock
  per name. Audit, traced. (RPU plan, phase 2)
  Updated `2026-1110-2001-rpu-phase-2-n265-n268`: started, no code yet. Plan, from reading the
  code: hold an OS file lock per name in `runs_dir/.held`
  (`btypedb.AcquireLock`, as `userdata.lockFile` uses it: flock on Unix,
  a share mode on Windows, dropped by the OS when the holder dies, so no
  staleness rule is needed), `pipeline-<name>` and `job-<name>`. Take it
  after the in-process check (`holdLocked`; for a job only when
  `jobLast` has no run of it), since this process's own run would make a
  second flock fail as "another process". Keep the closers in a map
  under `e.mu`, and release them where `finish` and `release` drop
  `pipes` and `jobLast`. Overlap `skip`: refuse, naming the holder's PID
  (the lock error's `holder_pid` field). Overlap `queue`: the run starts
  queued, and `executeJob` polls the lock before its walk. That is also
  the path for an in-process queued run once its predecessor lets go.
  Previews and an engine with no `RunsDir` take no file locks. Keep the
  `.fires` claims as they are; never unlink the lock files (flock and
  unlink race).
  closed 2026-11-13 (RPU plan, phase 2): built as planned, plus a queue lock. `jobs/held.go`: each in-memory hold is mirrored by an OS lock in `runs_dir/.held` (`btypedb.AcquireLock`), `pipeline-<name>`, `job-<name>` and `queue-<name>` (the prefixes differ in their first letter, so no name of one kind can spell another's). `holdFileLocked` runs under `e.mu`, after the in-process check: `StartPipeline` and `runStep` after `holdLocked`, `StartJob` when `jobLast` has no run of the job. The closers live in `Engine.held`, dropped by `release` and by `finish` (`dropRunFilesLocked`; an abandoned run lets go too, as N-268 chose for `pipes`). Skip: refused, the message naming the holder's PID (the lock error's `holder_pid`) and, when a live record says so, its run (`BusyRun`) and for a pipeline the job step running it: "nap is already running as step n of job napjob in another process (pid 9115, run …) — one run of a pipeline at a time". Queue: a queued run, whether it waits behind a run here or in another process, holds `queue-<name>`, so "one waits at most" holds across processes too (otherwise a cron firing every 5 minutes beside a 20-minute run piles up a waiter per fire). `executeJob` → `waitTurn`: waits for the run here (`done`), then polls `job-<name>` every `heldPoll` (1 s); once taken it drops the queue lock and turns running, both under `e.mu`. A lock that cannot be made (read-only runs dir) does not refuse the run; a Notice says only this process's runs are kept apart. A holder in the same process (a `script.run` node's private engine) reads "elsewhere in this process". Lock files are never removed; `.fires` claims kept (they decide which dbc web fires 02:00, which a lock cannot under `queue`). Tests: `jobs/held_test.go`, two or three engines over one runs dir standing for processes (a flock is per open file): `TestPipelineHeldAcrossEngines`, `TestJobOverlapAcrossEngines`, `TestHeldByAHolderWithNoRecord` (a lock taken directly, a waiter canceled, a waiter released). `go test ./jobs -race -count=3`, and `.`, `web`, `tui`, `sdb`, `script` green. Real binary (scratch config, a 4 s and a 30 s `go.action` pipeline): two `dbc job run napjob` 1.5 s apart, the second refused (exit 1) naming the first's PID and run; `dbc pipeline run nap` refused naming step n of napjob; under `queue` a second run waited (its log naming the first), a third was refused naming the waiter, and `kill -9` of the first let the waiter start within a poll. README: the overlap bullet under Jobs, and the crontab paragraph under Jobs headless. Raised N-319.

- **N-289** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Row-returning statements outside `queryVerbs` run as Exec and lose
  their rows (`db/manager.go:528-531,611-617,660`): `CALL`, `FETCH`,
  `EXECUTE`, MySQL `CHECK`/`ANALYZE`/`OPTIMIZE TABLE`. MySQL
  `CALL monthly_report()` (a procedure that SELECTs) shows "0 affected",
  as does Postgres `FETCH 10 FROM cur`, though completion offers `CALL`.
  `NextResultSet` is never used, so a procedure's further results cannot
  show. Fix: for a verb that is neither clearly a read nor a write, run
  as Query and fall back to affected when `Columns()` is empty. Read
  here. (RPU plan, phase 4)
  closed 2026-11-12, `2026-1112-1634-n289-rows-by-result` (RPU plan, phase 4), commit `9179296`: a statement is now one of three kinds (`db/stmtkind.go`, `kindOf`). The verb settles what it can: `queryVerbs` and a write with RETURNING are a Query, `execVerbs` (the writes, DDL, transaction, session and admin statements) an Exec. Everything else, on Postgres and MySQL only, is a `kindMaybe`: run as a Query, rows when columns come back, a count when none do. That is a list of known Execs rather than of row-returning verbs, so a verb in neither list costs a round trip instead of losing rows. The count of a Query is not in database/sql, so it is asked for per engine: on Postgres the command tag, through a pgx query tracer (`pgTagTracer`, a holder in the statement's context); on MySQL `SELECT ROW_COUNT()` on the same connection, a pooled run checking one out for the pair with one retry on `driver.ErrBadConn`. So `EXECUTE` of a prepared INSERT and a `CALL` that only writes report the count they did. On Postgres a kindMaybe goes out in pgx's `QueryExecModeDescribeExec`: with the pool's cached mode a cursor declared again over another query had `FETCH` decode its rows under the first one's columns ("convert field 0 failed: invalid length for int4", reproduced). A text of several statements stays an Exec (the extended protocol refuses the pair). SQLite and bytdb are unchanged. `NextResultSet` is used: `readSets` puts a statement's further sets in `model.Result.More` (each cut at `max_rows`; at most 50, `MoreCut` past that; `Result.Sets()` is all of them). The workspace lands each in a tab titled `CALL p() · 2/3`, and the same statement run again, or a rerun of one of the tabs (a pinned one included), refills them in place (`resultTab.set/sets/nth`, `placeRunLocked`); the done note says "3 result sets, showing the last". Headless: each set is a block at its statement's position, also for a lone statement (`export.RenderRun`), and a JSON envelope each. The item's premise was confirmed with a probe against postgres:17 and mysql:8.4 before the fix, except one part that was wrong: `(SELECT 1) UNION (SELECT 2)` already ran as a Query (`sqlsplit.Verbs` reads through the paren). Tests: `db` `TestKindOf`, `TestReadSets` (a fake driver with several sets); live `TestLiveStmtKindPostgres` and `TestLiveStmtKindMySQL` (rows, counts, the re-declared cursor, arguments, a procedure that raises after its first set); live `workspace.TestLiveWorkspaceResultSets`; `export.TestRenderRunSetsOfOneStatement`. Real binary against both servers: a two-SELECT procedure in text, JSON and CSV, a `FETCH` between `BEGIN` and `COMMIT`, a result cut by `--max-rows`. README (result tabs, headless formats), the dbc skill and `sdb/sdbapi/api.json` updated; the summary's 14 KB budget was met by shortening the first sentence of three `model.Result` field comments. Not seen on screen: N-316. Calls made without the user: N-318.
- **N-311** · raised `2026-1112-1538-lazy-catalog-after-connect` · value medium
  Levels of introspection: a per-connection `introspect` setting (with a
  global default) for how much of a database dbc reads unasked. The user
  floated the concept on 2026-11-12, beside the lazy catalog read
  (`8ffc279`), from a ProdDr log where the schema summary spent its whole
  5s budget on every connect. Since `8ffc279` that no longer holds
  "connected" back, but it is still paid — on every connect, refresh and
  relist after DDL of such a database — before the sidebar fills.
  Proposed shape, awaiting the user's yes or their own levels:
  - `off`: connect only; the sidebar reads nothing until a refresh, and
    completion offers the dialect's words until then.
  - `names`: databases, schema names (`db.SchemaNamesQuery`, no pass over
    `pg_class`), the open schema's tables; no per-schema counts, no "all
    schemas"; completion scoped to the open schema and `search_path`
    (`Manager.SchemaIn`) rather than the whole database.
  - `full` (the default): today's reads, counts included.
  Plus an adaptive default: when the summary times out once, remember it
  for the connection (as `complScoped` does for completion) and go
  straight to names on later reads, so no config edit is needed to stop
  paying the 5s. Open questions inside that: whether a user's Refresh
  tries the summary again, and whether the memory outlives the process.
  Row counts and routines would stay their own switches (already opt-in),
  not higher levels. Touches `workspace/connect.go` (`readCatalog`,
  `listSchemas`), `workspace/complete.go`, `config` (a connection field,
  so also the TUI's and the web's connection forms, `connedit`), README
  and `dbc.example.toml`.
  closed 2026-11-12, `2026-1112-1610-n311-introspection-levels`: built as proposed, the user's "next list item N-311" taken as the yes. `introspect` is a global key (default `full`) and a per-connection one, in the config file, `connections.toml` (left out when unset) and both connection forms (a chip row in the TUI, a select in dbc web); `config.IntrospectFor` settles the level, a derived connection reading at its base's, a level that is none warning and falling back. `names`: `readCatalog` lists schemas by `SchemaNames` and never tries the summary; completion (`LoadCompletions`, `ConnCompletions`) is scoped from the start on Postgres, and reads whole elsewhere. `off`: the connect lands with no `Load` and the workspace is `CatalogUnread` (both sidebars say "not read", with the refresh), completion is the dialect's words, a schema pick and a second click on the row are refused or ignored, no relist follows DDL; the user's Refresh reads as `names` for the pick the connect was asked for, and one that read nothing leaves it unread. Adaptive: a summary that runs out its budget is remembered on the `db.Manager` (`MarkSummarySlow`), shared by every workspace, and the connection reads as `names` from then on, completion included, with one note naming the setting. The two open questions were settled by the session, not the user (N-314): a Refresh does not retry, and the memory lasts the process (kept across a Disconnect, dropped by `Manager.Drop`, i.e. an edit of what the connection dials). `ConnCompletions` at `off` reads nothing, so the pipeline inspector offers no tables there. Diagram, Show columns, the designer, and the row-count and routines switches are untouched. Tests: `config/introspect_test.go`, `db` `TestSummarySlowMemory`, `workspace/introspect_test.go` (SQLite) and three live Postgres tests (`TestLiveWorkspaceIntrospectNames`, `…IntrospectOff`, `…SlowSummaryRemembered`), `connedit` `TestIntrospectRidesTheForm`, tui `TestConnFormIntrospectOff`, web `TestOffConnectionSidebarIsUnread` and a `TestConnEdit` case, and the e2e step "introspect off: an unread sidebar". Full suite and the 54-step browser suite green against Postgres 17. README ("Levels of introspection") and `dbc.example.toml` updated. The check on a database that is really slow is N-315.
- **N-268** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Nothing stands behind a node that ignores cancel. Cancel is cooperative
  by design, but `script/engine.go:155` and `script/plugins.go:321` call
  interpreted functions directly, and a retry loop that swallows errors
  spins on after Stop. `jobs/job.go:234` and `jobs/engine.go:604` wait
  unbounded, so `policy.timeout` and `Cancel` never finish the run; it
  keeps `pipes[name]` and `jobLast`, the pipeline is "already running",
  and scheduled fires are skipped until dbc web restarts. Headless,
  `interruptible()` (`main.go:1106`) swallows a second Ctrl+C and SIGTERM,
  and `jobscmd.go:305` waits on `context.Background()`: only SIGKILL ends
  it. Fix: a second signal exits hard; the engine abandons a run N
  seconds after cancel (marks it failed, releases its holds); look at
  yaegi's `EvalWithContext`. Audit, traced. (RPU plan, phase 2)
  closed 2026-11-10, `2026-1110-2001-rpu-phase-2-n265-n268` (RPU plan, phase 2): the jobs engine stands behind a stop. Each run gets a `watchdog` on the context whose end means "stop": the run's own (Cancel, Close) for a pipeline, and the walk's `runCtx` for a job (Cancel, Close, policy timeout, on_failure stop). A run still going `AbandonAfter` later (`Options`, default `DefaultAbandonAfter` 1 min, negative never) is `abandon`ed. Its running steps and fragments are marked failed and its queued ones skipped. The helpers are stopped, and `finish` makes the record final ("abandoned: still running 1m0s after it was stopped (timed out) — a node is not heeding the stop; its connection, and any lock or transaction it holds, stay busy until it returns or dbc exits"). That lets go of `pipes` and `jobLast` and closes `done`, so `Wait` returns. `finish` runs once (`liveRun.ended`), and `line`, `emit` (all but RunDone) and `progress` drop what a late-returning goroutine sends, so a finished run never moves. Headless: `interruptible` cancels on the first SIGINT/SIGTERM and exits 130 at once on a second. After 2 s it says "still stopping — Ctrl+C again to exit at once". `signal.NotifyContext` used to swallow every signal after the first. yaegi looked at and not used. `EvalWithContext`/`ExecuteWithContext` stop code by bumping the interpreter's run id through the unexported `stop()`, which ends every frame of that interpreter. User plugins share one interpreter across runs, so a stop there would end other runs too. And reaching `stop()` means swapping `interp.done` under running frames, a data race. Tests: `jobs.TestEngineAbandonsARunThatIgnoresItsStop` (Wait returns failed and abandoned; the tab and the pipeline can start again; no event after RunDone once the stuck node returns), `TestJobTimeoutAbandonsAStuckStep` (a 50 ms policy timeout; overlap skip admits a second run), and `TestAbandonAfterSettings`. The first two hang to their 10 s limit with the watchdog off. `TestSecondInterruptExits` is a child that interrupts itself twice: exit 130 at once, where the old `interruptible` sat out the child's 5 s. Real binary: `dbc script spin.go` (a loop that ignores its stop), SIGINT, still running 3 s later with the hint printed, SIGINT again, exit 130. README: the abandon rule under Jobs, and the second Ctrl+C under the headless flags. Not covered: a TUI or dbc web script run (the workspace's run slot) that ignores Stop has no backstop; raised as N-310.
- **N-267** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Headless exports have no way past `max_rows` from the command line.
  `dbc -t csv "SELECT …"` stops at 1,000 rows, notes it on stderr
  (`main.go:970-996`) and exits 0 (run 2026-11-10); with `--dsn` and no
  config file the cap cannot be raised at all. Add `--max-rows N` (0 =
  no cap), with N-282's streaming writer behind it. Same neighbourhood:
  collected output ignores a stdout write error (`main.go:953`,
  `fmt.Print(out)`), so `> /full/disk/x.csv` exits 0 with a short file;
  and a headless run that finds no config uses the demo silently
  (`config/config.go:363-367`, `warnConfig` at `main.go:481` says
  nothing), so cron with the wrong HOME gets "relation does not exist"
  with no hint: print one stderr line naming the paths searched.
  (RPU plan, phase 2)
  closed 2026-11-10, `2026-1110-2001-rpu-phase-2-n265-n268` (RPU plan, phase 2): `--max-rows N` (a root flag, so every command takes it) is the run's `max_rows`, and `0` lifts the cap (`applyMaxRows`: `math.MaxInt` to the fetch loop). A negative N is a usage error, said on stderr: the cli package does not print an error a flag's Action returns. The truncation note now names the flag. The collected output to stdout is a checked `io.WriteString`, so a failed write fails the run (exit 1, "write failed"). The streamed path already checked its writes, and a closed pipe never gets there because Go exits on SIGPIPE. With no config file, `config.LoadDemo` records where it looked (`Searched`, absolute). `pickConn` then says once on stderr, for a run going to a demo connection, "note: no config file found (looked for …) — running on the built-in demo connection …; --config FILE names one". It says nothing when the demo was asked for (`--demo`/`$DBC_DEMO`, `-c`, or `--dsn`). That covers the query, migrate, explain, erd and dump commands. Scripts, pipelines and jobs name their own connections and are left alone. N-282's streaming writer did not land with it, so a whole result is still held before it is written, as with a large `max_rows`. Tests (`maxrows_test.go`): `TestMaxRowsFlag`. `TestMaxRowsExport` exports 1,500 rows: 1,000 under the config's cap, 1,500 with 0. `TestStdoutWriteFailureFails` runs a child process whose stdout is read-only. It wants exit 1 and fails on the old `fmt.Print`. `TestDemoNote` and `TestLoadRecordsWhereItLooked` cover the note. Checked in the real binary (scratch HOME, empty cwd, `CATS_*` stripped): the note on a default run and none with `-c demo-sqlite`; 1,000 rows plus the note under the default cap, 1,500 with `--max-rows 0`, and 1,200 with `--dsn … --max-rows 1200`; exit 1 with a read-only stdout; exit 2 with a message for `--max-rows -1`. `cats-plugin.toml` completions list the flag. README updated: the flags table, and the paragraph on truncation, write failures and the demo note.
- **N-266** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  dbc web's event stream can lose events with no resync.
  `web/hub.go:164-176` and `:383-389` send through rweb's non-blocking
  `BroadcastRaw` (`ChannelSize` 256, `MaxDropped` 3); in rweb v0.1.32
  (`sse_hub.go:173-206`) a full channel drops the event and any later
  successful send resets the drop count, so one or two drops lose events
  without a disconnect and the page's `resync()`
  (`web/static/js/app.js:1468-1485`) never fires. Scenario: a script
  printing in a loop or a pipeline's `job.line` burst drops lines or the
  final `run` event, and the tab stays "busy". Log lines live only in the
  DOM (`web/static/js/core.js:121-142`), so they are also lost on every
  reload, and each appended line forces a layout (`core.js:136-138` reads
  `scrollHeight` per event), which makes the burst worse. Fix: force a
  resync on any drop, keep a per-tab log tail on the server that resync
  and reload fetch, and batch log lines per animation frame. Mechanism
  audit, traced; the burst size that triggers it is not measured.
  (RPU plan, phase 2)
  closed 2026-11-10, `2026-1110-2001-rpu-phase-2-n265-n268` (RPU plan, phase 2): any drop now forces a resync. The window's SSE hub evicts a client at its first missed event (`MaxDropped: 1`), so its EventSource reconnects. What it had queued is still written first. The page's reconnect then resyncs as before. Lost log lines come back from a journal: `web/journal.go` numbers every log line a window sends (`seq`), stamps its time (`at`), and keeps the newest 1,000 lines or 1 MiB. It assigns the number and sends under one lock, so the stream carries lines in order. `GET /api/v1/win/:id/log?after=N` returns the lines after N, plus the oldest number kept. The page (`catchUpLog`) asks for the lines after the last it drew whenever the stream opens: on the first attach after a reload (the log survives a reload now) and on every reconnect. Live lines are held while that fetch is out, and each line is drawn once, in order, by number. A late line shows its own time. A gap older than the journal is said once. The log scrolls to its end once per animation frame (`stickToEnd`) instead of reading `scrollHeight` per line. The window's own "log" events (the assistant's "could not save the conversation") had no case in `onEvent` and were dropped unseen. They now go to the log on screen. Tests: `TestStreamDropsAClientAtItsFirstMiss` (fails with `MaxDropped: 3`), `TestJournalKeepsTheNewestLines`, `TestWindowLogCatchUp`, `TestLogEventsCarrySeq`. Web e2e step "the log after a reload and a dropped stream": a run's lines survive a reload with their own times and are drawn once. A run's events dropped on the way into the page come back on the reconnect's open, as many lines as a run draws. The old code fails at the reload. The drop half is played in the page: CDP's offline mode does not cut a stream that is already open, and dbc web has no switch to cut one. Full web e2e passes. Not done: the job and pipeline lines (`job.line`) are not journaled. A run's record keeps them, and `pipeKit.sync` refetches runs on resync. Chat deltas are not journaled either.
- **N-265** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  dbc web's tab and console saves fail silently.
  `web/static/js/app.js:3948-3953` handles only a 409; a 400 (over 4 MB),
  401, 500 or network error is discarded, and `saveConsole` (`:2487`)
  swallows network errors too. Query-tab and console text has no local
  fallback (`drafts.js` covers scripts, pipelines and jobs only) and there
  is no `beforeunload`. Scenario: dbc web dies or restarts while the user
  types; everything since the last good save is gone on reload. The
  pagehide path has its own hole: `app.js:3995-4009` sends the whole
  buffer with `keepalive: true`, which the Fetch spec caps at 64 KiB, so a
  large console's last edits are not saved and its claims are not released
  (`web/claims.go:271-286` skips the release when the save errors); a tab
  opened inside the 15 s grace then shows "open in another browser tab".
  Fix: a "not saved" marker with retry, a localStorage draft for consoles
  as for files, and a release sent first and without the text. Read here
  (the swallowed catch); the keepalive quota is from the spec, not run.
  (RPU plan, phase 2)
  closed 2026-11-10, `2026-1110-2001-rpu-phase-2-n265-n268` (RPU plan, phase 2): a failed tab or console save is no longer dropped. `saveTrouble` records it (no answer, or any error but the 409 that marks a tab lost), puts `⚠` on every tab it covers (its tooltip gives the reason), logs one line per bout and reason, and retries every 2 s backing off to 30 s, and at once when the event stream reopens (a 400 waits for the next edit); "saved again" ends the bout. A console's text is kept in this browser while its save fails: a new drafts.js kit, `dbc.console.draft.`, with the same owner/orphan scheme as scripts. The goodbye writes a draft for every console with unsaved edits before it sends anything, and `loadConsole` puts a draft back. If its base is the file's revision it becomes the text and is saved. If the file moved on, the draft is shown under the file's text as one edit on first showing (`showConsoleDoc`), so Ctrl+Z brings it back, the same rule as a save's conflict. A rename moves drafts and a delete drops them. The goodbye (`release`) keeps within the keepalive quota (`KEEPALIVE_ROOM`, 60 KiB). The shown console's edits go as their own keepalive PUT when they fit. The release carries the tab's save only when it fits too, and otherwise goes alone. Before, it was one request carrying the text twice, and Chrome refused it outright. Server: `handleRelease` releases the window's claims even when its save is refused or the body does not parse. `beforeunload` asks only when text would be lost: a tab whose own text (no console: never connected, or a design) is failing to save, a console whose draft storage refused, or the shown own-text tab's pending edits too big to ride the goodbye. Tests: `web.TestReleaseFreesWhenItsSaveIsRefused` (fails on the old code: k1 held), and the web e2e step "saves dbc web did not take" (`web/e2e/savetrouble_test.go`, its own windows). With saves failing it shows the ⚠, the log line and the draft, then recovers and drops the draft. A reload while dbc web is still down puts the draft back and saves it. A draft older than a file the TUI wrote shows the file, and Ctrl+Z brings the draft back to save over it. A ~100 KB console reloaded before its save comes back. A window closed with one still frees its tab for a window opened at once. The old code fails at step 1 (no ⚠), at the 100 KB reload (text lost) and at the closed window (tab still held). Full web e2e passes. README (Consoles) says how it behaves. Neighbour: N-284 (the tab row's buffer still repeats the console's text).
- **N-264** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  `explain.Detect` never checks the statement was an EXPLAIN
  (`explain/detect.go:252-296`, used at `workspace/run.go:599`).
  `SELECT id, parent, detail FROM categories` on Postgres returns
  `ok=true`, engine sqlite, "3 steps": it replaces the connection's real
  plan and can go to the assistant. A column aliased `"QUERY PLAN"` does
  the same. Fix: require `Strip(r.Query)` to succeed. Also
  `Strip("EXPLAIN (SELECT 1) UNION (SELECT 2)")` returns
  `"UNION (SELECT 2)"` (`detect.go:38`). Audit, run. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): `Detect` first requires the result's own statement to ask for a plan (`isPlanQuery`): an EXPLAIN by `Strip`, or MySQL's `DESCRIBE`/`DESC` of a statement (its synonym; DESCRIBE of a table lists columns and stays no plan). `Strip` reads a bracket after EXPLAIN that holds a query (SELECT, WITH, VALUES, TABLE first — `parenQuery`) as the statement, not an option list, so MySQL's `EXPLAIN (SELECT 1) UNION (SELECT 2)` strips to `(SELECT 1) UNION (SELECT 2)`. Tests: `TestDetect` (SELECT id, parent, detail on Postgres, and a column aliased "QUERY PLAN", are no plans; `DESCRIBE SELECT` is; the plan fixtures now carry the EXPLAIN that made them, as every db result does) and `TestStrip` (the bracketed UNION, and `EXPLAIN ANALYZE ((SELECT 1))`); all four new cases fail on the old code.
- **N-263** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  A nested script run releases the outer script's Readers and Writers.
  `go.action` and `script.run` call `script.run()` on the same session
  (`script/plugins.go:418,441-459`), whose `defer s.Release()`
  (`script/engine.go:154`) empties the shared `openSet` (`sdb/etl.go:145`;
  `ForFiles` shares `st`). Scenario:
  `for rd.Next() { s.RunPipelineNamed(...) }` ends after one row with
  `rd.Err() == nil`. Fix: release only what the nested run opened. Audit,
  traced. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): `sdb.S.OpenScope()` (host-only, beside Release) marks how many Readers and Writers are open and returns the release for those opened after; `script.run()` — every script run, headless, TUI, web, and the nested ones `go.action` and `script.run` start — releases its own scope rather than the session's all. The outermost run's scope is everything, as before; the jobs engine's whole-session `Release` is unchanged. Test: `script.TestNestedRunKeepsOuterReader` — a Reader over the 8 demo cats, a pipeline with a `script.run` node per row (the inner script leaves a Reader of its own open): the loop sees all 8; on the old code it printed rows=1 with no error.
- **N-262** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  The formatter rewrites operators it does not know
  (`sqlsplit/format.go:403` `fmtOps`, `:965` `fmtUnary`). Split into two
  tokens: `a <=> b` → `a <= > b` (MySQL, pgvector), `<->` → `< ->`, `<#>`,
  `?|`, `#-`, `@?`, `~~*`, `<<=`, SQLite `==` → `= =`, `U&'…'` →
  `U & '…'`. A silent change of meaning: `SELECT - -1, 2` → `SELECT --1,
  2` and `y = - -3` → `y = --3`, which turn the rest of the line into a
  comment. Fix: extend `fmtOps`, treat a run of unknown operator
  characters as one token, and never glue two signs. Audit, run.
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): the fixed `fmtOps` list is gone. An operator is the whole run of operator bytes (`fmtOpChars`, Postgres's set), written back as it was, ending early only where a comment (`--`, `/*`, MySQL `#`), a MySQL `@var` or a placeholder `?` starts inside it; a `?` is an operator on Postgres and bytdb (jsonb's `?`, `?|`, `?&`), a placeholder on MySQL and SQLite, and on Generic an operator only before `|`, `&` or `-`. Postgres's own rule gives a run's trailing `+`/`-` back as signs unless it holds one of `~ ! @ # % ^ & | ` ?`, so `a=-1` still reads `a = -1`. `U&'…'`/`U&"…"` are one string/name token. And a glued sign is never written against an operator (`tok`): `SELECT - -1` stays `- -1`, not `--1`. Test: `TestFormatOperators` — `<=>`, `<->`, `<#>`, `?|`, `?&`, `#-`, `@?`, `~~*`, `<<=`, jsonb `?`, SQLite `==`, `U&` strings and names, `- -1`, `= - -3`, `a=-1`/`b*-2` still attached, MySQL/SQLite `?` and `@v`, a comment inside a run — each also re-split to the same statement count; 8 of its cases fail on the old formatter.
- **N-261** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  dbc web's idle reaper cancels running statements and tells nobody.
  `web/hub.go:273-281` calls `t.ws.Close()` on every tab of a window that
  has had no stream attached for `conn_idle_timeout` (1 h);
  `workspace/workspace.go:638` shows `Close` calls `Stop()` first, and
  `Busy()` is never checked. Scenario: start a long statement, close the
  browser tab (or Chrome discards it); an hour later it is cancelled, and
  an open transaction is rolled back. `wsState` (`web/api.go:245-288`) has
  no "released" field, so on return the "session state" badge is just
  gone and the rest of a `BEGIN … COMMIT` sequence runs in autocommit.
  Fix: skip busy tabs, record the release, and show it in state plus a
  log line when a stream reattaches. Read here (`hub.go`).
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): the reaper skips a tab whose workspace is `Busy` and leaves its window unreleased, so the next tick tries again once the run is over (the day-long forget rule still ends an abandoned window). A release now goes through `releaseIdle`, which reads `Session` first: a session that may have held a transaction leaves the tab a note (`tab.released`). When a page attaches the window's stream again (`handleEvents` → `sayReleased`, beside the blocking stream handler, after the client is counted), each such tab gets a warn line in its log — "this tab's session on X was released after 1h0m0s with no page attached: any open transaction was rolled back, and SET values and temp tables went with it — what runs next runs on a new session" — background tabs included, as the page files log lines by tab. No page change; the item's "released" field in `wsState` was not needed for that. Tests: `TestIdleReleaseSparesARunningStatement` (a script waiting on its context survives a 2 h idle reap; on the old reaper it was cancelled) and `TestIdleTabReleasedThenForgotten`, which now reattaches a stream and reads the note (absent on the old code) before the forget.
- **N-260** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  dbc web's background goroutines have no `recover` (`web/hub.go:508-523`,
  `:799-823`, `web/routines.go:112,212`, among others; the only `recover`
  calls in the repo are in `script/`). rweb recovers handler panics only,
  so a panic in a job or a `deliver` ends the process and every tab's
  session. No concrete panic was found on these paths; this is the
  backstop. Fix: one `safeGo` helper that recovers, logs the stack, and
  lands the failure on the tab. Audit, traced. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): `web/safego.go`: `goSafe(t, what, fn)` runs fn on a goroutine of its own under `runSafe`, which recovers a panic, logs it with its stack (`logger.LogErr`) and says it in t's log when the work was a tab's. Every goroutine dbc web starts goes through it — Job deliveries, recounts, relists, routines, a session's release, a tab's or window's close (reaper and shutdown included), the run ticker, the assistant's pump, lookup and sign-in, a dump, the reaper and plugin watcher loops — except a WaitGroup waiter and rweb's own Run. A run's Job that panics would have left its slot taken, the tab busy for good: `launch` hands runSafe a cleanup that calls the new `Workspace.AbandonRun(gen, tag, err)` — the slot released, a failed `RunDone` returned when gen is still the run in flight — and delivers it as a run's outcome, so the page leaves its busy state. Tests: `TestRunSafe` (recovered, after told, a panic in after recovered too) and `TestLaunchRecoversAPanickingRun` (a real run's Job swapped for one that panics: the tab's log says so, the run event fails, the tab is not busy and runs again); with the old `launch`, the panic ends the test process.
- **N-259** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  `designer.Import`'s expression recursion has no depth cap
  (`designer/importparse.go:1080-1106`). `WHERE c.id = ((((…1…))))` a
  million deep (2 MB, under dbc web's 4 MB `maxBuffer`) ends in
  `fatal error: stack overflow`, which no `recover` catches, so it takes
  dbc web down with every tab's session; 100k deep takes 400 ms. Fix: a
  depth counter in the parser that returns an `ImportError`. Audit, run.
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): the parser counts its nesting (`parser.depth`, `deeper`) where every recursion passes — `parseExpr`, `parseSelect` (a subquery in FROM recurses without parseExpr between), and the self-recursion of stacked NOTs and signs — and past `maxDepth` (500) returns an `ImportError` ("nested more than 500 levels deep …"), a refusal like any other. Tests: `designer.TestImportDepth` (a million brackets, 100k signs, 100k NOTs, 10k nested subqueries all refused; 100 brackets import) and a case in `web.TestDesignImportRoute`: the million brackets posted to `…/design/import` get a 400 and the next import works. On the old parser both tests die with `fatal error: stack overflow` — the web one taking its test server, as it took dbc web.
- **N-258** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  A script result with a short row panics the grid. `tui/grid.go:305`
  indexes `g.res.Rows[ri][rc]` unguarded (the `Raw` read two lines above
  and the width loop at `:237` are guarded); `s.Show` passes a hand-built
  `model.Result` through unnormalised (`workspace/run.go:393-403`). Fix:
  bounds-check in `value()`, or pad rows in `showLocked`. Read here.
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): both. `sdb.S.Show` hands on `evenRows(r)`: a result whose rows (and Raw rows) are not all as wide as its columns is copied with each row padded ("" / nil) or cut, so every consumer — the TUI's grid, dbc web's (`web/grid.go:182,210` index the same way), the exports — gets even rows; the script's own result is left alone, and an even one passes through uncopied. The TUI grid's `value` also returns a blank cell past a short row's end, for any result that does not come through Show. Tests: `sdb.TestShowEvensRows`, `tui.TestGridShortRow` (on the old grid it panics: index out of range [2] with length 1). Headless, a script showing a short row did not crash before either (the text writer copes); it now prints the row padded.
- **N-257** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  An open transaction is guarded on tab close (`tui/tabs.go:462`) and
  nowhere else. `interrupt()` when idle and `quitCmd`
  (`tui/app.go:939-975`) check for running queries, connects, the
  assistant and live runs, never `ws.Session()`; a click on another
  connection row switches at once (`tui/mouse.go` → `tui/sidebar.go:184`)
  with a note after the fact. Scenario: `BEGIN; UPDATE …`, then the psql
  habit of Ctrl+C to clear a line exits dbc and rolls back every tab's
  transaction. Fix: confirm, or "press again", when any tab's session is
  stateful. Read here. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): `quitCmd` asks when any tab's session may hold a transaction (`openTransactions`; a busy tab is skipped, since `Session` waits on its run and the quit stops it anyway). The menu names the tabs and connections, opens on Keep working, and ^Q or ^C again quits (a menu may now answer keys of its own, `menu.keys`); `quitNow` is the old quit, which SIGHUP uses, as no one is there to answer. `setActive` asks the same before a switch would release a stateful session — every user switch goes through it: a connection row, the menu, the navigator, a new connection or Docker Postgres — opening on Stay; the confirmed switch is `switchActive`. Tests: `TestQuitAsksAboutAnOpenTransaction` (idle ^C asks, Enter keeps working, ^Q then ^Q quits), `TestQuitWithoutATransactionAsksNothing`, `TestSwitchAsksAboutAnOpenTransaction` (Stay keeps the transaction; Switch rolls the DELETE back; a clean session switches without asking); `TestSwitchingConnectionReleasesSession` now confirms its switch. Real binary in a pty (`--demo sqlite`, CATS_* stripped): after `BEGIN;` ran, an idle Ctrl+C ended HEAD's dbc; the new one stayed up with the question on screen. TUI e2e suite passes.
- **N-256** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  One over-long statement stops history loading. The loader's scanner
  caps a line at 1 MiB (`userdata/history.go:32,99-100`) and `sc.Err()` is
  never checked, while `AddEntry` writes any size (dbc web takes 4 MB
  buffers, the TUI has no limit). After one 2 MB generated INSERT, every
  later start stops reading at that line; with fewer than 500 entries
  before it the trim never fires, so new entries are appended, never load,
  and the file grows without bound. The constant's own comment names this
  failure. Fix: cap or elide the SQL on write, and read with a
  `bufio.Reader` that skips an over-long line. Read here.
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): the loader reads with a `bufio.Reader` (`nextLine`), which reads a line past `histMaxLine` through to its end without keeping it and goes on with the next, so one over-long line costs itself and nothing after it. A load that skipped one rewrites the file without it (the locked, atomic trim of N-255), so the next start does not read it again. On the way in, `AddEntry` cuts SQL past 256 KiB (`histMaxSQL`, well under the read limit even JSON-escaped) to its head, on a rune boundary, with a closing comment `-- … cut here: the statement was N bytes, and history keeps the first M`. Tests: `TestHistoryReadsPastAnOverLongLine` (a 2 MB INSERT between three entries: all three load, the file shrinks, and a new 2 MB entry comes back cut and loadable) and `TestNextLine`. HEAD's loader, given the same file in a scratch worktree, loaded 1 entry of the 3.
- **N-255** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Consoles, the editor buffer and the history trim are written in place.
  `userdata/buffer.go:40` is `os.WriteFile`, reached from
  `userdata/console.go:322` by both the TUI and `web/consoles.go:178`,
  though `userdata/files.go` says consoles get the atomic write; a crash
  or a full disk mid-write truncates the user's SQL. Past 500 entries
  every start rewrites the history file (`userdata/history.go:184`) with
  no lock, racing a running dbc web's appends. `userdata.writeAtomic`
  (`files.go:33-57`), `SaveLayout` and `SaveChat` rename without an fsync,
  unlike `config/saved.go`, so scripts, pipeline specs and run records can
  come back zero-length after a power loss; leaked `.tmp-*` files are
  never swept. Fix: one temp + fsync + rename helper for all of them.
  Read here (`buffer.go`); the rest audit, traced. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): one helper for every user file, `userdata.writeAtomic`: temp file, `Sync`, rename, then a best-effort sync of the directory (Windows cannot sync one). `SaveBuffer` — so `SaveConsole`, the TUI's and dbc web's — `SaveLayout` and `SaveChat` now go through it, as scripts, specs, run records and picks already did; a symlinked path stays a link (the file it points at is replaced). The history's trim (`trim`, was `rewrite`) takes the file's sidecar lock (`lockFile`, btypedb's flock/share-mode lock, as config's saved-connections file uses), reads the file again under it, keeps the newest 500 and writes atomically; `appendLine` takes the same lock, so a dbc web's append during a TUI's startup trim is kept, not written into the file the trim renames away. Leaked temp files (`.<name>.tmp-*`, the layout's old `.tui-layout-*`) older than an hour are swept from a directory on the process's first write into it — once per directory, so a run record written every few seconds does not list its directory each time. Tests: `TestSaveBufferIsAtomic` (a new file under the old name, nothing left behind, 0600; fails on the old `os.WriteFile`), `TestWriteAtomicKeepsASymlink`, `TestSweepTemps`, `TestHistoryTrimKeepsAnotherProcessAppend` (an entry another History appended after the load survives the trim). Not done: the fsync of config's own atomic write was already there; `pruneChats` still re-reads every chat after each answer (noted in the plan, small).
- **N-254** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  The TUI saves editor text only on a clean quit, a console swap, or a
  tab open or close: `saveConsole`'s callers are `tui/app.go:398`,
  `tui/console.go:136,230,338` and `tui/tabs.go:382,471,1054`; there is no
  timer, and `saveLayout` runs only at quit. Bubble Tea v2.0.8 catches
  SIGINT and SIGTERM only, and dbc adds no SIGHUP handler (the one
  `signal.NotifyContext` is `main.go:1107`). So a closed terminal window,
  an ssh drop or a kill loses all SQL typed since launch, plus tabs,
  groups and layout. Quit also saves last: `tui/app.go:395-401` runs
  `shutdown()` first, which can block up to 30 s in `jobs.Close`
  (`tui/jobs.go:607`), with the terminal restored and nothing printed, so
  a second Ctrl+C kills dbc with the buffers unsaved. Fix: a debounced
  autosave keyed on `editor.version` (and on each run); a SIGHUP handler
  that quits through the same path; save before shutdown and print
  "stopping N runs…". dbc web already debounces its saves. Read here.
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): `tui/autosave.go`. Update notes, after every message, whether the editor on screen was edited (its edit version moved) and arms one timer; when it fires after a 2 s pause — or 20 s into steady typing — every tab whose editor moved past its `savedVer` is saved, and the layout with them. The tab on screen goes through `saveConsole`; a parked tab is saved from its own fields, not through `forEachTab`, whose load would close the completion popup on screen. A failed save is logged once. SIGHUP: `Run` takes the signal (Bubble Tea handles INT and TERM only) and sends `hangupMsg`, which saves every tab and the layout on the model's goroutine, then quits as ^Q does. Quit now saves before `shutdown`, and `stopJobsForQuit` prints "stopping N runs…" before its wait, so the up-to-30 s rollback wait cannot strand the buffers behind a second ^C. Only with persistence on: under NoPersist no timer runs (the harness's pause is 1 ms, as it runs a timer's sleep inline). README's console paragraph says when a console is saved. Tests: `TestAutosaveOnPause` (fails with the hook disabled), `TestAutosaveWaitsForAPause` (re-arms mid-typing, saves past the cap), `TestAutosaveSavesAParkedTab` (the parked tab's console saved, the popup on screen still open), `TestHangupSavesThenQuits`, `TestNoAutosaveWithoutPersistence`. Real binary in a pty (scratch HOME, CATS_* stripped), typing `SELECT 'n254 typed'` into the editor: HEAD's build saved nothing when killed (SIGKILL) after a 3.5 s pause, nor on SIGHUP (exit 1); the new build had it in the console file both times, and exited 0 on SIGHUP. Not checked by hand: the "stopping N runs…" line.
- **N-252** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Preview runs and commits a writing source. `previewShape`
  (`pipeline/run.go:784-838`) only swaps sinks and adds a limit; `stream`
  still ends with `source.Close(true)` (`run.go:584`). Pressing Preview on
  a `DELETE … RETURNING` source deletes the rows and writes them nowhere,
  against the README's "writing nothing". Fix: close the source with
  `ok=false` in a preview, and refuse a write-verb source on engines that
  have no read transaction to roll back (N-152's engines). Audit, traced.
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): a preview closes its source as failed — `source.Close(!src.env.preview)`, from a new unexported `Env.preview` the runner sets in a preview — so on Postgres, where the read is held (N-251), a `DELETE … RETURNING` shown in a preview is rolled back. On MySQL, SQLite and bytdb, whose read has no transaction and commits the write as it runs, `sqlRead.Open` refuses a query whose main verb writes (`queryWrites`, lexical like db's isQuery) in a preview, before it runs, saying to run the pipeline instead. The README's preview bullet and pipeline section say so. Tests: `TestLivePGPreviewRollsBackAWritingSource` (all 10 rows remain after a preview; 0 on the old code) and `TestPreviewRefusesAWritingSourceWithoutTransaction` (SQLite: refused, the 25 rows remain — the old code deleted 3; a SELECT preview and a real move are unchanged).
- **N-253** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  `sql.write` with `truncate` into a table the same fragment reads hangs
  on Postgres. `sqlWrite.Open` (`pipeline/builtin_sql.go:271-275`) uses
  plain `Truncate` → `TRUNCATE` (`etl/writer.go:108-110`); the DELETE swap
  and `lock_timeout` live only in `etl.Copy` (`etl/copy.go:451-468`).
  Scenario: `sql.table t → transform → sql.write t truncate`, or a source
  view over the destination: the reader's open transaction holds ACCESS
  SHARE and TRUNCATE waits on it forever. It passes on small tables (the
  reader closes inside one batch) and hangs on big ones; with N-251 fixed
  it hangs always. Fix: move `samePGDatabase`/`loadOptions` into the
  Writer path. Audit, traced. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): the same-database rules moved from `etl.Copy` into the Writer, where both paths get them. `sameDatabaseSetup` (with the cycle diagrams loadOptions had) makes a Postgres load empty its table with DELETE where Truncate would TRUNCATE, and, when the read is a query, puts the bounded lock wait first; `etl.NewSameDatabaseWriter(…, fromQuery)` is the way in, `ReadOptions.SameDatabase` bounds the read's waits, and `etl.SameDatabase`/`etl.LockTimedOut` are exported. Copy's `loadOptions` now only sets the (unexported) flags — fields on `WriteOptions` would have put the summary sdb sends the assistant over its 14 KB budget, and a script's Reader is not held anyway (N-309). In the pipeline, `fragRun.shareDatabase` marks a sql.read/sql.table source and each sql.write sink that reach one Postgres database before the source opens — asked only when the sink truncates or the source is a query — and a lock timeout on such a fragment gets a hint field. Test: `TestLivePGSameDatabaseTruncate` reads a 3,000-row table through a transform and loads it back with truncate through a second pool on the same database, as sql.table and as sql.read: on the old code it hung until the 30 s test deadline, now each pass doubles every value. Copy's own same-database live tests (`etl/live_pg_edge_test.go`) pass unchanged.
- **N-251** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  A pipeline "move" loses rows when the sink fails.
  `pipeline/builtin_sql.go:151` opens the source with the public
  `etl.Read`, so `holdTx` is never set (only `etl/copy.go:261` sets it),
  and `etl/reader.go:164-171` commits the read as the last row is fetched.
  `sqlRead.Close(false)` → `Abort` is a no-op by then, against the comment
  at `pipeline/run.go:582` ("commits only once every load has"). Scenario:
  `sql.read "DELETE … RETURNING *"` on Postgres into `csv.write` or any
  non-direct shape; under 1,000 rows (`DefaultBatch`) the DELETE commits
  before the sink opens, and a sink error or Stop loses the rows. This is
  the bug closed for `etl.Copy` (the move-rows item in Closed), still in
  the stream path. Fix: export a held read from `etl` and use it in
  `sqlRead`. Do N-253 right behind it. Read here; run the live Postgres
  suite. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): `etl.ReadWith(ctx, c, query, etl.ReadOptions{Hold: true}, …)` exports the held read Copy used inside etl: Next no longer commits as the rows run out, Close commits, Abort rolls back. `sqlRead.Open` reads held, so the runner's `source.Close(true)` after every sink's Commit is the commit, as `run.go`'s comment said, and a failure's `Close(false)` is a rollback. Test: `pipeline.TestLivePGMoveKeepsRowsWhenTheSinkFails` in a new opt-in `pipeline/live_pg_test.go` (two pools on `DBC_LIVE_PG_DSN`): a `DELETE … RETURNING` of 10 rows into a sink that fails leaves all 10 in the source (0 on the old code), and into `sql.write` moves them. With this alone, a same-table reload through a transform hangs every time (N-253, the next commit), as the plan said.
- **N-250** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  Completion panics when `.` is the first token of a statement
  (`sqlcomplete/complete.go:357`): `slice bounds out of range [:-1]` at
  `qualifiedRoutines(before[:n-2])`, reproduced 2026-11-10 with the buffer
  `.`. `prev(2)` returns a zero `tok{}`, whose kind is `tWord` (iota 0,
  `scope.go:17`), so `isName()` passes. The same for `SELECT 1;.`. The
  audit traced the TUI's auto-open after a typed `.`
  (`tui/complete.go:222,240`) to this call on the event loop; in dbc web
  rweb recovers it as a 500. Fix: guard `n >= 2`, and make the zero tok
  not a name. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): both halves of the fix. The zero `tok` is no longer a word: `tNone` is the zero `tokKind` (every token the tokenizer makes names its kind, so nothing relied on the zero being `tWord`), so a lookback past the statement's first token is no name and no punctuation; and the qualified branch returns when `n < 2` before it slices. Tests: `TestCompleteDotFirst` (`.`, `SELECT 1;.`, `(.`, `  .x` on all four drivers; 20 panics on the old code) and `tui.TestCompletionDotFirst`, which types `.` into an empty editor and after `SELECT 1;⏎` — on the old code it panics through the editor's auto-open, the path the audit traced; now no popup opens and the dot is typed.
- **N-249** · raised `2026-1110-1643-reliability-performance-usability-plan` · value low
  A UTF-8 BOM stays in the first statement (`sqlsplit/sqlsplit.go:77`;
  nothing strips it on the `main.go:510` file path). The statement is
  `﻿SELECT 1`, `FirstKeyword` is "", so it is classed as a non-read
  and the server rejects it. Strip a leading BOM in `Split` or where the
  file is read. CRLF is fine. Audit, run. (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): stripped in the scan rather than at each file read, so every path that splits — headless `-f`, the editors, migrations, pipelines — gets it: a leading U+FEFF stays outside every chunk (`scan` starts at 3), so the first statement's Text, Start and CodeStart begin past it and a caret on it still picks that statement. The formatter's lexer drops it too (it read `\uFEFFselect` as one word, no keyword, so the case was not set). Test: `TestSplitBOM` (every dialect, with CRLF; offsets and FirstKeyword; a heading comment after the mark; a mark-only buffer; Format), failing before. Real binary on SQLite: HEAD ran the BOM-headed `SELECT 1 AS one` as a write (`rows_affected 0`, the row dropped — SQLite accepts the text, Postgres refuses it); now it returns the row.
- **N-248** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  A compound body splits at its inner `;` (`sqlsplit/sqlsplit.go:507`):
  SQLite and MySQL `CREATE TRIGGER … BEGIN … END;`, MySQL procedures and
  functions, Postgres `BEGIN ATOMIC`, `CREATE RULE … DO ALSO (a; b)`.
  Reproduced 2026-11-10 on a SQLite trigger: the pieces are
  `CREATE TRIGGER … BEGIN DELETE FROM order_items …` and a bare `END`.
  With two statements in the body, a caret on a body line picks the inner
  statement alone; `workspace/pick.go:34` splits a selection the same way,
  so selecting the text does not help; `--keep-going` would run the body's
  statements for real. Such objects cannot be created from the editor or
  `dbc -f`. `DELIMITER` is unknown too. Fix: track `BEGIN…END` and
  `CASE…END` depth after `CREATE … TRIGGER|PROCEDURE|FUNCTION|EVENT`,
  track paren depth for `CREATE RULE`, and honour `DELIMITER` on MySQL.
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): `sqlsplit/body.go`. The scan reads each statement's head — `CREATE [OR REPLACE] [TEMP] [CONSTRAINT] [AGGREGATE] [DEFINER = user] TRIGGER|PROCEDURE|FUNCTION|EVENT` counts blocks, `CREATE [OR REPLACE] RULE` counts parens, anything else nothing — and a `;` inside an open block or paren holds. Blocks are a stack: BEGIN (outside parens, and followed by a word, so `IF begin > 0` and `SET x = begin;` are names) and CASE push; END pops a CASE, and pops a BEGIN only when a `;` or the end follows, past an optional label (so a column called `end` in `INSERT INTO log (start, end)` or `SELECT start, end FROM` does not close the body); `END IF|LOOP|WHILE|REPEAT` pop nothing (those openers are not counted: IF has a function form), the CASE in `END CASE` opens nothing, and `END CASE`/`END FOR` never close a BEGIN. Misreading leans safe: a head misread as a body is harmless (valid SQL closes every CASE), a missed END merges what follows (the server refuses it). MySQL's `DELIMITER` is honoured as the mysql client does: at a line start with nothing of a statement before it, its line is a chunk with no code (dropped, never sent), and until `DELIMITER ;` only the new delimiter ends a statement — looked for before comments and quotes, and ending a word (`END$$`); `chunk.term` carries the terminator's length so `Split` trims `//` or `$$` as it trimmed `;`. That needed N-306 (no dollar quotes on MySQL) first. The formatter knew no DELIMITER (it spaced `//` to `/ /` and joined `DELIMITER ;` onto the END), so on MySQL a buffer with one is formatted around it: command lines and custom-delimiter stretches kept as written (and no Unwrap, which took a leading DELIMITER line for log prose), the `;` stretches laid out. Bodies under `;` format as statements, untidily but split the same after (raised N-307). Not done: MariaDB's anonymous `BEGIN NOT ATOMIC … END` (its leading BEGIN reads as transaction control elsewhere; nobody asked). README's splitting paragraphs updated. Tests: `sqlsplit/body_test.go` — `TestBodySplit` (the item's SQLite trigger first; MySQL procedure, definer forms, one-statement trigger, event; Postgres BEGIN ATOMIC, procedure, rule, `$$` body; no-body statements unchanged), `TestBodyConstructs` (each tricky construct alone in a procedure, so two misreads cannot cancel — they did once while writing it), `TestBodyCaret`, `TestDelimiter` (`//`, `$$`, mysqldump's `;;` around `/*!50003 … */`, not-a-command cases, caret on the command line), `TestBodyFolds`, `TestBodyFormat`; all fail on the old scanner. Real binary, HEAD vs new: a SQLite trigger script (HEAD: "incomplete input"; new: the trigger fires on delete), a MySQL 8.4 script with a `DELIMITER //` procedure (WHILE, CASE) and an undelimited BEGIN…END trigger (HEAD: syntax error at DELIMITER; new: `CALL` inserts 4 rows through the trigger), and a Postgres 17 `BEGIN ATOMIC` function (HEAD: syntax error at end of input; new: it inserts its 2 rows).
- **N-306** · raised `2026-1110-1909-rpu-phase-1` · value low
  sqlsplit reads Postgres dollar quotes on every engine (`dollarTag`,
  `skipDollarQuoted`), as it read Postgres's comment rules before N-247.
  MySQL allows `$` inside an unquoted name, so `SELECT a$b$c FROM t;
  SELECT 2` opens a `$b$` quote at the first `$` that runs to the end of
  the buffer (no closing `$b$`): the statements merge, the server refuses
  them, and the editor draws the rest as a string. SQLite's `$name`
  parameters can do the same. It only merges, never cuts (a quote that is
  not there hides a `;`, it does not invent one), so nothing runs that was
  not written. Fix: dollar quotes on Postgres and Generic only (bytdb
  v0.21.2's lexer has none either). Raised while closing N-247; nobody
  has hit it.
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1`: done ahead of N-248 because MySQL's `DELIMITER $$` needs `$$` not to open a quote: `Dialect.dollarTag` opens one on Postgres and Generic only, and never where the `$` continues a word — Postgres's own rule (a name may hold a `$` past its first byte, and a quote starts only where a token does), so `a$b$c` was misread on Postgres too. Beside it, the meaning-changing half: the formatter lexed `a$b` as `a`, a parameter `$`, `b` and spaced it out as `a $ b` on every engine; its words now run through a `$`. `Lex` reads such a word whole (no parameter drawn mid-name), `HasKeyword` skips a word right after a `$` (`a$returning`, a `$name` parameter), and `hl.js` mirrors the quote rule and the word. Test: `TestDollarQuotesPostgresOnly` (split on MySQL, Postgres and Generic; `$a$` on SQLite and bytdb; Postgres and Generic bodies kept whole; Lex strings; Format), failing before the change.
- **N-247** · raised `2026-1110-1643-reliability-performance-usability-plan` · value medium
  sqlsplit follows Postgres's comment rules on every dialect
  (`sqlsplit/sqlsplit.go:490-520,577`, `lex.go:58`). On MySQL `#` is not
  taken as a comment, so `DELETE FROM t # old; cleanup⏎WHERE id = 1;`
  splits at the `;` inside it, and the first piece, `DELETE FROM t # old`,
  deletes every row (reproduced 2026-11-10 with `sqlsplit.MySQL.Split`).
  An apostrophe in a `#` comment swallows the statements after it into one
  string. `/*!40101 SET NAMES utf8mb4 */;` counts as no code and is
  dropped, so a mysqldump loses its conditional statements. Comments nest
  on MySQL and SQLite, where the server does not nest them, so
  `/* see /* note */ DELETE …; …` yields no statements. Fix in the shared
  scanner: `#` to end of line is a comment under the MySQL dialect
  (`designer/importparse.go:77` already does this), nest only on Postgres
  and bytdb, and count `/*!` and `/*+` as code on MySQL. Neighbour: N-241.
  (RPU plan, phase 1)
  closed 2026-11-10, `2026-1110-1909-rpu-phase-1` (RPU plan, phase 1): one helper, `Dialect.commentAt`, says what comment (if any) opens at an offset as the engine reads it, and every scanner in sqlsplit goes through it: `scan`, `remarkEnd`, `keywordAt`, `codeAt`, `headStart`, `Verbs`, `HasKeyword`, `Lex` and the formatter's `fmtLex` (so `Folds` and completion's tokenizer follow). `#` to the end of the line is a comment on MySQL only (an operator to Postgres, and Generic keeps that reading). `/* */` nests on Postgres and Generic only; the item said bytdb nests too, but bytdb v0.21.2's lexer closes at the first `*/` (`strings.Index`), so it is grouped with MySQL and SQLite. MySQL's executable comments, `/*!…*/` and MariaDB's `/*M!…*/` (mariadb-dump writes `/*M!100616 SET … */;`), are one opaque piece of code: they keep their statement, are never a heading comment or a remark, hide their inner `;` (dumps put trigger bodies there) and honour strings inside (`skipExecComment`); `Lex` draws one as a comment span and the formatter lays it out as an opaque token. Two choices against the item's text: `/*+ hint */` stays a plain comment, since the server reads hints only after a statement's verb, where the chunk already has code; and `--` stays a comment on MySQL with any byte after it (the server wants a blank), because a `--x` the scanner takes for a comment can only merge statements, never cut one, and a commented-out line with no space keeps working as in the mysql client. Found on the way: on MySQL a SELECT headed by a `#` comment was classed by `Verbs` as no verb, so `isQuery` ran it as an Exec and its rows were dropped; it now returns rows. `web/static/js/hl.js` mirrors the rules (`#`, nesting, executable comments), checked under node with a DOM stub. Tests: `sqlsplit/comment_test.go` (split per engine, the item's repros first; heading/remark/CodeStart; Verbs and HasKeyword; Lex agreeing with Split; Folds; Format), each failing on the old scanner except the ones pinning unchanged behaviour. Real binary against mysql:8.4: HEAD's build ran `DELETE FROM t # old` (3 rows deleted), dropped `/*!40101 SET @x = … */;` and returned no rows for the `#`-headed SELECT; the new build deleted 1 row, ran the executable comment, and returned the count. On SQLite `/* see /* note */ SELECT 1; SELECT 2` ran nothing on HEAD and both statements now. Raised N-306 (dollar quotes on every engine).
- **N-218** · raised `2026-1014-1945-editor-context-menu` · value low
  dbc web's editor menu (`app.js editorMenu`) has three rows the TUI's
  (`tui/menu.go openEditorMenu`) lacks: **■ Stop** (dim with nothing
  running), **Paste** and **Redo**, and its Undo/Redo dim when there is
  nothing to undo. Port them to the TUI menu if parity is wanted; no one
  has asked.
  closed 2026-11-03, `2026-1103-1915-n218-tui-editor-menu-parity` (from the cats-todo backlog): all four ported to `openEditorMenu`. **■ Stop** (^K, after Run all as in dbc web's query tab) runs `cancelRun`, and is dim with "nothing is running or connecting" unless `ws.Busy()` or `ws.Connecting()` — the two things `Workspace.Cancel` stops, so the row is wider than the toolbar's Stop button, which follows `Busy` alone. **Redo** (⌥Z) follows Undo; both dim on an empty stack (`editor.CanUndo`/`CanRedo`). **Paste** reads the clipboard itself, since a menu row has no terminal paste key behind it: new `clip.Read` (atotto's `ReadAll`) on a command goroutine (`tui/paste.go`). With no local clipboard (SSH, a container) it falls back to an OSC 52 read (`tea.ReadClipboard`), logged first, since many terminals refuse reads by never answering. The text goes to the editor the menu was opened on (`clipReadMsg.ed`, `Model.pasteInto`), not the one on screen when it lands; an unasked-for `tea.ClipboardMsg` is ignored. The harness stubs `clipReader` to fail, so no test reads the real clipboard. Tests: `TestEditorMenuDimsIdleRows`, `TestEditorMenuUndoRedo`, `TestEditorMenuPasteLocal`, `TestEditorMenuPasteViaTerminal` (the reply lands in the asking tab after a tab switch), `clip.TestRead`. Not checked by hand: raised as N-246.
- **N-229** · raised `2026-1027-1934-live-snippets` · value low
  Snippets expand only in SQL documents: the TUI's editor, and query tabs
  in dbc web (`editor.js updateSnipCtx` skips a fixed-language document,
  so not script or pipeline tabs). Go snippets for script tabs would need
  a language field on a snippet (`userdata.Snippet`), so a SQL name does
  not fire in Go and the reverse. Nobody has asked.
  closed 2026-11-03, `2026-1103-1901-n229-go-snippets` (from the cats-todo backlog): `userdata.Snippet.Lang` (`LangSQL`, `LangGo`; `NormLang` reads "" as SQL and refuses anything else, `Snippet.For(lang)`, `GetFor`, `ListFor`). The file gains `lang TEXT NOT NULL DEFAULT 'sql'` by `ALTER TABLE … ADD COLUMN IF NOT EXISTS` on every open, which backfills old rows as SQL; an older dbc's insert gets the default and its upsert does not name `lang`, so its edit of a Go snippet stays Go. Names stay unique across languages (the name is the key everywhere: primary key, routes, rename; a name meaning two things would make the dialogs' edit/delete ambiguous). Four Go starters (`iferr`, `qry`, `exec`, `each`), seeded under their own meta flag `seeded_go` (SQL keeps `seeded`), so a store seeded by an older dbc gets them once, `ON CONFLICT DO NOTHING` sparing a user snippet of the same name. TUI: Tab, the popup and `pickSnippet` see SQL only (`editorLang`); the dialog lists every snippet, the other language's after the SQL ones, dimmed and tagged `Go`, and a pick of one is refused with where it expands; the form has a Language row (chips, `^L` toggles; the body's placeholder follows). Web: `editor.js snippetLang()` ("sql" for a query tab, "go" for a script tab, "" for pipeline/job JSON) drives the `dbcSnippetWord` key (`dbc.snippets.has(name, lang)`); `expand` takes `lang` and the server refuses a snippet of another language (400 naming where it expands); `complSnippets` (ws `/complete`) is SQL only, and the Go provider in `scripts.js` offers the Go rows through `editor.js snippetSuggestions` (main editor only, so a pipeline inspector's Go field gets none); the dialog ranks the document's language first, dims the rest with a `.snlang` tag and refuses their pick; the form has a Language select; the script tab's editor menu gained the snippets row. README (Live snippets: SQL and Go, the Go starters; Script tabs; keys table) and the F1 line updated. Tests: `TestSnippetsLang`, `TestStarterSnippetsLangs`, `TestSnippetsOldFile` (an old-schema file: column added, rows SQL, Go starters once, a user `iferr` kept), `TestSnippetsOpenLeavesFile` (the per-open DDL does not rewrite the file, which would make the TUI and web re-read each other on every Tab), `TestSnippetGoNotInSQL`, `TestSnippetFormLang`, `TestSnippetsLangAPI`, and `goSnippetsInScript` in the `web/e2e` script-tabs step (iferr⇥ under a tab indent with the mirror, `sel` not claiming Tab, `qr` → `qry` from the suggestion list, the Go dialog refusing `countof`). Full web e2e green.
- **N-228** · raised `2026-1027-1934-live-snippets` · value low
  Live snippets are reached by their exact name then Tab, or from Alt+S;
  the completion popup does not list them. Offer them there (a row per
  snippet whose name the word prefixes, marked as a snippet, picking it
  expands as Tab does) if names turn out hard to remember. Both UIs would
  need it: `sqlcomplete` results in the TUI, a completion item that runs
  the expand in Monaco. Nobody has asked yet.
  closed 2026-11-03: one merge for both UIs, `sqlcomplete.AddSnippets(res, buf, []Snippet)` (new `sqlcomplete/snippets.go`, `KindSnippet`), run by the caller that holds the store — the TUI's `openCompletion` and dbc web's `handleComplete` (not `conn-complete`: a pipeline field is no place for a snippet). A row per snippet whose name the word begins, case-blind, shortest first; none on an empty word, after a `.` (Tab's rule), or for a body that does not parse. The rows go after the first `snippetSlot` (3) SQL items — `up`+Tab still picks UPDATE, not `upd`, yet the rows stay on the popup's first page — with `Sort` keys (`prev+"\x01NNN"`) that keep that place in Monaco's sortText. Detail `snippet · <desc>`, Doc the body. TUI: glyph `§`; `complPick` on a snippet row calls `pickSnippet` (re-reads it by name, then `insertSnippet` over the word), so Enter's "only when it changes the text" rule still holds for an exact name. Monaco: `K.Snippet`, the body shown as SQL, and the item inserts the name then runs `snipCmd` (an `ed.addCommand(0, …)` in `bindKeys`) which expands the name ending at the caret through `expandSnippet`. README (Completion table, Live snippets) and F1 help updated. Tests: `TestAddSnippets`, `TestSnippetInCompletionPopup` (TUI: listed below row 0, drawn `§ countof`, the pick expands with stops live), `TestSnippetsInCompletion` (web: ws `/complete` has it, `conn-complete` does not), and step 5 of the `web/e2e` live-snippets step (pick from Monaco's widget with Enter, expansion and live stop).
- **N-242** · raised `2026-1031-1735-n240-sqlite-nocase-prefix` · value low
  An index whose key collation is not the column's own serves none of the
  column's =, ranges or sorts (they compare in the column's collation), yet
  the designer counts them (`catalog.go finds`, `Index.sorts`, `leads`).
  On SQLite an index on `(ref COLLATE NOCASE)` over a plain `ref TEXT`
  serves only the case-blind LIKE (`EXPLAIN QUERY PLAN`: `ref = 'x'` SCAN,
  `ORDER BY ref` a temp b-tree), so with it alone the ⚡ shows fully lit;
  the ⚡ title's "beside this one" steers away from replacing the plain
  index. Postgres probably has the same gap for an explicit `COLLATE "C"`
  index on an `en_US` column (`OrderC` is counted for ranges and sorts;
  unchecked). The fix needs each key column's own collation: on Postgres
  `pg_attribute.attcollation`; SQLite has no pragma for it, so parse the
  CREATE TABLE, or probe — `SELECT count(*) FROM (SELECT ref FROM t WHERE 0
  UNION SELECT 'a' UNION SELECT 'A')` is 1 only under NOCASE (a compound
  compares in its leftmost term's collation). Nobody has hit it.
  closed 2026-11-03, `2026-1103-1726-n242-recollated-index-keys`: the listing gains a tenth column, `recoll`, read into `db.Index.Recollated` (per key column, parallel to `Cols`; nil when none is). Postgres compares the key's collation OID with `pg_attribute.attcollation`, as the planner's `IndexCollMatchesExprColl` does — so even `COLLATE "C"` in a C-default database is foreign to a default-collated column (checked on postgres:17: `=`, `>`, `ORDER BY` all seq-scan/sort; the LIKE uses the index, and so does a `text_pattern_ops` key in another collation). SQLite probes instead of parsing the CREATE TABLE (`db.sqliteRecoll`): the listing's tenth column carries the key's collation name, and `Indexes` asks every key column's own in ONE statement of paired UNION probes ('a'/'A' is 1 row only under NOCASE, 'a'/'a ' only under RTRIM); a key in a custom collation is not judged, and a failed probe leaves every key as its column's (the reading before). The designer: `finds` gives a recollated key no = or range but keeps its prefix (`btreePrefix(order)`); `Index.sorts` refuses one anywhere in `[0, to)`, the equalities before the sort included; `leads` still counts it (it starts with the column), and the join rule now asks `finds(eq)` instead of `leads`, its why naming the index via `unserved` (new case: "keeps it in another collation than ref's own"). The card gains `ColView.NoEq`; the ⚡ dims on it and its title says "starts with can use it, not =, IN or ranges — … they need an index on (ref) without the COLLATE". README updated. Tests: `TestIndexesOnSqlite` (recollated both ways, an RTRIM column, a name with a quote and a dot), `TestBuildIndexes`, `TestIndexesQueryOrderColumn`, `TestSqliteRecoll` (new: one probe per column, a failed probe), `TestRecollatedIndex` (new: card, =, prefix, sort, sort after a recollated equality, join; SQLite NOCASE, Postgres C, Postgres en_US-on-C), `TestDesignerSQLitePrefixIndex` (the NOCASE index alone and a BINARY one on a NOCASE column, against `EXPLAIN QUERY PLAN`), `TestLiveDesigner` (the C-collated step now also checks `=` and a range are not index-served), and the `web/e2e` designer step, whose fixture's `(country COLLATE NOCASE)` on a plain `country` was this very case and expected the fully lit ⚡. The `finds` and `sorts` halves and the Postgres column each fail their tests when reverted alone.
- **N-226** · raised `2026-1024-1437-sql-format` · value low
  Format (`sqlsplit.Format`, TUI ⌥⇧F, web Shift+Alt+F) always upper-cases
  keywords. Offer keeping their case (a config key or a second menu row)
  if anyone wants lower-case SQL kept lower-case; nobody has asked yet.
  closed 2026-10-31, `2026-1031-1751-n226-format-keyword-case`: a config key, `format_keywords = "upper" | "lower" | "keep"` (default upper), read by both editors — chosen over a second menu row since the case is a house style, not a per-format pick. `sqlsplit.FormatOptions{Keywords KeywordCase}` with `Dialect.FormatWith`/`FormatSpanWith` (the zero value is the old output, so `Format`/`FormatSpan` are unchanged); `fmtLex` now leaves keywords as written and `KeywordCase.apply` sets the case before the tree is built, so layout is the same in every case and only keywords are touched (identifiers, strings, comments, dotted names like `t.key` never). `ParseKeywordCase`/`String` are the one vocabulary; `config.checkFormatKeywords` warns on a typo and uses upper; `Config.FormatOptions()` (nil-safe) feeds `tui/format.go` and `web/grid.go handleFormat` (server side, so the page needed no change). README and `dbc.example.toml` updated. Tests: `TestFormatKeywordCase`, `TestParseKeywordCase`, `TestFormatKeepsTokensAndSettles` (all three cases; keep changes no token's text), `TestLoadFormatKeywords`, `TestFormatKeywordCaseFromConfig` (TUI), `TestFormat` (web, keep). Checked in a fresh `dbc web` build with `format_keywords = "keep"`.
- **N-240** · raised `2026-1030-1553-n236-pg-prefix-index-opclass` · value low
  On SQLite the designer still counts a plain index as serving a
  *starts with* (`catalog.go finds`: a prefix is served off Postgres). But
  SQLite's LIKE ignores the case of A–Z by default (`case_sensitive_like`
  off), so it uses only an index with `COLLATE NOCASE` for `LIKE 'ab%'`;
  a plain (BINARY) one is never used (`EXPLAIN QUERY PLAN`: SCAN). The
  size rules never speak on SQLite (no row estimates), so what shows is
  the ⚡ over-promising. The fix: read each key column's collation in the
  SQLite listing (`pragma_index_xinfo`'s `coll`, keys only) into
  `Index.Order`, count a prefix only on a NOCASE one, and say so in the ⚡
  title. Nobody has bumped into it.
  closed 2026-10-31, `2026-1031-1735-n240-sqlite-nocase-prefix`: the SQLite listing reads `pragma_index_xinfo` (key columns only, by its `key`, so the rowid and a WITHOUT ROWID table's trailing primary key are cut) and writes `nocase` for a NOCASE key column — named in the index, inherited from a column declared NOCASE, the name in any case — carried as `Index.Order` (`db.OrderNocase`). `Catalog.btreePrefix` says per engine which b-tree order serves a prefix: byte order on Postgres (as before), NOCASE on SQLite, any on MySQL; `finds` asks it. On SQLite `ruleFilterIndex` writes `(…, ref COLLATE NOCASE)` and says why (`unserved`, the why), though it needs row estimates SQLite never has. The ⚡ title on SQLite: "SQLite's LIKE ignores the case of A–Z, so a starts-with needs an index on (ref COLLATE NOCASE), beside this one for = and ranges". README updated. Tests: `TestIndexesOnSqlite` (new: the listing on a real SQLite), `TestIndexesQueryOrderColumn`, `TestPrefixIndex` (SQLite cases), `TestDesignerSQLitePrefixIndex` (new, workspace: the card against `EXPLAIN QUERY PLAN` of the designer's own SQL on modernc, the rule's fix run as written, an escaped prefix, a NOCASE column), the `web/e2e` designer step (the ⚡ class and title on a SQLite card). Each half fails its tests when reverted alone. The reverse over-promise — a NOCASE key on a BINARY column counted for =, ranges and sorts — raised as N-242.
- **N-239** · raised `2026-1029-1937-n237-import-summary-join` · value low
  A design with a summary and nothing ticked writes `SELECT *` (`sql.go
  selectList`: the stars skip the summary, and a single star is written
  as `*`), so the result also shows the summary's own columns: its key
  and the `count` the generator puts in an empty derived table. Writing
  the parent's `o.*` whenever a summary is on the canvas would show only
  the tables read into the result, as the comment there says; the import
  could then read that `o.*` back (it refuses `*` over a summary today).
  Contingent on someone running a summary with no columns ticked.
  closed 2026-10-31, `2026-1031-0204-n239-summary-no-columns-stars`: with nothing ticked and a summary on the canvas, the generator writes the other tables' stars even for one table (`sql.go selectList`: `o.*`, never `*`); `*` stays for designs without a summary. The import reads stars covering every FROM table but the summary as nothing ticked (`import.go selectList`; it read `o.*` as each of o's columns before, so the design wrote other SQL), and `ORDER BY 1` against them counts those tables' columns alone. `*` and `p.*` over a summary are still refused, the reason now naming the stars to write (`write o.* for the other tables' columns`). README's import paragraph says so. Tests: `TestSummaryJoin` (the `o.*` statement), `TestImportRoundTrip` (one and two tables beside a summary, nothing ticked, all four dialects), `TestImportHandWritten` (`o.*` with `ORDER BY 1 DESC`), `TestImportRefuses` (`*`, `p.*`, `o.*, p.*`, the message), `TestLiveDesigner` (a hand-written `o.*` over a summary, same rows as its design on Postgres 17 and MySQL 8.4; against the old generator it shows the summary's `order_id|count` on every row). Each half fails its tests when reverted alone.
- **N-238** · raised `2026-1029-1920-n235-like-escape-split` · value low
  sqlsplit's scanner still honors `\'` in every dialect (`skipQuoted`,
  MySQL's rule), so on Postgres, SQLite and bytdb any string literal ending
  in a backslash runs on past its quote. The designer no longer writes one
  for a LIKE's escape (N-235), but it still writes one for an equality
  value ending in `\` (`x = 'a\'`) and, on SQLite, for an ends-with value
  ending in one (`LIKE '%a\' ESCAPE '!'`); typed SQL can hold one anywhere.
  Split then merges that statement with the next, and the editor colors
  what follows as a string. The fix is a dialect-aware scan: `skipQuoted`
  taking the engine's rule (`''` only, except on MySQL), with a driver
  passed to Split and Lex by their callers (the TUI editor, workspace
  `pick`, headless `-f`, migrate, pipelines, codehl). Nobody has hit it;
  it takes a value ending in a backslash.
  closed 2026-10-31, `2026-1031-0158-n238-dialect-aware-scan`: `sqlsplit.Dialect` (`dialect.go`) — Generic (the zero value, the old rule: `\` escapes in every `'…'`), Postgres and bytdb (`''` only, `\` escapes in an `E'…'` standing as a token), MySQL (`\` everywhere), SQLite (`''` only); `DialectOf` reads config, canonical and fence-tag names. `skipQuoted` takes it, and `Split`, `Lex`, `HasKeyword`, `Verbs`, `Folds`, `Format`, `FormatSpan` are its methods; the package-level functions stay as Generic's, so a caller with no engine reads SQL as before. Generic over the strict rule for an unknown engine because it misreads only a string ending in a backslash, where the strict rule would misread every MySQL `'it\'s'`. Callers now pass their engine: `workspace.Pick`/`PickAll`/`StmtRange` take one (`Workspace.Dialect`, the active connection's), so the TUI's marker, menu and run, the TUI editor's coloring (`editor.setDialect`, which drops the cached highlight), ⌥⇧F and F12/F2 all agree; dbc web's `/stmt`, `/folds`, `/format`, `/picks` read a `driver` the page sends (`dbc.state.driver`), its run, design import and symbol lookup the tab's workspace; headless `-f` and `explain` (`connDialect`; explain now loads the config before counting statements), `runs --sql` (bytdb), migrate (`migrate.Dialect` carries its scan; `Load`/`ParseFile` take it, and the dialect is resolved before the files are read), `sql.exec`/`sql.write` setup (the conn's `etl.Engine.Dialect`), `sdb` DDL logging, `etl.Copy`'s Query check, `designer.Import`, `sqlcomplete` (Complete, Rename, `Resolve` now takes a dialect), and db's run path (`isQuery` — a Postgres/bytdb `INSERT … VALUES ('a\') RETURNING` ran as an Exec and dropped its rows — `isRead` for the session's stateful flag and explain). codehl's `LexDialect` reads a SQL block as its fence tag's engine, else the connection's; hl.js mirrors it (`dbc.hl(tag, code, driver)`). Left on Generic, as they read keywords or comments ahead of any string, or are best-effort: `txControl`, `db.IsRead`/`ChangesRows`, db's and explain's `sqlWords`, `explain.skipLeadingComments`, sqlcomplete's `quotedName`. Tests: `TestDialectSplit` and the other `sqlsplit/dialect_test.go` cases (per engine: split, Lex agreeing with Split, RETURNING, folds, format, `E'…'`, a word ending in e), `TestPickDialect`, `TestRunEditorDialect` (SQLite runs the caret's statement and Run all runs both), `TestBackslashValuesSplit` (the designer's `= 'a\'` per engine and SQLite's ends-with split from a following statement; Import sees two statements), `TestSplitsAsTheEngine` (a migration seeding `'C:\'` then a CREATE applies on SQLite and bytdb), `TestBytdbReturning` (the backslash value comes back as a row; fails with the old reading), `TestCompleteAfterBackslashString`, `TestHighlightFollowsDialect`, `TestLexDialect`, and web e2e `backslashSplit` (on SQLite the marker sits on line 2, the menu says Run statement 2/2, Run runs it; fails when the page omits the driver); hl.js checked under node. Real binary: `-f` of `SELECT 'a\' AS v; SELECT 2 AS n` gives both results on the SQLite and bytdb demos (before: SQLite returned only `n`, bytdb a syntax error), and `explain` of it says it holds 2 statements (before: a SQLite plan-parse error).
- **N-236** · raised `2026-1029-1718-n231-n232-n233-designer-import-saved-icase` · value medium
  The designer treats *starts with* as served by a b-tree index on the
  column (`lint.go sargable`) and its fix is a plain `CREATE INDEX … (col)`.
  On Postgres that index serves `LIKE 'abc%'` only under the C collation;
  in any other (the usual `en_US.UTF-8`) it needs `text_pattern_ops` (or
  `COLLATE "C"`), so the advice is wrong and the ⚡ mark over-promises. The
  fix: on Postgres, count a b-tree for a prefix only when its operator
  class is a pattern one (the index listing would need `indclass`), and
  suggest `CREATE INDEX … (col text_pattern_ops)` for a starts-with.
  Nobody has bumped into it yet.
  closed 2026-10-30, `2026-1030-1553-n236-pg-prefix-index-opclass`: the Postgres index listing reads each key column's operator class and collation (`db/indexes.go`, a ninth column: `pattern` for a `*_pattern_ops` class, `c` for a C-ordered collation — libc C/POSIX, any builtin one, or the database default by `datlocprovider`/`datcollate`, read through `to_jsonb` so Postgres 11–14 still run it — else `''`), carried as `Index.Order`. `Catalog.finds` asks per kind of filter: a b-tree serves = always, a range unless pattern, a prefix on Postgres only when pattern or `c`; hash serves = only; SP-GiST and a trigram index serve a prefix. `ruleFilterIndex` uses it, names an index that starts with the column but cannot serve it and why (`unserved`), and for a column filtered only by a starts-with writes `(col text_pattern_ops)` (`bpchar_pattern_ops` for char(n)). The reverse is counted too: a pattern index serves no range, and no sort (`Index.sorts`, `ruleSortIndex`). The card's ⚡ is dimmed with a title saying which filters its index serves (`ColView.NoPrefix`, `NoRange`). README updated. Tests: `TestPrefixIndex`, `TestBuildIndexes`, `TestIndexesQueryOrderColumn`; `TestLiveDesigner` grows `qd_orders` to 20k rows, runs the rule's own fix, and checks the rule, the card and EXPLAIN agree for the pattern, plain and `COLLATE "C"` indexes — passed on Postgres 17 under en_US.utf8, a C database, a builtin C.UTF-8 one and an ICU one with `datcollate` C, and on MySQL 8.4. The same over-promise on SQLite (a plain index serves no case-blind LIKE) raised as N-240.
- **N-237** · raised `2026-1029-1718-n231-n232-n233-designer-import-saved-icase` · value low
  Opening SQL as a design refuses a derived table, so the designer's own
  *summarize* join (`LEFT JOIN (SELECT key, sum(…) … GROUP BY key) s ON …`)
  cannot be read back: ⇪ Query, then ◇ Open as a design, round-trips every
  other shape (`TestImportRoundTrip`) but not that one. Reading it means
  matching the derived table's select list to aggregates of one table and
  mapping `s.sum_x`, `COALESCE(s.count, 0)` and the re-aggregated forms
  back to refs. Contingent on summarized designs being edited by hand.
  closed 2026-10-29, `2026-1029-1937-n237-import-summary-join`: a derived table in FROM is parsed (`importparse.go parseFrom`, `fromItem.sub`) and bound as a summary when it is the generator's shape (`import.go summaryItem`): LEFT JOIN, one table with its filters inside, grouped by exactly the key columns it is joined on with one earlier table, and nothing else in its ON; the derived alias becomes the canvas table's. The outer statement's summary columns are read in the generator's forms (`summaryRef`): `s.sum_x`, `s.min_x`, `s.max_x`, `s.avg_x`, `s.count_distinct_x` and `COALESCE(s.count, 0)` per row; `sum(s.sum_x)`, `min`, `max`, `COALESCE(sum(s.count), 0)` and `sum(s.sum_x) * 1.0 / NULLIF(sum(s.count_x), 0)` per group, with `summaryForms` refusing a form that does not match how the generator will group. Hand-made names are kept as output aliases. Everything else is refused with the fix: an inner join, no GROUP BY, grouped by more than joined on, HAVING/LIMIT inside, two tables inside, `*` over a summary, a summary column in another join, a bare count, COALESCE of a sum, an average of averages, a form that does not match the grouping. Column lookup split into `colRef` and `column` so a summary's columns are never read as a table's. README's import paragraph updated. Tests: `TestImportRoundTrip` (three summary designs on all four dialects), `TestImportHandWritten` (two), `TestImportRefuses` (19 summary cases), `TestLiveDesigner` (two hand-written summaries, same rows as their designs on Postgres 17 and MySQL 8.4), `TestDesignImportRoute` (the route on SQLite, rows checked). The no-columns summary's `SELECT *` raised as N-239.
- **N-235** · raised `2026-1029-1718-n231-n232-n233-designer-import-saved-icase` · value medium
  sqlsplit's scanner honors a backslash before a quote in every dialect
  (`skipQuoted`, MySQL's rule), so a Postgres string ending in a backslash
  runs on past its quote — and the designer writes exactly one, `ESCAPE
  '\'`, for any LIKE whose value holds `%`, `_` or `\`. With that SQL in a
  query tab (⇪ Query, or typed) beside another statement, Split sees one
  statement where there are two (checked: `… ESCAPE '\'\n AND x = 'a';
  SELECT 2` splits as one), so Ctrl+Enter runs both, and the editor colors
  what follows as a string. The cheap fix is in the generator: on Postgres
  and SQLite write `ESCAPE '!'` (escaping `!` itself), which no scanner
  misreads; bytdb accepts only `\` and MySQL's `'\\'` scans correctly, so
  both keep theirs. The import already reads any one-character ESCAPE. A
  dialect-aware split is the deeper fix, but the editor has no dialect.
  closed 2026-10-29, `2026-1029-1920-n235-like-escape-split`: the generator picks its LIKE escape per engine (`sql.go likeEscape`): Postgres and bytdb escape with `\` and write no ESCAPE clause (backslash is their default, and bytdb's only one), MySQL keeps `ESCAPE '\\'`, SQLite writes `ESCAPE '!'` (escaping `!` itself; its `\` is plain text there). Not `ESCAPE '!'` on Postgres as proposed: there a value's own backslashes would be written single, so an ends-with value ending in one would leave a lone `\` before the quote again, while backslash escaping always pairs them. bytdb could not keep `ESCAPE '\'` either: the scanner misreads it there too. Literals ending in a backslash in general are raised as N-238. Tests: `TestLikeEscapeScans` (each engine's exact LIKE, and it splits from a following `SELECT 2`; fails on Postgres, bytdb and SQLite against the old generator), `TestLikeEscapeRunsOnSQLite` (SQLite runs the `!` patterns for contains/starts/ends, with and without ignore case, against Go's matching), `TestImportRoundTrip` (a value with `!` and `\`), `TestLiveDesigner` (a backslash value matched as itself on Postgres 17 and MySQL 8.4); bytdb's no-clause pattern checked in the real binary (`-f`, the next statement run on its own).
- **N-233** · raised `2026-1028-1242-query-designer` · value low
  The designer's contains, starts with and ends with filters write plain
  LIKE. That is case-sensitive on Postgres, case-insensitive on SQLite for
  ASCII only, and set by the collation on MySQL. An "ignore case" toggle
  could write ILIKE on Postgres and `lower(col) LIKE lower(…)` elsewhere.
  The index rule would then need to name an expression or trigram index.
  Nobody has asked.

  closed 2026-10-29, `2026-1029-1718-n231-n232-n233-designer-import-saved-icase`: a filter's **ignore case** (`Filter.IgnoreCase`, the filter row's checkbox on contains, starts with and ends with) writes `ILIKE` on Postgres and bytdb and `lower(x) LIKE lower(v)` on MySQL and SQLite, with the escape kept (`sql.go like`); the story says "ignoring case", and on SQLite "the case of A–Z". The index rules follow (`lint.go ruleContains`): a folded starts-with no longer counts as served by a b-tree (`filterCols`), and a new rule, `ignore-case-like`, says so on a big table. On Postgres its fix is a trigram index; on MySQL it is an index on `lower(x)` or, for a `_ci` column, matching case ("Match case instead" is offered everywhere). A listed GIN or GiST index on the column is taken for a trigram one, which now quiets `leading-wildcard` too (`Catalog.trigram`); on MySQL an expression index the listing cannot name keeps the rule quiet (`Catalog.exprIndex`). Tests: `TestIgnoreCase`; `TestLiveDesigner` runs ends-with and escaped contains ignoring case on Postgres 17 and MySQL 8.4 to the same rows.
- **N-232** · raised `2026-1028-1242-query-designer` · value low
  A design lives only in its tab (`tabs.design` in `web.bytdb`), so
  closing the tab loses it. ⇪ Query keeps the SQL, but not the design.
  Named designs that outlive a tab (a list to reopen from, or a file
  beside saved queries) would cover it. Contingent on designs being
  reused.
  closed 2026-10-29, `2026-1029-1718-n231-n232-n233-designer-import-saved-icase`: **saved designs**, a `designs` table in `web.bytdb` (`Store.SaveDesign`, `Designs`, `DeleteDesign`; routes in `web/designs.go`, the name in the body since rweb hands path params over undecoded). **⤓ Save as…** in the designer's bar (and the tab menu) names a design; the tab takes the name as its title and keeps it (`Tab.DesignName`, `DesignRev`), and every save of the tab writes the named design too, as a console's text is written. Each save names the revision it was read as, so a save over a design another window changed or deleted is refused (409/404) and the tab lets go of the name, keeping its copy (`app.js designNameLost`). **⤒ Open…** / `Alt+Shift+D` lists them (filter, SQL preview, Enter opens on the design's connection, `Alt+D` deletes); renaming the tab renames the design. Closing a design kept only in its tab now asks (Save as… and close · Close without saving · Keep it open). A design's save timer is now per tab. Tests: `TestSaveDesignStore` (file and memory stores), `TestDesignsAPI`, and e2e step "query designer" part 6 (ask on close, save as, close silently, Alt+Shift+D reopens).
- **N-231** · raised `2026-1028-1242-query-designer` · value low
  A design writes SQL, but SQL can't be opened as a design. Importing a
  query (tables, FK-shaped joins, columns, simple filters, sorts, limit)
  would let the guide and the story judge an existing query. A statement
  the designer can't express (a CTE, a window, a subquery that isn't
  EXISTS) would be refused with the reason. `sqlsplit`'s scanner is a
  start; a real parse is the work. Nobody has asked.
  closed 2026-10-29, `2026-1029-1718-n231-n232-n233-designer-import-saved-icase`: **◇ Open as a design** (a query tab's editor menu) opens the statement Run would pick as a design (`designer.Import`, `POST …/design/import`). A dialect-aware lexer and a small recursive-descent parser (`designer/importparse.go`) feed a binder (`designer/import.go`) that maps one SELECT onto a design against the catalog: tables (case-folded, default schema first), JOIN/LEFT/RIGHT/FULL/CROSS/comma with ON pairs or USING, ON filters kept in the join, columns, `*`, aggregates, DISTINCT, filters of a column against values (incl. OR groups, BETWEEN, IN, IS NULL, LIKE/ILIKE/`lower()` shapes), HAVING, ORDER BY (ordinals and output names), LIMIT/OFFSET/FETCH and MySQL's `LIMIT m, n`. It reads some spellings in the designer's terms, each with a note: EXISTS/NOT EXISTS → has any/has none, `x IN (SELECT …)` → has any, `a.x = b.y` in WHERE → an inner join, adjacent `>= a AND < b` on dates → range/year/day, the engines' "last N days" → in the last N days, `(x op v OR x IS NULL)` → or empty, GROUP BY without an aggregate → DISTINCT. Anything else is refused with the reason and its line: CTEs, set operations, windows, derived tables, CASE, functions of a column, column-vs-column comparisons, `NOT IN (SELECT …)`, parameters, and a RIGHT/FULL JOIN the breadth-first FROM would reorder (checked against `plan`). Joins get their foreign key's name; tables are laid out by depth and the view fits on first show. It does not use sqlsplit's scanner, which honors `\'` in every dialect and misread the generator's own Postgres `ESCAPE '\'` (raised as N-235). Tests: `TestImportRoundTrip` (every design shape the generator writes, read back to the same SQL on all four dialects), `TestImportHandWritten`, `TestImportRefuses` (22 refusals and the line), `TestDesignImportRoute` (SQLite, the imported SQL run to the hand-written rows), `TestLiveDesigner` (six hand-written queries and their imported designs return the same rows on Postgres 17 and MySQL 8.4), e2e step part 7.
- **N-216** · raised `2026-1014-1603-encrypt-saved-passwords` · value low
  Only `connections.toml` encrypts its DSNs (`config/secret.go`). A
  `config.toml` or `dbc.toml` DSN with an inline password stays plain:
  `Load` does not decrypt an `enc:v1:` value, and there is no command that
  makes one. A `dbc encrypt` (prints the envelope for a DSN typed or piped
  in, made with `connections.key`), with `Load` opening `enc:v1:` values
  through the same `openDSN`, would cover it. Contingent on someone keeping
  inline passwords in the config file rather than in `${VAR}`s.
  closed 2026-10-25, `2026-1025-2227-n216-encrypt-config-dsns`: `dbc encrypt` (`encryptcmd.go`) reads one DSN — a no-echo prompt on a terminal, else stdin; never an argument, so it stays out of shell history — and prints its `enc:v1:` envelope via `config.SealDSN`, which takes the saved-connections writers' lock and makes `connections.key` if none exists. `Load` opens envelopes through `configKey` (`config/secret.go`) with the same key, before `ExpandDSN`, so an envelope may hold `${VAR}`s; it only reads the key, so a missing or wrong key fails the load and names the connection, and a config with no envelope needs no key. README (Configure connections), `dbc.example.toml`, the dbc skill and the cats completions cover it. Tests: `TestLoadOpensConfigEnvelope`, `TestLoadConfigEnvelopeFails`, `TestLoadPlainConfigNeedsNoKey`, `TestReadDSN`; checked in the real binary (sqlite envelope runs, missing key fails, pty prompt does not echo); `go test ./...` passes. Same day, the ad-hoc `--dsn` accepts an envelope too (`addAdHocConn` → `config.OpenDSN`, after the flag checks; not `${VAR}`-expanded, as no `--dsn` is); test `TestAdHocDSNEnvelope`.
- **N-222** · raised `2026-1022-1322-new-query-console-from-conn` · value low
  TUI parity for dbc web's connection-menu **New query console**
  (`conns.js` → `dbc.cmd.newConsoleTab`). It opens a new query tab on the
  right-clicked connection, showing a NEW, empty console of its database
  rather than the first unshown one. The TUI's connections menu
  (`tui/connform.go`) has no such row; with query tabs, the TUI equivalent
  would open a tab on that connection and give it the next free console
  name. Nobody has asked for it in the TUI.
  closed 2026-10-22, `2026-1022-1336-n222-tui-new-query-console`: the TUI's connections menu has **New query console on <conn>** on every row (`connMenuItems`). It opens a tab on that connection through `newConsoleTab`, which is `openNewTab(nil, conn, fresh=true)`; `newTabIn` now wraps `openNewTab` too. `openTabConsole(conn, fresh)` then takes the next free console name instead of reusing an unshown one. With 9 tabs the row is dimmed and gives `tabsFullWhy`. The README covers it for the TUI and web. Test: `TestNewQueryConsoleFromConnMenu`, which fails with `fresh` off; `go test ./...` and the TUI e2e suite pass.
- **N-211** · raised `2026-1014-1547-failed-connects-groups-conn-clicks` · value high
  `dbc tutorial` is missing its workspace's `dbc.toml`. The `.gitignore`
  rule `dbc.toml` (meant for the repo root's) also matches
  `tutorial/workspace/dbc.toml`, so the tutorial's commit (d0766e0) never
  included it. Lesson 0 cannot be written, and `go test ./tutorial` fails
  on a clean checkout (`TestTutorialEndToEnd`, `TestWorkspaceMatchesDoc`,
  `TestLessonFilesEmbedded`, `TestInitAndWriteFile`). Anchor the rule
  (`/dbc.toml`) and commit the file — from the session that wrote it, or
  rewritten from the tutorial doc's `dbc.toml` section.
  closed 2026-10-19, `2026-1019-1728-n211-tutorial-dbc-toml`: `.gitignore`'s `dbc.toml` rule is now `/dbc.toml`, so it ignores only the repo root's config, and `tutorial/workspace/dbc.toml` is committed. It was rewritten from the doc's `dbc.toml` block, the source `TestWorkspaceMatchesDoc` holds it to byte for byte. No other `dbc.toml` exists in the tree, so the narrower rule un-ignores nothing else. Test: `go test ./tutorial` passes (all four named tests), including from a fresh clone.
- **N-210** · raised `2026-1011-0054-n179-n203-n208` · value low
  The pipeline canvas's lane drag (N-179) does not scroll the canvas when
  the pointer nears its top or bottom edge, so a lane can only be dragged
  as far as the visible part of the stage; a long pipeline needs zooming
  out or ⊡ Fit first. Add edge auto-pan (the stage's `tx/ty`, as a pan
  drag sets them) if someone drags lanes across a pipeline taller than
  the canvas.
  closed 2026-10-11, `2026-1011-1400-n210-lane-autopan`: a lane held within 40px of the canvas's top or bottom edge (or past it, since the pointer is captured) pans the stage's `ty` on animation frames, up to 900 px/s and linear in the depth into the zone. It keeps panning while the pointer is still and stops when the pipeline's end is 12px inside the canvas (fit's margin). A view already panned past that bound is not snapped back. The lane now follows the pointer in stage coordinates (`stage.toStage` at press and now, `laneFollow`) instead of by screen distance, so it stays under the pointer through an auto-pan and through a wheel pan or zoom mid-drag (a canvas wheel listener re-follows). Found while testing: a pipeline check landing mid-drag (500ms after an edit) redrew the canvas and dropped the lifted lane and its bar. `check` now skips the canvas redraw while a lane is held; the drag's end redraws. Test: the e2e `pipelineLaneDrag` holds a lane at each edge of a twelve-lane pipeline, checks the pan stops at the bound and that the lane lands last, then first; it fails on the old JS.
- **N-187** · raised `2026-1009-1449-phase-5-tui-pipelines-jobs` · value low
  Every run listing reads every record file whole
  (`userdata.ListRuns` → `readHead` unmarshals each), whatever the
  filter's limit: `dbc runs`, dbc web's Runs view, the TUI's Runs list.
  The TUI's list re-reads only when `userdata.RunsStamp` moved, but that
  is every 2s while another process runs a job (its record is rewritten).
  With `runs_keep` 200 per name and many names this grows; reading only a
  record's leading bytes (the header fields come first) or a per-name
  index would bound it. Contingent on a `runs_dir` big enough to notice.
  Updated 2026-10-10 (`/next-list`): the record's head is not all stored
  fields. `RunHead.Rows` is summed by `readHead` from
  `pipelines[].fragments[].rows`, so reading only the leading bytes would
  also mean writing Rows into the header. `Log` comes last in `jobs.Run`,
  so a read could at least stop before it.
  closed 2026-10-11, `2026-1011-1341-n188-n187`: an in-process cache of record heads in `userdata` (`heads`, read by `readHeads`), so a listing parses only the records written since this process last listed. A head stays good while its file has the same identity (`os.SameFile`), size and modification time. `writeAtomic` renames a new file in on every write, so a rewrite is always a new file. `forget` drops the heads of pruned records on each directory read. Neither proposed fix was taken. A Limit cannot cut the reads short, because it keeps the newest by Started and an id's local wall-clock second can be out of order (the hour a clock falls back, a change of zone). Reading only a file's leading bytes would need Rows written into the header. The long-lived listers gain (the TUI's Runs list, dbc web's Runs view); a one-shot `dbc runs` still parses everything once. Measured on 4,000 records (20 names × 200) with logs: a 200-row listing took 482 ms cold and about 13 ms cached. Test: `userdata.TestRunHeadsCache`.
- **N-208** · raised `2026-1011-0035-scripting-etl-tutorial` · value low
  Two small stats oddities from the tutorial runs: `dbc -t json script`
  writes `"duration": "0s"` for each shown result while the text banner
  has the real time (`80µs`); and a `--preview` stats line counts rows in
  oddly, `src 0→4, paid 2→2` where `paid` received 4 (the inserted
  `rows.limit` seems to be counted before the transforms). Check both and
  make the numbers agree with what moved.
  closed 2026-10-11, `2026-1011-0054-n179-n203-n208`: both checked; both were presentation. (1) The JSON envelope (`export.jsonAll`) rounded a result's duration to the millisecond and the banners to 10 µs, so anything under half a millisecond was `"0s"` in JSON. One helper now, `export.durText`, for both: `-t json script` and multi-statement headless SQL say `"20µs"` where the banner does. (2) The counts were right; their order misled. `previewShape` appended the spliced `limit.preview` after every other node, so the stats read `src 0→4, paid 2→1, …, limit.preview 4→2`: the source read a whole batch (4) and the limit passed 2, which is exactly what `paid` took in. The item's "paid received 4" was a misreading caused by that order. The limit is now inserted right after the source in the node list, so the line reads `src 0→4, limit.preview 4→2, paid 2→1, …` and the log's shape `sql.read → rows.limit → rows.filter → …`. Node stats are matched by id everywhere (web canvas, TUI, record merge), so nothing depended on the position. The tutorial's preview log line is updated. Tests `export.TestJSONDurationMatchesBanner`; `pipeline.TestRunPreview` checks the order and that the filter's in equals the limit's out. Checked in a fresh build.
- **N-207** · raised `2026-1011-0035-scripting-etl-tutorial` · value low
  Headless SQL on SQLite reports a stale rows-affected for DDL: in a
  multi-statement run, a `CREATE TABLE` right after an `INSERT … 4 rows`
  shows "4 rows affected" (the driver's `changes()` carries over). Report
  0 (or nothing) for DDL statements, at least on SQLite.
  closed 2026-10-11, `2026-1011-0054-n179-n203-n208`: SQLite only, in `db.Manager.run`, the one Exec path for headless, the TUI, dbc web and scripts. The driver's RowsAffected is `sqlite3_changes()`, which only INSERT/UPDATE/DELETE set and nothing resets. So when the count is non-zero, the statement's main verb (`sqlsplit.Verbs`, so a `WITH … DELETE` counts) is not one of insert/update/delete/replace, and the connection is SQLite, it reports 0. Not applied to other engines, whose DDL counts are their own (MySQL's `CREATE TABLE … SELECT`, Postgres's `CREATE TABLE AS` report the rows copied); bytdb checked in a fresh build, already 0. Test `db.TestSqliteDDLRowsAffected` on a pinned session: CREATE/INDEX/DROP/ALTER/VIEW after writes give 0, while INSERT, REPLACE, UPDATE and WITH … DELETE keep their counts. Checked in a fresh build: the item's run now reads 0, 4, 0, 0.
- **N-206** · raised `2026-1011-0035-scripting-etl-tutorial` · value low
  `${run.id}` is empty when a script runs a pipeline
  (`s.RunPipelineNamed`/`s.RunPipeline`): documented in
  `pipeline.RunVars`, but easy to trip on. The tutorial's audit table
  first keyed on it and failed with a duplicate key on the second script
  run. Either give script runs an id of their own (same format, trigger
  `script`) or have `pipeline.Check` warn when `${run.id}` appears in a
  `sql.exec`/`sql.write` key position. At least say it in the README's
  run-values list.
  closed 2026-10-11, `2026-1011-0054-n179-n203-n208`: script runs get an id of their own. `pipeline.runValues` defaults `run.id` to `pipeline.RunID(start)`, the jobs engine's format (`20261009-020000-7f3a`; `jobs.newID` now calls it, so there is one generator). The engine always passes its record's id, which wins. `sdb.S.RunPipelineSpec` (and so `RunPipeline`/`RunPipelineNamed`) sets `run.trigger` to `script` unless the caller's `opt.Run` names one, on a copy of the map. The id names no record, since a script's pipeline run leaves none, but it is unique per run, which a key needs. `RunVars["id"]` and README's run-values list say so; the tutorial's `run.id` note is rewritten and its pitfalls row dropped. Test `sdb.TestRunPipelineRunValues` (two runs: two distinct ids of the format, trigger script; given values kept).
- **N-205** · raised `2026-1011-0035-scripting-etl-tutorial` · value low
  A whole-pipeline `--preview` fails on a fresh database when a later
  fragment reads a table an earlier fragment creates (a preview writes
  nothing, earlier sinks included): "the side query: no such table" from
  `lookup`. As designed, but the error does not say why; in a preview,
  add a hint ("earlier fragments write nothing in a preview; run once, or
  `--fragment`"), or have `pipeline.Check`/the preview warn when a node
  reads a table a preceding `sql.write` creates.
  closed 2026-10-11, `2026-1011-0054-n179-n203-n208`: the hint, not a Check warning. `pipeline.Run` keeps the fragments run so far that would write outside a preview (`writes`: an action, or a sink other than preview/discard). When a later fragment fails in a whole-pipeline preview, `previewHint` adds a serr `hint`: "a preview writes nothing, so what stage would have written is not there: run the pipeline once, or preview this fragment on its own". jobs' `errText` prints it after the error's other fields, so the headless log, the run record, dbc web and the TUI (all via the jobs engine) and a script's `s.RunPipeline` error carry it. It is added to any such failure, not only ones that look like a missing table, since matching each driver's wording would be brittle. A cancel gets no hint, nor does a first fragment's failure. The Check-time warning the item also offered was left out: a node reading a table a preceding `sql.write` creates would need parsing every SQL field and `lookup`'s query for table names, for a case the hint already explains at the moment it bites. README (Pipelines headless: a paragraph on what a preview skips) and the tutorial's pitfalls row. Test `pipeline.TestRunPreviewHint` (the hint names `stage`; after a real run the same preview passes; a first fragment's failure has none). Checked in a fresh build on a fresh SQLite file.
- **N-204** · raised `2026-1011-0035-scripting-etl-tutorial` · value medium
  A pipeline's stats print `2562047h47m16.854775807s` (the max
  `time.Duration`) as the time of a skipped fragment: actions in a
  `--preview`, and the fragments `--fragment` leaves out. Seen in `dbc
  pipeline run … --preview` text output; check the JSON stats, the run
  record and both UIs' run views for the same value. A skipped fragment
  should show no time (or 0).
  closed 2026-10-11, `2026-1011-0054-n179-n203-n208`: the max Duration came only from the fragments `--fragment` leaves out. They are reported skipped with zero Started and Ended, and `FragmentStats.Elapsed` was `time.Since(zero)`, which saturates. An action skipped in a preview has a Started (and showed `0s`), so the item's first case did not reproduce. Fixes: `Elapsed` is 0 for a fragment that never started; the headless stats line (`runText`) shows `-` for any skipped fragment; `FragmentStats.Started`/`Ended` are `omitzero` in JSON, so the stats and the run record no longer carry `0001-01-01T00:00:00Z`. Checked, no change needed: the record's tree (`jobs/tree.go` `took` is "" on a zero start), `runs --sql` (NULL), the web Runs view (`tOf` treats a zero or missing time as none; skipped rows say "skipped"), the TUI's (`took` ""). Tests `pipeline.TestRunFragmentSkippedHasNoTime`, `TestRunTextSkippedHasNoTime`; checked in a fresh build with `--fragment`, `--preview`, `-t json` and `dbc run show`.
- **N-203** · raised `2026-1011-0035-scripting-etl-tutorial` · value medium
  `os.Getenv` is always `""` inside a script, a `go.*` node and a user
  plugin: `script/engine.go` builds the interpreter with
  `interp.Options{}`, and yaegi then hands the interpreted `os` an empty
  environment. Nothing says so, and a script reading a knob from the
  environment silently takes its default (found writing the tutorial).
  Either pass `Env: os.Environ()` (scripts get the process's env, as a
  shell script would) or keep it empty on purpose and say so in the README
  and the scripting reference. The tutorial currently documents the empty
  environment; update its §2 and pitfalls row if this changes.
  closed 2026-10-11, `2026-1011-0054-n179-n203-n208`: scripts get the process's environment. `script.newInterp`, the one interpreter every script, `go.*` node, plugin and `--check` starts from, passes `interp.Options{Env: os.Environ()}`. It stays yaegi's restricted mode, so the interpreted `os.Getenv`/`LookupEnv`/`Environ` read a copy taken when the interpreter is made, and a script's `Setenv`/`Unsetenv`/`Clearenv` change only that copy, never the dbc process (which would leak into later scripts, DSN expansion and child processes in a long-lived dbc web). Nothing new is reachable: the full stdlib, `os/exec` included, was already there. Docs: README's scripts paragraph, the tutorial's §2 "Parameters" (an env var is a knob now, with dbc web's caveat: its own environment, from when it started) and its pitfalls row, the dbc skill's scripting reference. Test `script.TestScriptEnvironment` (a var set in the test is seen; a script's Setenv is seen neither by the next run nor by the process). Checked in a fresh build: `LIMIT=2 dbc script ./env.go` prints `LIMIT="2"`.
- **N-179** · raised `2026-1009-1122-phase-2-pipeline-tab` · value low
  Fragments are reordered from a lane's ⋯ menu (Move up / Move down). The
  plan sketched dragging a lane by its header; add it if the menu turns
  out slow for pipelines with many fragments.
  closed 2026-10-11, `2026-1011-0054-n179-n203-n208`: a lane is dragged by its header (`pipelines.js` drag type `lane`, `laneDragMove`). The press still selects the lane; past 3 px the lane lifts and follows the pointer, and a bar marks the gap it would land in, counted by midpoints among the other lanes. The drop is `moveFragment` by the difference, so the JSON, the draft and the check follow as for the ⋯ menu; a drag that ends where it began, or a pointercancel, redraws the lane in place. Only with two lanes or more; the header says "drag to move" in its tooltip, `cursor: grab`. No auto-scroll when the pointer nears the canvas edge: zoom out or ⊡ Fit first for a long pipeline. README's canvas paragraph. e2e `pipelineLaneDrag` (in "pipeline tabs"): three lanes a b c; b dragged below c shows the bar under c while held and lands a c b, on the canvas and in the JSON view; b dragged to the top gives b a c; a click on a header moves nothing.
- **N-145** · raised `2026-1007-1245-result-tabs-per-connection` · value low
  Drive a real share with the assistant end to end. Neither e2e harness has
  a connection with `ai_rows = true`, so `S` / "✦ Share with the assistant"
  is only checked as refused (web e2e) and through unit tests (workspace,
  tui, web). Add an `ai_rows` connection to the harnesses and check the ✦
  mark, the chip's "shared result N: …" note, and that a column hidden in
  the shared tab stays out of the prompt while another tab is on screen.
  closed 2026-10-10, `2026-1010-2032-n171-n157-n145` (from the cats-todo backlog): the web harness gains `liteai`, lite's file again with `ai_rows = true` (lite keeps refusing, as "result tabs" checks). New step "share a result with the assistant" (`shareWithAssistant`): run a query on liteai, hide breed (`-`), `S` marks the tab ✦, `P` pins it, then another query's tab comes on screen with the shared one ✦ beside it. The forecast a question would carry is asked as the chip asks it, `POST …/chat/context` with the page's grid view and its kept view of the off-screen shared tab (`dbc.cmd.sharedView`). It says "shared result 1: 3 of 3 rows (1 column hidden)": the column hidden in the shared tab stays hidden while another tab is on screen. The assistant pane is not opened, since that would start a real agent process in the run's HOME, and the forecast is the same code as the prompt (`chatContext` → `ai.Build`'s note). The TUI harness got no `ai_rows` connection: its share and chip are covered by the TUI's unit tests, and a TUI chip check would also need an agent. Full suite green with and without Postgres (twice each, after N-202).
- **N-202** · raised `2026-1010-2032-n171-n157-n145` · value medium
  The web e2e suite with `DBC_LIVE_PG_DSN` hangs until go test's timeout:
  "postgres schema picker" tabs between the DSN's database and one called
  `dbc`, so on a throwaway server (`docker run … postgres`, one database)
  the database box is hidden and rod's `MustClick` waits for it forever.
  Already so at `d9e99c3`; the step had last passed against a server
  with a `dbc` database. Also, now and then, a killed Chrome never
  reports its exit and the harness's teardown waits on it.
  closed 2026-10-10, `2026-1010-2032-n171-n157-n145`: the step moves between the DSN's own database (`pgDatabase`: a URL's path or key=value's dbname) and another (`env.pgHome`, `pgOther`). That is `postgres` when the DSN names a different database; when it names `postgres`, the seed makes `e2e_other` (`seedOtherDatabase`) and drops it `WITH (FORCE)` at the end. The browser teardown waits at most 15 s for `Launcher.Cleanup`. Found on the way, in N-171's own new check: its "first dump over" wait read a menu that was closed, so it was true at once, and the download's POST could meet "still running" and wait forever on `MustWaitDownload`. It now asks `GET /api/v1/dump` for no running dump, and the download wait gives up after 60 s. Full suite with Postgres: 2 of 2 green, every step run.
- **N-157** · raised `2026-1007-2355-routine-completion` · value low
  Routine completion has not been watched in either UI. The workspace's
  live tests cover the cache and the suggestions on postgres:17 and
  mysql:8.4. Not seen: the TUI popup's `λ` glyph for a procedure, Monaco's
  Method icon for `kind: "procedure"` (`editor.js` kindOf), or a signature
  doc in either. Add a step to the go-rod test in `web/e2e` (`CALL ▮` on a
  connection with a procedure), or check by hand.
  Updated 2026-10-10 (`/next-list`): the e2e harness's Postgres seed has a
  function (`e2e_b.twice`) but no procedure, so the step must seed one
  first.
  closed 2026-10-10, `2026-1010-2032-n171-n157-n145` (from the cats-todo backlog): both halves checked. Web: the go-rod step "routine completion" (`routineCompletion`, after "postgres routines", with `DBC_LIVE_PG_DSN`), on postgres:17. It creates `e2e_bump` through the page, so the DDL run drops the completion cache, and drops it in cleanup. `CALL e2e_bu` then offers e2e_bump with Monaco's method icon (`codicon-symbol-method`, from `kindOf`'s "procedure") and its signature in the detail, "public · e2e_bump(IN n integer)" (Postgres writes the argument's mode). The seed was left alone, so "postgres routines" still lists only e2e_b.twice. TUI: there is no Postgres in the TUI e2e harness, so `tui.TestCompletionRoutineGlyphs` gives the popup a procedure and a function and finds "λ archive", "ƒ arity" and the procedure's signature in the rendered frame. How λ looks in real terminals moved to N-115's glyph hand check. No defect found.
- **N-171** · raised `2026-1009-0748-pg-dump-cli-tui-web` · value low
  dbc web: download a single-file dump (plain, custom, tar) in the browser.
  Today the dialog writes on the machine dbc web runs on, which is right for
  the local workbench but not when `--listen` serves another machine.
  Streaming pg_dump's stdout as the response would do; directory and split
  stay server-side.
  closed 2026-10-10, `2026-1010-2032-n171-n157-n145` (from the cats-todo backlog): done, but not streamed, because the item's premise ("streaming pg_dump's stdout as the response would do") does not hold with rweb. Its responses are held in memory whole (`ctx.Bytes`, even static files are `os.ReadFile`), and only SSE writes as it goes. Streaming would mean changing rweb, which is the user's library and a release of its own, so that is left to them. Instead, the dialog's new ⤓ Download (single-file formats; hidden for directory and split) posts the dump with `download: true`. The server writes it to a temp directory (`dbc-download-*`, the out typed ignored) and answers a 128-bit token, and the dump runs as any dump does. At its end `readyDownload` keeps the file under the token and broadcasts `{ready, name, size}`. The page that holds the token (`conns.js` `downloads`) navigates to `GET /api/v1/dump/file/:token`, so the browser saves it as an attachment; the route serves it once and removes it. Bounds: over `MaxDumpDownload` (512 MB, since rweb holds it in memory) it stays on the server and the log says where; one never fetched is removed after 30 min, and every waiting one at Shutdown (after a running dump ends). README's dialog paragraph. Tests: `web.TestDumpDownload` (a directory refused; the token, the ready event, the attachment once, then 404 and the temp dir gone), with the fake pg_dump. e2e "dump database dialog" against postgres:17 (via N-170's Docker pg_dump): ⤓ Download of a custom dump, whose bytes the browser saved begin `PGDMP`, and the log's "⤓ downloading pg-….dump" line.
- **N-170** · raised `2026-1009-0748-pg-dump-cli-tui-web` · value medium
  Run pg_dump from Docker when no local one is new enough. `pgdump.Locate`
  refuses a server newer than every pg_dump it finds. (Corrected 2026-10-10
  by `/next-list`, replacing the `2026-1009-1632-n175-pipeline-code-editors`
  correction, which said libpq 17.5 was installed and postgresql@16 was not:
  this machine now has the reverse. No libpq keg exists and nothing named
  pg_dump is on PATH. The only pg_dump `Locate` can find is Homebrew's
  keg-only postgresql@16, 16.6, in `/opt/homebrew/opt/postgresql@16/bin`
  (installed 2024-12-05). So neither of the two newest majors a "Postgres in
  Docker…" container offers, 18 (`pgdocker.Versions` lists it first) and
  17, can be dumped here without installing libpq first.) dbc already drives
  the docker
  CLI (package pgdocker): `docker run --rm postgres:<server major> pg_dump`,
  with the output directory mounted and the service file passed in, would
  always match the server. Mind the network: a dbc container's server is on
  127.0.0.1 of the host, not of the pg_dump container.
  closed 2026-10-10, `2026-1010-2022-n184-n185-n170` (from the cats-todo backlog): as proposed, as a fallback (`pgdump/docker.go`). `LocateOrDocker` is `Locate`, and when that finds nothing new enough, with no tools directory named, the server's major known and Docker answering (`pgdocker.FindBin` plus `Check`), the tools are `postgres:<major>`'s: `Tools.Image` and `Docker`. Both the UIs' `Prepare` and `dbc dump` use it. `Run.run` builds its command through `command`, so pg_dump and, for split, every pg_restore run as `docker run --rm -i --user UID:GID … postgres:N TOOL <the same args>`. The output's directory (split: the output itself), the service file's temp dir and the TLS files the connection names are mounted at their own paths, so the args mean the same inside. PGSERVICEFILE and PGPASSWORD go as `-e NAME`, the values from the CLI's environment, not argv. The image is pulled first, said in the progress lines. THE NETWORK, the item's caveat: `dockerConn` rewrites a loopback host to `host.docker.internal` and drops a loopback hostaddr, except on Linux, which gets `--network host` instead. A Unix-socket connection (a path host, or no host) is refused with a hint; Windows is left out. Two touch-ups: the progress line no longer says "from ." for a Docker run, and the closing line adds a version note for an archive (`RestoreNote`), since this machine's pg_restore 16 cannot read a 17 custom archive ("unsupported version (1.16) in file header", seen). README "Which pg_dump" and the dialog paragraph, SKILL.md. Tests: `pgdump.TestDockerConn`, `TestDockerArgs` (mounts, `-e` by name, no secret in argv, the dry-run command), `TestLocateOrDocker` (Docker stubbed). Real binary against postgres:17 on 127.0.0.1:55432 with only pg_dump 16.6 installed: plain ("Dumped by pg_dump version 17.11 (Debian …)", file owned by the user), custom, directory, split (its pg_restores in Docker too) and stdout all dumped. The web e2e dump step took its success path against the same server. `--dry-run` still shows the local pg_dump: it never asks the server its version, as before.
- **N-185** · raised `2026-1009-1349-phase-4-jobs-tab-runs-view` · value low
  A preview sink's rows from a real run land in the grid of the tab that
  started it; a scheduled, webhook or CLI run has no such tab, and run
  records keep no rows, so the run page's ◎ can only preview the fragment
  again, today. Keep a capped preview (say the first 50 rows per preview
  node) in the record, for the run page to show as it was.
  closed 2026-10-10, `2026-1010-2022-n184-n185-n170` (from the cats-todo backlog): as proposed, at the suggested 50. `jobs.PipelineRun.Shown` keeps each result a pipeline showed: a preview sink's rows, and a go node's `s.Show` too, since both reach the run's session through one callback. Each `Shown` has its fragment (the result's Conn), title, columns, the first `MaxShownRows` (50) rows with each value cut at `MaxShownCell` (500) runes, the total and the source's truncation. Past `MaxShownResults` (20 per pipeline; a go node may show in a loop) none are kept, because the record is rewritten every flush and read whole by listings. `keepShown` runs in `runOne`'s show callback beside the Sink or `JobRequest.Show` hand-off, and a preview run keeps none (it is never recorded, and its rows are on screen). The run page draws a fragment's kept results under its node table (`runs.js` `shownTable`, a scrolling box; "the first 50 of 120 rows" when cut), and `Run.Tree` (`dbc run show`) names them ("◎ preview f/peek: 50 rows kept of 100"); `-t json` has the rows. README's run-records paragraph. Tests: `jobs.TestRecordKeepsShown` (120 source rows through a 100-row preview: 50 kept of 100, truncated, a 600-rune value cut to 500+…, on disk, in the tree; a preview run keeps none); e2e "job tabs": report's fragment on the run page shows the kept `breed,n` rows of "preview report/peek".
- **N-184** · raised `2026-1009-1349-phase-4-jobs-tab-runs-view` · value low
  A job tab's Runs face sits in the editor's pane, about a third of the
  work column by default: the run page's DAG fills it, and the drilldown
  (fragments, nodes, log) is below, out of sight until scrolled (a click on
  a step or fragment now scrolls its section in). Give the run page more
  room while it is up — fold the results under it, or let ◷ Runs open the
  page in the Runs dialog, which has the whole window.
  closed 2026-10-10, `2026-1010-2022-n184-n185-n170` (from the cats-todo backlog): the first option, results folded under the page. The Runs dialog would leave the tab with nothing to show after ▶ Run, which is the page's main use. While a job tab shows its Runs face, `jobs.js` `setFace` tells the host (`runsFace`) and `.app.job-runs` hides `#splitter` and `#results`. The editor pane, where the page is drawn, takes their room (`flex: 1`; its splitter height overridden), and the log stays below. `hide()` and `setMode` clear the class for any other tab. ◎ Open preview on a run page pointing at this very tab now switches it to ⊞ Design, where the grid with the preview's rows is, rather than doing nothing. README's job-tab ▶ Run bullet. e2e "job tabs": after ▶ Run, `.job-runs` is on, `#results` is `display: none` and the editor pane is over 60% of the work column; ⊞ Design brings them back. A screenshot (`job-run-fragment`) shows the DAG, the fragment timeline, the node table and the run's log all in view, where before the drilldown was below the fold.
- **N-186** · raised `2026-1009-1449-phase-5-tui-pipelines-jobs` · value low
  A preview sink in a job a script starts (`s.RunJob`) shows its rows
  nowhere. `Engine.ScriptRunner` starts the job with no origin, so dbc web
  drops the rows (no tab to land them in), and the TUI hands them to the
  tab on screen — usually the script's own, which refuses them while the
  script runs ("busy"). The script's workspace could pass itself as the
  run's origin (sdb's job runner hook would need the session's tag), so
  the rows join the script's own `s.Show` results.
  closed 2026-10-10, `2026-1010-2012-n183-n181-n186` (from the cats-todo backlog): the rows join the script's own `s.Show` results, as the item wanted, but without an origin tag. `runForScript` has the script's session in hand, so the run is asked to show its preview rows there: a new `JobRequest.Show`, kept on the live run, which `runOne`'s show callback calls in place of emitting a `Preview` event. This needs no session tag through sdb's job-runner hook and no host-side landing, and it covers every host at once. dbc web's script tab and the TUI's get the rows with the script's other shows. Headless `dbc script`, whose private engine dropped Preview events entirely, now writes them out: a script running the nightly example printed both of its previews. README (both mentions of `s.RunJob`) and scripting.md say so. Test: `jobs.TestScriptRunsAJob` now checks that the session's show got the job's preview result and that no Preview event reached the engine's sink; it fails on the old engine.
- **N-181** · raised `2026-1009-1254-phase-3-jobs-scheduler-runs` · value low
  `dbc job run --wait=false` (plan §4/§5): return the run id as soon as it
  has started, for an external trigger that polls `dbc run show ID`. The
  run lives in the command's own engine, so it needs a detached child
  (re-exec with `Setsid`, the parent picking the run id and passing it
  down; Windows needs its own `SysProcAttr`) that outlives the command and
  writes the record. Left out of Phase 3; cron and the webhook cover the
  triggers meanwhile.
  closed 2026-10-10, `2026-1010-2012-n183-n181-n186` (from the cats-todo backlog): as planned. `dbc job run --wait=false` checks the job in the calling shell (`CheckJob` with its pipelines, so a broken one fails there with its findings and exit 1), picks the run id (`jobs.NewRunID`), and re-executes dbc with the same arguments and `DBC_RUN_ID=<id>`. The child is detached: `Setsid` on unix, `CREATE_NEW_PROCESS_GROUP|DETACHED_PROCESS` on Windows (`detach_unix.go`, `detach_windows.go`), with stdio at the null device, since the record keeps the log. With the variable set, `dbc job run` runs in the foreground under that id (`JobRequest.ID`; an id that is not one is refused), as an ordinary Signalable run, so N-183's `dbc run cancel` and dbc web's ■ Stop interrupt it. The parent waits for the record to appear (at most 30 s), prints "started run ID (job NAME) — dbc run show ID · dbc run cancel ID" (`-t json`: `{"id", "kind", "name", "status"}`) and exits 0, releasing the child. A child that exits without a record is reported ("the run did not start (dbc job run exited 1) — run it with --wait to see why", exit 1): an unknown `-p` param, which only the engine checks. Only `dbc job run` has it, as the item asked; two detached runs of one job both start, since overlap is per process as for two cron runs. Also fixed: N-183 left `dbc run cancel`'s help text saying a `dbc job run`'s run is stopped where it runs. README "Jobs headless" and SKILL.md. Tests: `jobs.TestStartJobWithID`; cross-compiled for Windows. Real binary: two detached runs of a job waiting on its context returned in 0.75 s, listed running in `dbc runs`, and stopped by `dbc run cancel` (records canceled, no dbc process left); a broken job and an unknown param failed as above.
- **N-183** · raised `2026-1009-1349-phase-4-jobs-tab-runs-view` · value low
  A run another process runs — a cron's `dbc job run` — cannot be stopped
  from dbc web's Runs view or `dbc run cancel`: dbc web's engine has no
  hold on it, so cancel answers 409 (`jobs.ErrElsewhere`) and points at
  Ctrl+C there. Writing the process's PID (and host) into the run record
  would let `dbc run cancel` signal a local one (SIGINT, so it rolls back)
  when dbc web is not its owner; the record's heartbeat already says
  whether it is alive.
  Updated `2026-1009-1449-phase-5-tui-pipelines-jobs`: the TUI's run monitor and Runs list (`^K`) refuse
  the same way — its engine has no hold on another process's run either —
  and say where to stop it; a PID in the record would serve all three.
  closed 2026-10-10, `2026-1010-2012-n183-n181-n186` (from the cats-todo backlog): as proposed, with one narrowing. A record names its process (`jobs.Run.PID`, `Host`) only when the engine is `Signalable`: a headless `dbc job run` or `dbc pipeline run` (`newHeadlessEngine`), whose interrupt stops exactly its runs. dbc web's and the TUI's records name none, because their interrupt would stop far more than one run (and a script's `s.RunJob` has the script's process). `Engine.Cancel`, which serves dbc web's Runs view and ■ Stop and the TUI's run monitor and Runs list, now sends SIGINT to a run another process is running when its record names a process on this machine other than itself (`signalRun`, `jobs/signal.go`). That process's own Ctrl+C handling cancels the run, which rolls back and ends canceled; anything else is `ErrElsewhere` as before. A stale heartbeat makes the record read interrupted before any signal, so a PID since reused is not signalled. Windows has no SIGINT to send, so there it refuses as before (cross-compiles). `dbc run cancel` tries this first (`cancelLocal`, no dbc web or secret needed), then dbc web's API; the follow-to-the-end loop is shared (`followCancel`). README ("Jobs headless", the TUI's runs) and SKILL.md say so. Tests: `jobs.TestCancelSignalsTheRunsProcess` (unix: a child `sleep` named in a planted record is interrupted, and records naming no PID, another host or this process are refused, the child untouched), `TestRecordsNameASignalableProcess`. Real binary: a waiting `dbc pipeline run` in the background, `dbc run cancel ID` with no dbc web running prints "stopped run …"; the run's process exited 130 and its record reads canceled.
- **N-178** · raised `2026-1009-1122-phase-2-pipeline-tab` · value low
  The assistant in a pipeline tab is handed the pipeline's JSON as "the
  query": the editor under the canvas holds it, and `ChatContext` reads the
  editor's text as SQL. Give it the pipeline as a pipeline (the spec, the
  plugins' summary from `pipeline.Plugins()`, the last run's error or
  preview), as N-134 did for script tabs, or leave the editor out there.
  Updated `2026-1009-1349-phase-4-jobs-tab-runs-view`: a job tab's hidden editor holds the job's JSON
  too (`j:<name>`), so its assistant reads a job as SQL the same way.
  closed 2026-10-10, `2026-1010-2001-n176-n192-n178` (from the cats-todo backlog): the pipeline as a pipeline, not the editor left out, the way N-134 did script tabs. The page sends `pipeline` or `job` (the file) and `run` (the run its canvas shows: `latest` in pipelines.js, `e.run` in jobs.js, through `dbc.cmd.lastRun`). The server's `workspace.PipelineChatContext` marks the editor's text as the spec (`ai.Context.Pipeline`, `PipelineKind`) and adds the connections by name and driver (a node names its own) and the tables its SQL names. Its error is that run's, read from the jobs engine (`Server.runErr`), and only when the run's Source is this file, so an id from elsewhere cannot put another run's error under the spec; without an error, a preview's rows on screen go (a tab holding shown rows, as a script's). `ai.Build` fences the spec as JSON ("The dbc pipeline in question (orders.json)") with a pipeline preamble asking for JSON back. The plugin catalog and the sdb API (`ScriptAPI`, which already carried `pipeline.Summary()`) go on the conversation's first pipeline or job question, as a script's (`withAPILocked`). In a pipeline or job tab, "⤓ insert" on a SQL block now refuses with a hint: the tab's editor is the hidden JSON spec, which the insert would have corrupted. README: a pipeline-tab bullet. Tests: `ai.TestPipelineQuestion`, `workspace.TestPipelineChatContext`, `web.TestChatPipelineTab` (a real failed run's error goes with its own file's question and not another's). The TUI has no pipeline tab with a chat, so nothing there.
- **N-192** · raised `2026-1009-1632-n175-pipeline-code-editors` · value low
  A pipeline inspector's `sql` field is coloured but offers no completion:
  the workspace's SQL providers complete against the tab's connection, and
  a pipeline tab has none, so they skip the field's model (`editor.js`
  `minis`). Complete against the node's own `conn` instead: a completion
  route keyed by a connection name rather than a workspace — the same
  catalog read N-176 wants for the `table` field, so the two land together.
  closed 2026-10-10, `2026-1010-2001-n176-n192-n178` (from the cats-todo backlog): the completion route keyed by a connection name the item proposed, `POST /api/v1/conn-complete {conn, buffer, caret}`, the name in the body because a `<conn>/<database>` name holds a slash. It answers in the statement editor's shape (`completeAnswer`, shared with `handleComplete`). The server keeps one `workspace.ConnCompletions`, a cache per connection name with the workspace's reading rules: `readCompletions` and `readRoutines` were lifted out of the `Workspace` into package functions both share (whole or scoped read on the pool, the routines beside it, a failure remembered for `complRetry`). Nothing runs through this cache, so instead of a workspace's drop-on-DDL an entry is read again after `ConnComplTTL` (a minute), and an edited or deleted connection drops them all. In the page, `editor.js` `minis` became a WeakMap holding each small editor's options. A SQL field passes `conn()` (`pipelines.js` `connOf`, read at each ask, since the conn field may change under it), and the SQL provider asks by that connection for a mini rather than skipping it. F12 and F2 still skip the minis. README's inspector paragraph says so. Tests: `workspace.TestConnCompletions` (complete, tables, read once until dropped, unknown conn), `web.TestConnCompleteAndTables`; e2e `pipelineConnFields`: src's query field suggests lite's cats, failing on the old JS. Whole `./workspace` live suite green on postgres:17 after the lift.
- **N-176** · raised `2026-1009-1122-phase-2-pipeline-tab` · value low
  A node's `table` field is a plain line. A pipeline tab is on no
  connection, so there is no catalog to pick from; a route listing a
  connection's tables without a workspace (the Manager's catalog read, as
  the sidebar does it) would let the field offer them, for the node's own
  `conn`.
  closed 2026-10-10, `2026-1010-2001-n176-n192-n178` (from the cats-todo backlog), with N-192, as the item said. A table field offers its node's connection's tables in a `<datalist>`, as the conn and columns fields offer theirs. They come from `GET /api/v1/conn-tables?conn=`, answered from the same per-connection cache as N-192's completion (`workspace.ConnCompletions.Tables`): each table's sidebar label, tables then views, sorted. So it is the completion read, not the Manager's per-schema catalog read the item named: one read serves both fields, and a catalog too big to read whole is read scoped as completion's is. `pipelines.js` `tablesOf` asks once per conn and keeps the answer 30 s, since the inspector redraws after every check. A conn written through `${param}` offers nothing (only a run resolves it), and a failed read leaves a plain line (the route answers 200 with `error`). Tests: `workspace.TestConnCompletions`, `web.TestConnCompleteAndTables`; e2e "pipeline tabs" `pipelineConnFields` checks dst's table field offers lite's cats (fails on the old JS).
- **N-191** · raised `2026-1009-1546-phase-6-plugin-sdk-builtins` · value low
  Copying an example plugin twice (or duplicating a plugin file) gives two
  files declaring one `Name`; the second does not load ("… is already the
  plugin of …", said in the log and the list). The copy flows (both UIs)
  could offer to rename `Plugin.Name` in the new file to match its file
  name, when the name is a plain string literal.
  closed 2026-10-10, `2026-1010-1946-n177-n201-n191` (from the cats-todo backlog): renamed when needed, not offered. Every caller of either UI's `makePlugin` makes a copy, and a copy whose Name is taken never loads, so there is nothing to ask. `script.FitPluginName(text, file, taken)` parses the copy, finds `var Plugin = sdb.Plugin{Name: "…"}` written as a plain string literal (interpreted or raw), and when that Name is taken rewrites only the literal. The new name is the file's own (`PluginNameFor`: the stem with its underscores as dots, the examples' pairing, so `mask_email-2.go` gets `mask.email-2`), made free with -2, -3…. A computed Name, or text that does not parse, is written as it is. `script.PluginNameTaken` asks the registry (a built-in or a loaded file's plugin) and the load problems (a broken file's Name would take it back once fixed); both hosts sync the plugins first. The TUI's `makePlugin` calls it and logs "its plugin is named mask.email-2: mask.email is taken". dbc web's plugin PUT takes `fit: true` on a create and answers `renamed: {from, to}`; `scripts.js` `makePlugin` sends it, logs the rename, and its name prompt's hint now says so (it used to tell you to change Name by hand). README's plugins section says it. Tests: `script.TestFitPluginName` (7 cases), `tui.TestPluginCopyGetsItsOwnName` (an example copied twice: both load; fails on the old TUI), `web.TestPluginSaveFit` (fit renames; a plain save of a taken Name still does not load). The web e2e "plugin files and the palette" step still passes.
- **N-201** · raised `2026-1010-1946-n177-n201-n191` · value medium
  The web e2e suite fails in "sidebar fold keys" on its JavaScript-error
  check, not the step: Chrome reports "ResizeObserver loop completed with
  undelivered notifications" as a window error when the sidebar folds and
  the panes lay out again. With few steps before it ("boot, sidebar fold")
  it fails every time, already at `d9e99c3`; in the full suite about half
  the runs. The notice is benign (the notifications arrive a frame later),
  so the harness's probe should leave it out.
  closed 2026-10-10, `2026-1010-1946-n177-n201-n191`: the probe (`harness_test.go`) ignores an error event with no error object whose message is Chrome's ResizeObserver loop notice ("completed with undelivered notifications", or the older "limit exceeded"), with a comment saying why. Every other error still fails a step. "boot, sidebar fold" then passed 3 of 3, and the full suite 3 of 3 (with N-177's changes in).
- **N-177** · raised `2026-1009-1122-phase-2-pipeline-tab` · value low
  Pipeline drafts are one localStorage key per pipeline
  (`dbc.pipe.draft.<name>`), so two windows with one pipeline open share
  it and the last to type wins, as script drafts did before N-135. Port the
  script drafts' owner and heartbeat scheme (`scripts.js` DRAFTS), or share
  it between the two kits.
  Updated `2026-1009-1349-phase-4-jobs-tab-runs-view`: job tabs (`jobs.js`) have the same scheme
  (`dbc.job.draft.<name>`) and the same gap; the fix should cover all three kits.
  closed 2026-10-10, `2026-1010-1946-n177-n201-n191` (from the cats-todo backlog): shared, not ported. The script kit's scheme (owner id in sessionStorage, the 30 s heartbeat, orphans after 5 min, 15 s on pagehide, adopting the newest orphan, renaming closed windows' drafts) moved whole into a new `drafts.js` (`dbc.drafts`), loaded before `scripts.js` (`web/pages/workbench.go`). One owner and one heartbeat serve every kit. Each kit asks `dbc.drafts.kit(prefix, log)` for `read`, `write`, `adopt` (own draft, else the newest orphan, plus how many live windows hold one) and `rename`. The prefixes stay `dbc.script.draft.`, `dbc.pipe.draft.` and `dbc.job.draft.`, so an older page's one-key pipeline or job draft (`dbc.pipe.draft.<name>`) is adopted as an orphan, as the scripts' was. `forgetGone` keeps an owner's heartbeat while it has a draft in any kit, and app.js's duplicated-tab path calls `dbc.drafts.newOwner`. Pipeline and job tabs now say when another live window has unsaved edits, as script tabs do. Found on the way: both canvas kits had one draft timer for all files, so an edit to a second file within 300 ms cancelled the first file's draft write, and a pending timer could write a draft back after Discard. Each file now has its own timer, cleared by `forget`, and a non-discarding close writes the latest text at once. README: pipeline (and job) drafts are per browser tab. Tests: e2e "pipeline tabs" plants another live window's newer draft before its reload, then checks the tab's own key, that its own text comes back, and that the other's draft is untouched. "Job tabs" plants a closed window's draft before its reload and sees it adopted (unsaved, the orphan key gone, under this window's key), then restores the saved text. Both fail on the old JS, and "script tabs" passes on the shared module.
- **N-159** · raised `2026-1008-0000-rerun-result-tab` · value low
  dbc web's confirm before rerunning a tab whose statement may write
  (`rerun` in `app.js`, the "Run this statement again?" modal) has not been
  seen in a browser. The wire test checks `writes` on the strip's refs and
  the TUI test drives its confirm menu both ways. Add a step to the go-rod
  test in `web/e2e`: run an INSERT into a scratch table, press `r`, see the
  modal, Keep the result (nothing runs), then Run it again (a new seq).
  Updated `2026-1008-1450-rerun-button-on-result-tab`: a click on the tab's
  ↻ reaches the same `rerun`, so the step can click it instead of `r`.
  closed 2026-10-10, `2026-1010-1929-n150-n154-n159` (from the cats-todo backlog): the go-rod step is "rerun a write asks first" (`rerunWriteConfirm`), clicking the tab's ↻ as the update suggested. It creates `e2e_rerun` on lite (waiting for the DDL's relist line), runs an INSERT, and pins its tab, so the count queries open tabs beside it rather than replacing it; count 1. The ↻ opens "Run this statement again?" with the INSERT in its `<pre>`. Keep the result closes it, and no "rerun INSERT …" reaches the log. The ↻ again, then Run it again: "rerun INSERT … completed", count 2. Screenshot `rerun-write-confirm`. Passes alone and in the full suite. No defect found.
- **N-154** · raised `2026-1007-1606-run-all-tab-per-statement` · value low
  Tabs per statement (N-147) have not been watched in a browser. The
  workspace tests cover the strip, the web wire test covers the "run" event,
  and the TUI test covers its model; the page's JS is unchanged because it
  already redraws the strip from the run event. Add a step to the go-rod
  test in `web/e2e`: run all on two SELECTs, see two tabs with the second
  on the grid, run again and see the same two tabs refilled.
  closed 2026-10-10, `2026-1010-1929-n150-n154-n159` (from the cats-todo backlog): the go-rod step is "run all: a tab per statement" (`runAllTabs`, after "result tabs and logs per connection"). Run all on two SELECTs replaces the unpinned tab on screen with two tabs titled by their statements, the second on screen with its columns, and the first tab holds the first statement's result. Run all again (from the first tab) refills the same two tabs, the same `data-rt` ids, each with a fresh result, the second back on screen, no tab added. Passes 3 of 3 alone and in the full suite. No defect found.
- **N-150** · raised `2026-1007-1347-connection-refresh` · value low
  Refresh has not been tried against a real Postgres. Keeping the listed
  schema (or "all schemas") across a refresh (`refreshPickLocked`) is
  covered by unit tests, and the rest only on SQLite (workspace, web, TUI
  and e2e tests). Add a step to `TestLiveWorkspacePickSchema`: pick a
  schema, create a table in it through the pool, Refresh, and check that
  the schema stays picked and the table is listed.
  Updated 2026-10-10 (`/next-list`): the code to check has moved on.
  `refreshPickLocked` now returns a pick still loading (`w.schemaPick`,
  `d20b5c4`, `2026-1007-1612-sidebar-relist-after-ddl`), and the same
  re-read now runs by itself after a run's DDL (`kindRelist`). The step can
  cover both on Postgres: a CREATE TABLE run through the workspace should
  relist with the pick kept, without a Refresh.
  closed 2026-10-10, `2026-1010-1929-n150-n154-n159` (from the cats-todo backlog): `TestLiveWorkspacePickSchema` gains the step, covering all three paths the item named, on postgres:17 (Docker). With dbc_live_wsb picked, a table another client creates there is listed after a Refresh, with the pick kept: schema wsb, not public, and public's table not listed. A `CREATE TABLE` run through the workspace relists by itself (`Relist`, `Relisted`), pick kept, the new table listed. A Refresh while a pick of dbc_live_wsa is still loading re-reads wsa, the user's latest pick, not wsb, and the pick's own load lands stale. All three pass; the whole `./workspace` live suite stays green. No defect found.
- **N-180** · raised `2026-1009-1122-phase-2-pipeline-tab` · value low
  A canvas edit writes the spec again from what the canvas knows
  (`specText`), so a key the spec has no field for — a typo such as
  `"on_eror"` — is dropped by the first edit, silently. The check flags it
  first ("unknown field"), but the drop is not said. Keep unknown keys
  through the round trip, or refuse canvas edits while the text has any.
  Updated `2026-1009-1349-phase-4-jobs-tab-runs-view`: the job canvas does the same (`jobText`), and
  its check flags the key as `jobs.ParseJob`'s unknown field.
  closed 2026-10-10, `2026-1010-1913-n156-n200-n180` (from the cats-todo backlog): unknown keys are kept through the round trip, the first of the two options. Refusing canvas edits would stop all work over one typo, while a kept key leaves the check naming it ("unknown field", from the server's strict parse) until the JSON view puts it right. `keepRest(o, from, known)` sits beside `sorted` in both kits, which already keep their own copies of it and `SCALARS`. It appends the keys the canvas has no field for after its own, in the file's order, at every level `specText` and `jobText` rewrite: the pipeline or job, a param, a fragment, a node, a step, the triggers, the policy (cfg and ui are free maps already). Neither kit stores transient state on spec objects, so nothing of the page's leaks into the file. Tests: e2e "pipeline tabs" gains `pipelineUnknownKeys` and "job tabs" `jobUnknownKeys`. Each adds an unknown key at every level through the JSON view, sees the check's marker, edits the description in the canvas's own form, and finds every key still in the text. Both fail on the old JS. Also hardened N-193's F2 check in `pipelineCodeField`: it failed about one run in six by typing before Monaco had focused the rename box, so it now focuses the box and waits; 6 of 6 runs then passed.
- **N-200** · raised `2026-1010-1750-n199-script-path` · value low
  A `go.action` or `script.run` node's `s.Path` ignores the run's own
  files_dir. The node gets the session that ran the pipeline, and
  `s.Path` reads that session's `Paths.FilesDir`. When a script runs a
  pipeline with `PipelineOpts.FilesDir` set to another directory, the
  run's file nodes use that directory but the node's `s.Path` and
  `s.Export` still use the host's. Every host's runs agree today
  (`jobs.Engine.runOne` sets both from the config), so only that
  override splits them. A fix would hand the node a session (or a
  view of one) whose files_dir is the Env's; `S` holds a mutex and the
  open Readers/Writers, so it cannot simply be copied.
  closed 2026-10-10, `2026-1010-1913-n156-n200-n180` (from the cats-todo backlog): the node gets a view of the session, as the item proposed, through an optional host interface so that `pipeline` needs no `sdb`. `pipeline.FilesHost` (`Host` plus `ForFiles(dir) Host`) is asked once by `pipeline.Run`, with the run's `Options.FilesDir`, and every node's `Env.S` is the answer. `sdb.S.ForFiles(dir)` returns the session itself when dir is already its own, else a copy with `Paths.FilesDir` = dir. A copy is safe because the state a view must add to (the open Readers/Writers for `Release`, the catalog record for `CatalogChanged`) moved behind a pointer, `S.st *shared`, so `S` no longer holds a mutex and a view's DDL and forgotten Writers are the host's. `ForFiles` is host-only (`sdbapi.hostOnly`), so the assistant's API summary is unchanged; api.json regenerated (`Path`'s doc). A nested `s.RunPipeline` from inside such a node defaults to the view's files_dir, so it inherits the run's. Docs: README "Files" and scripting.md say a node's files_dir is the run's. Tests: `script.TestScriptPipelineOwnFilesDir` (a go.action, a script.run and a csv.write all land in the run's dir, none in the host's, and the node's CREATE TABLE is on the host's `CatalogChanged`; the go.action and script.run fail without the runner change), `sdb.TestForFiles`.
- **N-156** · raised `2026-1007-2355-routine-completion` · value high
  `TestLiveWorkspaceNotices` (Postgres) fails on main since N-155's
  per-write log lines: a `DO` block now gets a "statement 1/2: 0 affected"
  line between the NOTICE and the WARNING, and the test wants NOTICE,
  WARNING, then the done note. Confirmed on a clean HEAD worktree, so not
  the routine work. Repair the test (expect the write lines, or check the
  order of the three it names); decide while there whether a `DO` should
  count as a write that gets a line at all.
  Updated `2026-1009-1632-n175-pipeline-code-editors` (`/next-list`): still failing on HEAD (`8452803`,
  postgres:17). The notes are NOTICE, "statement 1/2: 0 affected — DO …",
  WARNING, "statement 2/2: …", then the done note: five, where the test
  wants three. Value raised to high: every live run of `./workspace` is red
  on it, so each session that runs the live suite must route around it.
  closed 2026-10-10, `2026-1010-1913-n156-n200-n180` (from the cats-todo backlog): repaired, and a `DO` keeps its line but says "done". Its "0 affected" was false: a block may write any number of rows, but Postgres's command tag (`DO`, `CALL`) carries no count, so the driver reports 0. MySQL's `CALL` reports only the last inner statement's. The line itself is worth keeping: it says the statement ran, between the notices it raised. `writeLog.see` now asks `countless(stmt)` (DDL, `DO`, `CALL`) for "done". Found on the way: the fold total added a DDL's count despite its comment saying it did not, and on SQLite that count is the INSERT's before it (`sqlite3_changes`), so a folded `CREATE TABLE` inflated the total. Countless writes now add nothing. The live test expects all five notes in order: the NOTICE, "statement 1/2: done — DO …", the WARNING, "statement 2/2: done — DO …", then the done note. README's write-line sentence names DO and CALL. Tests: `TestWriteLogCountless` (DO, CALL, the fold), and a folded-DDL case in `TestRunAllLogsEachWrite` (said 4 affected, not 1, on the old code). `TestLiveWorkspaceNotices` passes, and the whole `./workspace` live suite is green on postgres:17 (Docker).
- **N-182** · raised `2026-1009-1254-phase-3-jobs-scheduler-runs` · value low
  `dbc pipeline run NAME --preview N -t json` writes two JSON documents to
  stdout: the preview sinks' results (collected, as a script's) and then
  the run's stats. `jq` reads both; a single `json.load` refuses them.
  Older than Phase 3 (seen while checking it). Put the results inside the
  stats document, or send them to stderr under `-t json`.
  Updated 2026-10-10 (`/next-list`): only without `-o`. With `-o FILE`,
  `writeOut` sends the results to the file, so stdout carries the stats
  document alone (`pipelinecmd.go` `runPipelineHeadless`, `main.go`
  `writeOut`).
  closed 2026-10-10, `2026-1010-1903-n198-n193-n182` (from the cats-todo backlog): the results go inside the stats document, under `"results"`, rather than to stderr, where they would be mixed with the log. They keep the shape `dbc script -t json` writes (one result's rows as an array of objects, several as envelopes), the same as the `-o` file. The top-level stats keys are unchanged, so `jq .status` still works. The premise was narrower than the bug. It is not only `--preview`: a real run whose pipeline ends in a preview sink (`cats-report`) did the same. And the earlier update's "with `-o FILE` stdout carries the stats alone" was wrong: with `-o`, `scriptLog` sends the log to stdout and `writeOut` prints "wrote N rows to F" there, both before the stats. Now, under `-t json`, `newRunOutput` sends the log to stderr even with `-o`, and `runJSONResults` writes the `-o` file with the note on stderr (`writeOutTo`, a `writeOut` with its note writer). `dbc job run -t json` had the same two-document bug with the record, and gets the same fix (both pipelines' previews of the nightly example land in its `results`). README "Pipelines headless" and "Jobs headless" and SKILL.md say so. Test: `TestPipelineRunJSONOneDocument` decodes stdout as exactly one JSON value, with and without `-o` (fails on the old code). Checked in the real binary: `cats-report --preview 3 -t json` and `job run nightly -t json` each `json.load` whole, and with `-o` stdout is the stats alone and stderr has the log and the "wrote" note.
- **N-193** · raised `2026-1009-1632-n175-pipeline-code-editors` · value low
  F12 / Shift+F12 / F2 in a pipeline `go` field find nothing: the Go
  providers ask `/api/v1/script-symbol`, which resolves a whole file, and
  a snippet has no package clause (Monaco says "no definition found").
  Wrap it server-side as `checkSnippet` does (`script.WrapSnippet`) and
  shift the answer's offsets back by the header's length.
  Updated 2026-10-10 (`/next-list`): `WrapSnippet` returns header+code and
  the header's line count (`script/plugins.go`), not its byte length. Shift
  by those lines, or compute the byte shift as `len(src)-len(code)`.
  closed 2026-10-10, `2026-1010-1903-n198-n193-n182` (from the cats-todo backlog): in the script package rather than the handlers, so `script.Resolve` and `script.Rename` take a snippet as they take a script and every caller gets it. `checkText` wraps text with no package clause through `WrapSnippet` (as the node runs it) and keeps the header's byte length (`len(src)-len(code)`, the item's second suggestion) and line count on `checked`. The caret goes in moved by the bytes; spans, Def and Rename's edits come back moved, and what lies in the header (an implied import's declaration) is dropped from the answer, as a builtin has no Def. The lines Rename's sentences name subtract the header's lines ("on line 1" is the field's line 1), and an import the header holds reads "the name of a package the snippet uses". Two refusals are new: a snippet's top-level funcs that a go.* node calls by name (`snippetEntries`: Next, Open, Close, Apply, Flush, Write, Commit, Abort, Run, defined beside `bindPlugin`) and its implied imports. Found on the way: a plugin file (◈ tab) has a package clause, so F2 renamed its `Apply` or its `Plugin` var and broke the plugin, since dbc looks both up by name; a file declaring a package-level `var Plugin` now refuses both. The web handlers are unchanged (offsets stay UTF-16 there); README's inspector paragraph says F12/Shift+F12/F2 work in a Go field. Tests: `TestResolveSnippet`, `TestRenameSnippet` (both fail on the old code), two `TestRenameRefused` cases for plugin files; e2e "pipeline tabs" `pipelineCodeField` presses F12 on a use in src's go field (the caret lands on its `:=`) and F2 renames both, shown to fail on the old script package.
- **N-198** · raised `2026-1010-1650-n197-n196-locate-invalid-names` · value low
  N-195/N-196/N-197's bugs, in jobs. A step id may hold dots, but
  `jobs.js` `diagsAt` keys a finding by its where up to the first dot
  ("nightly.copy.after" → step "nightly", which is none, so the finding
  goes to the job's list), the inspector labels it by what follows the
  first dot, `lineOf` (the job JSON view's marks) looks for `"id":
  "nightly"`, and `jobs.Locate` (the TUI's `file:line:col`) splits on
  every dot. An invalid step id's `pipelines[2]` lands in the job's list
  and on the `"pipelines"` key. Match a where against the spec's step ids
  (the longest that is the whole where or is followed by a dot; a key
  after a step holds no dot) and `pipelines[i]` against the i-th step, as
  `pipelines.js` and `pipeline.Locate` now do.
  closed 2026-10-10, `2026-1010-1903-n198-n193-n182` (from the cats-todo backlog): as the item proposed, on all four places. `jobs.Locate` matches a where against the step ids the text declares (`stepAt`): `pipelines[i]` is the i-th step, else the longest id that is the whole where or is followed by a dot and a step key (`after`, `params`, `params.<p>`), so "triggers.tz" stays the job's even beside a step called triggers. The step's `"id"` is looked for inside `"pipelines": [` (a job named like a step no longer takes its findings) and decoded, through `pipeline.FindName`, the helper `pipeline.Locate` used as a closure, now exported with `IndexIn` for jobs to share. A param name may hold dots, so `params.a.b` is two keys, not three. `CheckJob` now names every finding about a step with an invalid id by its place (`pipelines[i]`, `pipelines[i].after`, `pipelines[i].params.x`), as `pipeline.Check` names a node, not only the id's own finding. dbc web's `job-check` returns each finding's line and column (`jobs.Locate`; a parse error by `ParseErrorAt`), as `pipeline-check` does, so `jobs.js` drops its `lineOf` guesswork; `diagsAt` matches as `stepAt` does and gives each finding a label (what follows the step), which `drawDiags` shows. Tests: `TestLocateSteps` (14 wheres; 7 fail on the old `Locate`), four `TestCheckJob` cases; e2e "job tabs" gains `jobDottedIDs` (steps copy, copy.x and "a b": ⚠1 on copy.x, none on copy, ⚠2 on "a b", the inspector's labels, the JSON view's marks on lines 5, 6, 6), shown to fail on the old `jobs.js`. `dbc job check` prints no line:col, so only the TUI's `file:line:col` and the web view use the placement.
- **N-194** · raised `2026-1009-1632-n175-pipeline-code-editors` · value low
  The pipeline inspector is a fixed 280px (`.pinsp`, app.css), which is
  tight for a Go field: a line of an `Apply` scrolls sideways, and the
  check's end-of-line note is out of view on all but short lines (the
  hover and the list under the inspector have it). A splitter on the
  inspector's edge, as the sidebar has, or a "⤢ wider" on a code field.
  closed 2026-10-10, `2026-1010-1837-n194-inspector-splitter`: a splitter, not a "⤢ wider" button, since a splitter also serves the other fields and job tabs. `.pisplit` is a 6px bar straddling the inspector's left border. It is a sibling of `.pinsp` in `.pbody`, because `renderInspector` replaces the inspector's children, and negative margins take back its width. Both canvas tabs make one (`pipelines.js`, `jobs.js` `mount`) and wire it through the new `dbc.inspector` in `stage.js`. A drag sets `--insp-w` on the root, a double-click removes it, and a release that moved saves the width the column actually got as the layout's `inspWidth`; `app.js` boot applies it. One width serves both tabs: the two inspectors are the same column. Monaco's small editors follow by `automaticLayout`. The clamp is flexbox's, not the drag's, so a narrower window later is clamped the same way: `.pinsp` is `flex: 0 1 var(--insp-w, 280px)` with `min-width: 200px`, and `.pcanvas`'s `min-width` went from 0 to 160px. Found on the way: a `max-width: calc(100% - 350px)` on the inspector, the first try, left the canvas 108px, not 160. The palette renders 242px, not its 190px basis, because its min-content wins. The width is floored at 0, since a negative `flex-basis` is invalid and would fall back to `auto`. README: both inspector paragraphs. e2e: "pipeline tabs" gains `pipelineInspectorWidth`, real-pointer drags with src's go field open. 200px left gives a 200px wider inspector, the field's editor follows and `inspWidth` is saved. Far left leaves the canvas exactly 160px, far right stops at 200px. A reload keeps 480px, and a double-click restores 280px and saves "". The full web e2e suite passes. Not seen: the edge in WKWebView (N-064), Safari or Firefox (N-061), or a window too narrow for palette + 160 + 200, which now overflows `.pbody` where the canvas used to shrink to 0.
- **N-199** · raised `2026-1010-1730-n190-files-dir` · value low
  A script's own relative paths still resolve against the process's
  working directory: `os.Create("out.csv")` in a script, a `go.action`
  or a `script.run` node writes into the shell's directory from `dbc
  script`, and into wherever dbc web was started when a schedule runs
  it — N-190's bug, outside the file plugins. A `go.*` node can call
  `e.Path`, but a script has only `s`. Add `s.Path(p)` (`Paths.FilesDir`,
  as `Env.Path` does) and say in the scripting docs to open files
  through it.
  closed 2026-10-10, `2026-1010-1750-n199-script-path` (from the cats-todo backlog): `s.Path(p) string` (`sdb/pipeline.go`) joins a relative path to `Paths.FilesDir`, expands `~`, and leaves an absolute path as written, through `pipeline.ResolvePath(filesDir, p)`, the rule `Env.Path` now calls too, so a script and a file node cannot disagree. It returns one value so it goes straight into `os.Create(s.Path("out.csv"))`; a `~` path with no home directory comes back as written. A `go.action` or `script.run` node gets the run's session, so the same `s.Path` works there (N-200 is the one case where it differs from the run's directory). Beyond the item, `s.Export` also goes through `s.Path`, the way `csv.write`'s path goes through `Env.Path`. That fixes the built-in `export_report` example and the `export` template for schedules. They now print where each file landed, and the template's "relative to the directory dbc runs in" caveat is gone. The cost is the shell: `dbc script` puts a relative export in files_dir, not the cwd. `s.Export` also makes missing directories, as `csv.write` does; the real-binary check found the example failing when `files_dir = "data"` did not exist yet. To fit the summary budget, the sdb API summary prints a field group (`Pipeline, Fragment, Node string`) on one line instead of repeating its doc per name: 14,293 bytes with `s.Path`, 43 under 14 KB. Docs: README "Files" under the `sdb.S` API, the API tables in the README and `scripting.md`, SKILL.md, `dbc.example.toml`, config comments, the `go.action` palette doc. Tests: `sdb.TestPath`; `script.TestScriptFilesDir` (a script's own file, `s.Export` into a missing files_dir and a new subdirectory, a `go.action`, a `script.run`, nothing in the cwd), shown to fail without the `Export` change and without its mkdir; `TestSummary` checks the one-line group. Checked in the real binary from another cwd: a script's own file and export, `export_report` by name with no `data/` yet, and `dbc pipeline run` with both node kinds, all under files_dir.
- **N-190** · raised `2026-1009-1546-phase-6-plugin-sdk-builtins` · value medium
  A relative `path` in `csv.read`, `jsonl.read`, `csv.write` and
  `jsonl.write` is resolved against the process's working directory. For
  `dbc pipeline run` that is the shell's, as expected; for dbc web, the
  scheduler and dbc.app it is wherever the process was started (dbc.app's
  may be `/`), so a pipeline that works from a shell writes elsewhere, or
  fails, when scheduled. Resolve a relative path against one place (a
  `files_dir`, or the pipeline file's own directory), or have the check
  warn on a relative path in a scheduled job's pipelines.
  closed 2026-10-10, `2026-1010-1730-n190-files-dir` (from the cats-todo backlog): one place — a new config key `files_dir`, default the home directory, resolved like `scripts_dir` (`${VAR}`, `~`, relative to the config file, so `files_dir = "."` in a checkout's `./dbc.toml` is that checkout). `pipeline.Env.Path` puts a relative path there (`~/` and absolute as before; no files_dir, the old cwd), and all four file plugins open through it; the directory reaches the runner as `Options.FilesDir`, set by the jobs engine's `runOne` (which dbc web, its scheduler, the TUI and `dbc pipeline run` all go through) and by `sdb.RunPipelineSpec` from the new `sdb.Paths.FilesDir` (headless and workspace script sessions, a node's session). Why not the pipeline file's own directory: Builder pipelines and the examples have none, and data would land among the specs in `pipelines_dir`; why not only a check warning: it fixes nothing for dbc web's manual runs, nor for a path that comes in through `${param}`. Home rather than a dir beside the scripts: these are the user's files, and the premise's "dbc.app's may be `/`" was off — `DbcApp.swift` starts the helper in `$HOME`, so dbc.app's runs resolve where they did. The cost is the shell: `dbc pipeline run` no longer reads the current directory, so README and the skill say `-p in=$PWD/…`. A relative path that is not there fails with "(a relative path is in files_dir, …)" in the message itself, which the node's error shows (a serr field would not reach it). The `wait.file` example and the SDK doc use `e.Path`; `Env`'s copy of the directory is unexported so a plugin has that one way, which also kept sdb's API summary under its 14 KB budget (was 73 bytes under; now 46). Tests: `TestEnvPath`, `TestFilesDirRun` (all four plugins relative, the missing-file text in the node error), `TestEngineFilesDir`, config `TestFilesDir`. Checked in the real binary from another cwd: `dbc pipeline run` wrote and read back under `files_dir`, a script's `s.RunPipeline` likewise, the missing-file message, and `wait.file` copied into plugins_dir found its relative flag file. Follow-up N-199.
- **N-196** · raised `2026-1010-1329-n195-dotted-node-diags` · value low
  An invalid name's findings reach no card or lane. The check names an
  invalid node id by index (`frag/nodes[3]`) and an invalid fragment name
  likewise (`fragments[2]`, its nodes' `fragments[2]/…`), but `parseSpec`
  keeps both on the canvas under the names they have, so `diagsAt` keys
  them where nothing looks: no ⚠ on the card or lane, nothing in the
  inspector (a node's gets a JSON-view mark on its fragment's name, a
  fragment's none: `pipeline.Locate` finds neither). Map `nodes[i]` to
  the fragment's i-th node and `fragments[i]` to the spec's i-th
  fragment (the tab's spec keeps the file's order).
  closed 2026-10-10, `2026-1010-1650-n197-n196-locate-invalid-names`: `diagsAt` maps an index where to the spec's own list — `fragments[i]` to the i-th fragment, `nodes[i]` (and `nodes[i].field`) to the fragment's i-th node — and keys the finding as the lane and card key themselves (`f.name`, `f.name + "/" + n.id`, whether that is "", "a b" or no name at all), so the ⚠ reaches the card and lane, the inspector lists them, and the label is the field. `fieldMarks` takes a field's own finding by its `label` rather than the whole `frag/id.field`, which an indexed node's where never equals, so its code fields are marked too. The JSON view's marks come from N-197's `Locate`. Found on the way: N-195's loop read `n.id.length` for every node of the fragment, so a node with no `"id"` threw in `diagsAt` and broke the canvas whenever that fragment had a node finding (an id-less node always has one); ids are now read only when they are strings. Checked with a Node harness over the extracted `diagsAt`/`fieldMarks` (20 wheres; the old code throws, and without the id-less node keys `w/nodes[2]`, `fragments[1]`). e2e: "pipeline tabs" gains `pipelineInvalidNames` (node `a b` with a `${nope}`, a fragment named ""): ⚠2 on the card, ⚠ 1 on both lanes, both findings listed, the query's mark on its `${…}`, and the JSON view's marks on lines 7, 7 and 13; shown to fail on the old `pipelines.js` (no ⚠) and, separately, on the old `Locate` (marks on line 5, the fragment's missing).
- **N-197** · raised `2026-1010-1329-n195-dotted-node-diags` · value low
  N-195's bug, server side: `pipeline.Locate` cuts a node's where at its
  first dot (`strings.Cut(rest, ".")`), so "w/my.src.query" looks for
  `"id": "my"`. Alone, my.src's finding is placed on the fragment's
  `"name"` line; beside a node `my`, on my's `"id"` line. That is the
  JSON view's mark and the TUI's `file:line:col` after $EDITOR. Try the
  longest prefix first: each cut from the last dot back, the first whose
  `"id"` is found after the fragment's name.
  closed 2026-10-10, `2026-1010-1650-n197-n196-locate-invalid-names`: `Locate` parses the text and matches the where's names against those it declares (`fragmentAt`, `nodeAt`): the fragment by `fragments[i]` or its name, the node by `nodes[i]` or the longest of the fragment's ids that is the whole rest or is followed by a dot. Matching against the spec rather than trying cuts in the text, as the item proposed, keeps a later fragment's node with the longer id from being taken. Names are compared decoded (`""`, escapes), and a duplicate is found as itself by skipping its earlier namesakes. A where naming nothing the text has, or text that does not parse, falls back to the first-dot cut. Found on the way: a fragment's `"name"` was searched from the top, so in a pipeline named like its fragment ("orders"/"orders") the fragment's findings were marked on the pipeline's name; it is now looked for inside `"fragments": [`. `TestLocateNames` (13 wheres, 2 with no place) fails on the old `Locate` in 10.
- **N-195** · raised `2026-1009-1632-n175-pipeline-code-editors` · value low
  A node id may hold dots (`pipeline.ValidName`), but `diagsAt` in
  `pipelines.js` keys a node's diags by the `where` up to its first dot
  ("load/my.src.query" → node "my"), and `drawDiags` labels a field diag
  by what follows the first dot. So a node called `my.src` gets no ⚠ on
  its card, no list in its inspector and no marks in its code fields.
  Split `where` against the fragment's node ids instead (the longest id
  that prefixes it). Seen while writing `fieldMarks`, which matches the
  whole `frag/id.field` for this reason.
  closed 2026-10-10, `2026-1010-1329-n195-dotted-node-diags` (from the cats-todo backlog): `diagsAt` matches a `frag/…` where against the fragment's own node ids, the longest that is the whole rest or is followed by a dot (a field name holds none, so `my.src.query` is my.src's query even beside a node `my`); a where naming no node the spec has keeps the old first-dot cut. Each diag comes back with a `label` — the field, the edge (`frag:edge a→b` → "edge a→b", which the list had shown with no label at all), the parameter — and `drawDiags` prints that instead of what follows the first dot, which also mislabelled a dotted fragment's findings ("my.load" → "load: …"). A fragment of the spec's is matched before the pipeline's own places, so one called `params.v2` keeps its findings on its lane. e2e: "pipeline tabs" gains `pipelineDottedIDs` (nodes `my.src` and `my`, a `${nope}` in my.src's query: the ⚠ on my.src's card and not my's, "query: ${nope} …" in the inspector, the mark on the `${…}` in the query's editor; the tab put back clean) — shown to fail on the old `pipelines.js`.
- **N-175** · raised `2026-1009-1122-phase-2-pipeline-tab` · value medium
  The pipeline inspector's SQL and Go fields are plain code boxes
  (`pipelines.js` field(): a textarea, Tab indents). A `go.transform`'s
  `Apply` is written there without colouring, `sdb` completion or the
  check's marks on its lines (its errors are listed under the inspector,
  as text). Use small Monaco editors for `sql` and `go` fields — the
  script tab's Go completion (`scripts.js` register) and its markers —
  disposed when the selection moves.
  closed 2026-10-09, `2026-1009-1632-n175-pipeline-code-editors` (from the cats-todo backlog): `editor.js` `mini()` makes a small Monaco on a model of its own — height follows the text between min and max lines, the page's theme, `setMarkers` drawing the script tab's squiggles, gutter dot, box and end-of-line note; null before Monaco loads, so the inspector keeps its code box until then and is redrawn once it is up. The pipeline inspector's `sql` fields are coloured in the dialect of the node's `conn` (the sidebar's driver, `editor.langOf`), its `go` fields get everything registered for "go" (scripts.js's sdb completion and hover); a Go field's check diags (`code:L:C: …`, already on snippet lines) and a field's own diags are marked on its lines (`fieldMarks`, matched on the exact `frag/id.field`). Editors are disposed before each inspector redraw and when the tab hides. Found on the way: the workbench's `addCommand` chords are page-wide in standalone Monaco, so Ctrl+S / Ctrl+Enter already work from a mini, but `!dbcScript` let Ctrl+X explain from one — each mini sets `dbcScript`; the workspace's SQL completion and symbol providers skip mini models (a pipeline tab has no connection); `scripts.js` `varType` now reads a parameter (`func Apply(b *sdb.Batch)` → `b.` completes); the inspector's `.ifield input/textarea` CSS scoped to a field's own control so it leaves Monaco's input alone. README's inspector paragraph. e2e: "pipeline tabs" types its query into the mini and gains `pipelineCodeField` (Go language, `e.` completion, a compile error marked on line 2 under the caret, Ctrl+X not explaining — shown to fail without the key — Ctrl+S saving from inside, disposal on reselect, `varType` cases). Follow-ups N-192–N-195.
- **N-174** · raised `2026-1009-1004-phase-1-pipelines` · value medium
  Pipelines Phases 3–6, in order once Phase 2 is in: jobs (a DAG of
  pipelines, the in-house cron scheduler in `dbc web`, the webhook, run
  records as one JSON file per run, `dbc job run`, `dbc runs [--sql]`);
  the jobs canvas and the Runs view with drilldown (a `dag` layout package
  extracted from `erd/layout.go`); the TUI browser, Runs modal and run
  monitor tree; the plugin SDK (user plugin files in
  `~/.config/dbc/plugins`, `go.sink`, `text.clean`, `lookup`, `cols.cast`,
  `cols.add`, `rows.dedupe`, `csv.*`/`jsonl.*`, `pipeline.check`,
  `sql.write` upsert). Each phase's scope is in the plan.
  Updated `2026-1009-1122-phase-2-pipeline-tab`: Phase 2 is in (N-173), so Phase 3 is next. Its engine
  half exists: `jobs.Engine` runs single pipelines with a `Run` record and
  events shaped for jobs; Phase 3 adds the DAG, the scheduler, the records
  on disk and the CLI.
  Updated `2026-1009-1254-phase-3-jobs-scheduler-runs`: Phase 3 is in — job specs and `CheckJob`, the
  in-house cron parser, the DAG walk with the failure, parallel, overlap
  and timeout policies, `s.RunJob`, run records in `runs_dir` (interrupted
  by heartbeat age), the scheduler in `dbc web` (claims per fire across
  processes), the webhook, `dbc jobs`, `dbc job run|check`, `dbc runs
  [--sql]`, `dbc run show`. Phase 4 is next: the `dag` layout package,
  the jobs tab, the Runs view with drilldown, and `dbc run cancel`.
  Updated `2026-1009-1349-phase-4-jobs-tab-runs-view`: Phase 4 is in — package `dag` (erd's layout
  steps 1–4, its output unchanged), the job layout (job-check, the jobs
  layout route, a job run's record), job tabs (`jobs.js`), the Runs view
  (`runs.js`: Alt+R, ◷ Runs, a job tab's face; the run page's DAG with the
  critical path, fragments on the run's time axis, node counters, the
  filtered log, live), `dbc run cancel` through dbc web's API. Phase 5,
  the TUI (browser, Runs modal, run monitor tree), is next.
  Updated `2026-1009-1449-phase-5-tui-pipelines-jobs`: Phase 5 is in — the TUI owns an engine (events
  through a non-blocking pump), the `Ctrl+J` browser (run, params, `$EDITOR`
  and the check placed by line, new, copy, trash), the run monitor tree,
  the `Alt+J` Runs list, run lines in the log and `● name 3m12s` on the
  status bar. Phase 6, the plugin SDK and the rest of the built-ins, is
  next.
  closed 2026-10-09, `2026-1009-1546-phase-6-plugin-sdk-builtins`: Phase 6 is in, so all of Phases 3–6 are. The plugin SDK — `.go` files in the new `plugins_dir`, `var Plugin = sdb.Plugin{…}` plus the kind's funcs reading `e.Cfg` (new `pipeline.Env.Cfg`), loaded by `script.LoadPlugins`/`SyncPlugins` (in `script`, as it needs the interpreter; one interpreter per node, not per process; the user set swapped whole by `pipeline.SetUserPlugins`, broken files listed by `pipeline.PluginProblems` and named in a check), `script.CheckPlugin`, `userdata/plugins.go`, `dbc plugins` (yours with their file) and `dbc plugins --check`; dbc web's plugin files (`web/plugins.go`: the Ctrl+O Plugins section, script tabs named `plugin:<file>`, load on save and a 2 s watch, the palette's Yours section with broken files ⚠), the TUI's Ctrl+O Plugins section (Enter edits, check and load on return), `pipeline.Summary()` for the assistant; the built-ins `csv.read`, `jsonl.read`, `csv.write`, `jsonl.write`, `cols.cast`, `cols.add`, `text.clean`, `lookup`, `rows.dedupe`, `discard`, `pipeline.check`, `go.sink`, and `sql.write mode: upsert` (Postgres: a temp table merged `DISTINCT ON … ctid DESC`; SQLite: `ON CONFLICT`); four example plugins (`scripts/plugins/`); README *Plugins of your own*, the dbc skill, the plan's outcome. Also found: yaegi mis-stores an operator's result put into a row (`b.Rows[i][c] = s + "!"`) and drops the batch — `lintStoreComputed`, a log line on a transform's first dropped batch, and a plugin Check's `warning:` now a warning (N-188). Tests in pipeline, etl (live Postgres run), script, web, tui; e2e steps "plugin files and the palette" and "Ctrl+O plugins: …".

- **N-173** · raised `2026-1009-1004-phase-1-pipelines` · value high
  Pipelines Phase 2: the pipeline tab in dbc web (`ai_docs/plans/
  pipelines.md`, §6 and Phase 2) — the routes (pipelines store, check,
  preview, run, export, plugins, schema), a minimal server-wide engine
  running single pipelines with `job.*` events, `stage.js` factored out of
  `plan.js`, `pipelines.js` (palette, lane canvas with ports and
  drag-to-connect, inspector generated from `Field`s, run panel), the
  scripts browser's Pipelines section, previews into the grid, an e2e
  step. Phase 1 (the `pipeline` package, the Go plugins, the builder,
  `dbc pipeline run|check|export`) is done.
  closed 2026-10-09, `2026-1009-1122-phase-2-pipeline-tab`: Phase 2 is in. Package `jobs` (the engine: single pipelines, several at once, a run record and events per run) owned by dbc web's `Server`; routes for the pipelines store (the scripts protocol), check (diags placed by line), preview (unsaved text), run, export, plugins and runs; `job.*` window events; a preview's rows land in the asking tab's grid (`workspace.ShowResult`); `pipeline.Options.Progress` also reports each fragment's start and end. The page: pipeline tabs (`pipelines.js`, `stage.js`) — palette, lanes of cards wired port to port by pointer drags, an inspector drawn from the plugins' fields, ⚠ from the check, ◎ Preview into the grid, ▶ Run and ■ Stop with counters on the cards, a JSON view, ⇪ Go into a script tab, drafts and a conflict dialog — and the scripts browser's Pipelines section. Not as sketched: no `pipeline-schema` route (the vendored Monaco has no JSON language service; a Monarch grammar and the check's markers instead), `plan.js` not moved onto `stage.js`, code boxes for SQL/Go fields (N-175), a plain `table` field (N-176). Route tests in `web/pipelines_test.go`, engine tests in `jobs`, and the web e2e step "pipeline tabs" (a pipeline built, previewed, saved, run, reloaded, edited as JSON, stopped and exported, in Chrome).

- **N-116** · raised `2026-1005-1450-tui-web-parity` · value low
  Tab groups in the TUI. dbc web has them (`tabgroups.js`: ad-hoc and
  connection groups, collapse to a chip); the TUI's strip has no groups.
  Only worth it once someone keeps more tabs than the strip shows.
  Updated `2026-1005-1533-new-tab-group-target`: the web strip's + now
  shows the group a new tab joins (its colour, its tooltip), and a
  right-click on + or a group's "New tab in <group>" opens a tab in any
  group, on that group's connection. A TUI port should carry both.
  Updated `2026-1006-1804-idle-connection-group-chips`: a connection group
  with no tab now keeps a hollow chip at the strip's end (click opens a tab
  on its connection, right-click its menu); a TUI port should carry that
  too.
  closed 2026-10-08, `2026-1008-1939-tui-tab-groups` (from the cats-todo backlog): new `tui/tabgroups.go` — dbc web's model ported decision for decision (ad-hoc and connection groups, deepest connection group wins, exclusions, one group per tab resolved by tab key, `arrangeTabs` reorders `m.tabs` after every Update so ⌥1…9 and the strip agree, fold hides members but never the tab on screen, names ≤8 letters/digits unique case-insensitively, six hues per light/dark background from app.css). The strip (`drawTabs`) draws each group's filled chip before its first tab (`name +N` folded), members underlined in the group's colour and joined by the border in that colour, idle connection groups as hollow `[name]` chips after the tabs (click opens a tab on its connection, right-click its menu), and + in the landing group's colour with a hover hint naming the group (the terminal's tooltip); right-click on + opens a tab in any group (`newTabIn`, on `connFor`'s connection). Chip click folds; chip right-click and the tab menu's group rows reach Add to group… / Remove / the group menu (New tab in, collapse, rename, make ad-hoc, close group's tabs — skipping transactional sessions — ungroup, member rows); ⌥G is the keyboard door. The strip now also shows with one tab when groups exist. Saved in the layout file (`userdata.LayoutTabGroup`, members by saved-tab index); a renamed connection takes its group along; a group whose connection was removed refuses New tab with a pointer to Ungroup. Help, README. Tests in `tui/tabgroups_test.go`.

- **N-118** · raised `2026-1005-1450-tui-web-parity` · value low
  A references list for ⇧F12 in the TUI, like Monaco's peek: today the uses
  are underlined, listed by line in the log, and ⇧F12 again steps through
  them. A small modal list (line + text, Enter jumps) if stepping is not
  enough.
  closed 2026-10-08, `2026-1008-1917-tui-references-list` (from the cats-todo backlog): `tui/usages.go` — ⇧F12 still marks and logs the uses, and with two or more opens `usesModal`: one row per use (line number, the line with leading blanks trimmed and the use underlined in the editor's syntax colours, "declared" on the declaration; a long line is shown from just before the use behind `…`). It places itself over the results pane under the editor (new `placedModal` in `modalRect`, centered when that pane is too short) so the editor previews the use the cursor is on, as a selection since the caret is hidden under a modal. ↑↓/PgUp/PgDn/Home/End and ⇧F12 (wraps) step, Enter or a click lands the caret at the use's start (no selection left for a key to replace), Esc or ✕ restores caret, selection and scroll (`caretView`). ⇧F12 again with the marks up reopens the list one use on, so repeated ⇧F12 still steps; a lone declaration gets marks but no list. Help, README. Tests `TestShiftF12MarksUsesAndStepsThroughThem` (reworked), `TestUsesListPreviewsAndEscGoesBack`, `TestUsesListRowsAndClick`, `TestShiftF12OneUseOpensNoList`; e2e step "Shift+F12 lists the uses; Enter goes to one" (new `term.raw`: x/vt cannot encode shifted function keys, so it sends xterm's `ESC[24;2~`).

- **N-137** · raised `2026-1007-0229-next-list-sweep-3` · value low
  The TUI assistant does not send a script's context. dbc web's script
  tabs now do (N-134: the source as Go, the connections, the run's error
  or result, the sdb API summary); in the TUI scripts go to `$EDITOR`, so
  the assistant sees only a script run's result. After a TUI script run it
  could attach `ScriptChatContext` for that script.
  closed 2026-10-08, `2026-1008-1856-tui-assistant-script-context` (from the cats-todo backlog): while the last run on the connection was a script (`workspace.LastScript`, the path now kept beside `lastScript` via `RunDone.ScriptPath`) and the editor is untouched since the run started (`editor.Stamp`/`Touched`: an edit or a caret move), `tui.chatContext` asks `ScriptChatContext` with the file's source — re-read only when its size or mtime changes, "" if it is gone — instead of the editor's statement. A statement or explain run clears it as before. The sdb API summary goes once per conversation (`chatPane.apiSent`, reset with `first`), and the chip forecasts it. The premise was off: the TUI sent nothing of a script run, since `lastStmt` is "" after one. The empty pane's hint and the README's TUI scripts section say so. Tests `TestAssistantAsksAboutTheScriptThatRan`, `TestAssistantScriptResultThenAStatementRun`, `TestAssistantRereadsAnEditedScript`.

- **N-141** · raised `2026-1007-1054-web-tab-to-table-find` · value low
  The TUI's Tables pane has no type-to-find. dbc web's sidebar now has a
  table box under db/schema (a schema picked with Tab lands there, typing
  narrows the list, Enter previews). In the TUI the pane's letters are
  already keys (`j k g G c e d s #`), so it would be a `/` that opens a
  filter line over the list, as the pickers' `pickModal` filters. Offered
  at the end of the session; the user did not answer.
  closed 2026-10-08, `2026-1008-1844-tui-tables-find` (from the cats-todo backlog): `tui/tablefind.go`. `/` in the Tables pane (or the pane menu's "Find a table…" / "Find a routine…") opens a `⌕` line under the navigator rows. Typing narrows the list case-insensitively anywhere in the name, as `pickModal` does, and the title reads `Tables · 3 of 40` (`Routines · …` likewise). While typing, letters are text and `?` is not help; ↑↓/PgUp/PgDn/Ctrl+N move; Enter previews (a routine: its DDL) and keeps the filter; Esc clears and keeps the cursor on the found row. Off the line, `/` or a click on it resumes and Esc clears. Typing ends whenever focus leaves the pane (settled in `drawTablesPane`). The filter sits between catalog and list (`setTableRows`, which `fillTables`/`fillRoutines` now call), so row counts and relists land under it. It is per tab (`tfind`, parked/loaded with `tables`). `refreshTables` (a new catalog) drops the text, and a relist keeps it. The "Diagram all tables" item's "no tables" check uses the unfiltered total. Tests `TestTablesFind`, `TestTablesFindEdges`, `TestTablesFindAcrossCatalogs`; README and F1 keys updated.

- **N-167** · raised `2026-1008-1826-script-rename-f2` · value low
  Script F2 can rename a method that satisfies an interface only an import
  knows, such as `String()` for `fmt.Stringer`. Imports are faked, so the
  recheck sees no error, and `s.Print(v)` silently stops calling it.
  (`Error()` is safe, because `error` is a universe type and the recheck
  catches the break.) Refuse, or warn on, a method whose name is a
  well-known interface's (String, Format, MarshalJSON, Scan, Value…).
  closed 2026-10-08, `2026-1008-1834-script-rename-kept-methods` (from the cats-todo backlog): `script/rename_iface.go`. A concrete type's method whose name and signature are a well-known interface's is refused both ways — up front as `Symbol.Fixed` (the box does not open), and as a rename *to* such a name, since the method would start being called. The signature is read from the declaration's syntax (imported parameter types are invalid under stand-in imports), normalized (`f.State` under a renamed import → `fmt.State`, `uint8` → `byte`, `interface{}` → `any`, a script's own type as `main.T`), so `String(w int) string` or `Len() int64` still rename. An interface's own method is not refused. `Error()` is on the list after all: the recheck catches a break only where the script uses the value as an `error`, not when fmt finds it by asserting. The list covers fmt, encoding/json/xml/gob's marshalers, `sql.Scanner`/`driver.Valuer`, errors' Unwrap/Is/As, io's Read/Write/Close/WriteTo/ReadFrom, and sort/heap. Tests in `script/rename_test.go`.
- **N-164** · raised `2026-1008-1518-script-goto-def-usages-inline-diags` · value low
  Rename (F2) in a script tab. `script.Resolve` already finds every use of a
  name the script declares, scope by scope, so the edits are those spans.
  Refuse an imported member (`s.Query`), a builtin, or a new name that is
  already taken in that scope (go/types' `Scope.LookupParent`). Mirror the
  SQL editor's rename provider (`editor.js` `registerSymbols`).
  closed 2026-10-08, `2026-1008-1826-script-rename-f2` (from the cats-todo backlog): F2 in a script tab renames through `script.Rename` (`script/rename.go`, `POST /api/v1/script-symbol-rename`, a provider in `scripts.js` modelled on `registerSymbols`). The rename box does not open on `Symbol.Fixed`: an imported member, a builtin, the script's `Run`, an embedded field, or a type that something embeds. A taken name is caught by `Scope.Lookup` at the declaration (package scope and file scope checked against each other) and by `LookupParent` at every use. Then the renamed text is type-checked again: every ident must bind as before and no new error may appear. That catches field/method collisions and an outer name's uses captured by the renamed one. An unnamed import gets a name (`import db "…/sdb"`). Tests in script and web; web e2e gains F2 on the shadowed-n script and a refusal on `s.Print`.
- **N-165** · raised `2026-1008-1518-script-goto-def-usages-inline-diags` · value medium
  The SQL editor's Shift+F12 has Monaco's two-reference quirk. With just
  the declaration and one use (an alias used once), Go to References jumps
  instead of listing, and from the use it does nothing. Script tabs now bind
  Shift+F12 to their own "Go to Usages"
  (`editor.action.referenceSearch.trigger`, always the list); do the same
  for SQL tabs, or widen that action's precondition.
  closed 2026-10-08, `2026-1008-1537-sql-usages-and-v0.11.0`: the `dbc.goToUsages` action (Shift+F12 and the right-click "Go to Usages", `editor.action.referenceSearch.trigger`) now has the precondition `editorHasReferenceProvider` instead of `dbcScript`, so SQL tabs get it too and always see the list. e2e `aliasRename` adds a step for an alias used once (`SELECT c.name FROM cats c`, caret on the use): two rows. With the old precondition the step times out.
- **N-158** · raised `2026-1008-0000-rerun-result-tab` · value low
  A rerun of a result tab (`r`, `RerunResultTab`) drops the grid's sort in
  both UIs: the TUI's `grid.SetResult` resets `sortCol` even when it keeps
  hidden columns and widths for identical columns, and dbc web's
  `grid.load` starts a new seq with no sort. Refreshing a pinned result you
  had sorted then needs the header clicked again. Could keep the sort when
  the columns match, as the hidden columns are kept — though for an
  edit-the-WHERE run the result-order reset may be what is wanted, so
  perhaps for a rerun only.
  closed 2026-10-08, `2026-1008-1429-rerun-keeps-sort`: a rerun now keeps the sort, and only a rerun does. The workspace records on the tab the seq of the result a rerun replaced (`resultTab.rerunOf`, exported as `ResultTab.RerunOf` and `LastResultRerun`; any other landing sets 0). The TUI grid tracks its seq; `syncResults` calls the new `grid.SetRerun` when `RerunOf` equals that seq, which keeps the sort (re-applied to the new rows) under the same same-columns test as hidden columns and widths. dbc web's `/result` page and the strip carry `rerunOf`. `grid.js` `load` keeps the sort when `rerunOf` is the seq on screen and the columns match, and `adopt` now takes the sort from the page. For a rerun that lands while the page is on another query tab or connection, `viewFor` falls back to the replaced result's kept view, and `restore` carries its sort, hidden columns and widths over (not the cursor or scroll). An edited statement run into the tab still starts in result order. Tests `TestRerunNotesTheResultItReplaced`, `TestGridSortSurvivesOnlyARerun`, `TestRerunKeepsTheSort`, `TestRerunOnTheWire` (rerunOf on the wire), and the e2e `resultTabsPerConn` step (the rerun stays sorted, arrow and all). The background-landing path in web (`viewFor`'s fallback) has no e2e check.
- **N-155** · raised `2026-1007-1606-run-all-tab-per-statement` · value low
  A run of several statements reports only one count: that of the result
  on screen. A write's "n affected" was lost before too unless it came
  last; since N-147 a write gets no result tab, so after
  `SELECT …; UPDATE …` even the last UPDATE's count is gone (the done note
  names the SELECT's rows). DataGrip writes a line per statement to its
  output. Could log one line per write statement (folded
  past a few, so a script of 500 INSERTs does not flood the log).
  closed 2026-10-07, `2026-1007-1646-run-all-write-log-lines`: each write in a run of several statements now gets a log line, `statement i/n: k affected — …` (`writeLog` in `workspace/run.go`, fed by `Run`'s loop). DDL says `done`, since its count is 0 on most drivers and stale on SQLite; BEGIN, SET, COMMIT and ROLLBACK get no line; a statement that returns rows has its tab. Past five writes the rest fold into one line with their total. A single statement keeps its count in the done note only. A failed run logs the writes before the failure, ahead of the error. Test `TestRunAllLogsEachWrite`; README's run-all paragraph, which already claimed "the log has its count", now says how.
- **N-153** · raised `2026-1007-1553-pg-copy-move-rows` · value low
  A same-database move whose load waits on the source's own uncommitted
  write now hangs until canceled. Examples: an archive with a foreign key
  into the table being emptied, or rows moved back into the table they came
  from. Postgres cannot see the cycle, which runs through this process
  (as with TRUNCATE in `loadOptions`). Before N-144's fix the same copy
  committed the source and lost the rows. A `lock_timeout` on the load
  within one database would turn it into an error.
  closed 2026-10-07, `2026-1007-1639-same-db-move-lock-timeout` (from the cats-todo backlog): a copy from a Query within one Postgres database sets a `lock_timeout` on both sides, the load (first in its Setup, `loadOptions`) and the source read (`sourceSetup`, through the new unexported `read` and in `copyDirect`'s transaction). The source needed one too: on the direct path a Truncate's DELETE runs before the read starts, so the read is the one that waits. The bound is 30s (`sameDBLockTimeout`), set with a conditional `set_config(…, true)`, so a lock_timeout the session already has stands. Copy now asks `samePGDatabase` once and passes `same` down. A 55P03 from such a copy is explained in the error's text (`lockTimeoutHint`), since a script shows only the text; the read rolls back, so the source keeps its rows. Live `TestLivePGMoveRows` gains six same-database cases (FK into the source, rows moved back, rows moved back with Truncate; each on both paths), which hang without the fix, plus a check that an existing lock_timeout stands. Checked with a script through the built binary: the FK move failed after 30s, and the source kept all 5 rows.

- **N-149** · raised `2026-1007-1347-connection-refresh` · value medium
  The sidebar does not relist after DDL run in dbc (CREATE / DROP / ALTER /
  RENAME of a table). The completion cache is dropped already
  (`dropCompletionsAfterRunLocked`), but the table list waits for the
  connections menu's Refresh. Could start the same catalog re-read
  (`connectLocked(…, refresh)`, keeping the pick and the session) after a
  run whose statements include a DDL verb, or a script. Other query tabs on
  the same connection keep their stale list either way, as they do for row
  counts until their own recount.
  Updated `2026-1007-1423-script-ddl-log`: a script now reports each DDL
  statement as it runs (`sdb.S.logDDL`, classified by `sqlsplit.IsDDL`), so
  "or a script" can narrow to a script that ran DDL. `IsDDL` counts
  TRUNCATE/GRANT/REVOKE but not ATTACH/DETACH; `workspace.ddlVerbs` is the
  reverse. They answer different questions (DDL vs catalog-changing), so
  check which this needs before sharing one.
  closed 2026-10-07, `2026-1007-1612-sidebar-relist-after-ddl` (from the cats-todo backlog): a run that may have changed the catalog now relists the sidebar on its own (`RunDone.Relist`, a `connectLocked(…, kindRelist)` re-read: Refresh's pick and session, quieter words, the status bar left to the run). The classifier is neither `IsDDL` nor a copy: `workspace.ddlVerbs` moved to `sqlsplit.ChangesCatalog` (catalog-changing: with ATTACH/DETACH, without TRUNCATE/GRANT/REVOKE), which completion's drop and the relist now share. A script relists only when it ran such a statement on its connection (`sdb.S.CatalogChanged`, noted where `logDDL` sees every statement, log on or off). Found on the way: DDL inside a transaction is invisible to the pool the relist reads through, so the COMMIT (or END) run after DDL relists again (`ddlSinceCommit`). Also a re-read during a schema pick now asks for the pick in flight rather than undoing it, Refresh included. The TUI starts a background tab's relist at once (else the tab stayed mid-connect until revisited), and dbc web's page keeps the run's status on a `relisted` "conn". Other tabs on the connection still keep their list until their own Refresh. Tests in sqlsplit, workspace, tui (one fails without the background-tab start) and web; web e2e passes.
- **N-147** · raised `2026-1007-1245-result-tabs-per-connection` · value low
  One result tab per statement for a multi-statement run. Run all (or a
  selection of several) still lands only the last statement's result, in
  one tab. DBeaver and DataGrip open a tab per statement that returns rows;
  with result tabs that is now a small step (placeLocked per statement),
  but it would interact with the cap and with "a run replaces its tab".
  closed 2026-10-07, `2026-1007-1606-run-all-tab-per-statement`: a run of several statements gives each statement that returned rows a tab (`placeRunLocked`); a write gets none, and with no rows anywhere the last result lands alone. One run's tabs form a group (`resultTab.run`). A rerun of several statements refills the group in order and closes the tabs it has no result for; a single-statement run replaces only its own tab. New tabs go after the group's last. The cap drops other runs' unpinned tabs before the run's own oldest, so the last results show, with a log line for the rest. A failed run still lands the results before the failure. The assistant gets the on-screen tab's rows only when that tab holds the statement under the caret (`attachTabLocked`). `RunDone.Tabs` added; `RunDone.Result` is the result on screen, and can be set alongside `Err`.

- **N-144** · raised `2026-1007-1156-pg-copy-hardening` · value low
  A Postgres `Query` that is a `DELETE … RETURNING` (a "move rows" copy)
  fails on the direct path with a bare syntax error. `describe` wraps it
  in `SELECT * FROM (…) LIMIT 0`, which can't hold DML. `COPY (…) TO
  STDOUT` could, and the row path (Args or a Transform) already runs it,
  committing the source only when its Reader closes. Either describe DML
  another way or refuse it up front with a clear message. Query is
  documented as "any SELECT", so nothing promises it today.
  closed 2026-10-07, `2026-1007-1553-pg-copy-move-rows` (from the cats-todo backlog): DML is described another way. `describe` now parses the query and describes it without running it (pgconn `Prepare` on the unnamed statement), so a write with `RETURNING` or a writing `WITH` copies on the direct path. On the way: the row path lost a failed move's rows, because the Reader committed the source at its last row, before the load's commit failed. Both paths now commit the source after the load (`Reader.holdTx`/`rollback`, `copyDirect`'s end). A write without `RETURNING` is refused from its text before it runs, on every engine (`returnsRows`), and `$1` without Args gets a clear refusal on the direct path. Live `TestLivePGMoveRows` and SQLite `TestCopyQueryThatWrites` both fail on the old code; checked with a script through the built binary.
- **N-140** · raised `2026-1007-1036-trailing-comment-split` · value low
  A comment on its own line between two statements still heads the one
  below it, so a separator such as `---` is inside that statement's gutter
  marker (and its text). The marker could start at the statement's first
  code line instead, leaving header comments unmarked. Offered at the end
  of the session; the user did not answer.
  closed 2026-10-07, `2026-1007-1541-stmt-marker-skips-header-comments` (from the cats-todo backlog): `sqlsplit.Stmt` gains `CodeStart`, the first byte outside blanks and comments (an open paren counts as code), and `workspace.StmtRange` starts the marker there, so the TUI and dbc web both leave a `---` header unmarked. The text is unchanged (it still carries the header comment, which runs and goes to history), and a caret on the header still picks the statement below. Unit tests in sqlsplit (`TestSplitCodeStart`) and workspace; checked against a fresh `dbc web`'s `/api/v1/stmt`.
- **N-148** · raised `2026-1007-1245-result-tabs-per-connection` · value low
  A dbc web script tab's log is keyed by the query tab, not the script: it
  survives a rename, but opening the script again in a new tab (or after
  closing its tab) starts an empty log. Key it by the script's name if
  script logs turn out to be read across tabs. Logs are per page (lost on
  a reload) in dbc web and per process in the TUI; neither is persisted.
  closed 2026-10-07, `2026-1007-1411-script-log-by-name` (from the cats-todo backlog): a script tab's log is keyed by the script's name (`"\x01script:" + name`, `logKeyOf` in `web/static/js/app.js`), so closing the tab and opening the script again shows its earlier lines. A rename moves the log, whether or not a tab is open on it (`dbc.moveLog` in `core.js`, called from `scriptKit.renamed`). Lines are appended to the target, so the rename's double apply (response and event) is harmless. Trash and restore keep the name, so they keep the log. On the way: the log header now follows a rename (it kept reading `Log · <old name>`). Logs are still per page; README says so. Covered by the "script tabs" e2e step: the log after a rename, the query tab's log without the script's lines, and the log back in a new tab after a close.
- **N-139** · raised `2026-1007-1036-trailing-comment-split` · value medium
  A comment after a statement's semicolon, on the same line, was taken as
  the next statement's header: the next statement's gutter marker started
  on that line (the two read as one), and Ctrl+R with the caret in the
  comment ran the next statement. From the cats-todo backlog.
  closed 2026-10-07, `2026-1007-1036-trailing-comment-split`: the splitter gives the rest of a semicolon's line, when it holds only blanks and comments, to the statement it ends (`chunk.tail`, `remarkEnd` in `sqlsplit/sqlsplit.go`): the caret there picks that statement and the next one starts on the line below. Code after the semicolon on the same line still starts the next statement there, its comment included. Unit tests in sqlsplit and workspace; checked against a fresh `dbc web`'s `/api/v1/stmt` and a headless run.
- **N-136** · raised `2026-1006-2224-scripts-tui-browser` · value low
  The TUI keeps only the last of a script's `s.Show`s: each one replaces
  the grid. dbc web keeps the newest 20 (`Workspace.ScriptResults`,
  `ShowScriptResult`) behind a "Result 1 · 2 · 3" switcher. The TUI could
  draw the same switcher on the results title (keys `[`/`]`, a click), since
  the workspace already keeps the list.
  closed 2026-10-07, `2026-1007-0229-next-list-sweep-3`: the TUI results title has the "Result 1 · 2 · 3" switcher (click a number, or `[` / `]` in the grid; a compact "Result ‹ k/N ›" when it does not fit), over the workspace's existing list, so copies, exports and the assistant follow the shown result (`tui/resultsets.go`). Unit tests plus the TUI e2e scripts step.
- **N-135** · raised `2026-1006-2020-scripts-web-ui` · value low
  Script drafts are keyed by name in one browser's localStorage. Two
  windows with the same script open in a tab share one draft key, and the
  last to type wins it. The file itself is still revision-checked, so
  nothing on disk is lost, only the other window's unsaved draft across a
  reload. Fix it with per-window keys plus a merge, or by keeping drafts on
  the server (the saved tab's buffer).
  closed 2026-10-07, `2026-1007-0229-next-list-sweep-3`: drafts are keyed `dbc.script.draft.<owner>:<name>` with the owner id in sessionStorage (a duplicated tab gets a new one) and a 30 s heartbeat. On open: this window's draft wins; else the newest draft of a closed window (or the old one-key format) is adopted and moved; a live window's draft is never read or overwritten. Rename moves drafts; dead owners are swept at boot. Covered by the "script tabs" e2e step.
- **N-134** · raised `2026-1006-2020-scripts-web-ui` · value low
  The assistant in a script tab is handed the Go script as "the query":
  `ChatContext` reads the editor's text as SQL, and its explain-this-query
  action and context chip say so. It should either send the script as a
  script (with the sdb API as context) or leave the editor out in a script
  tab.
  closed 2026-10-07, `2026-1007-0229-next-list-sweep-3`: a script tab asks about the script: the source fenced as Go and named, the configured connections, the tables its SQL names, its own last run's error or result, and the sdb API summary (`sdbapi.Summary()`, ~8 KB) once per conversation. The chip and menu say "script"; Go blocks get ⤓ insert. On the way: a script run no longer leaves its error/result attributed to the last SQL statement (`lastStmt` cleared, `lastScript` recorded), which also fixes the TUI's cats staging. The TUI assistant does not send a script's context yet (N-137).
- **N-132** · raised `2026-1006-1915-scripts-store-check-examples` · value low
  The built-in examples (`scripts/embed.go`) are reachable only from Go
  until the scripts browser lands (phases 3–5). So `dbc script loop_params`
  in a fresh install, with an empty scripts dir, fails "no script", and
  `dbc scripts` does not mention the examples. Options: fall back to a
  built-in example by name after `scripts_dir`, and list examples (marked
  as such) in `dbc scripts`. Offered at the end of the session; the user
  did not answer.
  Updated `2026-1006-2020-scripts-web-ui`: dbc web now offers the examples (Ctrl+O, Enter
  makes a copy). Headless `dbc script`/`dbc scripts` and the TUI still do
  not; phase 5 covers the TUI.
  Updated `2026-1006-2224-scripts-tui-browser`: the TUI's browser lists the examples too
  (Enter or `d` copies one into the scripts dir). Only headless
  `dbc script NAME` / `dbc scripts` are left without them.
  Updated `2026-1006-2234-scripts-docs-and-skill`: the README and the dbc skill now say
  that headless `dbc script loop_params` does not find an example by name
  (run it by path from a checkout). So the gap is documented, not closed.
  closed 2026-10-07, `2026-1007-0229-next-list-sweep-3`: headless `dbc script NAME` falls back to a built-in example after the cwd and `scripts_dir` (your script wins), says so on stderr, and runs the binary's copy without writing it. `--check` resolves names the same way (`example:NAME.go`). `dbc scripts` lists the examples no script of yours shadows, with a new last column `kind` (script/example; modified `null` in JSON). README and the dbc skill updated.
- **N-126** · raised `2026-1006-1346-etl-scripting-layer` · value low
  Live MySQL tests for the ETL paths. `etl/live_test.go` covers Postgres
  only; MySQL is reasoned about, not run: Create runs outside the load's
  transaction (implicit commit), Truncate is a DELETE, a text primary key
  becomes VARCHAR(255), and the text protocol's []byte values are read as
  strings by column type.
  closed 2026-10-07, `2026-1007-0229-next-list-sweep-3`: `etl/live_mysql_test.go`: MySQL→MySQL with Create (exact created types, VARCHAR/VARBINARY keys → (255), values with and without `parseTime`), a failed reload keeping the old rows (Truncate as DELETE inside the transaction; TRUNCATE makes it fail), Create's table left behind empty as documented, and MySQL↔Postgres both ways (text, numeric, timestamps, bytes). All pass on mysql:8.4. A Postgres `infinity` timestamp into DATETIME fails the load cleanly (pinned; see N-138).
- **N-120** · raised `2026-1005-1751-recent-chats-fold-v0.8.2` · value medium
  The e2e step "tab groups" (`web/e2e/web_test.go` `tabGroups`) times out
  after ~21s in most runs: 2 of 3 on untouched `main` (37ff3d7), 3 of 8
  with that session's change. Its failure dump showed status "ready on
  lite2" and no JS errors; the step's waitFor message was not captured.
  Together with N-110 it fails most full `DBC_E2E=1` runs, so the suite no
  longer gives a clean signal after an app.js/CSS change.
  Updated `2026-1006-1804-idle-connection-group-chips`: a lead. A new
  `p.MustElement("#conns .conn-item…").MustClick()` in this step hung
  forever right after a connect (sidebar redrawn, handle detached);
  clicking by coordinates (`at()`) fixed it, and the full suite then
  passed with "tab groups" in 2.3s (one run). The step keeps one such
  `MustClick` (lite2, after "Remove from group wip"), and the suite has a
  dozen more; moving them to coordinate clicks may end these timeouts.
  Updated `2026-1006-2020-scripts-web-ui`: it now fails on every run. On a clean checkout of HEAD
  (ecef8ac) it failed 3 of 3, and 3 of 3 with phase 4's changes, at the
  strip checks (`web_test.go:1098`/`1108`: an extra "Query 4", or `[lite]`
  before "Renamed tab"). Phase 4's step runs after it, so it was checked
  with `DBC_E2E_STEPS` set to every other step.
  closed 2026-10-07, `2026-1007-0229-next-list-sweep-3`: two app races, not the test. `tabBody` saved the on-screen tab's connection from `state.active`, which still holds the previous tab's between `activate` and its workspace's answer, so a quick switch saved "Renamed tab" on `lite`; it now uses `t.conn` (and `newTab` likewise). Layout PUTs could reach the server out of order, so quick Ctrl+B presses left `sideHidden` "1" under an open sidebar, and after the reload the folded sidebar's rows were unclickable; `dbc.putLayout` (`core.js`) now sends them in order. The e2e's sidebar/strip clicks go through a shared `clickAt` (coordinates, drawn targets only). Two new checks force each race and fail with its fix reverted. The full suite passed 5 of 5 runs in the fork and 3 of 3 on the merged tree.
- **N-119** · raised `2026-1005-1450-tui-web-parity` · value low
  The TUI connection form's TLS mode chips are cut off on terminals under
  about 75 columns. Wrap them onto a second row, or switch to a picker.
  closed 2026-10-07, `2026-1007-0229-next-list-sweep-3`: the chips wrap onto a second line where they do not fit (`chipRows` in `tui/connform.go`); the form's height counts the extra line, so rows below and click targets move with it. The real threshold was about 108 columns, not 75. `TestConnFormTLSChipsWrap`, `TestChipRows`.
- **N-097** · raised `2026-1002-0214-next-list-sweep-2` · value medium
  Run the live suites against a real MySQL (8.4), which this session could
  not: Docker Desktop's pulls hung in its proxy, and only `postgres:16-alpine`
  was cached. New or newly unskipped on MySQL: `TestLivePooledCancelReachesServer`
  (N-089's KILL of a canceled pooled statement), and the "at once" cases of
  `TestLiveSessionGuardFindsTheCut` and `TestLiveWorkspaceRetryOnce` (N-088's
  socket peek). With `DBC_LIVE_MYSQL_DSN` set: `go test -race ./db ./workspace`.
  Offline, both are covered by fakes (a v10-handshake server; a
  `driver.Connector`), and every Postgres live suite passes. Also N-094's
  MySQL half: editor completion on a real MySQL (backtick quoting, a
  `<conn>/<database>` pick, the first load), done on Postgres only.
  2026-10-06 (`2026-1006-1323-opt-in-exact-row-counts`): with postgres:17
  and mysql:8.4 containers, `TestLivePooledCancelReachesServer` FAILS —
  "connection N: busy is not 0 after 3s" (`live_session_test.go:564`) —
  also with that session's changes stashed, so it is not theirs. Which
  engine's subtest failed was not captured; it passed on Postgres 16 before,
  so probably MySQL, the KILL path. Every other live test passed.
  closed 2026-10-07, `2026-1007-0229-next-list-sweep-3`: the MySQL failure of `TestLivePooledCancelReachesServer` was a real bug: `connectionID` (`db/mysqlkill.go`) accepted only int64/[]byte/string, but go-sql-driver/mysql returns `CONNECTION_ID()` as uint64, so every pooled MySQL connection had an empty id and a canceled statement was never KILLed — N-089 never worked live (the offline fake returned int64). It now takes uint64, and the fake returns uint64 like the driver. With postgres:16 and mysql:8.4: `go test -race ./db ./workspace ./etl ./web ./tui .` passes on both engines, including the N-088 "at once" cases on MySQL. New `TestLiveWorkspaceCompletionMySQL` covers N-094's MySQL half headlessly (first load, backtick quoting, a `<conn>/<database>` switch); driving the editor by hand moved to N-115.
- **N-130** · raised `2026-1006-1855-scripts-dir-resolution` · value high
  Scripts revamp, phases 2–6 of `ai_docs/plans/scripts-revamp.md` (phase 1,
  where scripts live, is done): the script store (save with revision
  check, rename, trash and restore), `script.Check` (compile without
  running, plus a lint for `m[k], _ = …`), the repo samples built in as
  Examples and templates, the web API, script tabs in dbc web (Monaco Go,
  error markers, `sdb` completion, Run saves first), the TUI browser with
  `$EDITOR`, and `dbc script --check`. Until the Examples land, `./dbc` in
  a checkout with no `dbc.toml` and an empty `~/.config/dbc/scripts` warns
  that `./scripts` is no longer read.
  Updated `2026-1006-1915-scripts-store-check-examples`: phase 2 is done.
  It added the store (save with rev check, rename, trash/restore),
  `script.Check`, the embedded examples and templates, and
  `dbc script --check`. A checkout no longer warns about `./scripts`,
  because copies of the samples are skipped. Left: phases 3–6 (web API, web
  UI, TUI browser, docs rewrite).
  Updated `2026-1006-1937-scripts-web-api`: phase 3 is done. It added the web routes for
  the store, check, examples, templates and the sdb API, plus the `scripts`
  window event. Left: phases 4–6 (web UI, TUI browser, docs rewrite).
  Updated `2026-1006-2020-scripts-web-ui`: phase 4 is done. dbc web has script tabs (Monaco
  Go, check markers, sdb completion and hover, explicit save with
  conflicts and drafts, Run saves first), the Ctrl+O browser (templates,
  examples, trash), and a "Result 1 · 2 · 3" switcher for several
  `s.Show`s. Left: phases 5–6 (TUI browser, docs rewrite). README and the
  skill still describe Ctrl+O as a run-only picker until phase 6.
  Updated `2026-1006-2224-scripts-tui-browser`: phase 5 is done. The TUI's Ctrl+O is the
  browser (Scripts or templates, Examples, Trash; bare-letter keys, `/`
  filters), editing goes through `$VISUAL`/`$EDITOR` with `script.Check`
  on return, and every way of making a script edits it next. The README's
  Ctrl+O key row is updated; the rest of the docs and the skill are
  phase 6, which is all that is left.
  closed 2026-10-06, `2026-1006-2234-scripts-docs-and-skill`: phase 6 is done. The README's scripting section now covers the scripts browser (a TUI/web key table), script tabs, `$EDITOR` in the TUI, and the check. The dbc skill gained a write → check → run recipe and a browser section. Also `DescOf` now skips a directive-only comment group, so a script that starts with its build tag still gets a description.

- **N-110** · raised `2026-1005-1222-web-tab-groups` · value medium
  The e2e step "tabs survive a reload" timed out once on "its text back"
  (editor empty after the reload, status "ready on lite", no JS errors),
  then passed on five later runs with and without the tab-groups change.
  Likely a race between the reload and the console's load/save; worth a
  look if it recurs.
  Updated `2026-1005-1450-tui-web-parity`: recurs (3 of 10 runs), and narrowed down. In that
  step the new tab's typed text reaches the tab's saved buffer but never
  its console file: 20s after typing, `dbc.state.tab.console` is
  `console-2`, `dbc.editor.text()` is the typed SQL, and
  `GET /api/v1/consoles/…/console-2` is still `{text: "", rev: ""}` —
  so `scheduleSave`'s `saveConsole(docOf(tab))` writes nothing (the
  editor is likely on a document other than `docOf(tab)`, or `cons` has no
  entry for it). After the reload the tab's buffer and the empty console
  race for the editor. A user typing straight into a new tab could lose
  that text across a restart, so this is worth fixing in `followConsole` /
  `showConsole`, not only in the test.
  Updated `2026-1005-1751-recent-chats-fold-v0.8.2`: still recurs — 1 of 3
  runs on untouched `main` (37ff3d7) and 1 of 8 with that session's change.
  closed 2026-10-06, `2026-1006-2020-scripts-web-ui`: the root cause was `saveTab`. Called for the active tab, it cleared the debounced save timer (`scheduleSave`), and that timer also carried `saveConsole`. Typing into a new tab and then renaming it (or anything else that saves the tab) within 600 ms left the console file empty. Captured before the reload, the file was empty in every run, passing ones included. Those passed only because the page's goodbye request (`release`) saved the shown console as it unloaded. `saveTab` now saves the active tab's console as well (a no-op when unchanged). The step "tabs survive a reload" now checks the console file before reloading; with the fix reverted it fails there. It passed in 4 of 4 runs of every other step afterwards.

- **N-131** · raised `2026-1006-1855-scripts-dir-resolution` · value medium
  Copying a SQLite table into bytdb fails on a boolean column: SQLite
  hands back `adopted` as int64 0/1, and bytdb's bool column refuses it
  ("value does not fit column type", `bytdb.coerce`). Seen with
  `s.Copy("demo-sqlite", "demo-bytdb", "cats", …)`; the other direction
  works. Coerce 0/1 to bool in the etl writer for a bool destination
  column, or in bytdb's coerce.
  closed 2026-10-06, `2026-1006-1937-scripts-web-api`: fixed upstream in bytdb `v0.21.2`, whose `coerce` takes an integer 0/1 for a bool column (any other integer is an error). dbc now requires v0.21.2. `TestCopyBoolToBytdbCreates` copies a SQLite BOOLEAN with 1, 0 and NULL into a created bytdb table and filters `WHERE adopted`. It passes on v0.21.2 and fails on v0.21.1 with the N-131 error.

- **N-114** · raised `2026-1005-1352-sql-alias-rename` · value low
  Resolve columns too, starting with the ones the statement itself names:
  a CTE's or a derived table's output columns (`WITH t AS (SELECT count(*)
  AS n …) SELECT t.n`) and select-list aliases used in ORDER BY. Catalog
  columns would need the schema and a real idea of which table a bare
  column belongs to. Also: the e2e step covers F12 and F2 but not
  Shift+F12's references list.
  closed 2026-10-06, `2026-1006-1715-column-resolver`: `sqlcomplete/resolve.go` now resolves the columns a statement names itself. These are a CTE's or derived table's output columns (from the body's select list, or from a column list `t(n)` / `AS d(n)`, which wins) and select-list aliases used alone as ORDER BY items (a UNION's ORDER BY reads the first arm). A column passed through another CTE (`SELECT n FROM a`, `*`, `a.*`) is the same symbol, so F12 goes to the origin and a rename follows the chain. A bare `n` resolves only when every handle in its block has known columns. CTE and non-LATERAL derived bodies are sealed, so a bare name never resolves outward from them. A CTE column that is just a catalog column is found from `t.id` but not renamed. A column rename is refused if any reference in the statement would then resolve differently (a sibling with that name, an ambiguity, or a capture). The e2e step `aliasRename` now opens Shift+F12's references list (3 rows) and renames a CTE column, and the renamed statement runs. Catalog columns are still not resolved.

- **N-127** · raised `2026-1006-1346-etl-scripting-layer` · value low
  yaegi v0.16.1 silently drops a comma-ok assertion assigned straight into a
  map element (`m[k], _ = v.(string)` stores nothing, no error). Worked
  around in `scripts/copy_table.go` and noted in the README. Check a newer
  yaegi, or report it upstream with a minimal repro.
  closed 2026-10-06, `2026-1006-1659-yaegi-upstream-report`: no newer yaegi fixes it. v0.16.1 is still the newest tag, and master (`fcb76d1`, 2026-02-09) behaves the same. The bug is broader than a type assertion: any two-value assignment into a map element stores nothing (type assertion, comma-ok map read, two-value call), and a channel receive panics with `reflect.Value.SetBool on interface Value`. Slice elements and plain variables work. Upstream already had it as traefik/yaegi#1655 (open since 2024-08, no replies), so the minimal repro went there as a comment rather than a new issue. The README note and the `scripts/copy_table.go` comment now cover the wider scope and link the issue. The workaround stays until upstream fixes it.

- **N-128** · raised `2026-1006-1430-headless-dbc-copy` · value medium
  Copying a date column into bytdb fails ("invalid input syntax for type
  date"), from `s.Copy` and `dbc copy` alike. bytdb's driver
  (`stdlib.CheckNamedValue`, bytdb v0.21.0) binds every `time.Time` as
  `"2006-01-02 15:04:05…"` text, and `bytdb.ParseDate` accepts only
  `YYYY-MM-DD`. Postgres takes a midnight timestamp for a date, so the
  likely fix is in bytdb: accept it there (or in the driver).
  Fixed upstream in `2026-1006-1535-numeric-to-bytdb-and-date-fix-upstream`: bytdb N-026, released
  as bytdb `v0.21.1` (and `pgwire/v0.21.1`). `ParseDate` now accepts
  timestamp text and keeps the date as written, as Postgres does. To close
  this, bump dbc to bytdb v0.21.1 and add a date column to an etl
  SQLite→bytdb test. Run against the local bytdb, a SQLite→bytdb `Copy` of
  DATE columns already works.
  closed 2026-10-06, `2026-1006-1602-bump-bytdb-v0.21.1`: dbc requires bytdb `v0.21.1`. `TestCopyDateToBytdbCreates` copies SQLite DATE and TIMESTAMP columns, including pre-1970 dates and NULLs, into a created bytdb table. It passes on v0.21.1 and fails on v0.21.0 with the N-128 error.

- **N-129** · raised `2026-1006-1430-headless-dbc-copy` · value medium
  `Create` into bytdb fails on a `numeric`/`decimal` source column ("unknown
  column type", type=numeric). `etl.Engine.columnType` gives bytdb the
  Postgres type names, but bytdb's types are bool, int, float, string, bytes,
  timestamp, date, uuid, text_array, jsonb, so bytdb needs its own mapping in
  `etl/engine.go` (numeric → string or float; check timestamptz too).
  closed 2026-10-06, `2026-1006-1535-numeric-to-bytdb-and-date-fix-upstream`: `Engine.columnType` has a bytdb row, where numeric becomes `double precision`. A bytdb text column refuses SQLite's int64/float64 numerics; a float column takes those and the decimal strings from pgx and MySQL. The cost is silent rounding past ~15 significant digits, noted in the README. `timestamptz` stays, since bytdb parses it as timestamp. `familyOf` now also matches SQLite's `DECIMAL(10,2)`/`NUMERIC(5)`, which used to fall to text and failed the load the same way. `TestCopyNumericToBytdbCreates` checks the values and numeric ORDER BY, and fails on the old code.

- **N-125** · raised `2026-1006-1346-etl-scripting-layer` · value medium
  A headless `dbc copy` command over `etl.Copy` (`--from A --to B table`,
  `--create`, `--truncate`, `--where`, `--to`), so a cron job or shell
  pipeline can copy a table without writing a script. Today it takes a
  one-function script run with `dbc script`.
  closed 2026-10-06, `2026-1006-1430-headless-dbc-copy`: `copycmd.go` adds `dbc copy --from A --to B [--create] [--truncate] [--where SQL] <table> [dest-table]`, which goes through `sdb.S.Copy`. The second `--to` became the optional destination-table argument, since `--to` names the connection. Summary on stdout, progress on stderr only when it is a terminal; exit 0/1/2/130. Self-copy, unknown connections and the unused root flags (`-c -f --tx -k -t -o`) are usage errors. Unit tests plus binary runs on SQLite↔bytdb and Postgres 17 (2M-row direct COPY, rename with exact types, Ctrl+C rollback).

- **N-124** · raised `2026-1006-1323-opt-in-exact-row-counts` · value high
  The sidebar's row counts started on every connect, and on Postgres/MySQL a
  table the statistics put at 1M+ rows showed the estimate (`~1.2M`), which
  the user found far off. Wanted: counts off by default behind a checkbox,
  and exact counts only, via a `query_to_xml` `count(*)` per table.
  closed 2026-10-06, `2026-1006-1323-opt-in-exact-row-counts`: `Workspace.ShowRowCounts` (off by default, per workspace) gates every Counts job. The web Tables heading has a "rows" checkbox (`POST …/rowcounts`), and the TUI has `#`, a menu item and a `· rows` title. Counting is exact only: on Postgres one `PgCountsQuery` statement, falling back to a `count(*)` per table when it fails; MySQL, SQLite and bytdb count per table. Limits are 30 s per table and 2 min overall. `RunDone.Wrote` recounts other web tabs even when the writer's counts are off. Live PG/MySQL tests, including a privilege fallback, plus the e2e step, all pass.

- **N-123** · raised `2026-1006-1248-pg-error-context-and-script-notices` · value low
  Headless `dbc query` (`main.go` `runStatements`) runs on a pinned
  `db.Session` but never calls `Session.Notices`, so RAISE NOTICE output is
  dropped there. Print it to stderr as psql does (stdout carries the
  results), about five lines in `runStatements` or a `runHooks` callback.
  closed 2026-10-06, `2026-1006-1253-headless-query-notices`: `runHooks.onNotice` gets each notice right after its statement returns (before its result or failure is handled); `runQueryHeadless` prints them to stderr via `printNotices`, plus any left after `--tx`'s BEGIN and COMMIT/ROLLBACK (a deferred trigger's notice comes at commit). README notes it. Tests: `TestPrintNotices`, `TestRunStatementsNoticesOffPostgres`, `TestLiveRunStatementsNotices`; the real binary was driven against postgres:17.
- **N-122** · raised `2026-1006-1219-raise-notices-in-log` · value low
  Server notices (RAISE NOTICE …) are shown only for runs on the pinned
  session (the editor's runs). A Go script's `s.Query`/`s.Exec` goes through
  the pool (`Manager.RunContext`), where no sink is registered, so its
  notices are dropped. To fix it, pin a connection per script call (or
  register a sink around it) and send the notices to `s.Print`. MySQL's
  `SHOW WARNINGS` is the analogous gap on that engine.
  closed 2026-10-06, `2026-1006-1248-pg-error-context-and-script-notices`: new `db.Manager.RunNotices` runs a pooled Postgres statement on a checked-out connection with a notice sink (one retry on driver.ErrBadConn); `sdb.Query`/`Exec` use it and print each notice through `s.Print`. Tests: `TestRunNoticesOffPostgres`, `TestLiveRunNotices`, `TestLiveWorkspaceScriptNotices`. MySQL warnings left as they were; headless `dbc query` raised as N-123.
- **N-121** · raised `2026-1006-1219-raise-notices-in-log` · value low
  A failed Postgres statement's log line now carries the error's DETAIL and
  HINT (`db.withPgDetail`), but not its CONTEXT (`PgError.Where`), which
  says which function raised and from where ("PL/pgSQL function
  check_job(text,integer) line 7 at RAISE"). It was left out because for a
  DO block it only says `inline_code_block line 1`, and for nested calls it
  runs to several lines. Add it, perhaps only when it names a real function,
  if tracing a RAISE EXCEPTION through nested functions is wanted.
  closed 2026-10-06, `2026-1006-1248-pg-error-context-and-script-notices`: `db.withPgDetail` now appends ` — CONTEXT: …` via `pgContext`: frames innermost first joined by ←, the DO block's `inline_code_block` frame dropped, lines rejoined while a quoted statement's quotes are open, capped at 4 frames and 160 runes each. Tests: `TestPgContext`, `TestLiveRunNotices`.
- **N-113** · raised `2026-1005-1352-sql-alias-rename` · value medium
  Go to definition, usages and rename in the TUI editor. `dbc web` has them
  (F12 / Shift+F12 / F2, from `sqlcomplete.Resolve` and `Rename`); the TUI
  needs keys (one to jump to the declaration, one to step through the
  uses, one to rename in place), a way to show the uses (highlight them
  like the statement marker), and a small prompt for the new name. The
  resolver is UI-free and works in byte offsets, as the TUI's completion
  popup already does. The ask was "start with the resolver and web
  rename", so the TUI was left for later.
  closed 2026-10-05, `2026-1005-1450-tui-web-parity`: `tui/symbol.go` — F12 (and Ctrl+click) selects the declaration, ⇧F12 underlines every use and steps through them (F24 too, for terminals that send it), F2 renames through the shared `promptModal` as one undoable edit, quoted per dialect by `workspace.Rename`; the three are in the editor's right-click menu with the web's refusals. Tests: `tui/symbol_test.go`, e2e step "F2 renames an alias in place" (real binary in a pty). No references list (see N-118).
- **N-111** · raised `2026-1005-1247-web-grid-transpose` · value low
  Transpose in the TUI's grid. `dbc web` has it (`t`, ⇄ Transpose; copies
  and exports follow); the TUI could reuse `export.Transpose` and
  `PlainCellsTransposed` for its copy/export, but its grid drawing
  (`tui/grid.go`) would need a sideways mode. The ask said "at least the
  html js version", so only the web was done.
  closed 2026-10-05, `2026-1005-1450-tui-web-parity`: `tui/transpose.go` — `t` and the grid menu turn the grid; only the picture turns (cursor, sort, hidden columns keep their meaning), one shared record width plus a names column (keys, drags, double-click fit), copies/exports via `export.Transpose` (a single row as `column | value`), orientation kept across results as in the web. A turn starts the view at the left edge (`grid.reveal`). Tests: `tui/transpose_test.go`, e2e step "t transposes the grid and back".
- **N-102** · raised `2026-1005-1035-sql-consoles-per-database` · value low
  Rename and delete consoles in the TUI. `dbc web`'s tab menu has both; the
  TUI only has ⌥N (new) and ⌥C (next), so a TUI user renames or deletes
  the `.sql` file by hand.
  closed 2026-10-05, `2026-1005-1450-tui-web-parity`: editor menu **Rename console…** (`promptModal`, `ValidConsoleName`, refused when taken, a file-less console renamed in memory) and **Delete console…** (confirm menu; the editor moves to the first free console, never writing the deleted one back). With query tabs, a console another tab shows is reached by going to that tab. Tests: `tui/console_test.go`.
- **N-101** · raised `2026-1005-1035-sql-consoles-per-database` · value low
  Scope query history (`Ctrl+P`, TUI and `dbc web`) to the console's
  database, or offer that as a filter. History is still one list across
  every database, while the editor's text is now per database (consoles).
  closed 2026-10-05, `2026-1005-1450-tui-web-parity`: `userdata.Entry.DB` (the console key `host/database`, `omitempty`, old lines load as "all") recorded by the workspace; the TUI's Ctrl+P and dbc web's history (`GET /api/v1/ws/:id/history?scope=auto|db|all`) open on the tab's database when it has history, Tab or the `● db · ○ all` chip/button switches. Tests: userdata, workspace, web API tests, TUI harness, web e2e "history scoped to the database".
- **N-108** · raised `2026-1005-1132-assistant-code-highlighting` · value low
  Shell `$variables` in answers are drawn as Param, which is the error
  color (`synParam`, `.hl-p` → `--err`), the same as SQL bind parameters.
  If that reads as alarming next to real errors, give shell variables
  their own color: `codeStyle` in `tui/chat.go` and a rule in `app.css`.
  closed 2026-10-05, `2026-1005-1259-shell-vars-own-color`: shell variables are their own kind, `codehl.Var` (`"v"` in `hl.js`), drawn in the accent at regular weight — `synVar` in the TUI (`codeStyle`), `.cblock .hl-v` on the page. SQL bind parameters keep `Param`'s error color. Tests: `TestLex` shell cases (`V[$HOME]`), e2e `codeHighlight` (an `sh` block's `$HOME` is `.hl-v` in `--accent`, no `.hl-p`).
- **N-112** · raised `2026-1005-1247-web-grid-transpose` · value low
  The transposed web grid gives every record one width (the widest shown
  column's auto width, or `=` to fit content); there is no drag-resize of
  record columns, and the names gutter is capped at 40 characters with no
  way to widen it. Add a resize handle if a long name or value bites.
  closed 2026-10-05, `2026-1005-1254-web-transpose-resize`: transposed header gets resize handles — a record's border (`data-rzr`) sets the shared `recFit`, scrolling by j × Δw so the dragged record's left edge stays put (shared over j+1 widths when the browser cannot scroll); the `column` corner's border (`data-rzn`) sets `fnFit`, past the 40-char cap; double-click fits either. Kept per tab in the grid snapshot. e2e "transpose the grid" covers the unscrollable drag, a scrolled 200-row drag, the names drag + fit, and that a release is no click.
- **N-105** · raised `2026-1005-1109-completion-big-catalog` · value medium
  Scope the ERD's schema read on a catalog too big to read whole.
  `Workspace.Diagram` still calls `Manager.Schema` (every schema), which
  now skips partitions' columns and keys but can still fail with
  `db.ErrCatalogTooBig` on a database big for other reasons (many schemas,
  wide tables). Completion falls back to `Manager.SchemaIn` (the sidebar's
  schema + search_path); a diagram could do the same with `sel.Schema` plus
  the schemas of the tables `sel` names.
  closed 2026-10-05, `2026-1005-1135-erd-big-catalog-scoped`: `Workspace.Diagram` falls back to `Manager.SchemaIn` on `ErrCatalogTooBig` (Postgres) over `diagramScope` — the sidebar schema alone for a diagram of everything, else focus + search path + the schemas of `schema.table` names — and marks the connection in `complScoped`, now shared with completion. Tests: `TestDiagramScope`, `TestDiagramRememberedTooBig`, live `TestLiveWorkspaceCompletionBigCatalog` (diagram past the bound).
- **N-103** · raised `2026-1005-1035-sql-consoles-per-database` · value low
  Remember the caret and scroll per console across switches. The TUI's
  `SetText` puts the caret at the top on every swap, and `dbc web` drops a
  console's document (undo history with it) once no tab of the window
  shows it.
  closed 2026-10-05, `2026-1005-1047-caret-per-console`: the TUI parks the console it leaves (`editor.View`: caret, selection, scroll, undo) in `Model.consoleViews` and `editor.Restore`s it on the way back; a file changed meanwhile comes in as one undoable edit. `dbc web` keeps a console's Monaco model for the page's life (`leaveDoc`), dropping only a tab's own document or a deleted console's. Tests: `TestConsoleKeepsCaretAndUndoAcrossSwaps`, e2e `consolesPerDatabase` (caret + `canUndo` after lite → lite2 → lite).
- **N-100** · raised `2026-1002-1239-web-conn-marks` · value low
  The web sidebar's in-use mark (`.conn-item.inuse`, a dimmed accent bar) is
  subtle, and on adjacent rows the bars join into one line. If it is missed
  in use: shorten each bar so rows read apart, or add a small glyph.
  closed 2026-10-02, `2026-1002-1336-web-inuse-dash`: shortened. The mark is now a `::before` dash inset 4px
  top and bottom (`web/static/css/app.css`), so adjacent in-use rows show two
  dashes with a gap, and its shorter shape also tells it apart from
  `.active`'s full-height bar. Same dimmed accent; not drawn on an `.active`
  row. No glyph. `web/e2e` passes; a screenshot of two adjacent in-use rows
  showed separate 17px dashes with an 8px gap.

- **N-094** · raised `2026-1002-0157-sql-completion-from-schema` · value medium
  Exercise editor completion on a live Postgres and MySQL. Only SQLite (TUI
  harness, workspace, headless Chrome) and a fake catalog (`sqlcomplete`
  tests) have driven it. To check: a non-`public` table goes in qualified
  and `public` bare, quoting of mixed-case names, a `search_path` with more
  than `public` (bare names outside it get qualified needlessly today), the
  first-load wait on a big catalog, and the "without the schema" note when
  the catalog is past the ERD's 250,000-row bound.
  Updated `2026-1002-0157-sql-completion-from-schema`: for N-095,
  `TestLiveWorkspacePickSchema` ran on a local Postgres 16. It loads
  completion's schema, picks a schema, and checks that the cache stays and
  the picked schema's tables rank first. The rest above (qualification,
  quoting, search_path, a big catalog, MySQL) is still unchecked.
  closed 2026-10-02, `2026-1002-0214-next-list-sweep-2`: Postgres done, MySQL moved to N-097. Fixed the defect it named: completion now follows the connection's search path. `Manager.SearchPath` reads `current_schemas(false)` alongside the schema, `Request.SearchPath` carries it, and `completer.bare` inserts a table bare when its schema is on the path and no earlier path schema has a table of that name; a bare name in the statement resolves along the path. Without one, public is the path, as before. Unit test `TestSearchPath`. Live on Postgres 16, `TestLiveWorkspaceCompletionNames`: a non-public table goes in qualified and public's bare, `"MixedCase"` and `"Amount"` are quoted, and with `search_path=dbc_live_wsc,public` (set through the DSN) that schema's tables go in bare while the public table it shadows is qualified. `TestLiveWorkspaceCompletionBigCatalog` (opt-in `DBC_LIVE_BIG=1`): 240,000 column rows load in about 0.2s and complete; 260,000 fail, and completion goes on with the vocabulary. The failure now reads "the catalog is too big to read whole" (was "…to diagram", odd under "completion is without the schema:"). README notes the search_path rule.

- **N-088** · raised `2026-1001-1817-next-list-sweep` · value low
  On MySQL a pinned session the server cut less than a second after its
  last statement still fails the next run once: `db/sessionguard.go` pings
  only past `sessionPingIdle` (1s) there, since go-sql-driver/mysql does
  not expose its socket for the early check Postgres gets (`sockQuiet`).
  The live workspace tests skip the "at once" retry case on MySQL for it.
  closed 2026-10-02, `2026-1002-0214-next-list-sweep-2`: `Session.quiet` now peeks at a MySQL session's socket too. `mysqlNetConn` (`db/mysqlsock.go`) reads go-sql-driver's unexported `mysqlConn.netConn` with reflect plus unsafe, inside `sql.Conn.Raw`, which holds the connection exclusively. The lookup is by package, type name and field type, so a driver release that renames it returns nil (the old idle-threshold behavior), not a crash. `TestMySQLNetConnFindsTheSocket` connects go-sql-driver to a fake server (a v10 handshake and an OK), finds the socket, and sees the server's hang-up through `sockQuiet`; it is also the test that fails on such a rename. The MySQL skips of the "at once" cases in `TestLiveSessionGuardFindsTheCut` and `TestLiveWorkspaceRetryOnce` are gone. Not yet run against a real MySQL (N-097).

- **N-089** · raised `2026-1001-1817-next-list-sweep` · value low
  Stop reaches the server only for a pinned session's statement: pooled
  MySQL statements (a script's, the row counts', the catalog's) are
  abandoned by the driver but run on, as session statements did before
  `reapCanceled`. Each would need its connection's `CONNECTION_ID()`.
  closed 2026-10-02, `2026-1002-0214-next-list-sweep-2`: every MySQL pool now opens through `mysqlKillConnector` (`db/mysqlkill.go`; `openPool` no longer uses `sql.Open` for MySQL). Each connection learns its `CONNECTION_ID()` once, when dialed, and remembers its last statement's context. When database/sql closes a connection that the driver already dropped and that context was canceled (a Stop, or a row count's `countTimeout`), it sends `KILL <id>` over a fresh dial from the same connector, never the pool, which may be at its limit with the dying connection still counted. That covers scripts, row counts and catalog loads without wrapping Rows or Stmts. A Session reuses the id (no extra round trip) and marks the connection reaped so the KILL is not sent twice. `TestMySQLKillConnKillsACanceledPooledStatement` (a fake connector, pool of one) checks the KILL and that healthy closes send nothing. `TestLivePooledCancelReachesServer` passes on Postgres 16, but not run on MySQL: Docker Desktop's pulls hung in its proxy this session (see N-097).

- **N-093** · raised `2026-1001-1817-next-list-sweep` · value low
  The pty + VT-emulator driver used for N-087 (creack/pty, charmbracelet/x/vt,
  real keys and SGR mouse against the built binary) worked well, but lives
  only in that session's scratchpad. Commit it as an opt-in test beside
  `web/e2e` (its own module, skipped unless asked for), so the TUI's real
  frames are checked, not just the harness's.
  closed 2026-10-02, `2026-1002-0214-next-list-sweep-2`: the old driver was gone with its scratchpad, so it was rewritten as `tui/e2e`, a nested module like `web/e2e` (creack/pty, charmbracelet/x/vt), skipped unless `DBC_TUI_E2E=1`. It builds dbc, seeds two SQLite files through headless mode, runs the TUI at 140×45 in a pty, and pumps the emulator's replies back so keys and SGR mouse are encoded per the modes the app set. Seven steps, read off the screen: startup and row counts, Ctrl+R into the grid, completion (`c.` → `br` → Tab gives `c.breed`), a double-click preview, header-click sort both ways, a click to switch connection, Ctrl+Q. 3/3 runs pass in about 4s each. README's Tests section lists it.

- **N-092** · raised `2026-1001-1817-next-list-sweep` · value low
  ERD: `fanOut(80, 8)` (80 distinct keys, so no buses) still sends 23 lines
  round the outside after `widen`'s four rounds. A limit that predates the
  bus lanes (N-071), which made stars need no widening at all.
  closed 2026-10-02, `2026-1002-0214-next-list-sweep-2`: not a widen limit, so no router change. With 8 mids the fixture's mids wrap into three columns that start ~180px above root's first key and end below its last; the lines from root's top and bottom keys meet a mid at their own height, and the open side over or under it is the shorter way by hundreds of pixels against any gap (they leave the boxes' extent by up to 60px at (80, 8), 88px at (100, 8)). Probes: 6, 10 and 20 widen rounds give the same 23; an open-side surcharge while measuring changes nothing, since the choice is the final routing's; with every hole charge removed 14 still go round. fanOut(60, 6) and (120, 10) stay at 0 and 1. Written into the `fanOut` fixture's doc so the next look starts there.

- **N-090** · raised `2026-1001-1817-next-list-sweep` · value low
  The recount after a write (N-072) refreshes only the workspace that ran
  it: another dbc web tab or window on the same connection keeps its old
  numbers until its next connect, and writes by other clients are never
  reflected without one (no timer). The hub could broadcast a "counts"
  event to every tab on the connection.
  closed 2026-10-02, `2026-1002-0214-next-list-sweep-2`: a RunDone that carries Counts now also calls `Server.recountOthers`, which asks every other query tab (any window) for `Workspace.Recount(conn)`; a tab whose sidebar shows conn's tables gets its own counts Job and "counts" event. `Recount` does not drop the Manager's cache again — the writer's `landRun` already did — so the tabs share one counting. Writes by other clients are still seen only at the next connect (no timer), now said in the README. `TestWriteRecountsOtherTabsOnTheConnection` fails without the fan-out.

- **N-091** · raised `2026-1001-1817-next-list-sweep` · value low
  `TestChatSignInThenQueuedQuestionGoes` (web) failed once under the full
  `-race` suite: the chat went dead with no ⎆ sign-in offer, so the exit's
  error was not seen as `ai.ErrAuthRequired` (`needAuth`). It passed 5/5
  alone. Likely an ordering race between the fake agent's refusal and its
  exit; if real, a user would be told "click ⟲ new" instead of offered
  sign-in.
  closed 2026-10-02, `2026-1002-0214-next-list-sweep-2`: real, and in `ai.Chat`, not the web. A refused session/new made `connect` close the connection and send the explained (ErrAuthRequired) EventExit, but closing ended the read loop, whose `onExit` sent its own bare "Copilot exited" — two exits, in either order, and the pump stops at the first. `connect` now owns the exit while `connecting` (onExit only records `lost`), and `claimExit` makes the one exit the API promises. `ai/exit_test.go` (300 rounds) fails on the old code at round 0 with the second exit. Also fixed a second web flake found while repeating the chat tests: `assistant.close` left the chat able to save after it (a turn ending in the pump), so `TestChatStaleViewWithHiddenColumnsIsRefused` sometimes wrote into a TempDir being removed; `closed` now stops landing, saving and restarting.

- **N-096** · raised `2026-1002-0157-sql-completion-from-schema` · value low
  bytdb gets Postgres's function list in completion
  (`sqlcomplete/vocab.go`). Some of those functions (full-text search,
  `pg_*` admin, `jsonb_path_*`) may not be served by bytdb, so completion
  can suggest a call that fails. Trim the list to what bytdb implements, or
  give it its own dialect.
  closed 2026-10-02, `2026-1002-0157-sql-completion-from-schema`: bytdb has its own dialect in `sqlcomplete/vocab.go`, with Postgres's keywords, clauses and quoting but only the 36 functions bytdb evaluates (from its `aggNames`, `winNames`, `evalFunc` and `sysFuncs`) and the casts that give a real type. The `pg_*_size` stubs that always return 0 and the `pg_get_*` psql helpers are left out on purpose. `TestBytdbFuncsEvaluate` runs every offered function on an embedded bytdb and requires a sample call for each, so drift fails the build. A probe confirmed the old list suggested functions bytdb rejects (`trim`, `round`, `jsonb_agg`, `date_trunc`).

- **N-095** · raised `2026-1002-0157-sql-completion-from-schema` · value low
  A sidebar schema pick drops the completion cache (`setCatalogLocked`),
  though `Manager.Schema` already read every schema and only `Focus` changed.
  On a big Postgres catalog each pick re-reads it all for the next
  suggestion. Keep the cache across picks on the same connection and
  generation.
  closed 2026-10-02, `2026-1002-0157-sql-completion-from-schema`: the cache drop moved out of `setCatalogLocked` (shared by connect, pick and disconnect) into `landConnect` and `Disconnect`; a pick keeps the cache and re-ranks through `w.schema` (the request's Focus), which `Complete` reads on every ask. A reconnect to the same connection still reads afresh. `TestCompletionCacheAcrossPickAndConnect` (fails on the old code), and `TestLiveWorkspacePickSchema` now loads once, picks, and checks the cache stayed and the picked schema's tables rank first — run on a local Postgres 16.

- **N-086** · raised `2026-1001-1741-tui-navigator-disconnect-and-release-fixes` · value medium
  Release what is on main: bump `version` in `cats-plugin.toml` and
  `version/version.go` (0.2.1 now), tag to match, push. This session adds
  the TUI's database/schema pickers and Disconnect, derived-pool closing,
  partitioned-table estimates, DSN `${VAR}` escaping and the rename fix.
  Updated `2026-1001-1817-next-list-sweep`: main now also has the MySQL database picker, encrypted
  client keys (`tls_key_password`), the session guard (a cut connection
  found before a run, Stop reaching MySQL), recounts after writes, saved
  TUI schema picks, ERD bus lanes and the opt-in browser test.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: v0.3.0 — `version/version.go` and `cats-plugin.toml` bumped by hand to 0.3.0 (a minor bump: the MySQL picker, `tls_key_password` and the session guard are new behavior), main pushed and fast-forwarded onto `release`, whose workflow tests, tags `v0.3.0` and runs goreleaser.

- **N-085** · raised `2026-1001-1741-tui-navigator-disconnect-and-release-fixes` · value low
  A rename in dbc web moves only the schema picks the renaming window holds
  (`connRenamed`): a `tableSchema.<old>/<db>` pick saved by another window
  that has since closed stays under the old key, and is lost. The server
  moving `tableSchema.*` layout keys in `handleConnEdit` (as it retags saved
  tabs) would close the gap.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: `handleConnEdit` moves every `tableSchema.<old>` and `tableSchema.<old>/<db>` layout key in the store (`moveSchemaPicks` → `Store.MoveLayout`, one simultaneous rename that deletes the old keys rather than blanking them). `TestMoveLayout` (chains like a → a/b), and the rename test checks a closed window's picks.

- **N-084** · raised `2026-1001-1741-tui-navigator-disconnect-and-release-fixes` · value low
  The TUI remembers a schema pick per connection only until dbc exits
  (`Model.schemaPicks`); dbc web saves its picks in the layout. A restart
  opens every Postgres connection on its default schema again. Persist the
  picks under `userdata` (a small file, like the buffer) if that bites.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: picks are saved per connection to `~/.config/dbc/schema-picks.json` on each pick (`userdata.SavePick`: re-read, set one key, atomic rename, so two TUIs keep each other's), loaded in `New`, and the first connect opens on the saved pick (`connectCmd` → `ConnectPick`). `TestPicksRoundTrip`; `TestLiveNavigatorPostgres` restarts on the saved pick.

- **N-081** · raised `2026-1001-1537-postgres-database-schema-navigator` · value low
  The assistant reaches `schema.table` in a schema the sidebar has not
  loaded (`TableIndex.SetSchemas`), but the words have lost their quotes, so
  the name is taken in lower case. A quoted mixed-case table there
  (`billing."Invoices"`) gets no columns, and is dropped from what is sent.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: `sqlWords` marks a quoted part (control-byte delimiters) instead of dropping its quotes, and `Mentioned` keeps a quoted name's case when guessing a table in an unloaded schema (`billing."Invoices"`), folds an unquoted one; a dot inside quotes stays in the name. `TestTableIndexSetSchemas`, and `TestLiveColumnsPostgres` fetches the columns of `dbc_live."MixedCase"` through a one-schema index.

- **N-079** · raised `2026-1001-1537-postgres-database-schema-navigator` · value low
  The database picker is Postgres-only (`config.supportsDatabases`,
  `db.Navigable`). MySQL's catalog is scoped to the DSN's database as well,
  and could be derived the same way: `mysql.ParseDSN`, then set `DBName` in
  `openPool` and in `mysqlConnector` (TLS path), plus a
  `SHOW DATABASES`-style `DatabasesQuery`.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: `db.HasDatabases` (Postgres, MySQL) gates the database picker, `db.Navigable` (Postgres) the schema level. MySQL lists `information_schema.schemata` less the server's own databases, and `<conn>/<database>` opens through its own connector with `DBName` set (`mysqlConfig`, shared with TLS). TUI: the `⛁` row and `d` only. The web page's `connItem` now treats a MySQL row as a derived connection's base (a bug the browser check found). `TestLiveDatabasesMySQL`, `TestLiveNavigatorMySQL`; 24 scratch go-rod checks.

- **N-075** · raised `2026-1001-1415-connection-tls-and-dsn-fields` · value low
  `tls_key` must be an unencrypted PEM key. A passphrase-protected client key
  works for Postgres only through the DSN's own `sslpassword`. MySQL has no
  way to give one, and there is no `tls_key_password` key. Add one (from
  `${VAR}`, never stored inline) if someone's key is encrypted.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: `tls_key_password` must be a `${VAR}`/`$VAR` reference (a literal is refused, and it needs `tls_key`); the reference is what is stored and sent to the browser, and the variable is read when the pool opens. dbc decrypts the key itself (`db/tlskey.go`: legacy PEM and PKCS#8 PBES2/PBKDF2/AES, stdlib only; scrypt/DES refused with the `openssl pkcs8` fix); MySQL uses it in `mysqlTLS`, Postgres keeps the pair out of the DSN and attaches it after parsing (`pgClientCert`). Web form "Key password" field, `--tls-key-password`. Live-tested against cert-only Postgres 17 and a `REQUIRE X509` MySQL 8.4 user.

- **N-072** · raised `2026-0930-1557-sidebar-table-row-counts` · value low
  The sidebar's row counts refresh only on a connect (served from the
  Manager's 2-minute cache), not on a timer or after a statement that writes.
  Sitting on one connection for ten minutes leaves ten-minute-old numbers,
  and an INSERT/DELETE/TRUNCATE the user just ran is not reflected. Could
  drop the connection's cache and re-run the Counts job after a run whose
  statement is not a plain read (db.Session.Stateful already judges that).
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: a run that may have changed rows (`db.ChangesRows`: not a plain read, not session setup like SET/BEGIN; or a script) forgets the Manager's cached counts and recounts the listed tables (`RunDone.Counts`, run by the TUI and the web hub). A counting started before the forget is neither served nor cached (`forgotAt`), a superseded one lands Stale (`countGen`). SQLite counts read uncommitted on one connection: on a shared-cache database a read of a table written in an open transaction otherwise waited past its context (the full suite hung on it). No timer: raised N-090.

- **N-071** · raised `2026-0930-1217-erd-ports-partitions-widening-raster` · value low
  A big hub's lines stay between the boxes now (N-070), but each one gets
  its own lane through every gap it crosses, so a 400-child star is 14%
  taller than with ribbons (4426×4571 against 4426×4018). Lines that share
  a port slot (all of a hub's keys to its id) could share a lane through a
  gap and fan out only after it, like a bus, which would need no widening
  at all for a star.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: lines from one port slot share a lane as a bus through every hole they take in common (a per-slot trie of routes, so lines fork but never merge back), holes cost per lane, `earlyTilt` makes a bus climb near its root, and shared stubs are stroked once (`erd/route.go`, `picture.go`). star(400) 4426×4571 → 4426×3411 with no widening; star(120) 2466×2099 → 2466×1935; demo unchanged. `TestBusSharesLane`, `TestBusesKeepStarsCompact`, a `fanOut` schema for `widen`. Raised N-092.

- **N-063** · raised `2026-0928-1917-show-table-columns` · value low
  Check `dbc web`'s "Show columns" in a browser: the tables menu item, the `c`
  key on a selected table (and that ⌘C / Ctrl+C there still copies rather than
  firing it), and a copy out of the resulting grid. Only the Go route test and
  `node --check app.js` covered the page side.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: covered by N-051's `web/e2e` test: the tables menu item, `c` on a selected table, ⌘C/Ctrl+C there copying without firing it, and a copy out of the columns grid read back from the clipboard.

- **N-051** · raised `2026-0925-1554-dbc-web-phases-3-4` · value low
  Commit the `dbc web` browser checks as an opt-in test (go-rod against a
  built binary, skipped unless asked for, like the `db/live_*` tests). Phases
  2–6 were verified by throwaway scratch programs (283 checks for Phase 4,
  63 for Phase 5 — with a fake ACP agent binary on `PATH` — and 53 for
  Phase 6) that are gone after the session, so a regression in the page's
  JavaScript is caught only by hand. Phase 6's run found three real bugs
  (a disposed Monaco model, a console rejection, a rename redrawn away).
  The connection form's Fields/DSN toggle and TLS section
  (`2026-1001-1415-connection-tls-and-dsn-fields`, 23 checks) and the
  sidebar's schema filter (`2026-1001-1439-sidebar-schema-filter`, against a
  154-schema Postgres) were verified the same throwaway way, as was the
  connections menu's Disconnect (`2026-1001-1704-disconnect-connection`), and the rename of a connection with derived tabs
  (`2026-1001-1741-tui-navigator-disconnect-and-release-fixes`, 34 checks).
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: `web/e2e/` is its own module (go-rod stays out of dbc's `go.mod`), skipped unless `DBC_E2E=1`: builds the binary, temp HOME, sign-in, run, tables, Show columns, copy chords, connection switch, Disconnect, the connection form's Fields/DSN rows, a Postgres schema picker step with `DBC_LIVE_PG_DSN`, tabs across a reload, and fails on any page error. Caught both of two bugs planted to test it. README "Tests".

- **N-047** · raised `2026-0925-1425-workspace-extraction-web-phase1` · value low
  Opt-in live `workspace` tests on Postgres/MySQL (same `DBC_LIVE_*` DSNs):
  retry-once, session lost, cancel mid-statement and connection switch through
  the workspace, not just `db`. Its own tests use in-memory SQLite only.
  closed 2026-10-01, `2026-1001-1817-next-list-sweep`: workspace/live_test.go (opt-in, same DSNs): connect, retry-once, session lost, cancel (with and without a transaction), cancel of an explain, switch, and on Postgres a derived database (`Connected.Left`, pool closed) and `PickSchema`. They found two `db.Session` bugs, fixed in `db/sessionguard.go`: a pinned connection the server cut while idle failed the next run (now pinged after 1s idle, reported as `driver.ErrBadConn` and retried when stateless), and Stop left a MySQL statement running on the server (now `KILL <CONNECTION_ID()>`). Raised N-088, N-089.

- **N-078** · raised `2026-1001-1537-postgres-database-schema-navigator` · value medium
  The TUI has no database or schema picker. It opens with
  `Options.WholeCatalog`, listing every schema of the connection's own
  database up to `db.AllSchemasLimit` (5,000 tables), and past that only the
  default schema, with a note. It cannot reach another database on the
  server or another schema past the limit. Give its sidebar the web's two
  levels (`Workspace.Databases`/`Schemas`, `PickSchema`, and a connect to
  `<conn>/<database>`).
  closed 2026-10-01, `2026-1001-1741-tui-navigator-disconnect-and-release-fixes`: the Tables pane has the web's two levels as picker rows (`⛁ db ▾`, `◫ schema · N ▾`; click, or `d`/`s`), each a type-to-filter list (`tui/navigator.go`); a database pick switches to `<conn>/<database>` with the base's row marked, a schema pick is `PickSchema`, remembered per connection for the run. `WholeCatalog` dropped: the TUI opens on the default schema, as the web does. `TestLiveNavigatorPostgres`. Raised N-084.

- **N-083** · raised `2026-1001-1704-disconnect-connection` · value low
  The TUI has no Disconnect: leaving a connection there still means picking
  another. `workspace.Workspace.Disconnect` is UI-neutral, so the TUI needs
  only a key or a menu entry, an empty sidebar, and a status line for "not
  connected".
  closed 2026-10-01, `2026-1001-1741-tui-navigator-disconnect-and-release-fixes`: `x` in the Connections pane, or the connection menu's first row (toolbar chip and right-click), is `workspace.Disconnect`; a stateful session asks first with a menu; the status bar, chip and Tables pane read "not connected"; the pool is closed after the session (the TUI's workspace is its Manager's only one). `TestDisconnectFromTheConnectionsPane`, `TestDisconnectAsksWhenTheSessionHoldsState`.

- **N-082** · raised `2026-1001-1537-postgres-database-schema-navigator` · value low
  Each database picked opens its own pool (`<conn>/<database>`), and the pool
  stays open after the tab moves on, until `conn_idle_timeout` closes its idle
  connections (the `*sql.DB` itself lives until the base is edited or dbc
  exits). Browsing many databases on one server leaves a pool per database.
  Closing a derived pool when no tab is on it would bound that. An explicit
  Disconnect (`2026-1001-1704-disconnect-connection`) now does close the pool,
  derived ones with it, once no tab is on it; moving to another database or
  connection still does not.
  closed 2026-10-01, `2026-1001-1741-tui-navigator-disconnect-and-release-fixes`: `Connected.Left` names the connection a switch left, and `Workspace.Derived` says whether it is `<conn>/<database>`; after the Release job, web closes that pool when `tabsOn` is 0 (logs "closed the connection to …"), and the TUI closes it unless it is back on or dialing it. Configured connections' pools are kept. `TestLiveDerivedPoolClosedWhenLeft` (web), and the TUI live test fails with the close turned off.

- **N-080** · raised `2026-1001-1537-postgres-database-schema-navigator` · value low
  Renaming a connection in dbc web retags saved tabs on its derived
  connections (`<old>/db` → `<new>/db`, `web/conns.go`). The page's
  `connRenamed` moves only exact-name tabs and the exact `tableSchema.<conn>`
  layout key, though. An unshown tab on `<old>/db` keeps its old name until
  reload, and the schema picks saved for the derived names are lost.
  closed 2026-10-01, `2026-1001-1741-tui-navigator-disconnect-and-release-fixes`: `connRenamed` maps every name through `renamedConn` (`<old>/<db>` → `<new>/<db>`, unless a configured connection has that exact name, as `derivedFrom` rules): tabs shown or not, the active connection and every schema pick, in one layout write; idempotent by remembering the last rename (a → a/b). 34/34 headless-Chrome checks (the old page fails 12). Raised N-085 for a pick another, since-closed window saved.

- **N-074** · raised `2026-1001-1415-connection-tls-and-dsn-fields` · value low
  A Postgres DSN built from `dbc web`'s fields puts the password in libpq's
  quoted keyword form (`password='${PGPASS}'`). `config.ExpandDSN` substitutes
  the variable's value raw, after the quoting, so an environment password
  holding `'` or `\` ends the quotes early and the DSN fails to parse. A
  password typed into the field is escaped correctly. A fix would expand
  `${VAR}`s per field before quoting, or escape the expansion when it lands
  inside quotes.
  closed 2026-10-01, `2026-1001-1741-tui-navigator-disconnect-and-release-fixes`: `config.ExpandDSN` takes the driver, marks each `${VAR}`, walks the DSN as the driver parses it, and escapes each value for its spot (`config/dsnexpand.go`): libpq quoted values backslashed, bare ones re-quoted when needed, Postgres URL userinfo/path/query values and MySQL database/param values percent-encoded where they would split. A `%XX` already in a value is kept, so a pre-encoded password that worked still does. Table tests through `pgconn.ParseConfig`/`mysql.ParseDSN`; live connect with `q'uo\te @/#%`.

- **N-073** · raised `2026-0930-1557-sidebar-table-row-counts` · value low
  A partitioned Postgres parent's own `reltuples` is usually -1, so the row
  counting runs an exact `count(*)` on it, which reads every partition. On a
  big partitioned table that hits the 3 s timeout and shows no number. Sum
  the partitions' `reltuples` (pg_inherits) into the parent's estimate so it
  gets `~N` like any other large table.
  closed 2026-10-01, `2026-1001-1741-tui-navigator-disconnect-and-release-fixes`: `RowEstimatesQuery` (Postgres) walks `pg_inherits` recursively and sums the leaf partitions' `reltuples` (float8, never-analyzed leaves left out) as a partitioned parent's estimate, falling back to its own when no leaf has one. `TestLiveRowCountsPostgresPartitioned` (two-level tree gets ~5M/~2M; fails on the old query).

- **N-076** · raised `2026-1001-1439-sidebar-schema-filter` · value low
  The Tables heading's ERD button diagrams every schema even while the list
  is narrowed to one. On a catalog large enough to need the filter, that
  diagram is the unreadable one. Pass the picked schema to
  `GET …/erd` (`web/erd.go` has no schema selection yet) so ERD draws what
  the list shows.
  closed 2026-10-01, `2026-1001-1537-postgres-database-schema-navigator`: `workspace.Diagram` fills `erd.Selection.Schema`
  from the schema the sidebar lists, so ERD with no tables named draws that
  schema only (a neighbourhood still follows its keys across schemas).
- **N-077** · raised `2026-1001-1439-sidebar-schema-filter` · value low
  The schema filter only narrows what is drawn. The server still loads and
  row-counts the whole catalog, and on Postgres/MySQL every table under the
  1M-row estimate gets an exact `count(*)` (3 s timeout each). On a catalog
  of thousands of tables the counts job is long. It could count the picked
  schema first, or estimate-only past some table count.
  closed 2026-10-01, `2026-1001-1537-postgres-database-schema-navigator`: on Postgres the sidebar now loads (and
  counts) one schema's tables at a time, "all schemas" only up to 5,000
  tables; a fresh count cache is merged across schema picks. MySQL still
  counts its one database whole, which has no schema to narrow by.
- **N-070** · raised `2026-0930-1152-erd-channel-routing` · value low
  ERD channel routing fits only about five lines through the 24 px gap between
  two boxes. When a column is crossed by more lines than its gaps hold (a
  400-child star's first wrapped column is crossed by ~370), the rest are
  routed above or below the column in ribbons that make the picture ~18%
  taller. Widening a column's gaps to fit the lines crossing it, which means
  routing before the final placement, would keep them between the boxes.
  closed 2026-09-30, `2026-0930-1217-erd-ports-partitions-widening-raster`: routing measures before the final placement
  (`widen` in `erd/route.go`). The lines are routed once as if every gap held
  any number (past a gap's capacity costs `growLoad`, 12, instead of
  `overLoad`, 120), each gap past its capacity is widened to fit its lines
  `minLane` apart, and the columns are placed again, for up to four rounds.
  A gap that fits keeps `stackGap`, so ordinary diagrams are unchanged
  (the fixture, `chain(12)` and `star(12)` are placed exactly as before). No line of
  `star(120)` (7 before) or `star(400)` (98 before) goes round the group
  any more; star(400) is 4426×4571 (was 4018), star(45) 1197 → 1208.
  `TestCrowdedGapsWiden` fails with the widening turned off. Raised N-071.

- **N-069** · raised `2026-0930-0003-erd-diagrams-png-jpeg-mermaid` · value low
  `erd/paint.go` and `explain/picture.go` each carry their own copy of the Go
  font setup, text fitting and the vector fill (about 150 lines), because the
  plan's painter is unexported and draws only vertical curves. Extract a
  shared raster package if a third picture arrives. The ERD's general
  `polyline` could then replace the plan's `curve`.
  closed 2026-09-30, `2026-0930-1217-erd-ports-partitions-widening-raster`, at the user's request rather than for a third
  picture: the new `raster` package holds the Go fonts, `Faces`
  (`Width`/`Fit`/`Wrap`), `Painter` (`Fill`, `RoundRect`, `Box`, `Circle`,
  `Polyline`, `Text`), `CubicPts`, `Mix` and `RGB`. `erd/paint.go` keeps only
  the diagram's text styles and palette, and `explain/picture.go` only the
  plan's. The plan's `curve` is now `Polyline` over `CubicPts`. The ERD
  pictures are byte-identical before and after. The plan pictures differ only in
  the edges' anti-aliasing (≤28/255 on ~2,000 px). `Fill` now clips a shape to the picture
  (erd's rule) where the plan's skipped one that was not wholly inside;
  none is, by construction. Tested in `raster/raster_test.go`.

- **N-068** · raised `2026-0930-0003-erd-diagrams-png-jpeg-mermaid` · value low
  On Postgres, a partitioned table's partitions appear in the ERD as tables of
  their own, each with a clone of the parent's foreign keys (`pg_constraint`
  rows with `conparentid <> 0`), since the sidebar's catalog lists partitions.
  Hide partitions from the diagram (`pg_class.relispartition`) and skip the
  cloned keys.
  closed 2026-09-30, `2026-0930-1217-erd-ports-partitions-widening-raster`: `db.PartitionsQuery` (Postgres only: `pg_class.relispartition`)
  is a fourth catalog query in `Manager.Schema`, and `BuildSchema` takes its
  rows as `hidden`. Hidden tables get no box, so the keys Postgres cloned
  onto partitions and the ones it cloned to reference partitions drop out
  with them. Labels still follow the whole catalog. `conparentid` was not
  needed. Tested by `TestBuildSchemaHidesPartitions`, and live by
  `TestLiveSchemaPostgres` (a partitioned table with a partition in each
  schema, one sub-partitioned, and a composite key to it), which fails
  with the hiding turned off.

- **N-067** · raised `2026-0930-0003-erd-diagrams-png-jpeg-mermaid` · value low
  Check the web ERD dialog's ⧉ Copy as Mermaid (button and `m`) with a real
  click in a browser, and that ⤓ PNG / JPEG / Mermaid download under
  `erd-<conn>-<stamp>.<ext>`. Chrome verified the dialog itself: ERD button,
  table menu, `e`, fit/100%, depth, views, the light picture. But the
  automated copy stayed pending on the clipboard permission, and the
  downloads were only checked by the Go route test.
  closed 2026-09-30, `2026-0930-1217-erd-ports-partitions-widening-raster`: checked with a scratch go-rod program against a
  built `dbc web` (sqlite pets schema, clipboard permissions granted).
  ⧉ Copy as Mermaid clicked with real input and `m` in the dialog both put
  the same 620-byte erDiagram on the clipboard and log "copied the diagram
  as Mermaid". ⤓ PNG / JPEG / Mermaid download as
  `erd-pets-<yyyymmdd>-<hhmmss>.png|jpg|mmd`, the PNG and JPEG decode, and the `.mmd`
  equals the copied source. 12/12 checks passed.

- **N-066** · raised `2026-0930-0003-erd-diagrams-png-jpeg-mermaid` · value low
  When several foreign keys reference the same parent column, their parent-end
  markers are drawn on top of each other at one port. When they differ (one key
  NOT NULL, another nullable), the result reads as `||o`, which is no notation.
  Fan the ports out down the row, or draw the parent end once per distinct
  marker.
  closed 2026-09-30, `2026-0930-1217-erd-ports-partitions-widening-raster`: ports (`setPorts` in `erd/route.go`). Each
  row·side of a box is a port, and each distinct marker at it gets a slot:
  `portGap` (14) apart, centred on the row, within `portSpan` (20). Keys with the
  same marker share a slot and are drawn with one marker (`drawer.markers`
  dedupes, after all lines). Slots are ordered by where their lines go.
  A loop takes the outermost slot toward its other end, so a line to
  another column does not cross it (the fixture's `cats.id`: `||` to visits
  above, the `|o` mother_id loop below). Child ends use the same rule.
  `TestPortsFanOutByMarker`.

- **N-062** · raised `2026-0928-1917-show-table-columns` · value medium
  Run the opt-in live tests for "Show columns" (`DBC_LIVE_PG_DSN`,
  `DBC_LIVE_MYSQL_DSN`). `TestLiveColumnsPostgres` now runs
  `db.InfoColumnsQuery` on a table and on a materialized view. It is the only
  check that the query's `information_schema.columns` ∪ `pg_attribute` UNION
  type-checks on a real server. `TestLiveColumnsMySQL` checks that the
  lower-case aliases hold on MySQL 8. The ERD's `TestLiveSchemaPostgres` and
  `TestLiveSchemaMySQL` (`db/live_test.go`) are the only checks of
  `db.SchemaKeysQuery` on those servers: `conkey::text` and `confkey` read
  across schemas, and a dropped column's gap in attnum, on Postgres; the
  `key_column_usage` ⋈ `table_constraints` join on MySQL. Docker was not
  running in either session, so none of the four has run.
  closed 2026-09-30, `2026-0930-1217-erd-ports-partitions-widening-raster`: Docker was up, and all 15 live tests passed on
  postgres:17 and mysql:8.4, the four named here included. The first run
  failed on a test bug: `checkPets` keyed relationships by `Name`, but
  on Postgres its prefix is a schema (`dbc_erd.`), which only the `Label`
  carries. It now keys by `Label`.

- **N-065** · raised `2026-0930-0003-erd-diagrams-png-jpeg-mermaid` · value low
  ERD lines to a far rank, or to a wrapped column of a hub's children, pass
  under the boxes in between (drawn first, so they are hidden rather than
  striking through text). A 45-child star reads, but a line can be hard to
  follow. Routing lines through the gaps between boxes (channel routing, or
  dummy nodes per rank as full Sugiyama does) would fix it. Until then,
  `--table` with `--depth` gives a cleaner picture of a big hub.
  closed 2026-09-30, `2026-0930-1152-erd-channel-routing`: channel routing (`erd/route.go`). After the boxes are
  placed, a line that skips a column crosses it through a hole — the
  stackGap band between two of its boxes, or the open space above or below
  it — picked by a small DP over the columns (vertical travel plus a charge
  per line already in a hole), with the lines through one hole spread into
  ordered lanes. Boxes never move for a line. A group grows (downward) to
  hold lines routed over its top; a 400-child star still gets ribbons of
  overflow lines there (raised N-070), so `--table`/`--depth` remains the view for a
  giant hub.

- **N-053** · raised `2026-0925-1641-dbc-web-phases-5-6` · value low
  A macOS app wrapper for `dbc web`, the way gonotes has one — the plan's
  optional last item of Phase 6, left out: `dbc web` and the cats "dbc —
  web" action already launch it, and a `.app` is a second packaging path to
  keep building and signing. `/api/v1/health` is there for a wrapper to
  poll.
  closed 2026-09-29, `2026-0929-1619-macos-app-wrapper`: `mac-install.sh` builds a checkout (or a clone of main
  in `~/.dbc-src`) into `~/Applications/dbc.app`. That is a Swift/WebKit
  shell (`macapp/DbcApp.swift`) around a bundled dbc: its own port and
  secret, the login shell's environment, a health poll, then sign-in.
  Hidden `dbc web --exit-on-eof` ties the server to the app through a stdin
  pipe, so a crash leaves nothing behind. It is built locally and signed ad
  hoc, so it is not a second release pipeline. Raised N-064.

- **N-060** · raised `2026-0925-1944-cats-plugin-release-setup` · value medium
  Add a LICENSE. dbc now publishes release archives, but has no license file,
  so by default nobody else may use the code (ced ships one). Once
  it exists, put `LICENSE*` back in `.goreleaser.yml`'s archive `files`. It was
  removed there so the archive glob didn't match nothing.
  closed 2026-09-25, `2026-0925-1944-cats-plugin-release-setup`: MIT
  `LICENSE` (Copyright 2026 Rohan Allison) added after v0.2.0 shipped;
  `LICENSE*` is back in the goreleaser archive files.
- **N-059** · raised `2026-0925-1902-explain-plan-sharing-pdf-jpeg-mermaid` ·
  closed 2026-09-25, 2026-0925-1935-N-059-light-plan-pictures — the shell's
  and the TUI's plan pictures can be light.
  `plan_theme = "light"|"dark"` in the config (normalized by `config.Load`;
  a typo warns and draws dark) sets it for `dbc explain -t pdf|jpeg|png` and
  the TUI's Save as PDF / JPEG. `dbc explain --theme light|dark` overrides
  it for one run, and is refused, before the explain runs, for a format with no
  palette. `theme.ByName` maps the name to `Default()` / `Light()` (only
  the built-ins: a cats host palette is the terminal's, not the reader's).
  dbc web is unchanged: it still follows the view. Tested in
  `explain_test.go` (flag > key > dark, PNG corner = the palette's Bg),
  `tui/explain_test.go` (a light JPEG), `config` and `theme`, and by hand
  with a built binary.

- **N-057** · raised `2026-0925-1812-web-add-connection` ·
  closed 2026-09-25, 2026-0925-1930-N-057-shared-connections — connections
  added in `dbc web` now live in `~/.config/dbc/connections.toml` (the user
  chose a dbc-owned TOML file over a second bytdb file), which every command
  merges in `main.setup` after the
  config file and the ad-hoc `--dsn` one (`config.LoadSaved`; a clash, an
  unknown driver or a nameless entry is skipped with a warning). Readers take
  no lock. `config.SavedStore` writes by a locked read-modify-write
  (btypedb's `AcquireLock` sidecar, polled up to 3s), then a temp file,
  fsync and rename, so a reader never sees half a file. The file is `0600`
  in the `0700` directory, and DSNs are stored as typed, with `${VAR}`s
  unexpanded. A file that fails to parse is never overwritten. `dbc web`
  moves any `web.bytdb` `conns` rows to the file at startup
  (`moveStoreConns`). A rename's saved-tab retag is now `Store.RetagTabs`.
  A second `dbc web` can add connections too; one the file already has is a
  409. A running `dbc web` reads the file only at startup. Tested in
  `config/saved_test.go` (including concurrent writers and waiting on a held
  lock) and `web/conns_test.go`, and end to end with real binaries: an old
  build's row moved, headless runs on it while `dbc web` ran, and a rename
  and a delete were seen by the next headless run.

- **N-056** · raised `2026-0925-1812-web-add-connection` ·
  closed 2026-09-25, 2026-0925-1831-N-056-edit-connection — a connection
  added in the browser is edited in place from the sidebar's right-click
  *Edit…* (`PUT /api/v1/conns/:name`). The
  form is the add form, filled from the sidebar (`ai_rows` now rides in the
  connection list); its DSN field starts empty, and empty means "keep the
  stored DSN" — for Save, and for Test via `from` (`keepDSN`). A kept DSN
  goes only with its own driver. `config.ReplaceConn` swaps the entry in
  place under the lock (a rename keeps its position; a clash or a removal by
  another window is caught there); `Store.UpdateConn` keeps `added` and, on a
  rename, moves the saved tabs' `conn` in the same transaction, and the
  "conns" event carries `renamed {from, to}` so every window moves its
  not-yet-shown tabs too. A rename, driver or DSN change is refused while a
  tab is on the connection (as a removal is); `ai_rows` alone is not, since
  the assistant reads it afresh. History and saved chats keep the old name.
  Tested in `web/conns_test.go` on both the memory and the bytdb store, and
  end to end in headless Chrome.

- **N-054** · raised `2026-0925-1641-dbc-web-phases-5-6` ·
  closed 2026-09-25, 2026-0925-1728-N-054-tab-claims — a window claims the saved tabs it shows
  (`web/claims.go`; the hub keeps key → window). Boot claims every free
  tab (`POST /api/v1/win/:id/tabs`); a second browser tab gets the rest, or
  a fresh tab of its own. Saves, deletes and layout writes carry `?win=`, and
  a tab another live window holds is refused with a 409. A claim lasts while
  its window is live: a stream attached, or detached less than 15 s ago (a
  reload, a reconnect). pagehide sends one `…/release` carrying the last
  save, so a closed browser tab frees its tabs at once. A duplicated browser
  tab (sessionStorage copied, so the same window id) is refused at boot and
  opens its own window. A tab taken while its window was away is marked ⊘
  and no longer saved there. Layout writes keep the `tabs` order and `plans`
  keys of tabs another window holds. Tested in `web/claims_test.go`, and
  end to end in headless Chrome (two windows, a reload, a duplicate, a close
  and reopen, a lost tab).
- **N-055** · raised `2026-0925-1641-dbc-web-phases-5-6` ·
  closed 2026-09-25 — a tab's `planOpen` is saved in one layout key,
  `plans` (the keys of the query tabs showing their plan, comma-separated),
  rather than a column: bytdb has no `ADD COLUMN IF NOT EXISTS`, and the
  order and active tab already live in the layout. Rewritten whole, so a
  closed tab drops out. `planview.js` reports each results/plan switch
  (`dbc.cmd.onPlanPane`, silent during a tab switch's reset); `app.js`
  writes the key when it changes, on a switch, and with the order. A
  reload reattaches the same workspace, so its plan loads and reopens.
  Also fixed along the way: a background run with a plain result kept the
  tab on its old plan, where the foreground switches to the grid. Checked
  in headless Chrome (reload on the plan, reload on the grid, a background
  tab's plan across a reload, a background run, closing a flagged tab).
- **N-052** · raised `2026-0925-1554-dbc-web-phases-3-4` ·
  closed 2026-09-25, 2026-0925-1708-numeric-column-widths — a numeric column (`export.NumericColumns`) is now sized
  from every row, by `workspace.WidestNumeric`: a `len()` per cell, since a
  number's text is ASCII. Text columns keep the 500-row sample. It measures
  the widest text rather than using min/max, because a float's text is not
  monotonic in its value (`0.123456789` is wider than `1000`). The web grid
  now caches its widths per result in `resultView` rather than measuring on
  every page fetch. `TestGridSizesNumericColumnsFromEveryRow` in `tui` and
  in `web` (1,000 rows: `1000` gets width 4, a text value past row 500 is
  still unmeasured); both fail on the old code.
- **N-050** · raised `2026-0925-1451-dbc-web-phase2-skeleton` ·
  closed 2026-09-25, 2026-0925-1656-rweb-ssehub-race — rweb's `SSEHub` bumped each
  client's drop counter under its read lock, so concurrent broadcasts
  raced. Fixed in rweb v0.1.32 (`3169f85`): the counter is an
  `atomic.Int32`, keeping broadcasts parallel rather than serializing them
  on the write lock; `TestSSEHubConcurrentBroadcast` fails under `-race`
  without it. dbc upgraded and dropped the per-window `sendMu` from
  `web/hub.go` (the item said `tab.sendMu`; it lived on `window`). On
  v0.1.31 without the mutex `web`'s tests race; on v0.1.32 the full suite
  is clean under `-race`.

- **N-049** · raised `2026-0925-1451-dbc-web-phase2-skeleton` ·
  closed 2026-09-25, 2026-0925-1651-bytdb-file-lock — two dbc processes
  shared one bytdb file. bytdb
  v0.18.0 now locks it itself (an exclusive lock on a `<file>.lock`
  sidecar, taken in `sql.Open` and held for the pool's life), and dbc
  upgraded to it. `db.Manager` turns the lock error into `db.ErrInUse`
  ("another dbc — a TUI or dbc web — most likely has it open"), so a held
  demo is dropped with that warning and a held configured connection says
  so where it was opened. `web.bytdb`'s own flock (`web/lock_*.go`) is gone:
  it took the very sidecar bytdb now locks, and the lock is not reentrant,
  so it would have refused the store's own open. Checked by
  `TestBytdbFileInUse`, `TestSeedDemosDropsHeldBytdbDemo`,
  `TestStorePersistsAndLocks`, and two real `dbc web` processes on one HOME.

- **N-048** · raised `2026-0925-1425-workspace-extraction-web-phase1` ·
  closed 2026-09-25, 2026-0925-1641-dbc-web-phases-5-6 — dbc web Phases 5 (`d7dd3f0`) and 6 (`51bcf15`). Phase 5: the
  assistant pane on the window's stream (`web/chat.go`, `chat.js`: lazy
  agent, server-side transcript, stop, model/agent switch, the shared
  archive, device-flow sign-in in the page; context through
  `workspace.ChatContext`, a stale grid view with hidden columns refused),
  "✦ ask" from the grid menu, inspector, Monaco's menu, the plan header and
  each step, and scripts (`web/scripts.go`: by name, never a path). Phase
  6: windows holding query tabs (one stream and assistant per window, a
  workspace per tab, Alt+T/W/1–9, per-tab editor model, grid view and
  plan), layout persistence, light/dark from `theme.Light`, the F1 key
  list, error pages, the cats "dbc — web" action, the README section. The
  macOS wrapper was left out (N-053). Raised N-053, N-054, N-055.

- **N-046** · raised `2026-0925-1425-workspace-extraction-web-phase1` ·
  closed 2026-09-25, 2026-0925-1554-dbc-web-phases-3-4 — the plan page's script is now
  `explain/assets/plan.js` (`DbcPlan.mount`, scoped, per-mount state) with
  `plan.css` under `.dbc-plan`; the standalone page inlines both and dbc
  web's Plan tab loads the same files. The parity checklist passed in
  headless Chrome on the fixture pages and on live Postgres, MySQL, SQLite
  and bytdb plans in the web tab, plus the web's extras (explain from the
  editor, again with before/after, copy text/raw, open/save the page,
  insert a finding's SQL). Phase 3 (Monaco, virtualized grid, copy/export,
  history, preview) shipped in the same session.

- **N-045** · raised `2026-0925-1425-workspace-extraction-web-phase1` ·
  closed 2026-09-25, 2026-0925-1451-dbc-web-phase2-skeleton — `dbc web`
  Phase 2 is built: `dbc web [--listen] [--no-open] [--secret]`, package
  `web/` (rweb server; guard middleware with Host and Origin checks, the
  per-launch secret traded for a SameSite=Strict cookie at `/login?s=`,
  Bearer for scripts; the envelope and serr → status mapping; the element
  shell and result table; embedded assets; one workspace and SSE stream per
  browser tab with reattach, idle release and forget; cleanup on Ctrl+C;
  health; `web.bytdb` for tabs and layout, advisory-locked), and
  `db.Manager.SetMemoryPool` for the in-memory SQLite cap. Auth was kept
  small at the user's word (no TLS, login form or CSRF token). The plan's
  Phase 2 outcome lists the decisions. Checked by 17 tests under `-race` and
  end to end in headless Chrome. Raised N-049, N-050.

- **N-030** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-25, 2026-0925-1353-x11-clipboard-owner — Linux rich copy served text/html only. Premise
  narrowed first: Wayland was already fine (wl-copy offers text/plain and the
  X11 text atoms for any text/* type); the gap was X11, where xclip lists only
  text/html and GTK/Qt terminals pasted nothing. dbc now owns the X11
  CLIPBOARD itself (`clip/x11owner.go`, pure-Go `jezek/xgb`): a detached
  re-exec of the binary serving text/html, UTF8_STRING, text/plain(;charset),
  TEXT and Latin-1 STRING, with INCR for large copies, until another client
  copies. xclip remains the fallback. Verified in Docker/Xvfb by
  `clip/live_linux_test.go` (opt-in `DBC_CLIP_LIVE=1`) and a headless
  `dbc script` export whose clipboard outlived the process.

- **N-011** · raised `2026-0913-2158-dbc-migrate-replaces-goose` ·
  closed 2026-09-25, 2026-0925-1330-tag-v0.1.0-release — Tag a release. Annotated tag `v0.1.0` on `aec93c8`
  (main, even with `origin/main`) is pushed, matching `version = "0.1.0"` in
  `cats-plugin.toml`. Before it was pushed, build, vet and the full test suite
  passed, and go.mod has no `replace` directives. `go list -m
  github.com/rohanthewiz/dbc@latest` now resolves to `v0.1.0` rather than a
  pseudo-version of `main`. When `cats-plugin.toml`'s version changes, tag to match.

- **N-043** · raised `2026-0925-1203-live-session-and-timeout-tests` ·
  closed 2026-09-25, 2026-0925-1252-pgx-ping-cut-pooled-conns — Postgres pools are now opened through `pgxstdlib.OpenDB` with `OptionShouldPing(pgShouldPing)` (`db/manager.go`). pgx's 1s rule stays. On top of it, a non-blocking `MSG_PEEK` on the socket (`db/sockpeek_unix.go`, the same check go-sql-driver/mysql runs, minus consuming the byte) asks for a ping when bytes or a FIN arrived while the connection was idle. There is no extra round trip. It was not always-ping, because that would cost a round trip per pooled statement, which is heavy for a script on a remote server. `TestLiveCutPooledConnReplaced` now reuses the killed connection both at once and after 1s. Against Postgres 17 the at-once case failed 3/3 without the option (57P01) and passed 5/5 with it. MySQL 8.4 passes both. `TestSockQuiet` covers the peek on loopback TCP. A malformed DSN now fails at parse, still with the password masked.

- **N-042** · raised `2026-0925-1145-readme-example-and-live-schema-lookup` ·
  closed 2026-09-25, 2026-0925-1212-postgres-matviews-in-catalog — `TablesQuery` for Postgres adds `pg_matviews` rows with `UNION ALL`, typed `MATERIALIZED VIEW`, and filtered by `has_table_privilege(..., 'SELECT')` so they follow the same rule as `information_schema.tables`. bytdb has no `pg_matviews`, so it gets its own case with the old query. `TestLiveColumnsPostgres` now covers a matview; ran against Postgres 17.

- **N-035** · raised `2026-0924-1725-conn-mgmt-session-discard-timeouts` ·
  closed 2026-09-25, 2026-0925-1203-live-session-and-timeout-tests — ran against Postgres 17.11 and MySQL 8.4.11 in throwaway containers; no product change needed. `db/live_session_test.go` (opt-in, same DSN variables) checks: Close ends the transaction, row lock, SET and temp table, and the server drops the connection; the drivers' own pool reset keeps SET/temp tables on both, and MySQL keeps an open transaction (the reason Close discards); killed and idle-timed-out sessions classify Drop/Lost, then Retry/Lost, with the pgx `IsClosed` branch doing the catching; an SQL error keeps the session; `conn_idle_timeout` closes idle pooled connections and spares a session; `connect_timeout` spares long statements. `TestConnectTimeoutBoundsOpen` now covers MySQL too. Raised N-043.

- **N-032** · raised `2026-0924-1458-assistant-schema-context` ·
  closed 2026-09-25, 2026-0925-1145-readme-example-and-live-schema-lookup — ran against Postgres 17.11 and MySQL 8.4.11 in
  throwaway containers; no change needed. `db/live_test.go` keeps it
  repeatable (opt-in: `DBC_LIVE_PG_DSN`, `DBC_LIVE_MYSQL_DSN`) and walks the
  assistant's path — `TablesQuery` → `TableIndex.Mentioned` → `Columns` —
  comparing types exactly: modifiers, `text[]`, a schema-qualified enum, a
  dropped column, a view, a partitioned parent, quoted mixed case, one name in
  two schemas; MySQL `int unsigned`, enum values, `decimal(5,2)`,
  `datetime(3)`, `json`, a view. Found on the way: matviews are not listed
  (N-042).

- **N-041** · raised `2026-0925-1111-rename-sqlite-demo-to-demo-sqlite` ·
  closed 2026-09-25, 2026-0925-1145-readme-example-and-live-schema-lookup — regenerated from the binary. The example was
  broken, not just stale: its INSERT failed on `demo-bytdb` (no id given), and
  the old output lacked the Bengal and Sphynx rows. It now inserts `id 9` and
  orders `n DESC, breed`; both demos print the same.

- **N-028** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-25, 2026-0925-1129-copilot-sign-in-from-dbc — Copilot sign-in from inside dbc. `ai/signin.go` runs
  the language server in LSP mode (`--stdio`; the transport gained
  Content-Length framing next to ACP's NDJSON) and drives GitHub's device
  flow: `signIn` → code → `workspace/executeCommand` (≤15 min). ACP's own
  `authenticate` was not used: it is an OAuth code flow that needs a browser
  on the dbc host, which fails over SSH. A handshake or turn refused for lack
  of auth is now `ai.ErrAuthRequired`. The pane offers ⎆ sign in under it,
  puts the code in the transcript, copies it, opens the page, and reconnects
  on success. A question refused with the handshake (even mid schema lookup)
  goes out after sign-in. The transcript menu has "Sign in to Copilot…" at any
  time. Checked against the real server (1.526.0): signed in →
  `AlreadySignedIn`; with an empty `XDG_CONFIG_HOME` → ACP refuses with
  `Authentication required (-32000)` and `signIn` returns a real device code.
  Not checked: entering a code end to end (it would mint a real token).

- **N-009** · raised `2026-0807-2148-bytdb-v0.9.1-and-dual-demo-defaults` ·
  closed 2026-09-25, 2026-0925-1111-rename-sqlite-demo-to-demo-sqlite — the rename was wanted: the SQLite demo is now
  `demo-sqlite` (`config.DemoSQLite`), symmetric with `demo-bytdb`. The
  three scripts, the README (demo table, `-c`, script examples) and the two
  test harnesses that run shipped scripts (`newTestManager`, the TUI's
  `newTestModelInHost`) follow it. No alias: `-c demo` and user scripts that
  name `"demo"` now fail with "unknown connection". The rename alone does not
  make the scripts run on either demo — their `?` placeholders are SQLite's,
  bytdb takes `$1`. Checked through the binary with no config:
  `dbc script scripts/loop_params.go` lands on `demo-sqlite`.

- **N-038** · raised `2026-0924-1958-assistant-conversation-archive` ·
  closed 2026-09-25, 2026-0925-1058-delete-live-assistant-conversation — the transcript's right-click menu has a **Delete this
  conversation** row (disabled, saying why, on an empty pane). It removes
  the live conversation's file if it has one, then clears the pane through
  `resetChat` — the half of `newChat` after the save — so nothing writes the
  file back, and the next question starts a fresh agent session rather than
  one that still remembers the deleted conversation. A file that will not
  delete leaves the pane untouched. As with saved conversations, the menu
  row is the deliberate second step; there is no keyboard shortcut.

- **N-006** · raised `2026-0728-2022-multi-statement-headless` ·
  closed 2026-09-25 — `Ctrl+Shift+R` (and `Alt+R`, since a terminal without
  the kitty keyboard protocol sends Ctrl+Shift+R as plain Ctrl+R) runs every
  statement in the buffer, wherever the caret or selection is. The design it
  was waiting on did not have to change: `Ctrl+R` keeps its one-statement
  default, and run-all is a second key onto the path a multi-statement
  selection already took (`runStmts` → `run`: in order, on the pinned
  session, stopping at the first failure, last result shown, each statement
  recorded in history). The editor's right-click menu has a `▶ Run all N
  statements` row, disabled with a reason when the buffer holds one
  statement or the selection already covers all of them. It is not on the
  toolbar and has no ⌘ twin.
- **N-040** · raised `2026-0925-1026-headless-streaming-tx-keep-going` ·
  closed 2026-09-25, 2026-0925-1042-headless-script-streaming — a headless
  script now streams each `s.Show` result to stdout in a block format
  (`scriptStreams`: no `-o`, `export.Streamable`), so its blocks interleave
  in order with the `s.Print` lines. `RenderBlock` takes `n <= 0` as an open-ended total and banners it `#i` (`export.Pos`);
  `blockStream` with `total: 0` names its blocks `result #i` in notes and
  errors, and its `show` drops later results and cancels the script's
  context after a failed write, which is reported as "render failed" rather
  than "script canceled". Every streamed script result has a banner, even a
  lone one, since the stream cannot know a second will not follow. That
  changes a one-`Show` script's `text`/`markdown` output, which used to
  render bare. `-o` in a block format writes `export.RenderOpen`, the same
  `#i` document, so `> file` and `-o file` agree. HTML and JSON still
  collect via `RenderAll`. Checked through the binary on a scratch SQLite
  file with a script that sleeps between shows: each block appeared a
  second apart, right after its log line.
- **N-004** · raised `2026-0728-2022-multi-statement-headless` ·
  closed 2026-09-25, 2026-0925-1026-headless-streaming-tx-keep-going —
  both exist. `--tx` runs dbc's own `BEGIN` before the
  buffer and `COMMIT` after it. On the first failure or a Ctrl+C it runs
  `ROLLBACK` instead (`endTx`, under a context of its own, since Ctrl+C has
  killed the run's) and notes it on stderr; a failed COMMIT exits 1 as
  "commit failed". `-k`/`--keep-going` reports each failure as it happens
  (`statement=2/3`), goes on, and exits 1 at the end with "N of M
  statements failed". It still stops for a cancel or a dead connection
  (`Session.Classify` ≠ `FaultNone`). Refused as usage errors (exit 2):
  `--tx` with `-k` (all-or-nothing, and Postgres rejects everything after an
  error in a transaction); `--tx` over a buffer with its own transaction
  control (`txControl`: BEGIN, START TRANSACTION, COMMIT, END, ROLLBACK but
  not ROLLBACK TO, ABORT, PREPARE TRANSACTION), since a second BEGIN is an
  error on SQLite and an implicit COMMIT on MySQL; and both flags on
  `script`/`migrate` (`refuseFile` → `refuseQueryFlags`). MySQL's implicit
  commit before DDL is documented in the README, not detected.
  `runStatements` now takes `runHooks` and returns `runOutcome`, which keeps
  each result's statement position. New `export.RenderRun(rs, at, total, f)`
  numbers banners and HTML headings by statement, and picks the document's
  shape by statement count, not by how many succeeded. That also fixed two
  existing quirks of a failed run: collected banners said `2/2` where the
  error said `statement 3/5`, and `-t json` for a multi-statement run that
  failed after one success printed a bare row array instead of the envelope
  array. Checked through the binary on a scratch SQLite file and a scratch
  bytdb file: a failed `--tx` run kept 0 rows, a good one kept both.

- **N-003** · raised `2026-0728-2022-multi-statement-headless` ·
  closed 2026-09-25, 2026-0925-1026-headless-streaming-tx-keep-going —
  a headless multi-statement query streams: each result
  is written to stdout as its statement finishes. It streams in every block
  format (text, markdown, csv, tsv), not only `text` — their multi-result
  document is just the blocks joined by a blank line, so writing them one
  at a time gives the same bytes. HTML and JSON (one document around every
  result), `-o` (one file, a "wrote N rows" total) and a single statement
  (renders bare, no banner) still collect. `export.RenderBlock` renders one
  block and `RenderAll` is now built from it, so the two shapes cannot
  drift. `runStatements` takes an `onResult` callback; `blockStream`
  (`main.go`) writes each block and its truncation note together. One
  visible difference when a statement fails: streamed banners count against
  every statement (`2/5`), where the collected shape counts only the ones
  that ran (`2/2`) — gone since N-004, which numbers both by statement. Checked through the binary with a 1.7s recursive CTE as
  statement 2: block 1 printed at once, block 2 when it finished; `-t json`
  still printed at the end. Scripts still collect (N-040).

- **N-039** · raised `2026-0924-2007-returning-rows-not-rows-affected` ·
  closed 2026-09-24, 2026-0924-2029-lazy-demo-seeding-with-main-verb — a
  `WITH … INSERT/UPDATE/DELETE` now runs as an Exec and reports rows
  affected. New `sqlsplit.Verbs` walks a WITH at paren depth 0
  (lexically, like the rest of the package) and returns the verb after the
  CTE list (`Main`), where that verb starts (`MainAt`), and the leading
  verb of each CTE body (`CTEs`). A parenthesized main statement, a nested
  WITH, `[NOT] MATERIALIZED` and Postgres `SEARCH`/`CYCLE … SET` are
  handled. If it cannot find a main verb, `Main` stays `with`, which keeps
  the old Query path. `isQuery` goes by `Main` and looks for `RETURNING`
  only in the main statement, so a CTE's own `RETURNING` does not turn an
  `INSERT … SELECT` into a Query. `isRead` is false when `Main` is a write
  or when any CTE body writes. That covers Postgres's
  `WITH d AS (DELETE … RETURNING *) SELECT …`, which marks the session
  stateful even though it comes back as rows. `FirstKeyword` now uses
  `Verbs`' helpers. Tested on SQLite (session, and headless through the
  binary). bytdb itself rejects a write after a CTE list (its parser wants
  `SELECT` there), so it is a bytdb limit, not a dbc one.

- **N-010** · raised `2026-0807-2148-bytdb-v0.9.1-and-dual-demo-defaults` ·
  closed 2026-09-24, 2026-0924-2029-lazy-demo-seeding-with-main-verb — a
  built-in demo is seeded on its first open, by `Manager.open`, not up front.
  `config.Connection.Demo` (`toml:"-"`, set only by `demoFallback`) marks
  the demos. `setup` now takes a `demoOpen` mode. The TUI opens every demo
  (`SeedDemos`: prune and fall back, as before). A headless query or
  migrate with no `-c`/`--dsn` opens only the active demo
  (`OpenDefaultDemo`: the other demo is tried only if that one fails, so the
  fallback survives). `dbc script` opens nothing up front. So
  `--demo sqlite` and `-c demo` runs no longer touch the bytdb file. The bare
  default run still opens it, because bytdb is the default demo. Found on
  the way, and the bigger fix: with no config, `SeedDemos` seeded every
  connection, including the ad-hoc `--dsn` one. So `dbc --driver … --dsn …`
  ran `CREATE TABLE IF NOT EXISTS cats` and `DELETE FROM cats` on the
  user's database. This was reproduced against a scratch SQLite file, which
  lost its row. Only `Demo` connections are opened or seeded now
  (`TestDemoSeedingLeavesUserConnectionAlone`).

- **N-008** · raised `2026-0731-2200-dbc` ·
  closed 2026-09-24, 2026-0924-2007-returning-rows-not-rows-affected — a write
  with `RETURNING` shows its returned rows, not `rows_affected`. `isQuery`
  now also counts a statement whose leading verb is `insert`/`update`/
  `delete`/`replace`/`merge` and that carries a bare `RETURNING`, found by the
  new `sqlsplit.HasKeyword` (the word inside a string, a quoted identifier, a
  comment, or a dollar-quoted body doesn't count, and neither does
  `t.returning` or `:returning`). The fall-back-to-Query idea was dropped:
  drivers run the write and discard the rows without complaint, and a retry
  would run it twice. `Session` now marks itself stateful on any statement
  that is not a plain read (`isRead`) instead of on `IsExec`, so an
  `INSERT … RETURNING` in a transaction still counts. Tested on bytdb
  (insert and update) and SQLite (session).

- **N-027** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-24, 2026-0924-1958-assistant-conversation-archive — assistant conversations are kept. `userdata/chats.go` ports ced's `internal/chatstore` (stdlib + serr): one JSON file per conversation in `~/.config/dbc/chats/`, user-only, written via temp file + rename, newest-first listing that skips unreadable files, capped at the last 30. Each records the agent, model and active connection; the title is the first line of the first question. The TUI saves after every answer (and on an agent exit), on `⟲ new`, and on quit; a pane that was never asked anything saves nothing. The empty pane lists the five most recent as clickable rows (the time, message count and — when it differs from the active one — the connection, shed in that order on a narrow pane), with `all N recent…` and a right-click **Recent conversations…** list for the rest. Reopening saves the live one, starts a fresh agent session, reloads the transcript into the same file, and says in the transcript that the agent has no memory of it. Deleting a saved one: right-click its row (pane or list) → **Delete conversation**, or `d` twice on it in the list (the first press marks the row and says what the second will do; any other key, moving the cursor, or Esc disarms). The live conversation is never offered for deletion, since its next save would write it back.

- **N-037** · raised `2026-0924-1908-assistant-hidden-columns-grid-sort` ·
  closed 2026-09-24, 2026-0924-1908-assistant-hidden-columns-grid-sort — the assistant gets rows in the grid's order after a header sort, as copies do. `ai.Context` gained `Order` (the grid's permutation, only the prefix that could be sent, cloned, since `applySort` rewrites it in place and a submit's context waits on its schema lookup), `SortedBy` and `SortDesc`. The prompt says "The user sorted the result in the grid by age, descending (NULLs last), so the rows below are in that order, not the query's", so the model does not read the order into the SQL. The note reads `3 of 8 rows (sorted by age desc, 1 column hidden)`. With no rows sent, the sort is not mentioned.

- **N-036** · raised `2026-0924-1823-grid-column-resize-hide` ·
  closed 2026-09-24, 2026-0924-1908-assistant-hidden-columns-grid-sort — decided: hidden columns stay out of what the assistant gets, as they stay out of copies and exports. Hiding is how a user says "not this one", and a sensitive column is what gets hidden before sharing. Getting it wrong the other way costs one `+`. The hidden columns' names still go ("The user hid these columns in the grid, so they are left out above: …"), since names are schema. `ai.Context.Hidden` carries the grid's hidden result columns; `ai.Build` leaves them out of the rows it sends and of the column-names line. The note (chip and transcript) says `3 of 8 rows (1 column hidden)`, worded like the copy log. The context chip now wraps to a second row instead of truncating, since the end of the note was cut off at the default pane width.

- **N-031** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-24, 2026-0924-1823-grid-column-resize-hide — grid columns resize and hide. Drag a header border to resize (highlighted `┃` on hover), double-click it or `=` to fit to content past the 40-cell auto cap, `<`/`>` by keys. Hide from the right-click menu (the cursor's column or the range's) or `-`; the menu lists hidden columns by name to show again, `+` shows all; the last column cannot be hidden. The grid now works in display columns (`grid.cols`, like `order` for rows), so the cursor, hit-testing, copies and the file export take what is on screen; `║` in the header marks a gap, the strip counts hidden columns, and a whole-result copy's log line says how many were left out. Hidden columns and hand-set widths survive a re-run with identical columns. The file export now also follows the grid's sort order, as its clipboard button already did.

- **N-005** · raised `2026-0728-2022-multi-statement-headless` ·
  closed 2026-09-24, 2026-0924-1810-cli-urfave-file-stdin-input — `-f`/`--file` reads the SQL from a file (`-f -` = stdin), and piped stdin with no SQL argument runs headless too; the output format moved to `-t`/`--format`. The CLI moved from Go's `flag` to `urfave/cli/v3`: every flag has a long name (`--conn`, `--out`, …), flags may follow the SQL or a subcommand, more than one SQL argument is an error, `-f` on `script`/`migrate` is refused, and `-f csv` points at `-t csv`.

- **N-034** · raised `2026-0924-1725-conn-mgmt-session-discard-timeouts` ·
  closed 2026-09-24, 2026-0924-1744-conn-cancel-dead-sessions-retire-tview-ui — `Session.Classify` asks the driver whether the connection is still usable after any error (`driver.Validator` for MySQL/SQLite/bytdb, `IsClosed` for pgx, which has no Validator), so a connection cut mid-statement is caught at once: stateful → `ErrSessionLost`, `ErrBadConn` on a stateless session → retry once, possibly-sent on a stateless session → drop without retrying. Tested with a fake driver (`db/fault_test.go`); the pgx branch waits on N-035.

- **N-033** · raised `2026-0924-1725-conn-mgmt-session-discard-timeouts` ·
  closed 2026-09-24, 2026-0924-1744-conn-cancel-dead-sessions-retire-tview-ui — each connect runs under its own context: Ctrl+K cancels one still dialing, Ctrl+C cancels instead of quitting, quitting abandons it; a newer pick cancels an older connect and a generation counter drops the older outcome, which could previously land last and switch the connection back.

- **N-025** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-24, 2026-0924-1744-conn-cancel-dead-sessions-retire-tview-ui — the classic tview UI is removed: `ui/` (~5,300 lines), the `-ui` flag, `DBC_UI` and `envOr`; `go mod tidy` dropped tview, tcell, `gdamore/encoding`, `x/term`. The history and buffer copies went with it (`userdata/` keeps the same on-disk format), as did its host-palette copy (`theme.FromHost` is the only one now).

- **N-007** · raised `2026-0731-2016-feature-items-from-the-review-backlog` ·
  closed 2026-09-24, 2026-0924-1744-conn-cancel-dead-sessions-retire-tview-ui — moot: every lint site (`ui/modals.go`, `ui/catsagents.go`) went with the classic UI (N-025).

- **N-026** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-24, 2026-0924-1458-assistant-schema-context — schema context for the assistant. `db.TableIndex` word-matches the statement (lexed, so strings and comments don't count) and the question against the catalog the sidebar already holds; the chip forecasts "schema of …" live; on Enter `Manager.Columns` runs one catalog query per driver (`db.ColumnsQuery`: `pg_attribute`+`format_type` for Postgres and bytdb, `column_type` for MySQL, `pragma_table_info` for SQLite) and `ai.Build` sends one line per table, up to 8 tables and 80 columns each, without `ai_rows`. bytdb views went without columns until bytdb v0.16.0 (bytdb's N-017); dbc now pins v0.16.0, where they report their columns and `information_schema.tables` lists them, so `db.TablesQuery` uses the Postgres query for bytdb too. Live-server check is N-032.

- **N-024** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — `tui` is the default; `-ui classic` / `DBC_UI=classic` keeps the tview UI. Retiring it is N-025.

- **N-023** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — the `tui` package: Bubble Tea v2, drawn on a cell canvas so draw and hit-test share one layout; click-to-focus, drag selection in editor and grid, right-click menus, wheel, scrollbars, draggable pane borders, header sort, cats glue ported.

- **N-022** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — `71281f6` (`ai` package: ACP client, Copilot default, rows only with `ai_rows`) and the assistant pane in `tui/chat.go` (streaming, model/agent picker, context chip, ⤓ insert, Ctrl+K stop).

- **N-021** · raised `2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — `20be4e4`: `clip` writes text and HTML flavors together (macOS NSPasteboard via JXA, Windows CF_HTML, Linux wl-copy/xclip) and `export.HTMLFragment` renders a self-styled table; the new UI's right-click and ⧉ Copy menus offer HTML table, Markdown, CSV, TSV, JSON for a range or the whole result.

- **N-002** · raised `2026-0728-2000-stmt-under-cursor-and-query-cancel` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — the new status bar drops key hints in tiers rather than truncating (`tui/layout.go`, `drawStatus`), and Stop moved to the toolbar. The classic UI keeps the old behavior until it is retired (N-025).

- **N-001** · raised `2026-0728-1923-dbc-tui-db-client` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — the Bubble Tea UI's inspector: double-click a cell or press Enter (`tui/modals.go`, `inspectModal`); JSON is pretty-printed, the value wraps and scrolls, with copy and ask-the-assistant buttons.

- **N-020** · raised `2026-0807-2148-bytdb-v0.9.1-and-dual-demo-defaults` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — "`~/Library/Caches/dbc/demo.bytdb` is real; deleting it
  is safe." A note, not a task; README (`README.md:65`) documents the demo
  file's location and that it persists.
- **N-019** · raised `2026-0913-2158-dbc-migrate-replaces-goose` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — Push dbc so `go install …@latest` delivers `migrate`.
  `main` is even with `origin/main` at `f35f520`. The tagging half stays open
  as N-011.
- **N-018** · raised `2026-0731-1930-low-hanging-fruit-review-and-fixes` ·
  closed 2026-09-24, 2026-0924-1422-ui-revamp-mouse-ai-assistant-rich-copy — Persist the editor buffer across sessions. Done in
  `5104d9e` (2026-07-31, `ui/buffer.go`), though no session doc writes it up
  and `ai_docs/fable_recommends.md` still shows it without a ✅.
- **N-017** · raised `2026-0728-1923-dbc-tui-db-client` · closed 2026-09-24 —
  Per-connection query history. Query history landed in `72b487a`: each entry
  records its connection and the `Ctrl+P` filter matches on the connection
  name. History is one file across connections, not scoped per connection; if
  scoping is wanted, raise it as a new item.
- **N-016** · raised `2026-0728-1923-dbc-tui-db-client` · closed 2026-09-24 —
  gopls flags the module when the editor workspace is rooted elsewhere. Editor
  setup advice (open dbc as its own project), not a change to dbc.
