---
name: dbc
description: "Drive dbc — this repo's TUI database client for Postgres, MySQL, SQLite and bytdb — from the shell: run SQL headless with machine-readable output, run Go scripts (sdb.S), run pipelines and jobs (DAGs of pipelines) and read their run records, copy tables between connections, explain plans, draw ERDs, and apply goose-format migrations. Also how to build dbc, run its unit and opt-in test suites, and check a change in the real binary. Use when asked to query a database with dbc, write or run a dbc script, run a pipeline or job, copy/ETL a table, explain a slow query, produce a schema diagram, run migrations, or verify a dbc change end to end."
---

# dbc

`dbc` is a terminal database client (Postgres, MySQL, SQLite, bytdb) that is
scripted in Go. With no SQL it opens the TUI; with SQL (argument, `-f FILE`,
or piped stdin) or a subcommand it runs **headless** and exits. Headless is
the mode to use from a shell or an agent — the TUI needs a human or the
`tui/e2e` harness.

The README is the full manual; this skill is the working subset. Section
names below are README headings.

## Before running anything

1. **Use a fresh build, not `./dbc`.** The checked-in-tree binary is often
   stale. Build to a scratch path:

   ```sh
   go build -o "$SCRATCH/dbc" .
   ```

2. **Strip `CATS_*` from the environment.** Sessions run inside a live Cats
   pane; a dbc launched with those vars talks to the host's control socket
   (theme, pane labels). Unset them for every launched binary and every test:

   ```sh
   for v in $(env | grep -o '^CATS_[A-Z_]*'); do unset $v; done
   ```

3. **Isolate when experimenting.** `HOME=$SCRATCH/h` keeps the run off the
   user's `~/.config/dbc/` (config, `connections.toml`, history) and puts the
   demo database in `$HOME/Library/Caches/dbc/`. Run from a scratch cwd too,
   so the repo's own `./dbc.toml` (if any) is not picked up.

4. **Ask before writing to a real connection.** Anything other than a
   scratch SQLite/bytdb file or the demo is someone's data. Reads are fine;
   `INSERT`/`UPDATE`/`DELETE`/DDL, `dbc copy --truncate`, and
   `migrate up/down` against a configured server need the user's go-ahead.

## Which database a run uses

Config resolution: `--config FILE`, else `./dbc.toml`, else
`~/.config/dbc/config.toml`. Connections added in the TUI or `dbc web` live
in `~/.config/dbc/connections.toml` and are usable by name too.

- `-c NAME` picks a connection; otherwise `default_connection`.
- `--driver D --dsn S` is a one-off connection in no config file
  (`--driver sqlite --dsn file:/tmp/x.db`). Its name in banners is `dsn`.
- With no config at all, dbc falls back to two built-in demos —
  `demo-bytdb` (default) and `demo-sqlite` — each with a `cats` table
  (`id, name, breed, age, adopted`). `--demo sqlite` or `DBC_DEMO` picks
  which is active.
- On Postgres/MySQL, `NAME/otherdb` reaches another database on the same
  server with the connection's credentials.
- `${VAR}` in a DSN is expanded from the environment; an unset var warns by
  name. A literal `$` is `$$` (`S3cr$$t9`).
- An unknown config key warns at the top level and fails the load inside a
  `[[connection]]` (an entry in `connections.toml` is skipped instead).
- A config file's `dsn = "enc:v1:…"` is decrypted at load with
  `~/.config/dbc/connections.key` (the key `connections.toml` uses); a
  missing or wrong key fails the load. `dbc encrypt` makes one. `--dsn`
  takes one too (decrypted, never `${VAR}`-expanded).

Placeholders follow the driver: `$1` for postgres/bytdb, `?` for
mysql/sqlite.

## Headless SQL

```sh
dbc -c NAME -t json "SELECT …"            # parse this, don't scrape text
dbc -c NAME -t csv -o out.csv "SELECT …"  # straight to a file
dbc -c NAME -f report.sql                 # SQL from a file (- = stdin)
dbc -c NAME --tx -f backfill.sql          # all-or-nothing
dbc -c NAME -k -f many.sql                # continue past failures, exit 1 at end
dbc -- "-- leading comment\nSELECT 1"     # -- before SQL starting with a comment
```

