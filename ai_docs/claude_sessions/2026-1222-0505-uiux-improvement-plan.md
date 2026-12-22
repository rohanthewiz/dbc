# A review of dbc's UI and UX, and the plan to improve it

Session: `86d153d6-3e2d-4e0f-840f-546816cf60da`

## Ask

"Take a deep look at the UI/UX of the repo and come up with a detailed plan
for improvement in `./ai_docs/plans/opus5.6-uiux-improv.md`. Ease-of-use,
intuitiveness, convenience, responsiveness should be the key."

No product code changed in this session. It produced the plan and one list
item. The author has not yet accepted the plan or answered its four
questions.

## What was done

The review ran against `main` at `4048bf0`. The earlier plans, the living
list, its Roadmap and its Non-goals were read first, so that nothing already
declined was proposed again.

- **dbc web, rendered.** A fresh build in a scratch HOME, on a scratch SQLite
  shop database (5 tables, 1 view, about 15,000 rows), driven by headless
  Chrome through go-rod at 1440, 1100, 900, 700 and 420 px (one shot at
  1920). About 30 screenshots. The suspected defects were then measured in
  the page.
- **The TUI, rendered.** The real binary in a pseudo-terminal read through
  the VT emulator `tui/e2e` uses, at 140×45, 100×30 and 80×24, with `CATS_*`
  stripped.
- **Read:** the code behind each finding.

The drivers, the database and the screenshots were in the session's
scratchpad. None of it is in the repo.

## What it found

Speed is not the problem: click to rows is 16 ms for 1,000 rows on local
SQLite. The problems are feedback and findability. The main ones, all seen on
screen or measured:

- **A cut result looks whole in dbc web.** The results bar says "1000 rows",
  and an export of it logs "the result (1000 rows)" with no word that rows
  are missing. The TUI's title does say "truncated"; its export does not
  (read, not run).
- **A failed connect reads as fine.** The status bar goes back to "ready on
  shop" (web) or keeps the last result's summary (TUI). The reason is only in
  the log, and ends in `location[…] function[…]`. Headless output already had
  those taken out (`errline.go`).
- **The web's F1 dialog scrolls sideways**: 7,722 px of columns in an 858 px
  box, 115 rows, no filter. `.keyhelp` has both `columns` and a `max-height`,
  so the overflow goes into more columns.
- **The active tab can be out of sight** in dbc web. With 15 tabs, it and the
  **+** are past the strip's right edge, and `renderTabs` never scrolls to it.
- **The assistant covers the topbar's buttons** below 1000 px: it starts at a
  fixed 40 px, and the wrapped topbar is 65 px tall.
- **SQL strings are pure red** in both themes. Monaco's `string.sql` rule is
  more specific than dbc's `string`.
- **No guard on writes.** A `DELETE` with no `WHERE` ran with no question (on
  the scratch database), and a connection can't be marked production or
  read-only.
- **The TUI at 100 columns and below** shows nine unlabelled glyphs for a
  toolbar, and nine tabs that all read "Que…".

Both e2e suites run at one large size but for one accessibility step, which
is why the narrow-window defects got through.

## What was saved

`ai_docs/plans/opus5.6-uiux-improv.md`: 32 items, U-1 to U-32, in six phases.
Fix what misleads or is broken; make writes safe; make features findable;
results; queries; fit the window. It holds the evidence for each finding, the
rules the items follow, the order and dependencies, and what was left out on
purpose. Phase 1 is recommended first whatever happens to the rest, and phase
2 next, because it is the one that prevents lost data.

## Decisions waiting on the author

- Ask before risky writes on every connection (recommended), or only on ones
  labelled production?
- May F1 become a palette that runs commands? Recommended: yes, with the keys
  list as what an empty box shows.
- May `s` in the TUI's grid sort, as in the web? Today it shares the result
  with the assistant. Recommended: yes.
- Leave cell editing for a plan of its own, after phase 2? Recommended: yes.

## Choices made, for the author to overrule

- **One list item, not 32.** The plan is unaccepted, so its items stay in the
  plan as U-numbers, and N-343 on the list stands for the decision. On
  acceptance each item gets an N-number of its own.
- **U-2 reopens part of N-291**, which chose the status bar alone for a failed
  query's error. The plan keeps the bar and also marks the old grid as the
  previous result.

## Not checked

- Nothing ran against a live Postgres or MySQL, so the schema pickers,
  notices, error positions and transaction state (U-13, U-26) are from code.
- Safari, Firefox, Windows, Linux, a real terminal emulator, a screen reader,
  a live assistant, and the pipeline and job canvases.
- No one was watched using dbc. The priorities are a reviewer's judgement.
- No tests were run: there was no code change to test.

## Lessons for next time

- **Pause after Esc when driving the TUI through a pty.** The first capture
  sent Ctrl+R 15 ms after Esc, the two were read as one Alt chord, and the
  query never ran. That looked like a dbc defect and was the harness's. A
  250 ms wait after Esc fixed it.
- **Don't use Chrome's `--screenshot` flag on dbc web.** With
  `--virtual-time-budget` it hung for over a minute; the likely cause is the
  page's event stream, which never goes idle. go-rod with a hard time limit
  worked.

## Next

Closed: None. Declined: None. Raised: N-343. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
