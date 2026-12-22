# Read-only connections, risky runs ask, the real transaction (N-355, N-356, N-357)

Session: `4af01257-1c23-4be3-8517-8a803b00312d`

## Ask

The third wrap of an unattended `/work-next-list` run over the whole Open
section. It carries on with phase 2 of the UI/UX plan, the write-safety items.

## What was done

| Commit | Item |
|---|---|
| `4919b3d` | N-355: a connection can be read-only |
| `913188f` | N-356: a risky statement asks before it runs |
| `c6be838` | N-357: the transaction shown is the real one, with Commit and Rollback |

### Read-only connections (N-355)

- The engine enforces it where it can: a Postgres startup parameter, MySQL's
  session setting, SQLite's `query_only`. bytdb has only `BEGIN READ ONLY`, so
  its driver connection is wrapped (`guardConn`) and dbc checks each statement.
- dbc reads the statement first (`db/readonly.go`), so the refusal names the
  connection and the key, and nothing that would turn the setting off is sent.
- `migrate status` and `version` look without creating the version table.
- Not covered: a script that takes `s.DB` and turns the setting off itself. The
  README says so.

### Risky runs ask (N-356)

- `workspace/ask.go` decides and words the question; both UIs draw it. The yes
  carries a key over the connection and the exact statements, so an edited
  buffer or a switched connection is a new question.
- `sqlsplit.NoWhere` treats every doubt as "no WHERE": a needless question is
  the cheap mistake. `FuzzNoWhere` holds it to that.
- Scripts, pipelines, jobs and headless runs never ask. `read_only` is the
  setting for those.

### The real transaction (N-357)

Who knows whether a transaction is open (`db/txstate.go`):

| Engine | Source |
|---|---|
| Postgres | `pgconn`'s `TxStatus`, from every reply |
| MySQL | the in-transaction flag in every OK packet, which the driver keeps in an unexported field; a ping after an error inside a transaction, since errors carry no flags |
| bytdb | its session's `tx` and `aborted`, unexported |
| SQLite | `BEGIN`, which it refuses inside a transaction |

- The unexported fields are read by reflection. If a driver version moves one,
  the old cautious guess stands in and `TestTxState` or its live twin fails.
- Two hazards were found while writing it. The driver closes a MySQL connection
  whose ping times out, which would lose the transaction asked about, so the
  limit is 15 s. SQLite's probe ends in a `ROLLBACK`, which switches off a
  `PRAGMA defer_foreign_keys` set ahead of its `BEGIN`, so it is tried only when
  the answer may have changed.
- `db.Held` is what a close would lose, and writes the words. `Stateful` stays
  for `Classify`, and still counts a `CALL` or a `DO`; the questions do not.
- `workspace.Held` waits for nothing, so a frame can ask it. `Session` waits on
  a run.
- `EndTx` is a run that lands no result (`RunDone.Bare`). As an ordinary run it
  replaced the rows on screen, and was refused when every result tab was pinned.
- The browser asks before a switch, which it never did.
- `⌥E` in the TUI opens the transaction's menu.

## Tests

- New: `db/readonly_test.go`, `db/risk_test.go`, `sqlsplit/nowhere_test.go`,
  `workspace/ask_test.go`, `tui/ask_test.go`, `db/txstate_test.go`,
  `workspace/tx_test.go`, and the web e2e steps "a risky run asks first" and
  "the open transaction and its buttons".
- N-355 and N-356: the live Postgres and MySQL suites, every unit part, and the
  web and terminal suites passed, after fixes and reruns of what had failed.
- N-357: the live suites, every unit part and all six web shards passed. The
  terminal suite failed once: a new row in the keys dialog had pushed the one it
  looks for off the first screen. The test now finds it by typing. After that
  run only tests changed; the terminal suite and the changed browser step were
  run again, both passing.
- Looked at in screenshots, dark theme only: the risky-run question and the
  open transaction at 1400 and 420 px, and the disconnect question at 1400 px.
- Not run: `-race`. Not tested: a pooler that drops
  `default_transaction_read_only`.

## Next

Closed: N-355, N-356, N-357. Declined: None. Raised: N-378. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