Formats (`-t`): `text` (default), `csv`, `tsv`, `markdown`, `html`, `json`.
For CSV/TSV files headed to Excel, two config keys (off by default):
`csv_bom = true` (a UTF-8 BOM first) and `csv_formula_guard = true` (a `'`
before text cells starting `= + - @`; numbers untouched).
Prefer `json` for reading results programmatically: one statement gives an
array of row objects; several give an array of envelopes
`{"statement","conn","duration","columns","rows"}` (or `"rows_affected"`).
A statement that returns several result sets (a MySQL `CALL` whose procedure
runs several `SELECT`s) gives an envelope per set, even when it is the only
statement; each of those envelopes carries `"set"` (1-based) and `"sets"`,
and text banners read `1/1 · set 2/3`. At most `max_result_sets` (config,
default 51) sets are kept per statement.
Duplicate column names become `a`, `a_2`.

Rules that trip people up:

- The SQL is **one quoted argument**. Two positional args is an error, not a
  truncated query.
- `-f` is the SQL file. The output format is `-t` (`dbc -f csv` errors out
  with a hint).
- Several statements run in order on **one pinned session**: `BEGIN … COMMIT`,
  `SET`, temp tables carry across. Nothing is wrapped in a transaction unless
  `--tx`, which refuses SQL that manages its own transaction and doesn't mix
  with `-k`. MySQL DDL commits implicitly — keep it out of `--tx`.
- A run stops at the first failing statement (earlier results are still
  written); the error names it (`statement=2/3`).
- Results are capped at `max_rows` (config, default 1000); a capped result is
  noted on **stderr**, so check stderr before trusting a count.
- An error is one plain line on stderr: `dbc: query failed: <error> [conn=… statement=2/3]`
  (`DBC_LOG_ERRORS=1` for the old structured `level=error msg=… error=…` line).
  An unknown `-c` exits 2 and lists the configured names.
  Postgres `NOTICE`s also go to stderr.

`$DBC_CONN` picks the connection when `-c` does not (before `default_connection`),
and `$DBC_CONFIG` the config file.

Exit codes: `0` ok, `1` failure, `2` bad usage (incl. unknown connection),
`3` `explain --fail-on` tripped, `4` the connection could not be opened
(unreachable, refused, bad DSN or TLS file, in use), `130` Ctrl+C.

## Subcommands

