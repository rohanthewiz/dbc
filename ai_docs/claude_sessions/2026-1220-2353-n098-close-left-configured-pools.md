# N-098: close a connection's pool when the last tab leaves it

Session: `694cba93-2928-4fb9-a202-b186b3ea2ef4`

## Ask

"Next list item N-098" (from Roadmap, deferred in
`2026-1002-1239-web-conn-marks`, when the user chose the in-use mark alone
"for now"). The item: close a configured connection's pool when a tab
switches away from it and no other tab is on it, as was already done for a
derived `<conn>/<database>` (`web/hub.go` `closeLeft`, the TUI's
`releaseThenClose`). A switch kept the pool, so its idle connection stayed
on the server for up to `conn_idle_timeout` (1h), and neither UI showed it.
Then `/sw`.

## What was there already

- `Connected.Left` names the connection a switch moved away from. Release
  closes the tab's session there.
- web `closeLeft` and TUI `releaseThenCloseOn` closed `Left`'s pool only
  when `workspace.Derived(Left)` was true and no tab was on it. Configured
  pools were kept "by design", so switching back would not redial.
- `db.Manager.Disconnect(name)` closes `name` **and every pool derived from
  it** (`droppedWith`), and keeps an in-memory SQLite pool (its anchor).
- The "tab on" counts already include a tab on a derived connection as on
  its base: web `hub.tabsOn` (`derivedFrom`), TUI `tabOn` (`baseOf`).
- Gaps found on the way, each with the same lingering problem:
  - web tab close (`hub.close`) closed no pool at all, not even a derived
    one. The TUI's `closeTab` closed derived ones.
  - Disconnect from `pg/analytics` closed only that pool, so `pg`'s stayed
    open, idle.

## Design: one rule, `workspace.PoolsLeft`

```
left = pg/analytics            left = pg
   │ a tab on pg/analytics?       │
   ├─ yes ─► keep all             │
   └─ no ──► close pg/analytics   │
             │                    │
             └──── a tab on pg or any pg/<db>? ─┬─ yes ─► keep pg
                                                └─ no ──► close pg (and every pg/<db>)
```

- `func (w *Workspace) PoolsLeft(left string, inUse func(string) bool) []string`
  (`workspace/connect.go`, beside `Derived`). `inUse` is the UI's count, as a
  predicate.
- **The base waits for the whole family**, because Disconnect(base) closes
  the derived pools too. Moving pg → pg/analytics keeps pg until the tab
  leaves that server.
- **The derived pool goes first**, under its own name, so dbc web logs a line
  for each pool closed. That kept `TestLiveDerivedPoolClosedWhenLeft`'s
  existing assertion as it was.
- An unknown name (a connection removed meanwhile) gives nothing: `Drop`
  already closed it.
- `func (w *Workspace) Holds(name string) bool`: the workspace is on, or
  dialing, `name` or one of its databases. Active counts only once
  `Connected()`, as web `tab.on` does. The TUI asks it after the release,
  off the UI goroutine, since the user may have switched back meanwhile.
- `func (m *Manager) IsOpen(name string) bool` (`db/manager.go`): read-only,
  so tests can see a pool's state without `Disconnect` closing it.

### Applied at every way a tab leaves

