# N-342: every test builder clears the cats environment

Session: `8aa8b65a-7885-4dc8-aa10-9dd7292d62e3`

## Ask

"Next list item N-342" (raised in
`2026-1220-2353-n098-close-left-configured-pools`): `go test -race ./tui`
failed locally in `TestBigSortThroughUpdate` and `TestHintsFollowFocus`. The
cats stream's callback (`tui/cats.go` `catsSubscribe` → `m.send`, i.e. the
harness's `sent` append) runs on the stream's goroutine while `drive` reads
`sent`. CI's `go test -race ./...` passes. The item suggested the harness
keep the model from subscribing, or lock `sent`. Then commit and `/sw`.

## What was really wrong

The race reproduced exactly as described (stack: `catsHandle(catsReady)` →
`catsSubscribe` → `Stream.state` → the harness's `m.send` writing `sent`,
racing `drive`'s read at `harness_test.go:161`).

The item's premise, that the subscription starts "even with the `CATS_*`
variables cleared (`newTestModel`)", was not quite right. The variables were
**not** cleared for these two tests:

- Only `newTestModel` cleared `CATS_ENV`, `CATS_PANE_ID`,
  `CATS_CONTROL_SOCKET` and `CATS_SOCKET_PATH`. It then called
  `newTestModelInHost` → `newTestModelCfg`, which built the model.
- Both failing tests call `newTestModelCfg` directly (one to raise
  `MaxRows`, one with `nil`), so they skipped the clear.
- The developer's terminal is a cats pane. `catsInit` read the real
  variables, probed the live control socket, got Tier 1 back, and
  `catsSubscribe` opened the event stream. That is the race, and it also
  reported "dbc" states to the live pane, which is what the clear exists to
  prevent.
- CI has no cats variables, so it never probes or subscribes.

The other two `newTestModelCfg` callers had already hit this and worked
around it by hand: `TestFormatKeywordCaseFromConfig` (`format_test.go`) and
`newJobsModel` (`jobs_test.go`) each cleared the four variables themselves
before calling it. So the defect was the harness's default, not the two
failing tests.

## Change (commit `447b179`)

`tui/harness_test.go`:

- `newTestModel` → `newTestModelCfg(t, nil)`.
- `newTestModelCfg` → `clearCatsEnv(t)`, then `buildTestModel(t, tweak)`.
- `newTestModelInHost` → `buildTestModel(t, nil)`, with no clear. It is the
  one builder for tests that point the model at a fake host
  (`TestCatsReportsRunTransitions`, which sets `CATS_CONTROL_SOCKET` empty,
  so it never subscribes either).
- `clearCatsEnv` holds the four `t.Setenv(k, "")` calls, and its comment
  says why they matter (the probe, the live-pane reports, the stream
  goroutine against the unlocked `sent`) and why only a local run sees it.
- `buildTestModel` is the former body of `newTestModelCfg`, unchanged.

`format_test.go` and `jobs_test.go`: the hand-written clears (now redundant)
and their only use of the `cats` import were removed.

Why not lock `sent`: it would silence the detector but leave tests talking
to the developer's real cats host. A message arriving from another
goroutine at any time also makes `drive`'s delivery order nondeterministic.
Keeping the model from subscribing fixes the cause.

`t.Setenv` panics under `t.Parallel`. No test in `tui` is parallel, and the
subtests in `TestFormatKeywordCaseFromConfig` already called it before.

## Verification

All three runs were from the cats pane with all four `CATS_*` variables set:

- `go test -race ./tui -run 'TestBigSortThroughUpdate|TestHintsFollowFocus'`
  failed before the change. It no longer fails.
- `go test -race ./tui -count=1`: ok (67s).
- `go test -race ./... -count=1`: every package ok.
- `go vet ./tui`: clean.

## Found, not changed

- `gofmt -l tui/` lists `tui/app_test.go`. That's the trailing-comment
  alignment at line 336 (`TestTablesSidebarPreview`), last touched in
  `e576f44`. It predates this session, and CI does not run gofmt.

## Next

Closed: N-342. Declined: None. Raised: None.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