| Command | Use | README section |
| --- | --- | --- |
| `dbc script FILE.go\|NAME` | run a Go script headless (`-t`/`-o` apply); a bare NAME is looked up in `scripts_dir` | Scripts headless |
| `dbc script --check NAME\|FILE…` | check scripts without running them (parse, `Run`'s signature, yaegi compile, the map-assign lint); exit 1 on an error, `-t json` for JSON | Scripts headless |
| `dbc scripts [-t json]` | list `scripts_dir` (default `~/.config/dbc/scripts`); the directory goes to stderr | Scripts headless |
| `dbc pipeline run [-p K=V]… [--preview N] [--fragment F] NAME\|FILE.json` | run a pipeline (fragments of source → transforms → sinks, in batches; `-t json` prints the run stats as one document, preview rows under `results`); a bare NAME is looked up in `pipelines_dir`, then the examples | Pipelines headless |
| `dbc pipeline check NAME…` / `dbc pipeline export NAME [-o f.go]` | validate without running (exit 1 on an error) / write the pipeline as a dbc script | Pipelines headless |
| `dbc pipelines [-t json]` / `dbc plugins [-t json]` | list `pipelines_dir` and the examples / list the node kinds and their fields (user plugins from `plugins_dir` say their file) | Pipelines headless |
| `dbc plugins --check [FILE…]` | check plugin files (all of `plugins_dir` by default): `path:line:col: msg`, exit 1 on an error | Plugins of your own |
| `dbc job run [-p K=V]… [--wait=false] [--resume ID\|last [--rerun STEPS]] NAME\|FILE.json` | run a job (a DAG of pipelines: fan-out, fan-in, failure policy) here and wait (`--wait=false`: start it detached and print its run id); lines carry their step, text ends with the run's tree, `-t json` prints the whole run record as one document, preview rows under `results`; `--resume` takes over the steps an ended run finished (unchanged pipeline and params) as `reused` ↻ and runs the rest with that run's `${run.id}`/`${run.date}`, `--rerun` forces steps (and what follows) to run; exit 0/1/130 | Jobs headless |
| `dbc job check NAME…` / `dbc jobs [-t json]` | validate a job and every pipeline it runs (exit 1 on an error) / list `jobs_dir` and the examples with schedule, next fire, last run | Jobs headless |
| `dbc runs [--job N\|--pipeline N] [--status S] [--since 7d] [--limit N]` | the run records in `runs_dir` (every process's: dbc web's schedule, cron, headless), newest first; a dead process's `running` reads `interrupted` | Jobs headless |
| `dbc runs --sql "SELECT …"` / `dbc run show ID [-t json]` | query the records as tables `runs`, `pipelines`, `fragments`, `nodes` (a throwaway bytdb) / one run as a tree, or its record | Jobs headless |
| `dbc run cancel ID [--url U] [--secret S]` | stop a run: a `dbc job run`/`dbc pipeline run` on this machine by interrupting its process (its record names it; no dbc web needed), else a running `dbc web`'s (a scheduled job, a run started in the browser) through its API, with the secret dbc web was started with (`$DBC_WEB_SECRET`); waits for it to end | Jobs headless |
| `dbc copy --from A --to B [--create] [--truncate] [--where C] [--columns a,b] [--batch N] [--dry-run] SRC [DST]` | copy a table across connections/engines in one transaction; `--query SQL DST` copies a query's rows instead; `--tables a,b [-k]` copies several, each under its own name, with a total line; `--batch` sizes INSERTs off Postgres; `--dry-run` prints the plan (query, rows, CREATE, truncate) and writes nothing | Copy headless |
| `dbc explain [-a] [-t text\|json\|markdown\|html\|pdf\|png\|jpeg\|mermaid] [--fail-on warn\|crit] "SQL"` | plan + findings; one statement | Explain headless |
| `dbc erd [-t mermaid\|markdown\|png\|jpeg] [--table T] [--depth N] [--views]` | schema diagram | Diagrams headless |
| `dbc dump [-t plain\|custom\|directory\|tar\|split] [-j N] [-o PATH] [--schema-only] [--table P] [--dry-run] [-- pg_dump opts]` | Postgres only: runs pg_dump (found on PATH, Homebrew kegs, or `--pg-bin`; when none is new enough for the server, `postgres:<major>`'s in Docker) on the connection; `split` = SQL file per table + `restore.sql`; config `pg_bin` names the tools' dir. Also "Dump database…" in the TUI/web connections menu | Dumps headless (Postgres) |
| `dbc migrate status\|version\|pending\|up\|up-by-one\|up-to V\|down\|down-to V\|redo\|create NAME` | goose-compatible migrations; `pending` prints the SQL `up` would run; `--dir`, `--allow-missing` | Migrations |
| `dbc web [--no-open] [--listen ADDR]` | browser workbench on 127.0.0.1:8450 | The browser workbench |
| `dbc tutorial [init [DIR] \| step N [--run] [--files] [--force] \| check [N]] [--dir D]` | the scripting and ETL tutorial (`docs/scripting-and-etl-tutorial.md`) interactively: `init` makes a workspace (`dbc.toml` with `shop` SQLite + `warehouse` bytdb), `step N --run` writes lesson N's files and runs its commands, `check` verifies the state each lesson leaves (exit 1 on a failure). Lessons live in `tutorial/lessons.go`; `tutorial/workspace/` must match the doc's code blocks (`TestWorkspaceMatchesDoc`) | Scripting in Go |
| `dbc conns` | list the connections `-c` can name — config, saved in dbc web/TUI, `--dsn`, demos — with the default marked; no DSNs; `-t json` | Configure connections |
| `dbc completion bash\|zsh\|fish\|pwsh` | print the shell's completion script for the subcommands and flags | Build |
| `dbc encrypt` | print the `enc:v1:` envelope of a DSN piped in (or typed at a no-echo prompt) for a config file's `dsn`; never an argument; reads no config | Configure connections |
| `dbc version` | version | Build |

A relative `path` in a file node (`csv.*`, `jsonl.*`) is in `files_dir`
(default `$HOME`), from the shell as from dbc web — never the current
directory. Write absolute paths (or `$PWD/…` in a `-p`) for files you made
here. A script's own files go through `s.Path` (`os.Create(s.Path("out.csv"))`)
to land there too, and `s.Export` does that itself: a script's relative
export from `dbc script` lands in `files_dir`, not the shell's directory
(scripting.md).

A pipeline or job written to `pipelines_dir` / `jobs_dir` is what the user
sees in both UIs: dbc web draws it on a canvas (`Ctrl+O`, then a pipeline
or job tab), the TUI lists, runs and checks it in its pipelines & jobs
browser (`Ctrl+J`, editing the JSON in `$EDITOR`). Every run, whichever
process ran it, is in dbc web's Runs view (`Alt+R`) and the TUI's (`Alt+J`).

Binary outputs (`pdf`, `png`, `jpeg`) need `-o` or a pipe — dbc refuses to
print them on a terminal. `explain -t json | jq .insights` is the
tool-friendly form. `copy` refuses `-c`, `-f`, `--tx`, `-t`, `-o`, and `-k` without `--tables`.

## Go scripts

A script is a `.go` file with `//go:build ignore`, `package main`, and
`func Run(s *sdb.S) error`, interpreted by yaegi (no compile step, full
stdlib). Run it with `dbc [-c …] [-t FMT] [-o FILE] script path.go`.
`s.Print` is progress (moves to stderr when `-t` is machine-readable);
`s.Show(r)` is data.

A user's scripts live in `scripts_dir` (default `~/.config/dbc/scripts`;
`dbc scripts` prints it on stderr). Write one there, `dbc script --check`
it, then run it by name. Both UIs list that directory in their scripts
browser (`Ctrl+O`): dbc web edits a script in a Go tab, and the TUI hands it
to `$VISUAL`/`$EDITOR`.

See [scripting.md](scripting.md) for the `sdb.S` API, ETL
(`Copy`/`Reader`/`Writer`), the scripts browser, and the yaegi
map-assignment bug that silently drops writes. Samples to copy from live in
the repo's `scripts/` (`loop_params.go`, `sweep_conns.go`,
`export_report.go`, `copy_table.go`, `plan_check.go`). They are built into
the binary as the browser's read-only Examples, and headless `dbc script
loop_params` runs one by name when no script of the user's has that name
(`dbc scripts` lists them with kind `example`).

## Working on dbc itself

```sh
go build ./... && go vet ./... && go test ./...   # unit tests; strip CATS_* first
```

Opt-in suites (README "Tests"):

- **Live DBs** — `db/live_*`: set `DBC_LIVE_PG_DSN` / `DBC_LIVE_MYSQL_DSN` to
  throwaway servers, e.g. `docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=pw postgres`.
- **Web e2e** — `cd web/e2e && DBC_E2E=1 go test -count=1 -v .` (go-rod,
  headless Chrome; its own module). `DBC_E2E_HEADFUL=1` to watch,
  `DBC_E2E_STEPS=pipeline` for one step, `DBC_E2E_SHOTS=dir` for the
  screenshots a step takes (the pipeline canvas's).
- **TUI e2e** — `cd tui/e2e && DBC_TUI_E2E=1 go test -count=1 -v .`
  (pseudo-terminal + VT emulator; its own module). It points `EDITOR` at a
  shell stand-in, so the scripts browser's `e` runs without a real editor.

To show a change working, prefer a headless run of a fresh build against the
demo or a scratch SQLite/bytdb file (see "Before running anything"); use the
e2e suites when the change is in the TUI or the web page.

Layout, for orientation: `main.go` (CLI, headless runner), `copycmd.go`,
`explain.go`, `erdcmd.go`, `migrate.go`, `webcmd.go` at the root; `db/`
(connection manager, drivers), `sdb/` + `script/` (script API and yaegi
host), `etl/` (copy engine), `explain/`, `erd/`, `tui/`, `web/`, `config/`,
`export/`, `sqlsplit/` (statement splitter shared by editor, headless and
migrations), `sqlcomplete/`, `learn/` (Learn SQL, dbc web's interactive SQL
course: lessons in `learn/content/`, written to `learn/AUTHORING.md`, every
solution and example checked by `go test ./learn/`).

Releasing is in the README "Releasing" section — don't push `release` or tags
without being asked.