| | dbc web | TUI |
|---|---|---|
| switch | `closeLeft` → `closeUnused`, logs "closed the connection to X: no tab is on it" per pool that was open | `releaseThenCloseOn` → `closePools` (Holds re-check) |
| Disconnect | `handleDisconnect`: when `tabsOn(left)` is 0, `closeUnused` (was `mgr.Disconnect(left)`) | `disconnectNow`: `PoolsLeft` + `closePools` (was `!tabOn` → Disconnect(left)) |
| tab close | `hub.close(id, then)`: `left := t.on()` read before `Stop` (which forgets a dial's target); `then` runs after `ws.Close` → `closeUnused` | `closeTab`: `PoolsLeft` counted after the tab leaves `m.tabs`; plain Disconnect loop, **not** `closePools`, since the closed workspace still names `left` as active and `Holds` would keep everything |

- `Server.closeUnused(ws, left) []string` is the web's single
  implementation. It returns the pools that were open.
- In `disconnectNow`, `ws := m.ws` is captured on the UI goroutine. The
  first draft read `m.ws` inside the Cmd, which is a race if the user
  switches tab.
- Doc comments updated: `Derived` (no longer says configured pools are
  kept), `Connected.Left`, `closeLeft`, `handleDisconnect`'s diagram,
  `handleClose`, `hub.close`, `releaseThenClose`.
- README: the TUI query-tabs paragraph says ● and ○ are the connections the
  tabs hold open, and that leaving one closes it (in-memory SQLite
  excepted). dbc web's connection paragraph covers switch, tab close, the
  log line, and the base waiting for its databases.

### Not covered

- dbc web's reaper forgetting a window (24 h) closes its workspaces but not
  their pools. By then `conn_idle_timeout` has closed the idle connections,
  so nothing lingers on the server.
- Other pool users (Learn's `learn-sql`, pg_dump's prep) fetch the `*sql.DB`
  per use, so a close between uses only means a reopen. A tab moving onto a
  pool between the count and the close is the same window the derived close
  always had.

## Verification

- `workspace`: `TestPoolsLeft` (table of nine cases, configured, derived,
  in use or not), `TestHolds` (on demo, and a started but not run Switch
  to `pg/analytics` holding `pg`).
- `web/poolclose_test.go` `TestPoolClosedWhenTheLastTabLeaves`, over two
  SQLite file connections (in-memory ones are never closed):
  - two windows' tabs on f1; one leaves and the pool is kept; the last
    leaves and the log line appears, `!IsOpen(f1)`
  - switch back dials afresh, and `SELECT 1` runs
  - Disconnect closes it; deleting the last tab on f2 closes f2
- `tui/tabs_test.go` `TestPoolClosedWhenTheLastTabLeaves`: the same
  sequence through `setActive`, `alt+1/2`, `disconnectNow`, `alt+w`.
- Mutation check: with `PoolsLeft` returning nil for configured connections
  (the old behaviour), both new tests fail. Restored from a scratch backup
  (no `MUTATION` left).
- `TestLiveDerivedPoolClosedWhenLeft` also awaits "closed the connection to
  live: no tab is on it" and `!IsOpen("live")`.
- Live suites on a throwaway `postgres:16` container (port 55441, since
  55432/55433 hold other projects' containers; stopped afterwards):
  `web`, `tui`, `workspace`, `db` all ok, the live tests confirmed run
  (`-v`), not skipped.
- `go vet ./...`, `go test ./...`: ok. `-race` on `web` and `workspace`:
  ok.
- `web/e2e` (`DBC_E2E=1`): ok, 80 s.
- staticcheck 2026.2.2 on `db workspace web tui`, darwin and `GOOS=linux`:
  clean.

Commit: `4479a4e` Close a connection's pool when the last tab leaves it
(N-098).

## Found, not changed

- **CI on main has been red since the Learn SQL commit** (`0f8def6`, then
  `1d8c0e0`). Staticcheck S1011 at `learn/learn.go:279`: the loop over
  `splitSQL(x.Verify)` should be `append(e.Verify, splitSQL(x.Verify)...)`.
  It is the only staticcheck finding repo-wide (`GOOS=linux`). Left alone
  to keep this change to N-098, and pointed out to the user.
- **`go test -race ./tui` fails locally** in `TestBigSortThroughUpdate` and
  `TestHintsFollowFocus`, on unmodified HEAD too (checked in a scratch
  worktree). The cats subscription's callback appends to the harness's
  `sent` on the stream's goroutine while `drive` reads it. CI's `-race`
  passes, so the subscription only starts where a cats host is reachable.
  Raised as N-342.

## Next

Closed: N-098. Declined: None. Raised: N-342.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
