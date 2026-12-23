# dbc — a TUI database client, scriptable in Go

`dbc` is a terminal database client for Postgres, MySQL, SQLite, and
[bytdb](https://github.com/rohanthewiz/bytdb) with a twist: instead of a
bespoke macro language, you script it in **Go**. Write a `.go` file — in
dbc's own script editor or yours — loop over parameters, run queries against
any configured connection, and export the results — CSV, Markdown, HTML,
JSON — to a file or straight to the clipboard. And when a query is slow,
**explain it**: the plan as a tree or a flame graph, the step that costs, and
what to do about it, on every engine — in the terminal or as an interactive
page in the browser. And when you would rather have a browser than a
terminal, `dbc web` serves the whole workbench there.

## Build

```sh
go build -o dbc .
```

Or install a tagged release with `go install github.com/rohanthewiz/dbc@latest`,
through Cats ([As a Cats plugin](#as-a-cats-plugin)), or from the archives on
the GitHub Releases page. `dbc version` (or `dbc --version`) prints the version.

### Tests

`go test ./...` runs the unit tests. Four opt-in suites need more than Go:

- **Live databases** (`db/live_*`): set `DBC_LIVE_PG_DSN` and/or
  `DBC_LIVE_MYSQL_DSN` to a throwaway Postgres or MySQL.
- **dbc web in a browser** (`web/e2e`, a module of its own so go-rod never
  enters dbc's dependencies): `cd web/e2e && DBC_E2E=1 go test -count=1 -v .`
  It builds dbc, serves `dbc web` from a temporary HOME on two SQLite files,
  and drives a headless Chrome through it: sign-in, a run, the Tables list,
  Show columns, copies, switching, Disconnect, Refresh, the connection form,
  the Postgres in Docker dialog (opened, never started), tabs across a
  reload, script tabs, and a pipeline built on the canvas by hand
  (dragged, wired, previewed, saved, run, stopped). A JavaScript error on
  the page fails it. `DBC_E2E_CHROME` names the browser,
  `DBC_E2E_HEADFUL=1` shows it, `DBC_E2E_SHOTS=dir` keeps the screenshots
  the pipeline step takes, and `DBC_LIVE_PG_DSN` adds the Postgres schema
  picker.
- **Postgres in Docker** (`pgdocker`): `DBC_LIVE_DOCKER=1 go test -run
  LiveDocker -v ./pgdocker`, with Docker running, starts a real container,
  connects through the connection it registers, restarts it, then removes
  the container and its volume. `DBC_LIVE_DOCKER_PG` picks the version
  (default: the newest). A `dbc-pg<version>` container that is already
  there makes it skip rather than touch it.
- **The TUI in a terminal** (`tui/e2e`, also a module of its own):
  `cd tui/e2e && DBC_TUI_E2E=1 go test -count=1 -v .` It builds dbc, runs
  the TUI in a 140×45 pseudo-terminal (and its layout at 100×30 and 80×24) on two SQLite files, and reads the
  screen through a VT emulator while it types and clicks: a run,
  completion, a table preview by double-click, a sort by header click, a
  connection switch and quitting.

### Releasing

Fast-forward the `release` branch to main and push it
(`git push origin main:release`). The Release workflow runs the tests, bumps
the patch number in `version/version.go` and `cats-plugin.toml`, tags
`v<x.y.z>`, and publishes linux/darwin archives. For a minor or major release,
edit both files by hand in the commit you push and the workflow uses that
number as-is. Merge `release` back into main afterwards.

## Configure connections

Copy `dbc.example.toml` to `./dbc.toml` (or `~/.config/dbc/config.toml`):

```toml
# scripts_dir      = "scripts"   # default ~/.config/dbc/scripts; relative = beside this file
# jobs_dir         = "jobs"      # pipelines_dir, jobs_dir, runs_dir, plugins_dir likewise (see Jobs)
# files_dir        = "data"      # pipelines' and scripts' relative file paths; default ~ (see Pipelines)
# runs_keep        = 200         # run records kept per job and per pipeline
max_rows           = 1000   # rows fetched from the server
max_result_sets    = 51     # result sets kept from one statement (a CALL's SELECTs)
max_display_rows   = 2000   # rows the results table draws (0 = all)
result_tabs        = 10     # result tabs per connection, per query tab (1–50; see Result tabs)
conn_idle_timeout  = "1h"   # close pooled connections idle this long ("0" = never)
connect_timeout    = "5s"   # give up opening a connection after this ("0" = no limit; Ctrl+K cancels)
catalog_timeout    = "1m"   # give up reading the sidebar's table list after this ("0" = no limit)
introspect         = "full" # how much of a database is read unasked: full | names | off (see below)
default_connection = "local-pg"

[[connection]]
name   = "local-pg"
driver = "postgres"          # postgres | mysql | sqlite | bytdb
dsn    = "postgres://postgres:${PGPASS}@localhost:5432/mydb?sslmode=disable"
```

Two of the four drivers are embedded — there is no server to start, and the
DSN is just a file:

```toml
[[connection]]
name   = "scratch"
driver = "sqlite"
dsn    = "file:scratch.db"

[[connection]]
name   = "notes"
driver = "bytdb"
dsn    = "notes.bytdb"       # created on first open
```

[bytdb](https://github.com/rohanthewiz/bytdb) is an embedded relational store
over an ordered key-value engine, with a Postgres-flavored dialect (`$1`
placeholders, `pg_catalog` introspection) and serializable transactions. dbc
opens it in-process, so `Ctrl+T`, cancellation, exports, and scripts work
against it exactly as they do against the other three. Unlike SQLite it has no
in-memory mode, so the DSN is always a real path.

Env vars in DSNs are expanded, so secrets can stay out of the file. A DSN
referencing an unset var warns by name at startup (a typo'd `${PGPASS}` will
not silently become an empty password). A `$` that is part of the text — a
password such as `S3cr$t9` — is written `$$` (`S3cr$$t9`): a lone `$` before
a name is a reference, so `$t9` would be looked up, and the unset-variable
warning says so. `$$` works wherever `${VAR}` does: DSNs, the `tls_*` paths,
`scripts_dir` and the other paths. Duplicate connection names and a
`default_connection` that names no connection are rejected at load.

A key dbc does not know is reported rather than skipped. At the top level it
is a warning naming the key, and the nearest real one (`max_row = 50000` is
ignored — did you mean `max_rows`?). Inside a `[[connection]]` it fails the
load, naming the connection and the key: a misspelled setting there could be
the one that was meant to protect the connection (`ssl = "verify-full"` or
`tls_mode = …` in place of `tls` would connect unverified), so dbc does not
connect without it. The same holds in `connections.toml`, where such an entry
is skipped with a warning, and the file is not rewritten until it is fixed.

A password that has to sit in the file can be kept there encrypted instead.
`dbc encrypt` asks for the DSN (it is not shown as you type, and never goes
on the command line, so it stays out of your shell's history), or reads it
from stdin, and prints it encrypted:

```sh
$ dbc encrypt
DSN (not shown): ********
enc:v1:Wz3iJ+UYZYhVelPJtHFTSW9cMFf2…
$ pbpaste | dbc encrypt | pbcopy      # or from the clipboard and back
```

Paste the line in as the connection's `dsn = "enc:v1:…"`; dbc decrypts it
when it loads the config, then expands any `${VAR}` in it as usual. The key is
`~/.config/dbc/connections.key`, the one that already encrypts
[saved connections](#the-browser-workbench-dbc-web) (made by the first of the
two to need it), so a `dbc.toml` checked into a project holds no key — and
opens only on machines that have that key. A missing key or one that does not
match fails the load, naming the connection, rather than dialing the envelope.
The ad-hoc `--dsn` takes an envelope too, so a script or a cron line can carry
one in place of the password (`dbc --driver postgres --dsn 'enc:v1:…' …`); it
is used as sealed, with no `${VAR}` expansion, as a `--dsn` always is.

### Marking a connection

`label` and `color` mark a connection, so that production does not look
like a scratch database. Both are optional, and both are in the connection
forms too.

```toml
[[connection]]
name   = "ProdDr"
driver = "postgres"
dsn    = "postgres://app:${PGPASS}@proddr.example.com/app"
label  = "prod"              # a word or two, at most 16 characters
color  = "red"               # red | yellow | green | teal | blue | purple
```

The colour is on the connection's row, on its tabs, on its name (the header
in `dbc web`, the status bar in the TUI) and on a line over the editor while
the tab is on it. The label is written out beside it, so nothing rests on
colour alone; `dbc conns` lists it as well, and says which are read-only. A connection's
[tab group](#tab-groups) takes its colour, and no other group is drawn in a
colour a connection uses. The server's other databases (`ProdDr/analytics`)
are marked as it is.

### Read-only connections

`read_only = true` on a connection (the **Read-only** box in the connection
forms) refuses every write on it, in the editor, headless, in scripts,
pipelines and jobs, in a `dbc copy` into it and in `dbc migrate up` and
`down`. `migrate status`, `version` and `pending` still work.

```toml
[[connection]]
name      = "ProdDr"
driver    = "postgres"
dsn       = "postgres://app:${PGPASS}@proddr.example.com/app"
read_only = true
```

Two checks stand behind it:

- **The engine.** On Postgres, MySQL and SQLite dbc opens every session
  read-only (`default_transaction_read_only`, `SET SESSION TRANSACTION READ
  ONLY`, `query_only`), so a write hidden in a function or a procedure is
  refused too. bytdb has no such setting, so dbc checks each statement
  itself, and refuses the ones it cannot read, such as `EXECUTE`.
- **dbc.** It looks at the statement before sending it, so the message is
  plain (*ProdDr is read-only (read_only = true), so dbc did not run
  DELETE*), and it refuses statements that would switch the engine's setting
  off. A refusal leaves an open transaction as it was.

It guards against accidents. It is not a permission: a Go script that takes
the raw handle (`s.DB`) can still switch the engine's setting off, and a
function that acts outside the tables (`pg_terminate_backend`, say) still
runs. For a hard limit, connect as a user with no right to write.

The connection's row says `ro`, and the header or the status bar says
**read-only**. A read-only SQLite or bytdb file must exist: dbc does not
create one. Behind a PgBouncer that drops
`default_transaction_read_only`, the connection fails to open rather than
being read-only in name alone. Changing the setting reconnects, so switch
the connection's tabs away first. The server's other databases
(`ProdDr/analytics`) are read-only as it is.

### Asking before a risky statement

Some statements cannot be taken back. Run from the editor, these ask once
before anything is sent, naming the connection and the statement:

- an `UPDATE` or a `DELETE` with no `WHERE` of its own, in a `WITH` too;
- `DROP …`, `TRUNCATE`, and an `ALTER TABLE` that drops a column or a
  partition;
- `EXPLAIN ANALYZE` of any of these typed in the editor, since that runs it.

**Cancel** has the focus, so Enter pressed twice runs nothing. Running
several statements asks once for all of them and lists the ones to look at.
This is on for every connection. `confirm_writes` sets it for one, in its
`[[connection]]` or with **Ask before** in the connection forms:

```toml
confirm_writes = "all"       # risky (the default) | all | off
```

`all` asks before anything that may change the database. Scripts,
pipelines, jobs and headless runs never ask, wherever they are started
from: use [`read_only`](#read-only-connections) to hold those back.

### Values for a statement

A statement with a parameter in it, `:name` or `$1` (and on MySQL and SQLite
`?`), asks for the value before it runs or is explained:

```sql
SELECT * FROM orders WHERE customer_id = :customer AND placed >= :since
```

A form has a box for each, holding the value given last time, so running it
again is one more Enter. A name used twice is asked for once, and running
several statements asks for all of their names in one go; a `$1` is each
statement's own.

| Typed | Is |
| --- | --- |
| `5`, `1.5`, `true` | a number, a boolean |
| `NULL` | null |
| `2026-03-04`, `O'Brien` | text (which a date column reads as a date) |
| `'5'`, `'NULL'`, `''` | that text, and the empty one |

The values are bound by the driver, never pasted into the SQL, so a quote in
one is only a quote. The SQL in the history and on the result's tab keeps its
`:name`; the log says what it was given, and so does the tab (its card in the
browser, its menu in the terminal). A rerun, **Get more** and an export of
every row use the tab's values without asking.

The last values are kept beside the [console](#consoles-and-multi-statement-buffers) they were given in, as
`<console>.values.json`, readable by you alone; outside of a console, until dbc
is closed. A `::type` cast, an array's slice (`a[1:n]`), a string, a comment and
the body of a function are not parameters. Scripts, pipelines, jobs and headless
runs have parameters of their own and never ask.

### Levels of introspection

`introspect` says how much of a database dbc reads without being asked: on
a connect, a refresh, the relist after DDL, and for
[completion](#completion). Set it at the top of the file as the default for
every connection, and in a `[[connection]]` (or the connection forms) for
one database; the connection's own wins.

```toml
introspect = "full"          # the default for every connection

[[connection]]
name       = "ProdDr"
driver     = "postgres"
dsn        = "postgres://reader:${PGPASS}@proddr.example.com/app"
introspect = "names"         # a big production catalog: no counting
```

| Level | The sidebar reads | Completion reads |
| --- | --- | --- |
| `full` (default) | the server's databases, the schemas **with their table counts**, the open schema's tables | every schema's tables and columns |
| `names` | the databases, the schema **names** (no counts, so no "all schemas"), the open schema's tables | the open schema's and the `search_path`'s |
| `off` | nothing, until you refresh; the refresh then reads as `names` does | nothing until that refresh (the dialect's keywords and functions only), then as `names` |

`full` is right for most databases: the reads are milliseconds, and the
sidebar and completion then know everything. `names` is for a Postgres
catalog too big to count. The schema counts are one pass over `pg_class`,
which on a production database with many partitions can hold millions of
rows, and takes seconds each time a tab connects. Its schema picker lists
names alone, and a schema's tables are read when you pick it. `off` is for
a connection you only run statements on: connecting reads nothing, the
Tables list says *not read*, and a refresh (`r` in the TUI's Connections
pane, **Refresh** in `dbc web`) lists the tables when you want them.

`names` differs from `full` only on Postgres. MySQL, SQLite and bytdb have
no schemas to count or to scope completion by, so there the two read the
same; `off` works on every engine. A connection opened on another of its
server's databases (`ProdDr/analytics`) reads at its connection's level.

**`full` adapts.** If the schema counts do not arrive within 5 seconds, dbc
lists the schemas by name that once, says so in the log, and reads that
connection as `names` for the next 15 minutes — every tab, every refresh.
After that the counts are tried again: a database that only had a slow
moment gets them back, and one that times out again is read as `names` for
another 15 minutes. So a catalog too big to count costs one wait per 15
minutes rather than one on every connect. A restart, or an edit of the
connection's name, driver, DSN or TLS, tries the counts at once;
`introspect = "names"` skips the wait altogether.

The level covers what dbc reads on its own. What you ask for by name is
read whatever the level: a schema you pick, a diagram, **Show columns**, the
query designer. The sidebar's row counts and routines are switches of their
own, off until turned on.

### TLS

Postgres and MySQL connections take TLS settings of their own, spelled the
same way for both engines:

```toml
[[connection]]
name     = "prod"
driver   = "postgres"           # or mysql
dsn      = "postgres://app:${PGPASS}@db.example.com:5432/app"
tls      = "verify-full"        # disable | prefer | require | verify-ca | verify-full
tls_ca   = "certs/ca.pem"       # CA to verify against (blank: the system's trusted CAs)
tls_cert = "~/certs/client.pem" # client certificate, if the server asks for one
tls_key  = "~/certs/client.key" # its private key (PEM)
tls_key_password = "${PGKEYPASS}" # only for an encrypted key: the env var holding its passphrase
```

The modes are libpq's `sslmode` names, and mean the same on both engines:

| `tls` | Encrypted | Server certificate checked |
| --- | --- | --- |
| `disable` | no | — |
| `prefer` | if the server offers TLS (else plaintext) | no |
| `require` | yes | no; with `tls_ca`, the chain (as `verify-ca`) |
| `verify-ca` | yes | signed by the CA; host name not checked |
| `verify-full` | yes | signed by the CA **and** issued for the host |

Only `verify-full` stops a man in the middle. Leave `tls` out and TLS is up to
the DSN, as before (`sslmode=…` for Postgres, `tls=…` for MySQL). Set, it wins
over the DSN: `tls = "verify-full"` beside a copied `?sslmode=disable` still
verifies. For MySQL this is the only way to name a CA file or a client
certificate: its DSN cannot. Paths may use `~` and `${VAR}`; a relative path
is relative to the config file. A misspelled mode, or a `tls_ca` with no
`tls`, is rejected at load rather than silently connecting without TLS. A
CA, certificate or key that cannot be read fails the connect and names the
file.

An encrypted client key needs `tls_key_password`, which is always an
environment variable reference (`"${PGKEYPASS}"` or `"$PGKEYPASS"`), never the
passphrase itself: a literal is rejected at load, so the passphrase stays out
of the config file, the saved-connections file and the browser. The variable
is read when the connection opens; unset, the connect fails and names it. Both
encodings OpenSSL writes are read, on both engines: legacy PEM encryption
(`Proc-Type: 4,ENCRYPTED`, from `openssl rsa -aes256 -traditional`) and
PKCS#8 (`ENCRYPTED PRIVATE KEY`, OpenSSL 3's default) with PBKDF2 and AES-CBC.
A key encrypted with scrypt or DES is refused with the `openssl pkcs8` command
that re-encrypts it.

The same settings are in `dbc web`'s connection form, and for a one-off
connection there are `--tls`, `--tls-ca`, `--tls-cert`, `--tls-key` and
`--tls-key-password '${VAR}'` (single-quoted, so the shell leaves it to dbc).

With **no config at all**, dbc starts on two built-in connections, one per
embedded engine, each seeded with the same `cats` table — so you can try
everything immediately, and compare the two engines on the same query:

| Connection | Engine | Storage |
| --- | --- | --- |
| `demo-bytdb` | bytdb | `demo.bytdb` in the OS cache dir (`~/Library/Caches/dbc`, `~/.cache/dbc`) — persists between runs |
| `demo-sqlite` | SQLite | in-memory, fresh every run |

`demo-bytdb` is the active one out of the box. `--demo sqlite` (or
`DBC_DEMO=sqlite`) makes `demo-sqlite` active instead; either way both are in the
connections list, so `Ctrl+L` — or `-c demo-sqlite` headless — switches between them.
The flag is ignored once a config file exists, since a config names its own
`default_connection`.

Until something has been run, the empty results pane offers **ways to start**:
run a sample query (on a demo connection), add a connection, start Postgres in
Docker, or, in `dbc web`, open the Learn SQL course. Click one; in the TUI,
`Tab` to the pane, `↑` `↓` and `Enter` work too. The sample is put in the
editor, after anything you have there, and run from it.

If the bytdb demo cannot be opened — another dbc already holds the file, or the
cache directory is not writable — it is dropped with a warning and dbc starts
on the SQLite demo rather than failing.

## The TUI

```sh
./dbc                 # mouse-first, with the AI assistant
```

```
 dbc  ▶ Run  ■ Stop  ◈ Explain  ⧉ Copy ▾  ⤓ Export  ⌕ History  ƒ Scripts  ▦ Tables  ✦ Ask  ● conn ▾
╭ Connections ╮╭ Query ─────────────────────────────╮╭ ✦ Copilot · model ▾ ─ ⟲ new ✕ ╮
│● local-pg   ││ 1  SELECT …                         ││ ❯ why is this slow?           │
╰─────────────╯╰─────────────────────────────────────╯│ …                             │
╭ Tables · 12 ╮╭ Results · 8 rows · 1.2ms ───────────╮│ ┌ sql ─── ⤓ insert  ⧉ copy ┐ │
│ cats        ││  │ id │ name     │ …                 ││ [✓] with: query, 10 rows      │
│ owners      │╰─────────────────────────────────────╯│ ask about the query…   ⏎ send │
╰─────────────╯╭ Log ───────────────────────────────╮╰───────────────────────────────╯
 ● conn │ 8 rows in 1.2ms                                ^R run  ^K stop  ^A ask  ^E export
```

A toolbar, a connections and tables sidebar, the SQL editor, the results
grid, a log, and — when you open it — the AI assistant. Everything has a
mouse gesture and every gesture has a key.

Under 100 columns there is no room for three side by side. The sidebar starts
folded (`Ctrl+B`, or the `›` on the left edge, brings it back), and the
assistant and the work column take turns: the one with the keyboard is on
screen, so `Ctrl+A` goes from one to the other, and running a statement brings
its results forward.

Row counts in the tables list are off until you ask for them: tick the
**rows** box in the Tables heading in `dbc web`, or press `#` in the
terminal's tables list (also on its right-click menu; the pane's title then
reads `Tables · 12 · rows`). Each count is an exact `count(*)` — never the
database's statistics estimate, which can be far off — so it reads every
table, and on a big schema it can take a while; the box's label pulses
until the numbers land. They show as `cats (8)` in `dbc web`, where hovering
says "cats with 8 rows", and a right-aligned `8` in the terminal. The switch
is per query tab, and unticking it cancels a counting still running.

The same list can show the schema's stored functions and procedures
instead of its tables, on Postgres and MySQL: click **Routines** beside
**Tables** in the heading in `dbc web`, or press `f` in the terminal's
Tables pane (the title then reads `Routines · 3`; `f` again goes back). The
list is the schema the tables are of — pick another schema and its
routines come with it — and each row shows its kind (`fn`, `proc`, `agg`,
`trigger`, `window`), with the arguments of overloads that share a name.
`Enter` or a double-click on one shows its DDL: the `CREATE` statement as
the server renders it (`pg_get_functiondef`, MySQL's `SHOW CREATE
FUNCTION|PROCEDURE`), colored as SQL, with **Copy** (`y`) and **Insert
into editor** (`i`, at the caret — nothing in the editor is replaced). On
Postgres an aggregate has no such rendering and says so. Like the row
counts, the switch is per query tab, and the routines are read only while
it is on; a `CREATE FUNCTION` run in dbc relists them, as a `CREATE TABLE`
does the tables.

On Postgres the whole list is counted in one statement (`query_to_xml` runs
a `count(*)` per table server-side); if that fails — a table you can see
but not `SELECT` from, say — each table is counted on its own, so only that
one goes without a number. MySQL, SQLite and bytdb count table by table. A
single count gives up after 30 seconds and the whole counting after two
minutes; what is not counted by then shows no number. Views are not
counted.

Counts load after the list, never holding it up, and are cached per
connection for two minutes. While they are on, a run that may have changed
rows (an `INSERT`, `DELETE`, `TRUNCATE`, DDL, a `COMMIT`, a script) recounts
the list straight away, past the cache; a `SELECT`, `SET` or `BEGIN` does
not. In `dbc web` every query tab on that connection with counts on, in any
window, is recounted, not just the one that ran it; writes made by other
clients show at the next connect. A write inside an open transaction shows
once it is committed, since the counts are read outside your session.

When a connection's tables span more than one schema, `dbc web` puts a
schema filter under the Tables heading, so a big catalog can be narrowed to
the one you are working in. Click it (or tab to it) for the list of schemas,
each with its table count; type to narrow the list — names starting with
what you typed come first — then `Enter` or a click picks one, and `Enter`
again moves to its tables. `Tab` does both at once: it picks the schema
typed to (or arrowed to) and moves on to its tables, so `sal` `Tab` `ord`
`Enter` previews `sales.orders`. `Esc` drops the typing; emptying the box and
picking "all schemas" (or its `×`) shows everything again. The heading then
reads `· 12 / 340`. The pick is remembered per connection, across reloads
and windows. The heading and the filter stay put while the tables scroll.

Under the pickers, a **table** box finds a table in the list: type part of
its name and the list narrows to the matches, the ones starting with it
first, with the first selected. `↑`/`↓` move the selection while you keep
typing, `Enter` previews the selected table, and `Esc` clears the find (a
second `Esc` leaves the box). Typing `schema.` matches qualified names.
`Tab` goes on to the selected row, where `c` and `e` work. Typing on a row
starts a new find with what you type, except for `c` and `e`, which are
that row's own keys; `/` goes back to the box.

A connection is ready as soon as it is open: the log says "connected" and
the editor runs on it, while the sidebar says `loading tables…` and reads
the catalog behind it. A big production catalog can take seconds to list,
and that is no longer time spent waiting to run a statement. `Ctrl+K` with
nothing running stops the read (the connection stays), and a refresh reads
it again.

On Postgres the sidebar is loaded a level at a time, so connecting to a big
server costs what the sidebar shows, not what the server holds:

- **db**: the server's databases (those you may `CONNECT` to; templates
  left out). Picking one switches the tab to it, using the same host,
  credentials and TLS. A Postgres connection is bound to one database, so
  this opens a connection named `<conn>/<database>` (e.g.
  `ProdDr/analytics`). It shows in the header, and tabs, history and the
  schema pick remember it like any connection. Moving off it closes its
  connection to the server once no tab is on it, so browsing a server's
  databases does not leave one open per database visited. Picked with
  `Tab`, the keyboard moves on to the schema box once it is connected.
- **schema**: the database's schemas with their table counts, empty ones
  included. A connect opens on the first schema on `search_path` if it has
  tables (else the first schema that does), or on the schema last picked
  for that connection. "all schemas" is offered while the database has at
  most 5,000 tables. On a connection whose
  [`introspect`](#levels-of-introspection) is `names`, or whose counts
  were too slow to read, the schemas are listed without counts and one at
  a time.
- **tables**: the picked schema's tables, read from `pg_catalog`. That
  includes ones your role holds no grant on (as psql's `\dt` does), which
  `information_schema.tables` would hide, making the schema look empty.
  Names are schema-qualified whenever the database has more than one
  schema, so a preview works off the `search_path`.

MySQL has the **db** level too: the server's databases you hold a privilege
in (all of them with `SHOW DATABASES`), less the server's own
`information_schema`, `mysql`, `performance_schema` and `sys` unless your
DSN opened one. Picking one opens `<conn>/<database>` in the same way,
TLS settings and all. A MySQL database is its one schema, so there is no
schema level: the picked database's tables are listed whole. A DSN that
names no database (`user:pw@tcp(host:3306)/`) lists no tables until you
pick one.

The terminal UI has the same two levels, as two rows at the top of its
Tables pane: `⛁ analytics ▾` and `◫ sales · 40 ▾` (on MySQL, the first
only). Click one, or press `d` or `s` in the Tables pane, for a list you
can type into to narrow; `Enter` or a click picks. The schema picked is
remembered per connection, across restarts too (in
`~/.config/dbc/schema-picks.json`).

The terminal's Tables pane finds a table as the web's table box does: press
`/` in it for a `⌕` line over the list, and type — the list narrows to the
names holding what you typed, in any case, and the title reads
`Tables · 3 of 40`. While you type, the pane's letter keys are text; `↑` `↓`
move through the matches, `Enter` previews the one under the cursor (or
shows a routine's DDL, with the routines listed) and leaves the filter in
place, and `Esc` clears it with the cursor kept on the table you found.
Back in the pane, `/` (or a click on the line) goes on typing and `Esc`
clears. A new catalog — another connection, database or schema — starts
with no filter.

The assistant matches table names in the loaded schema, and also
`schema.table` names in any other schema of the database. The ERD
button diagrams the picked schema. No table list is cut at `max_rows`, which applies only to results you ask
for (Ctrl+T included). SQLite and bytdb list their tables whole, as before,
with no database picker.

### Mouse

| Where | Gesture | Does |
| --- | --- | --- |
| anywhere | click | focuses that pane — the keyboard follows the mouse |
| toolbar | click | Run, Stop, Explain, Copy ▾, Export, History, Scripts, Tables, Assistant; where they do not all fit in words, **⋯ More** has the ones left out; `● conn ▾` switches connection. The status bar names the button under the mouse, and says why one is dim |
| connections | click | connects |
| connections | right-click (or the toolbar's `● conn ▾`) | **Disconnect** the active connection, **Refresh** it (read its databases, schemas and tables again, for what another client created or dropped — the session and any open transaction stay), then the list to connect to; on a row, **New query console on** it (a new query tab on that connection with a new, empty console; the tab you are in keeps its connection), **Edit…** and **Remove…** for a connection added in dbc (below), and **Stop container** on one Postgres in Docker made; **Dump database…** on a Postgres one ([below](#dumping-a-database)); **Add a connection…**; **Postgres in Docker…** ([below](#postgres-in-docker)) |
| tables | click `⛁ db ▾` / `◫ schema ▾` | *(Postgres; MySQL has `⛁ db` only)* pick another of the server's databases / another schema, from a list you can type into |
| tables | click / double-click / right-click | select / preview the first 100 rows / show columns, diagram it, diagram all tables, copy the ERD as Mermaid, insert name, copy name |
| tables | click its `▸` · `→` · `←` | open a table to its columns under it, with their types and keys (`PK`, `↗`) · fold it — see [Columns in the sidebar](#everything-else) |
| a column there | click · `Enter` | put its name in the editor at the caret, quoted where it must be; one after another makes a list (`id, name, placed`) |
| tables | `c` on the selected table | show its columns in full: its `information_schema.columns` rows (name, type, nullable, default, length) in the grid, ready to copy |
| tables | `#` | show or hide each table's row count (an exact `count(*)` per table; off by default) |
| tables | `e` on the selected table | diagram it and its neighbours (an ERD, below), saved as a PNG and opened |
| tables | `f` | *(Postgres, MySQL)* list the schema's functions and procedures in place of its tables, and back |
| routines | `Enter` / double-click / right-click | show its DDL (`y` copies it, `i` inserts it at the editor's caret) / the same / show DDL, insert name, copy name, show tables |
| editor | click, drag, double-, triple-click | caret, selection, word, line |
| editor | right-click | run, stop, copy, cut, paste, select all, undo, redo (dim when there is nothing to undo or redo), history, ask the assistant; go to definition, usages, rename; the consoles |
| editor | `Ctrl`+click | go to where the alias or CTE under the pointer is declared |
| results | click, drag, shift-click | cell, rectangular range, extend |
| results | row number click | selects the row |
| results | header click | sorts by that column (again: descending; again: result order). A result of more than 50,000 rows sorts in the background: the strip says `sorting by …` until the rows move. Copies and exports of a large result are also rendered in the background |
| results | header border drag / double-click | resizes the column / fits it to its content (past the 40-cell auto-size cap) |
| results | header right-click | hide that column (or the selected range's); hidden ones are listed there to show again |
| results | double-click | inspects the value in full (JSON is pretty-printed) |
| results | right-click | copy cell / row / range / whole result as **HTML table**, Markdown, CSV, TSV, JSON; sort; transpose; hide, fit, show columns; export; ask the assistant |
| results, transposed | name click · row-number click · border drag | sorts by that column · selects the row · widens every row (or, beside `column`, the names) — see [Transposed](#copying-results--including-into-teams) |
| any pane | wheel, shift+wheel | scrolls what is under the pointer, vertically / sideways |
| scrollbars | click, drag | jump, drag |
| pane borders | drag | resize the sidebar, the editor/results split, the log, the assistant — the sizes are kept for the next start |
| `‹` on Connections · `›` on the left edge | click | fold the sidebar away · bring it back (`Ctrl+B`) |
| assistant | `⤓ insert` on a code block | puts that SQL in the editor at the caret |
| results title | click `Results` / `◈ Plan` | switches the results pane between the grid and the plan |
| result tabs (the results pane's bottom border) | click · right-click | shows that result · rerun its query, copy its query, pin or unpin, share with the assistant, close, close the unpinned ones (see [Result tabs](#result-tabs-and-the-log-per-connection)) |
| ↻ after the result tab on screen | click | reruns its query into that tab, as `r` does (a statement that writes asks first) |
| log title | click `▾` · `⧉ copy` / `✕ clear` | folds the log to one line (a click on the line opens it) · copies the connection's log to the clipboard / empties it |
| plan | click / double-click / right-click | select a step (fold it) / step menu: copy, zoom the flame graph, ask the assistant |
| plan | `▸`/`▾` beside a step | folds or unfolds it |
| plan | chips | Tree · Flame · Insights, size by time / cost / rows, ▶ Analyze, ↗ Browser, ⧉ Copy |
| flame graph | click / double-click | select a step / zoom into it (click the breadcrumb to zoom out) |
| insights | `go to step` · `⧉ copy` · `⤓ insert` | show the step · copy the suggested SQL · put it at the end of the editor |

Mouse reporting takes the terminal's own text selection away, so every pane
that shows text has its own copy. To select raw terminal text anyway, hold
**Shift** (most terminals) or **⌥ Option** (iTerm2, Terminal.app) while
dragging.

### Keys

| Key | Action |
| --- | --- |
| `Ctrl+R` | Run the statement under the caret (or the selection); the gutter marks which. A `DELETE` or `UPDATE` with no `WHERE`, a `DROP` or a `TRUNCATE` [asks first](#asking-before-a-risky-statement) |
| `Ctrl+Shift+R` / `Alt+R` | Run every statement in the buffer, in order |
| `Ctrl+X` | Explain the statement under the caret (or the selected one) — the plan opens in the results pane |
| `Alt+X` / `Ctrl+Shift+X` | Explain **analyze**: run it and measure every step (a write is rolled back or not run — see below) |
| `Ctrl+K` | Stop the running query or script, a connect still dialing, the sidebar's catalog read — or the assistant's answer |
| `Alt+Shift+F` | Format the selection, or the whole buffer — and unwrap a query pasted from a log line (see [Formatting a query](#formatting-a-query)) |
| *name* `Tab` · `Alt+S` | *(editor)* Expand the snippet of that name · the snippets dialog: insert one (wrapping the selection), new, edit, delete (see [Live snippets](#live-snippets)) |
| `Ctrl+A` | Open the assistant / move between it and the editor (under 100 columns, the one with the keyboard is the one on screen) |
| `Ctrl+E` | Export the result (format picker; file, or clipboard) |
| `Ctrl+O` | The scripts browser: `Enter` runs, `e` edits in `$VISUAL`/`$EDITOR` (checked when the editor exits), `n` new from a template, `d` duplicate, `r` rename, `Del` trash, `/` filter; the built-in examples and the trash are listed too (its title names the directory) |
| `Ctrl+J` | The pipelines & jobs browser — the scripts browser's twin for pipelines and jobs: `Enter` runs (asking for a parameter with no default), `p` runs asking for every parameter, `e` edits the JSON in `$EDITOR`, `h` lists its runs (see [Pipelines and jobs in the TUI](#pipelines-and-jobs-in-the-tui)) |
| `Alt+J` | The runs: every pipeline and job run, live ones and the records of any process's; `Enter` opens one as a tree, `Ctrl+K` stops it |
| `Ctrl+P` | Query history of this database (`Tab`: every database) — filter, then `Enter` inserts (never runs) |
| `Alt+T` · `Alt+W` · `Alt+1`…`9` | A new query tab · close the tab · go to tab N (see [Query tabs](#query-tabs)) |
| `Alt+E` | Commit or roll back the open transaction (or click `transaction open` in the status bar) |
| `Alt+G` | Tab groups: add the tab to one, remove it, each group's menu (see [Query tabs](#query-tabs)) |
| `Alt+N` · `Alt+C` | A new console of the database · the database's next console (see [Consoles](#consoles-and-multi-statement-buffers)) |
| `F8` | After a failed run: the caret to where the statement went wrong (see [Where the error is](#everything-else)) |
| `F12` · `Shift+F12` · `F2` | *(editor)* On an alias, a CTE name or a column the query names: go to its declaration · mark and list its uses · rename it (see [Go to definition, usages and rename](#go-to-definition-usages-and-rename)) |
| `Ctrl+F` | Find in the focused pane — the editor, the results or the log: typing jumps to the first match from the cursor, `Enter` / `Shift+Enter` the next / previous (wrapping), `Esc` closes and leaves the cursor on the match. In the editor the match is selected, and `:42` goes to line 42 |
| `Ctrl+Space` | *(editor)* Suggestions at the caret — they also open by themselves after `.`, `::` and two letters of a word (see below) |
| `Ctrl+T` | List the tables and views on the active connection |
| `Ctrl+L` | Jump to the connections list |
| `Ctrl+B` | Fold the sidebar away / bring it back (also the `‹` on the Connections box and the `›` left on the edge). Under 100 columns it starts folded; each choice is kept for windows of that size |
| `Alt+M` | Fold the log to one line, its newest message / open it (also the `▾` on its title, and a click on the line). In a window under 30 rows it starts folded; each choice is kept for windows of that height. An error opens it until a run succeeds |
| `F1` · `?` | The palette (`?` outside the editor and the assistant's input): type what to do — `transp`, `commit`, `csv` — or the name of a table, a connection, a console or a script, and `Enter` does it. What cannot run now is dim and says why. With nothing typed it is the list of every key; typing also finds the keys whose description holds the text (`Esc` clears, then closes). The status bar's hints follow the focused pane |
| `x` | *(connections)* Disconnect without picking another connection. If the session has a transaction open, or settings or temp tables of its own, dbc asks first, because disconnecting loses them |
| `r` | *(connections)* Refresh the active connection: read its databases, schemas and tables again, on the schema the list shows now. The session, and any transaction open on it, stays; if the tables cannot be read, the old list stays up |
| `a` · `+` · `e` | *(connections)* Add a connection · a menu of **Add a connection…** and **Postgres in Docker…** · edit the one under the cursor (see [Adding connections](#adding-connections-in-the-terminal)) |
| `d` / `s` | *(tables, Postgres; `d` on MySQL too)* Pick a database / a schema |
| `c` · `e` · `D` | *(tables)* Show the table's columns · diagram it and its neighbours · show a view's DDL |
| `t` · `v` · `f` · `#` | *(tables)* Fold or show the Tables · Views · Routines sections · row counts |
| `Ctrl+G` | *(inside Cats)* Hand the statement to an agent in another pane |
| `y` / `Y` / `c` | *(results)* Copy the cell or range / the row / open the copy menu |
| `<` / `>` / `=` | *(results)* Narrow / widen the column / fit it to its content |
| `-` / `+` | *(results)* Hide the column (or the range's columns) / show every hidden column |
| `Enter` | *(results)* Inspect the value under the cursor |
| `t` | *(results)* Transpose: each row a column, each column a line — copies and exports follow; `t` again turns it upright |
| `p` | *(results)* Switch between the result grid and the plan |
| `{` / `}` | *(results, plan)* The previous / next result tab of the connection (see [Result tabs](#result-tabs-and-the-log-per-connection)) |
| `P` · `x` | *(results, plan)* Pin the result tab (a run then opens a new one) or unpin it · close it |
| `r` | *(results, plan)* Rerun the result tab's query into that same tab, pinned or not (a statement that writes asks first); or click its ↻ |
| `S` | *(results, plan)* Share the result tab with the assistant, or stop sharing it (needs `ai_rows` — see [Sharing a result](#ai-assistant)) |
| `1` · `2` · `3` · `v` · `m` | *(plan)* The tree · flame graph · insights · the next view · size by the next metric |
| `e` · `a` · `y` / `Y` · `b` · `c` | *(plan)* Explain again · analyze · copy as text / the engine's own output · open in the browser · the plan menu |
| `A` | *(plan)* Send the plan to the chat: it goes with every question until stopped from the plan menu, and a question about it is drafted (see [Sending a plan](#ai-assistant)) |
| `[` / `]` | *(results)* After a script that showed several results (`s.Show`): the previous / next one within its result tab — also a click on its number in "Result 1 · 2 · 3" on the results title |
| `z` | *(results)* Give the results pane the whole column / give it back (`Alt+M` does too, and shows the log) |
| `/` · `n` / `N` | *(results, log)* Find (as `Ctrl+F`) · the next / previous match of the last find. In the results, a cell's text, any case, row by row over the shown columns; in the log, a line's message, lit where it is |
| `f` | *(results)* Filter the rows in hand by a text; `Enter` keeps the filter, `Esc` clears it (see [Filter the rows in hand](#everything-else)) |
| `d` | *(results)* Go to the row that a foreign key's value (`↗`) points to, in a result tab of its own |
| `o` / `s` | *(results)* Sort by the cursor's column: ascending, descending, the result's order — a header click from the keyboard |
| `y` · `x` | *(log)* Copy the connection's log · clear it |
| `Tab` / `Shift+Tab` | Cycle focus through the panes |
| `Esc` | Close a dialog or menu |
| `Ctrl+C` | Stop what's running; quit when idle (a query running in another tab keeps it from quitting — `Ctrl+Q` quits anyway) |
| `Ctrl+Q` | Quit |

The editor is a code editor, not a text box: it keeps the indent on
`Enter`, highlights SQL (keywords, strings, numbers, comments, parameters —
from the same scanner that splits statements, so what looks like a string is
one), and undoes typing a word at a time (`Ctrl+Z`, redo `Alt+Z`; `Alt+A` selects all). Long lines
scroll sideways rather than wrap, so a click lands exactly where you point.

What a copy or a saved file came to is said in the status bar (`copied 3×4
cells`), as well as in the log.

In terminals that deliver the kitty keyboard protocol, `⌘E`, `⌘P`, and
`⌘G` are equivalents for export, history, and handing to an agent.

Nothing rests on colour alone: a warning in the log starts with `⚠` and an
error with `✗`, and on a terminal with fewer than 256 colours, or with
`NO_COLOR` set, the editor's selection and the grid's cursor and range are
drawn in reverse video rather than by their background.

#### Adding connections in the terminal

`a` in the Connections pane, or **Add a connection…** in its right-click
menu or in the menu `+` opens there (beside **Postgres in Docker…**), opens
the same form as `dbc web`'s **+** (see
[the browser workbench](#the-browser-workbench-dbc-web)): name, driver,
*Enter as* **Fields** (host, port, user, password, database and options —
or a file for SQLite and bytdb) or the whole **DSN**, TLS for Postgres and
MySQL, a [label and a colour](#marking-a-connection), the
[level of introspection](#levels-of-introspection) (the line
under the form says what the level under the cursor reads), and whether
the assistant may see result rows. On a short terminal the rows scroll with
the focus. `Tab`/`Shift+Tab` (or
`↑`/`↓`) move between the controls, `←`/`→` or `Space` change a choice,
and a click works everywhere. **Test connection** (`Ctrl+T`) dials, pings
and closes, and says how long it took or the driver's error, inside the
form; `Enter` saves, `Esc` cancels. A save adds the connection to
`~/.config/dbc/connections.toml` and connects to it.

Connections added this way — here or in `dbc web`; they share the file —
show a muted `✎` before their driver (`· tls` after it when TLS is on). `e`
on one, or **Edit…** in its right-click menu, opens the form filled in, the
password withheld as in the browser (leave it empty to keep it; the DSN as
text starts empty, meaning "keep the saved one"). **Remove…** asks first.
The connection dbc is on can't be renamed, given a new DSN, driver or TLS,
or removed — disconnect (`x`) or switch first — though whether the
assistant may see its rows, its level of introspection, its label and its
colour can change at any time (a new level shows at the next refresh). A rename takes the
connection's schema picks along. The config file's connections are changed
in the file: their Edit and Remove rows say so.

#### Postgres in Docker

**Postgres in Docker…** in the connections menu — the TUI's and
`dbc web`'s — starts a PostgreSQL server in a local container and adds the
connection to it, for a scratch database without installing anything but
Docker. Pick a version from the supported ones (PostgreSQL 18 back to 14;
each leaves the list at its [end of life](https://www.postgresql.org/support/versioning/)):
the TUI shows them as a menu, `dbc web` as a dropdown. Beside each is the
state of its container, if there is one (`running on :5518`, `stopped`).

A pick pulls `postgres:<version>` if Docker does not have it yet (about
150 MB; the log says so), runs it as the container `dbc-pg<version>`
(`dbc-pg18`) on `127.0.0.1` port `55<version>` (`5518`, or any free port
when that one is taken), with its data in the Docker volume
`dbc-pg<version>-data` and a generated password. Once the server accepts
connections, dbc adds `docker-pg<version>` to `connections.toml` (as the
image's `postgres` superuser on its `postgres` database) and connects to it.
Picking the same version again starts the container if it was stopped, and
reuses it and its connection as they are. If the container was removed and
made again, the connection is pointed at the new one. A config-file
connection that already has the name is left alone, and the new one is
`docker-pg18-2`.

**Stop container dbc-pg18** in the right-click menu of a connection made
this way stops its container (`docker stop`). It is refused while a query
tab is on the connection: disconnect first, as for **Remove…**. The data
stays, and picking the version again starts the container. dbc never
removes containers: `docker rm dbc-pg18` does, keeping the data in the
volume, which the next pick reattaches. `docker volume rm dbc-pg18-data` deletes the data.
A container named `dbc-pg18` that dbc did not create is refused, not used.
The `docker` CLI must be installed and running (Docker Desktop, colima,
Rancher Desktop…). dbc looks for it on `PATH`, then in the usual install
directories, so the macOS app finds it too.

#### Dumping a database

**Dump database…** in a Postgres connection's right-click menu — in the TUI
and in `dbc web` — dumps it with `pg_dump`, exactly as
[`dbc dump`](#dumps-headless-postgres) does, from a form:

```
╭─ Dump pg ───────────────────────────────────────────────────────── ✕ ╮
│ Format         plain   custom   directory   tar   split              │
│               one SQL file, for psql                                 │
│ To file       ~/Downloads/pg-20261009-1430.sql                       │
│ What           everything   schema only   data only                  │
│ Schemas       all — or patterns: public, sales*                      │
│ Tables        all — or patterns: orders, sales.*                     │
│ Skip tables   none                                                   │
│ Skip data of  none — tables kept without their rows                  │
│ Options       [ ] no owners   [ ] no grants   [ ] INSERTs, not COPY  │
│               [ ] CREATE DATABASE first   [ ] DROP before creating   │
│ More options  other pg_dump options, e.g. --no-comments              │
│  ⇩ Dump    Cancel                                                    │
╰──────────────────────────────────────────────────────────────────────╯
```

The file suggested is in Downloads (else your home directory), named for
the connection and the minute. Its suffix follows the format as you change
it, unless you have typed a name of your own. `~` is the home directory;
`dbc web` writes on the machine it runs on. **directory** and **split** take
a directory (new, or empty) and a **Jobs** count of tables dumped at once.
The archive formats hide the owner, create and drop boxes: those are
`pg_restore`'s choices when you restore. Patterns are `pg_dump`'s, separated
by commas or spaces.

**Dump** first checks the form, asks the server its version and finds a
`pg_dump` new enough (or the server's image in Docker, as for
[`dbc dump`](#dumps-headless-postgres)). Anything wrong is said in the form,
which stays open.
Then the dump runs in the background. Each step and each line `pg_dump`
writes go to the log, and the last line says where the dump went, its size,
and how to restore it. A dump that fails or is stopped leaves no partial
file behind. While one runs, the menu offers **Stop dump of X** instead (one
dump at a time). Quitting the TUI or stopping `dbc web` stops it too. To
point dbc at client tools it doesn't find itself, set `pg_bin` in the
config (or `$DBC_PG_BIN`).

In dbc web the dialog also has **⤓ Download**, for a dbc web that serves
another machine (`--listen`): a plain, custom or tar dump is written to a
temp file where dbc web runs, then saved by your browser, whatever its size,
and removed.

### Completion

The editor suggests what comes next from the connection's schema — its
tables, columns, types and foreign keys, and its stored functions and
procedures, read once per connection — and from the dialect's vocabulary:

| Where | Suggested |
| --- | --- |
| `FROM ▮` · `UPDATE ▮` · `INTO ▮` | tables and views (the browsed schema's first), schemas, the statement's CTEs; then set-returning functions (`SETOF`, `TABLE(…)`) |
| `JOIN ▮` | first the tables a foreign key links to the ones already named, as whole clauses: `customers c ON c.id = o.customer_id` |
| `ON ▮` | the foreign key's condition between the table just joined and the others |
| `o.▮` | the columns of the table or CTE alias `o` stands for (a `SELECT *` CTE included); `public.▮` lists a schema's tables, and its routines of the kind the context calls for |
| `SELECT ▮` · `WHERE ▮` · `= ▮` … | the columns of every table the statement names — written after the caret too, so `SELECT ▮ FROM orders` works — qualified when two share a name; then functions (built-in and the database's own) and keywords |
| `CALL ▮` | the database's procedures |
| `DROP FUNCTION ▮` · `ALTER PROCEDURE ▮` · `EXECUTE FUNCTION ▮` … | the functions, procedures or (for a trigger) trigger functions, by name |
| `INSERT INTO t (▮` | `t`'s columns |
| `::▮` · `CAST(x AS ▮` | type names |
| after a finished phrase | the clauses that can follow it: `WHERE`, `GROUP BY`, `ILIKE`, `ON CONFLICT` … |
| a word anywhere | also your [snippets](#live-snippets) whose names begin with it, a few rows down; picking one expands it |

Each column shows its type and keys, and each table its DDL. Postgres gets
its keywords and its everyday functions with their signatures — aggregates,
window, string, regex, date/time, JSON/JSONB, array, full-text search and
admin (`pg_size_pretty`, `pg_terminate_backend` …). bytdb gets Postgres's
keywords but only the functions and casts it implements (a test runs every
one against bytdb), so nothing it would answer with "unknown function" is
suggested. MySQL and SQLite get their own. Names are quoted where the engine needs it
(`"Orders"`, `` `order` ``), and keywords follow the case you type in.
A table goes in bare when its bare name finds it on the connection's
Postgres `search_path` (read with the schema), and schema-qualified
otherwise: with `search_path = app, public`, `app.users` goes in as
`users`, and a `public.users` it shadows as `public.users`. That is the
path a new connection gets from the role and database, not a
`SET search_path` run in your session.

Stored functions and procedures come from `pg_proc` on Postgres and
`information_schema.routines` on MySQL (SQLite and bytdb have none to
list). A function goes in as a call with the caret between its
parentheses, qualified by the same `search_path` rule as a table, and its
overloads are one suggestion whose detail lists every signature. What no
statement calls is left out: the built-ins of `pg_catalog` (the
vocabulary has those), and an extension's type I/O and index-support
functions (those taking `internal` or `cstring`). Trigger functions are
offered only after `EXECUTE FUNCTION`, procedures only after `CALL` (and
`PROCEDURE`/`ROUTINE`).

In the terminal the list opens by itself after `.` or `::` and on the second
letter of a word, and follows your typing; `Ctrl+Space` asks anywhere. `↑`/`↓`
choose, `Tab` picks, `Enter` picks only when that changes the text (at the
end of a word already typed in full it is a new line), `Esc` closes. In dbc
web it is Monaco's suggest list, fed by the same rules. Running DDL
(`CREATE`, `ALTER`, `DROP` …) or a script makes the next suggestion read the
schema again. In dbc web a slow schema read doesn't hold up the editor or
the rest of the page. Until the read is done, the list offers the dialect's
keywords and functions, and tables and columns join the list as you keep
typing once it has finished.

How much of the schema is read follows the connection's
[`introspect`](#levels-of-introspection). At `full` it is every schema; a
Postgres catalog too big for that (some catalog query past 250,000 rows) is
read scoped instead, to the browsed schema and the `search_path`'s. At
`names` it is scoped from the start, and tables of other schemas are
suggested once you browse to them. At `off` nothing is read until you
refresh the sidebar, and the suggestions until then are the dialect's own.

### Go to definition, usages and rename

On a table's alias, a CTE's name, or a column the statement names itself,
`F12` (or `Ctrl`/`⌘`+click) goes to where it is declared, `Shift+F12` lists every use, and `F2` renames it. All
three are also in the editor's right-click menu, in the terminal as in
`dbc web`.

In the terminal, `F12` (or `Ctrl`+click) selects the declaration.
`Shift+F12` marks every use in the statement (underlined), names their
lines in the log, and opens a references list under the editor — one row
per use, its line number and text with the use underlined. `↑`/`↓` (or
`Shift+F12` again, wrapping round) step through it while the editor above
shows each use; `Enter` or a click puts the caret there and `Esc` goes back
to where you were. Pressed again on the same name the list reopens on the
next use. The marks outlive the list: `Esc` in the editor or any edit
clears them. `F2` opens
a prompt holding the current name: type the new one and `Enter` renames
every use as one edit, which one `Ctrl+Z` undoes. A refused rename keeps the
prompt open and says why under the field. They work within the
statement under the caret, and as SQL scopes names: a subquery that
aliases a table `o` keeps its own `o` when you rename the outer one, and a
correlated `o.id` inside it still follows the outer one. The new name is
quoted where the engine needs it (`"Ord"` on Postgres, `` `order` `` on
MySQL). A rename is refused if the name is already taken in the same query.

It works by scanning the text, not by parsing SQL, the same way
completion does. A table referenced without an alias is found (`orders.id`
goes to `FROM orders`) but not renamed: renaming the text would not rename
the table, only stop the query from finding it.

Columns are resolved when the statement itself names them:

- a CTE's or a derived table's output columns: in
  `WITH t AS (SELECT count(*) AS n FROM orders) SELECT t.n FROM t`, `t.n`
  goes to `AS n`, and renaming either renames both. A column list
  (`WITH t(n) AS …`, `(…) AS d(n)`) declares them instead. A column passed
  on by another CTE (`SELECT n FROM t`, `SELECT * FROM t`) is the same
  column, so a rename follows it through;
- a select-list alias used in `ORDER BY` (`count(*) AS n … ORDER BY n`).

A bare `n` (no `t.`) is resolved only where nothing else could own it:
every table in that part of the query must be a CTE or a subquery whose
columns are known, since one catalog table in scope could have an `n` too.
Catalog columns are not resolved: that needs the schema. A CTE column that
is just a table's column (`WITH t AS (SELECT o.id FROM orders o)`) is
found from `t.id` but not renamed, as a table is not; alias it
(`o.id AS order_id`) and rename that. A column rename is refused if it
would change what any other name in the statement refers to. An alias used bare, without a column (`SELECT o FROM orders o`,
MySQL's `DELETE o FROM …`), is left alone.

### Formatting a query

`Alt+Shift+F` (right-click → **Format SQL**) lays out the selection, or
the whole buffer when nothing is selected. dbc web does the same with
`Shift+Alt+F`, and so does Monaco's own Format Document. It is one undo step.

```sql
UPDATE t
SET service_account = (string_to_array(name, '_'))[1];

WITH tmp AS (
  SELECT g.*, ga.location_id AS locationid
  FROM stg_dim_group g
  JOIN (
    SELECT DISTINCT group_location_id, location_id
    FROM location_group_allocation alloc
    JOIN dim_location l ON alloc.location = l.location
  ) ga ON (g.group_location_id = ga.group_location_id)
)
UPDATE stg_dim_group s
SET location_id = tmp.locationid
FROM tmp
WHERE tmp.group_location_id = s.group_location_id;
```

- Each clause starts a line (`SELECT`, `FROM`, each `JOIN`, `WHERE`,
  `GROUP BY` …), and a blank line separates statements.
- A clause stays on one line if it fits in 80 columns. Otherwise a list
  (`SELECT`, `SET`, `GROUP BY`, `VALUES` …) breaks to one item per line, a
  condition to one `AND` / `OR` per line, and a long `CASE` to one `WHEN`
  per line.
- A subquery or a CTE body becomes an indented block, with its `)` back
  at the left. A two-clause subquery that fits stays inline:
  `IN (SELECT id FROM u)`. A `CREATE TABLE`'s columns go one per line.
- Keywords are upper-cased. Identifiers, strings, quoted names and
  comments are written as they were. Nothing is reordered or dropped.
  To keep lower-case SQL lower-case, set `format_keywords = "keep"` in
  the config (each keyword stays as you typed it), or `"lower"` to
  lower-case them all. The default is `"upper"`. It applies to the TUI
  and dbc web alike.

**A query copied from a log.** Formatting first takes off what a program
wraps around a query on its way into a log:

- a label in front, such as `SQL query after template replacement:` or
  `executing:`;
- the quotes of a string literal, as in `"…"` or a JSON field;
- escaped `\n` newlines (a `\n` inside a SQL string is left alone).

So a line like this formats in one step into the query above:

```text
"SQL query after template replacement:\nupdate t set service_account=  (string_to_array(name ,'_'))[1];\n\nwith tmp as\n (\n  select g.*, …"
```

### Live snippets

A snippet is a saved piece of SQL (or, for [script tabs](#script-tabs-in-dbc-web), Go) with
fields to fill in. Type its name and press `Tab` to insert it. Or press `Alt+S` (right-click → **Insert
snippet…**) to pick one from a list, which is also where you add, edit
and delete them. The same snippets work in the TUI and in dbc web.

```text
cnt⇥        →   SELECT column, count(*) AS n
                FROM ▒table▒                 ← the first field, selected
                GROUP BY column
                ORDER BY n DESC
```

Type over the selected field, then press `Tab` for the next one
(`Shift+Tab` goes back). A field used twice, like `column` above, is
filled in both places as you type. `Tab` after the last field puts the
caret at the end, and `Esc` stops early. While you are filling fields,
the TUI underlines the fields still to come.

**Writing a body.** Everything is literal text except these:

| In the body | Means |
|---|---|
| `$VAR1$`, `$VAR2$`, … | A field. `Tab` visits fields by number, not by position, and a number used twice is one field that appears twice |
| `$VAR1:id$` | A field with default text, inserted already selected: type to replace it, or `Tab` to keep it |
| `$SELECTION$` | The text that was selected when the snippet was picked |
| `$END$` | Where the caret goes after the last field (otherwise, the end of the snippet) |
| `$$` | A literal `$`. Any other `$` is already literal, so `$1` parameters need no escaping, but a `$$` dollar quote must be written `$$$$` |

The snippet's lines after the first take the indentation of the line it
is inserted on.

**Wrapping a selection.** Select some SQL, press `Alt+S` (the menu row
reads **Surround with snippet…**), and pick a snippet that uses
`$SELECTION$`; the list marks those with `⇲`. A selection of several lines
keeps its own relative indentation under the field. Typing a name and
pressing `Tab` never wraps anything, because typing replaces the
selection.

**Starter snippets.** A new store comes with five SQL snippets and four
Go ones, which you can edit or delete like your own. Deleted starters are
not brought back. (A store made before Go snippets existed gets the Go
starters once, the first time a newer dbc opens it, skipping any name you
already use.)

- `sel`: a `SELECT … FROM … WHERE … LIMIT`
- `cnt`: rows per value
- `cte`: wrap the selection in a CTE
- `countof`: count the rows the selection returns
- `upd`: an `UPDATE` inside `BEGIN`, ending on a reminder to `COMMIT` or `ROLLBACK`
- Go: `iferr` (`if err != nil { return err }`), `qry` (`s.Query` and a loop
  printing each row), `exec` (`s.Exec` and the count it changed), `each`
  (the selection in a loop over `s.Conns()`)

**SQL and Go.** Each snippet has a language, chosen in its form (in the
TUI, `^L` switches it). A SQL snippet expands in the TUI's editor and in
dbc web's query tabs, a Go snippet only in dbc web's script tabs, so `sel`
typed in a script, or `iferr` typed in a query, is just a word. The
dialog lists every snippet, the current editor's language first; the
others are dimmed, tagged with their language, and are not inserted when
picked. Names are unique across both languages, so `sel` can't be both.
Pipeline and job tabs expand no snippets.

**Where they are kept.** In `~/.config/dbc/snippets.bytdb`, shared by
every dbc on the machine, so a snippet saved in dbc web expands in the
TUI and the other way round. A name is letters, digits and `_`, since it
is typed as one word. A body that doesn't parse (an unclosed `$VAR1`, two
`$END$`s) is refused when you save, with the reason.

`Tab` claims the key only when the word just before the caret (with no
`.` in front of it) is a snippet's name. Otherwise `Tab` does what it
always did: it moves the focus in the TUI and indents in dbc web. When
the word is a snippet's name, expanding wins over picking a suggestion
from the completion list. While you are filling a field, the list's
`Tab` still picks, and the next `Tab` moves on.

**In the completion list.** If you don't remember a name, start typing
it: the completion list shows the snippets of the editor's language whose
names begin with the word, marked `§` in the TUI and with the snippet icon in dbc web, and
picking one expands it just as `Tab` on the full name does. The snippets
sit a few rows down, after the first SQL suggestions, so `up` then `Tab`
still picks `UPDATE` rather than the `upd` snippet.

### Explaining a query

`Ctrl+X` (or `◈ Explain`) asks the database how it will run the statement
under the caret. The plan opens in a **◈ Plan** tab beside the results; the
rows from the last run stay one click (or `p`) away.

```
╭─ Results · 5 rows │ ◈ Plan · 26.8 ms · ▲1 ─────────────────────────────────────────╮
│ ◈ postgres · analyzed · execution 26.8 ms · planning 0.4 ms   was 131 ms → 26.8 ms ▼80% │
│  Tree   Flame   Insights ▲1   size by  time  cost  rows       ▶ Analyze  ↗ Browser  ⧉ Copy │
│ step                                   rows   self time    % share  │ ⋈ Hash Join       │
│ ▾ ⇅ Sort  (sum(o.total)) DESC        5 rows       16 µs   0% ▏      │ time  9.9 ms total │
│ └▾ Σ HashAggregate  u.city           5 rows      5.6 ms  21% ██▏    │ rows  36,650 · est │
│    └▾ ⋈ Hash Join  (o.user_id…  36,650 rows      9.9 ms  37% ███▊   │ Hash Cond  (o.use… │
│       ├─ ▤ Seq Scan · orders o ▲ 50,000 rows     6.4 ms  24% ██▍    │ ▲ Full scan of …   │
```

- **Tree** — every step with its rows, its *own* time (or cost) and share, a
  heat bar from green to red, and a marker on each step with a finding. The
  panel beside it shows everything the engine said about the selected step:
  time total and self, loops, rows actual against estimated, rows a filter
  threw away, buffers, spills, and every property in the engine's own words.
- **Flame** — an icicle graph: each step's width is its subtree's share, so a
  wide block with nothing under it is the step to look at. Double-click zooms
  in.
- **Insights** — findings in plain words, each with the step it is about, why
  it costs, what to try, and — where there is one — the statement that does it
  (`CREATE INDEX idx_orders_user_id ON orders (user_id);`), with `⧉ copy` and
  `⤓ insert`. Nothing is run for you. The rules look for a full scan that keeps
  a sliver of the table, a scan repeated inside a loop or a correlated
  subquery, an index that fetches rows only to discard them, a planner
  estimate off by ×10 or more (named where it starts, not everywhere it
  cascades), a sort or hash that spilled to disk, a temporary index built on
  every run, and where most of the time goes. Small tables stay quiet.

Explain the statement again after adding an index and the headline compares
the two runs: `was 131 ms → 26.8 ms ▼80%`.

`Alt+X` explains **analyze**: the statement is run and every step measured.
What that means depends on the engine, and on whether the statement writes:

| Engine | Plan | Analyze a read | Analyze a write |
| --- | --- | --- | --- |
| Postgres | `EXPLAIN (FORMAT JSON)`; a `$1` statement is planned for the [values given](#values-for-a-statement), and headless, where there are none, gets a generic plan (16+) | per-step time, rows, loops, buffers — inside the same rolled-back transaction, as a query can write through a function it calls | inside a transaction dbc **rolls back** — or a savepoint, if you have one open, so your own work survives |
| MySQL | `EXPLAIN FORMAT=TREE`, else the classic table (MariaDB) | `EXPLAIN ANALYZE` (8.0.18+) | not run — the estimate, with a note |
| SQLite | `EXPLAIN QUERY PLAN`, plus each table's size | the whole statement, timed | not run — the estimate, with a note |
| bytdb | `EXPLAIN` | the whole statement, timed | not run — the estimate, with a note |

A query that takes a lock, sets a variable or makes a table counts as a write
here: MySQL's `SELECT GET_LOCK(…)` is not analyzed, so the lock is not taken
behind your back. On Postgres a session advisory lock outlives the rollback,
so analyzing `SELECT pg_advisory_lock(…)` takes it, as running it would.

The explain runs on the editor's pinned session, so your `SET`s, temp tables
and open transaction shape the plan just as they would the next `Ctrl+R`.
Engines that report no costs (SQLite, bytdb) are sized by a labeled heuristic,
never by invented numbers.

Already typed `EXPLAIN ANALYZE SELECT …`? `Ctrl+X` unwraps it (keeping the
ANALYZE), and running an EXPLAIN with `Ctrl+R` opens its output in the Plan
tab too, with the raw rows still in Results.

`y` copies the plan as text, `Y` the engine's own output. The assistant, asked
about an explained statement, gets its plan and findings too — and **✦ Chat**
on the plan (or `A`) sends the plan to the chat whatever the caret is on: see
[Sending a plan](#ai-assistant).

#### The plan in your browser

Every plan can also be opened as an **interactive web page** — a bigger canvas
than a terminal pane, and a file you can send to someone.

**Opening it**

| From | How |
| --- | --- |
| the TUI | `↗ Browser` in the Plan tab, `b`, or right-click ▸ **Open in browser (interactive)** |
| the shell | `dbc explain --open "SELECT …"` — explain and open in one step |
| the shell, to keep | `dbc explain -t html -o plan.html "SELECT …"` — write the page, open it yourself |

The TUI and `--open` save the page as `plan-<connection>-<date-time>.html`
in a `dbc-plans` folder in the system temp directory, and the log (or, for
`--open`, the terminal) says exactly where. The file is readable only by
you, since a plan quotes your SQL.

**Sharing it where a page won't go.** A plan is also a PDF, a picture, or a
Mermaid chart: the same graph, cards and heat colors, with the statement
above and the findings below, drawn by dbc itself (no browser needed, so it
works from the shell and on CI too).

| Form | For | From |
| --- | --- | --- |
| PDF | a document, an email, a printer | web: ⧉ Copy / save ▸ PDF · TUI: right-click ▸ **Save as PDF** · shell: `-t pdf -o plan.pdf` |
| JPEG / PNG | a chat, a ticket, a slide | web: ⧉ Copy / save ▸ JPEG / PNG · TUI: right-click ▸ **Save as JPEG** / **Save as PNG** · shell: `-t jpeg` / `-t png` |
| Mermaid | a pull request or wiki (GitHub, GitLab and Notion draw ` ```mermaid ` blocks) | web: `m` or ⧉ Copy / save ▸ Copy as Mermaid · TUI: right-click ▸ **Copy as Mermaid chart** or **Save as Mermaid chart (.mmd)** · shell: `-t mermaid` |

The web's files are drawn as the view is showing them: sized by its metric,
in its light or dark, with the before/after comparison when there is one.
The shell's and the TUI's use dbc's dark palette, like the page — or light,
for a PDF headed to a printer: `plan_theme = "light"` in the config sets it
for both, and `dbc explain --theme light|dark` for one run. The PDF is a
picture on a page sized to fit the plan, so its text is not selectable; `y`
copies the plan as text.

**What you see**

- **Header** — the engine, how the plan was obtained (estimated or analyzed),
  execution and planning time, the EXPLAIN dbc sent, any notes (a rolled-back
  write, JIT time), and your statement, collapsible, with SQL highlighting.
- **Graph** (the default tab) — one card per step, laid out as a tree from
  the final result at the top to the table reads at the bottom. Each card
  shows the step, the table and index, its key condition, its rows, a
  `×N↑`/`×N↓` badge where the estimate was off, and its own time (or cost)
  with a share bar. Card color runs from green to red with that share, so the
  expensive step is the one that stands out. Edges get thicker with the rows
  flowing through them and are labeled with the join side (Outer/Inner) or
  subplan. A step with a finding carries a severity mark; a step that never
  ran is dashed.
- **Flame** — the same plan as an icicle: each block's width is its share of
  the total including everything under it, so a wide block with nothing below
  it is where the time goes.
- **Side panel** — everything about the selected step: time total and self,
  loops, rows actual against estimated, rows thrown away by a filter, cost,
  buffers, spills, every property in the engine's own words, and the findings
  about it.
- **Insights** — the same findings as the TUI, most serious first, each with
  its fix and, where there is one, the SQL with a **Copy** button. Click a
  finding to jump to its step.

The page opens on the step behind the most serious finding.

**Using it**

| Action | Does |
| --- | --- |
| click a card | select it and show it in the side panel |
| double-click a card, or its chevron | fold / unfold the steps under it |
| hover a card | highlight its path up to the result |
| drag the background | pan |
| mouse wheel | zoom toward the pointer (− / + / **Fit** buttons do the same) |
| **Time · Cost · Rows · Shape ≈** | choose what colors, bars and flame widths measure |
| click a flame block | select it and, if it has steps under it, zoom into it; click the top block again, or a step in the breadcrumb above, to zoom back out |
| ◐ (top right) | switch between dark and light |

| Key | Does |
| --- | --- |
| `↑` / `↓` | parent / first child |
| `←` / `→` | previous / next sibling |
| `Enter` | fold / unfold the selected step |
| `1`–`4` | size by time, cost, rows, shape (as available) |
| `f` | fit the graph to the window |
| `g` | back to the graph tab |
| `Esc` | zoom the flame graph back out |

**Good to know**

- The page is one self-contained file: no server, no internet, nothing loaded
  from anywhere. Attach it to a ticket or a chat and it opens the same for
  whoever receives it.
- `Shape ≈` appears for SQLite and bytdb, which report no costs or timings;
  it sizes steps by a labeled rough estimate, not measured numbers.
- A very large plan (over 120 steps) opens folded below the fifth level, so
  the first view is a map; unfold what interests you.
- Add `#flame` to the file's URL to open straight on the flame view.
- It looks like dbc wherever it is opened, whatever your terminal's theme.

### Entity-relationship diagrams

dbc draws a connection's schema as an ERD: a box per table with its columns,
types and key badges (`PK`, `FK`, `UK`, and `PF` for a primary-key column
that is also a foreign key), and a line per foreign key, from the child's key
column to the parent's, with crow's-foot ends:

| End | Means | When |
| --- | --- | --- |
| `┼┼` at the parent | exactly one | the key's columns are `NOT NULL` |
| `┼o` at the parent | zero or one | one of them is nullable |
| `>o` at the child | zero or many | the usual foreign key |
| `┼o` at the child | zero or one | the key's columns are unique in the child (1:1) |

Keys to the same parent column with different ends (one `NOT NULL`, one
nullable) attach a little apart on its row, one point per kind of end; keys
with the same end share it.

Parents sit to the left of their children, a column per level. A table with
many children has them wrapped into a block. Lines to a far column run
through the gaps between the boxes in their way; a gap is widened when more
lines need it than it holds. Tables with no relationships
are packed together underneath. Views are left out unless asked for, since
they have no keys. Past 40 columns a table shows its key columns and then as
many others as fit.

| Form | For | From |
| --- | --- | --- |
| PNG / JPEG | a chat, a ticket, a slide, a design doc | web: **ERD** beside *Tables*, or a table's right-click ▸ **Diagram around it** (`e`), then ⤓ PNG / ⤓ JPEG · TUI: `e` on a table, or right-click ▸ **Diagram around it** / **Diagram all tables** (saved as a PNG and opened) · shell: `dbc erd -t png` / `-t jpeg` |
| Mermaid | a pull request, a README or a wiki (GitHub, GitLab, Notion and Obsidian draw ` ```mermaid ` blocks) | web: ⧉ Copy as Mermaid (`m`) or ⤓ Mermaid · TUI: right-click ▸ **Copy ERD as Mermaid** · shell: `dbc erd` (`-t markdown` adds the fence) |

"Around" a table means the table plus every table one foreign-key hop away,
in either direction: what it references and what references it. The web
dialog can widen that to 2 or 3 hops or to everything it connects to, and
can include views. `f` there switches between fitting the window and actual
size. The shell and the TUI draw dark unless `plan_theme = "light"` or
`dbc erd --theme light`. The web's pictures follow the page's light or dark.

The schema is read fresh each time, from the engine's own catalog. On
Postgres and bytdb that is `pg_constraint` and `pg_attribute`. On MySQL it
is `information_schema.key_column_usage`, and on SQLite its `pragma_*`
functions. A Postgres partitioned table is drawn once: its partitions, and
the copies of its foreign keys Postgres keeps on each of them, are left
out (the sidebar still lists them). It runs on the connection pool, never inside your open
transaction, and it doesn't wait for a running query. Mermaid needs a plain
word as an entity name, so a table like `public.cats` on a multi-schema
connection becomes `t1["public.cats"]`, an alias that needs Mermaid 10.5 or
later. A type such as `numeric(10,2)` becomes `numeric(10_2)`, with the
original kept as the attribute's comment.

### Copying results — including into Teams

Right-click a result (or `⧉ Copy ▾`) and pick **Table for Teams / Outlook /
Docs (HTML)**: dbc puts a real HTML table on the clipboard, with inline
styles, so it pastes into Teams, Outlook, Slack or Google Docs as a formatted
table rather than as markup. The table carries only its borders, padding,
alignment and a bold header — no fill and no text color — so it takes the
look of the message it lands in and reads the same in Teams' light and dark
themes (Teams keeps a pasted background but repaints the text, which would
turn a light-filled table into white on white). Where the table flavor cannot land — a target
that pastes only text, or a copy over SSH that goes through the terminal —
the paste is the same result as an aligned text table, never the HTML
source (that is `Export → HTML page`). Markdown, CSV, TSV and JSON are one
row down.
The scope is the selected range when there is one, or the whole result.

**As SQL.** **SQL INSERTs**, in the same menus, writes each row as an `INSERT`
into the table it came from, or into `table_name` for a join. **SQL IN (…)** writes
a column's values, or the picked cells of one, each value once, for the next
`WHERE`: `IN (7, 8, 12)`. Names and values are quoted for the result's engine: a
backslash is escaped for MySQL and Postgres, bytes are hex, and a number that a
driver hands over as text is a number again. NULLs are left out of an `IN`, which
does not find them, and the message says so. These two are of the rows also when
the grid is transposed.

**Transposed.** `t` in the grid (or **Transpose** in its right-click menu;
`⇄ Transpose` on the results bar in `dbc web`) turns the result on its side,
as psql's `\x` does: each row becomes a column headed by its number, and
each column a line led by its name — the easy way to read, or share, one
wide record. Copies and exports follow what the grid shows, so **Table for
Teams** pastes the vertical table (names as row headers; a single row comes
out as `column | value`), `y`/`Y` copy the values in the grid's
orientation, and an export (`Ctrl+E`; `⤓ Export ▾ → HTML page` in `dbc
web`) writes it. Sorting, hiding and selecting work as they do upright; the
arrow keys follow the screen. Click a name to sort by that column, a row's
number to select it whole. Every record shares one width: drag any record's
border to widen them all (in the terminal `<` `>` step it and `=` fits it),
or the border beside `column` to widen the names; a double-click on either
fits it. The grid stays turned for the next result until `t` turns it back.

The rich copy needs the local clipboard (macOS, Windows, or Linux with an
X11 display or `wl-copy` on Wayland). Over SSH dbc falls back to the terminal's clipboard
protocol, which carries plain text only, and says so in the log.

### AI assistant

`✦ Ask` (or `Ctrl+A`) opens a chat about the query in the editor and the
result in the grid. It runs GitHub Copilot by default through its official
language server, speaking the Agent Client Protocol, so dbc holds no
credential: the language server keeps it, shared with every editor that uses
it (ced, VS Code, Neovim). Signed in from one of those, dbc just works. If you
are not, the pane says so and offers **⎆ sign in to Copilot**. It shows a
code to enter at github.com/login/device, copies it, and opens your browser
there. The question you asked goes out once GitHub confirms. It is GitHub's
device flow, so it works over SSH too: enter the code in a browser on any
machine. The transcript's right-click menu has **Sign in to Copilot…** at any
time, which also tells you which account is signed in.

```sh
npm install -g @github/copilot-language-server   # if you do not have it
```

**What is sent.** Each question carries the statement under the caret and,
if its last run failed, the error. It also carries the **schema** of the
tables involved: every table the statement or the question names (up to
eight) is described by its column names and declared types, read from the
database's catalog when you press Enter, so the SQL that comes back uses
your real columns. Schema is the table's shape, not its contents, so it goes
on every connection. **Result rows are not sent unless the connection allows
it** — rows are your data:

```toml
ai_context_rows = 10        # cap on rows per question (0 = none)

[[connection]]
name    = "scratch"
ai_rows = true              # this connection may send result rows
```

Without `ai_rows` only the column names go. The rows the assistant gets are
the grid's view, as a copy's are: in the header sort's order (and it is told
the order is yours, not the query's), without the hidden columns. It is
still told the hidden columns' names, so it can point out that the answer
may be in a column you hid. The chip above the input says
what the next question will carry (click it to send the question alone), and
the transcript records what each one did carry.

**Sharing a result.** By default a result goes with a question only when
it is the result of the statement under the caret. To ask about a
particular one — an earlier result tab, a result next to the query you are
fixing — share it: **✦ Share with the assistant** on the result tab's or the
grid's right-click menu, or `S` in the results. Its tab is marked `✦`, and
its result goes with every question asked on that connection, framed as
"shared result 2" together with the statement it came from, until you stop
sharing it (the same item, or `S` again) or close the tab. One result per
connection is shared at a time; sharing another moves the share. A shared
tab keeps its result as a pinned tab does — the next run opens a new tab
rather than change what the assistant sees. Sharing is offered only on a
connection with `ai_rows = true`; elsewhere the item says which setting
would allow it. The data rule still holds: at most `ai_context_rows` rows go,
in that tab's sort order, without the columns hidden in that tab, and if
`ai_rows` is turned off after sharing only the column names go.

**Sending a plan.** A plan goes with a question on its own only while the
caret is on the statement it explains. To talk about one after moving on —
to write the fix, say — send it: **✦ Chat** in the Plan tab's header (dbc
web: **✦ Send to chat**), `A`, or the plan menu's ✦ rows. The assistant opens
with a question about the plan drafted, not sent, and the plan goes with
every question asked on that connection, framed as "shared plan" together
with the statement it explains, until you stop it: **Stop sending the plan
with questions** on the plan menu (dbc web: **✕ Stop sending**). It goes from
a script tab too. While it is sent the Plan tab is marked `✦` and the chip
says "shared plan". Explaining again replaces what is sent with the new
plan, so "is it better now?" is asked about the plan on screen. Unlike a
result, a plan needs no `ai_rows`: it is the database's strategy — table
and index names, estimates, timings — not its rows.

The assistant can answer but not act: dbc declines every request from the
agent to run a command or touch a file. SQL in an answer gets `⤓ insert`,
which puts it in the editor for you to read and run — there is deliberately
no run-it-for-me button. Click the title for the model picker (Copilot's
premium multiplier is shown beside each model) or to switch assistant:
`ai_agent = "claude"` uses Claude Code (`claude-code-acp`), `"gemini"` uses
the Gemini CLI.

**Reasoning effort.** The same menu's **effort** section sets how hard the
model thinks before it answers — for Copilot `low`, `medium` (its default),
`high`, `xhigh` and `max`. The levels are the agent's and differ by model:
some offer fewer, and a model with no setting (Claude Haiku 4.5, say) gets
no section. The level in force is in the title, `· high effort` (in a
narrow pane the agent and model names are shortened first). Switching model
resets the agent to its default, so dbc asks for your level again; a model
without that level keeps its own default, shown in the title.
`ai_effort = "high"` sets the level each conversation starts with, as
`ai_model` sets the model. dbc changes it through ACP's session settings
(`session/set_config_option`, the option of category `thought_level`), so
any agent that offers one works the same way.

**Conversations are kept.** Each one is saved to `~/.config/dbc/chats/` (one
JSON file per conversation, readable only by you, the last 30 kept) after
every answer, on `⟲ new`, and on quit. The empty pane lists the most recent
ones — click one to reopen it — and right-click the transcript for
**Recent conversations…** to see them all. Click the list's header to
fold it down to the header and its count; it stays folded (across reloads
in `dbc web`, across runs in the terminal) until you click it again. A reopened conversation is the
transcript, not the agent's memory: it starts a fresh session, so quote what
matters in a follow-up. To delete one, right-click its row (in the pane or
the list) and pick **Delete conversation**, or press `d` twice on it in the
list; to delete the one on screen, right-click the transcript and pick
**Delete this conversation** — the pane clears without saving it.

### Everything else

Non-SELECT statements (INSERT/UPDATE/DDL…) run as exec and report rows
affected. A real SQL `NULL` is drawn muted and italic, so it cannot be
confused with a column holding the string `"NULL"`.

Queries run on a session pinned to the active connection, so `BEGIN` …
`COMMIT`, `SET`, and temp tables carry across runs as they do in psql.

`max_rows` is how many rows are fetched from the server; `max_display_rows`
how many of those the grid shows. The grid is virtualized, so drawing is cheap
either way, but the cap keeps both UIs showing the same thing; rows past it
are still in the result and still go into an export or a whole-result copy.

A read cut at `max_rows` is stopped on the server rather than streamed to the
end, so `SELECT * FROM events` over 100M rows is done once its 1,000 rows are
in, not when the server has sent the rest. A result that finishes within
100 ms of the cap is just read to the end. Past that, Postgres gets a cancel
request and MySQL a `KILL QUERY`. Both keep the session, with its `SET`s and
temp tables.

Inside a Postgres transaction you opened, a cancel would abort the
transaction, so dbc runs the read inside a savepoint of its own
(`dbc_read`). After a cut it rolls back to that savepoint, and your
transaction carries on with its work and its locks. This costs two more round
trips (`SAVEPOINT`, `RELEASE`) on each such read, cut or not, unless a
`LIMIT` no larger than `max_rows` means it cannot be cut. A cut read lets go
of its tables' share locks at the cut. A read that fails on its own, or that
you stop, still aborts the transaction, as in psql: its work is undone and
its locks are freed at once, and it refuses statements until you `ROLLBACK`.
To get there, dbc rolls back to its savepoint and fails a `DO` statement,
which shows in the server's log.

Two cases are read to the end as before:

- a read that takes row locks (`FOR UPDATE`, `FOR SHARE`, …) or
  transaction-level advisory locks inside a Postgres transaction, so that
  it keeps every lock until `COMMIT`;
- a statement that writes or leaves state, such as `DELETE … RETURNING` or
  `SELECT set_config(…)` per row, so all of its work still happens.

A cut result says so wherever it is shown or leaves dbc. The results bar (the
pane's title in the TUI) reads `first 1,000 rows · more on the server`, in the
warning colour, and the log `1000 rows (truncated at max_rows)`. The export
dialog says `incomplete: the first 1,000 rows` before the file is written, and
the log line of an export or a whole-result copy says it after. A script's
`s.Export` of one says it in the script output.

**Get more ▾** beside the notice has the ways to the rest. They are in the
grid's right-click menu and the palette too:

- **Fetch 10,000 rows** (then 100,000) and **Fetch all rows** run the statement
  again with a bigger cap, into the same tab. The sort, the hidden columns and
  a pin stay, and so does the cap when you rerun the tab. Every row fetched
  this way is shown, whatever `max_display_rows` says. "All" stops at 500,000
  rows, since a tab holds its rows in memory.
- **Export all rows** runs it again with no cap and writes each row to the file
  as it is read, so a table of any size can be exported in little memory. It
  writes CSV, TSV or JSON (the others need every row first), without the
  columns you hid and in the statement's own order. `Ctrl+K` stops it, and
  nothing is left of a stopped one. In the TUI, the export dialog's
  **All rows…** leads here as well.

A statement that may change data is never run again for its rows, and a
script's result has no statement to run: the rows are greyed and say so.

**Filter the rows in hand.** `f` in the results opens a line under the rows, and
typing keeps only the rows with that text in one of the columns shown, in any
case. `Enter` goes back to the rows with the filter on; `Esc` clears it, with the
cursor still on its row. Right-click a cell for **Only this value** and **Not
this value**, which add up. The line says what is kept (`▽ breed is Tabby`) for
as long as the filter is on, and the count reads `12 of 1000 rows`.

Nothing is asked of the database: a filter sees only the rows that were fetched.
Over a cut result the count reads `12 of the first 1,000 rows · more on the
server`, and **Get more** keeps the filter. A sort, a find, copies, exports and
the assistant all go by the rows kept, and the words of a copy or an export say
so. **Export all rows** is the exception: it is the statement's every row. A
rerun keeps the filter, as it does the sort, and each result tab has its own.

**Where the error is.** A failed statement is marked in the editor: the word the
engine tripped over in red, or, where the engine does not say (a division by zero)
or names something the statement has twice, the lines of the statement. That
tells which of twenty failed, too. The note over the results has a `→ line 3` that
puts the caret there, as `F8` does from anywhere. The mark goes with the first edit
of the statement, and the note with the next run.

**Columns in the sidebar.** A click on a table's `▸`, or `→` on its row, lists its
columns under it, with their types, `PK` for the primary key and `↗` for a
foreign key; `←` folds it. A click on a column, or `Enter`, puts its name in the
editor at the caret, quoted where SQL needs it, and a second right after it adds a
comma: `id, name, placed`. The columns come from the schema that completion reads,
so opening a table asks nothing more of the database, and they follow a run that
changes the table. **Show columns** (`c`) is still the full listing, with
defaults, lengths and the rest, in the grid.

**What a column is.** Under each column's name the browser has its type, and the
TUI has it beside the name where there is room, and always in the strip under the
rows for the cursor's column. When the result is of one table, `PK` marks its
primary key and `↗` a foreign key. The marks come from the schema that completion
reads, so they can follow the rows by a moment, and with `introspect = "off"`
there are none. A join's or a union's columns have types and no marks.

**Follow a foreign key.** On a value under `↗`, `d`, or **Go to owners 7** in its
right-click menu, opens the row it points to in a result tab of its own; `{` goes
back. A key of several columns needs them all in the result.

**Select numbers to add them up.** With a range selected (drag, or Shift and the
arrows), the results bar, or the strip under the rows in the TUI, reads
`12 cells · sum 1,204.50 · avg 100.38 · min 3.00 · max 240.00`. The numbers are
added as decimals, so money stays exact, and NULLs and texts are left out (a ZIP
code in a text column too): with
some in the range it says how many numbers there were. Only the rows that were
fetched can be added up.

Hidden columns are a view of the result, and copies and exports take that
view (so does the assistant): hide the noisy columns, then copy the table
into Teams. The header
marks where columns are hidden with `║`, the bottom strip counts them, and
the copy's log line says how many were left out. Hidden columns and
hand-set widths survive re-running a query with the same columns; any other
result starts fresh. The sort survives only a rerun of the result tab (`r`).

`Ctrl+T` is the `\dt`: it runs the active driver's catalog query and drops
the tables and views into the results as `table_schema · table_name ·
table_type` — the same three columns on all four drivers.

The editor's consoles, the query history and the assistant's conversations
persist between sessions under `~/.config/dbc`.

The interface wears a muted green theme — dark gray-green surfaces with a
single green accent, shared with [cdx](https://github.com/rohanthewiz/cdx).
The accent is the focus cue: the pane holding the keys is the one whose
border and title are lit.

### Cats integration

When dbc runs inside [Cats](https://github.com/rohanthewiz/cats), it detects
the host automatically; no dbc configuration is required. Its colors follow
the active Cats theme, including live theme changes. Outside Cats — or if the
host control socket is unavailable — dbc continues as the standalone client
described above.

Cats labels the dbc pane with its current state: **working** while a query or
script runs and **idle** when it finishes. That lets Cats show its normal
completion badge, toast, or notification for a long-running task.

`Ctrl+G` (or `⌘G`) gathers the selected SQL, or the statement under the
cursor, along with its connection, driver, and most recent error. Choose a
sibling agent pane to stage the question there and switch to it; dbc never
presses Enter on your behalf. The Cats chat panel is always available as an
alternative and receives the question immediately.

#### As a Cats plugin

dbc is also a Cats plugin of type `db_client`, declared in
[`cats-plugin.toml`](cats-plugin.toml):

```sh
catctl plugin install rohanthewiz/dbc   # or, from this checkout: catctl plugin link .
catctl plugin run rohanthewiz.dbc       # opens the TUI in a new tab
```

Installing builds `bin/dbc` and links it as `~/.cats/bin/dbc`, so `dbc`
typed in any shell is the same build the plugin launches. `catctl completion`
picks up dbc's subcommands and flags as well. `catctl plugin update
rohanthewiz.dbc` fetches and rebuilds; add `--ref v0.2.0` to the install to pin
a release instead of tracking main.

The plugin tab opens in your current directory, so a project's own
`./dbc.toml` is used when there is one, otherwise
`~/.config/dbc/config.toml`, otherwise the demo connections. The integration
described above works the same either way. Its declared type is what keeps
Cats from offering the dbc pane as a place to drop an agent prompt.

The palette also has **dbc — web**, which runs `dbc web` (below) in a pane
of its own: the pane is the server's console, and closing it stops the
server.

### Query history

Every statement you run is recorded, with how it ended: the rows and the time,
or the error. `Ctrl+P` opens the history newest first, with the whole of the
statement under the cursor beside the list (below it in a narrow window). `✖`
marks one that failed, `■` one that was stopped, `–` one that never ran.

| Key | Does |
| --- | --- |
| type | keeps what has every word you typed, in the SQL, the connection's name, a parameter's value or the error; `failed` and `stopped` find those that did |
| `↑` `↓` | pick; with `Shift`, scroll a long statement |
| `Enter` | drops the statement into the editor at the cursor. It is *not* run: a recalled query can be edited first, which is usually why you went looking for it |
| `Ctrl+R` (`dbc web`: `Ctrl+Enter`) | runs it again, with the values it had, in a result tab of its own beside what is on screen |
| `Ctrl+S` | stars it, or takes the star away |
| `Tab` · `Shift+Tab` | this database or every one · only the starred ones |

Each has a button too. Running again asks what a run from the editor
[asks](#asking-before-a-risky-statement), and only runs a statement on the
database it ran on before: one of another database can be inserted, not run.

The history is one list, but it opens on **this database**: the statements
run on the database the editor is connected to — the same idea of "database"
the consoles use, so two connection names onto one database share it, and a
`<conn>/<database>` has its own. `Tab` (or the `● app · ○ all` chip beside
the filter) widens it to every database and back, keeping what you typed. A
database with no history yet opens on all of them. `dbc web`'s `Ctrl+P` does
the same for the query tab's database (the scope button over its list, or
`Tab`). Statements recorded by a dbc from before this was kept belong to no
database, and show only under "all".

Each statement of a multi-statement run is recorded on its own, so any one of
them is recallable. A statement identical to the one before it on the same
database is not recorded twice (the entry says how the last run went), and the
app's own catalog query (`Ctrl+T`) never is.

History lives in `~/.config/dbc/history.jsonl` — one JSON object per line, so
multi-line SQL comes back exactly as it was written — capped at the last 500
entries, besides the starred ones, which stay, and readable only by you. How a
statement ended, and a star, are lines of their own after it, which an older dbc
passes over. Delete the file to forget everything.

### Consoles and multi-statement buffers

The editor holds a **console**: a running SQL file of the database you are
connected to, not one buffer for everything. Consoles are kept per host, then
per database on it, and a database can have as many as you like — one per
line of work. Switch connections and, once the connect lands, the editor
saves what you were writing to the old database's console and opens one of
the new database's (the one you last had open there this session, else its
first); the log says which (`console: db.example.com:5432 · app · console`).
Two connections onto the same database (another name, another role) share
its consoles, and a derived `<conn>/<database>` has its own. A connect that
fails leaves the console where it was.

`⌥N` (`Alt+N`) opens a new console of the database, `⌥C` (`Alt+C`) moves to
its next one, **New query console on** in a connection's right-click menu
opens a new query tab on that connection with a new, empty console, and the editor's right-click menu lists them all; the Query
pane's title names the one you are in. The same menu renames the console in
the editor (**Rename console…**: a name of letters, digits, `.`, `-` and `_`,
not one the database already has; the text, caret and undo stay) and deletes
it (**Delete console…**, after asking; the editor moves to the database's
next console, or a fresh empty one if it was the last). A `dbc web` tab
showing that console finds out at its next save, which is refused because the
file moved on; the tab then shows the file as it is, and `Ctrl+Z` brings its
text back.

Consoles are plain `.sql` files, readable only by you, under
`~/.config/dbc/consoles/<host>/<database>/<name>.sql`:

```
consoles/
  localhost_5432/          host and port
    app/                   a database on it
      console.sql          its first console
      console-2.sql
    analytics/
      console.sql
  db.example.com_5432/
    app/                   another server's "app": consoles of its own
      console.sql
  local/                   SQLite and bytdb: the file, by name + path hash
    scratch.db-0b5e9f12/
      console.sql
```

A host or database name that is not already a safe file name (a socket path,
a database with a space in it, an embedded database's full path) gets a short
hash of the original added, so two names that fold together stay apart. A
console is saved two seconds after you stop typing (and every 20 seconds of
steady typing), on every switch, on quit, and when the terminal goes away
(`SIGHUP`: a closed window, a dropped ssh session), along with the tabs and
the layout — so each database's scratchpad is still there tomorrow, and a
dbc that is killed loses at most the last few seconds. One that never had
anything typed into it gets no file.
On the first launch with consoles, the old single `~/.config/dbc/buffer.sql`
seeds the console you start on; it is left in place, no longer written.
`dbc web` edits the same files (see [the browser workbench](#the-browser-workbench-dbc-web)): the TUI writes a
console back only when you changed it, so one it merely had open does not
overwrite what a browser tab saved meanwhile.

In `dbc web` a save the server did not take is not lost. That happens when
`dbc web` stopped or is restarting, or the network went. The tab gets a `⚠`
(its tooltip says why), the log says so once, and the save is tried again:
every few seconds, and at once when the page reconnects. Meanwhile the
console's text is kept in the browser. The next time that browser opens the
console (the page's reload, or a new window once this one is closed), the
kept text comes back and is saved. If the console changed elsewhere in
between, the newer file is shown and `Ctrl+Z` brings the kept text back. The
browser asks before you leave the page only when leaving would lose text: a
tab with no console (one that never connected, or a query design) whose
save is failing.

A console you switch back to is as you left it: the caret, the selection, the
scroll and the undo history come back with it (for as long as dbc runs). If its
file changed while it was away, the new text comes in as one edit, so `Ctrl+Z`
brings back what you left.

Keep a whole scratchpad of SQL in the editor and run one statement at a time:
`Ctrl+R` executes only the statement the cursor sits in, and the log says
which one (`running statement 2/4 …`), then that it finished
(`statement 2/4 completed on pg in 12ms — 3 rows`). Select a region first and `Ctrl+R`
runs exactly that instead — a selection holding several statements runs them
in order, stopping at the first failure, with a result tab for each statement
that returns rows (see [Result tabs](#result-tabs-and-the-log-per-connection))
and the last of them on screen.
To run the whole buffer without selecting it, press `Ctrl+Shift+R` (or
`Alt+R` — a terminal without the kitty keyboard protocol sends Ctrl+Shift+R
as plain Ctrl+R, and on macOS `Alt+R` needs Option set to send Meta), or pick **▶ Run all** from the editor's right-click menu;
it takes the same path as a selection of every statement.

Statements are separated on semicolons, ignoring the ones inside strings,
quoted identifiers, comments, and PostgreSQL `$$` bodies — so a function
definition stays in one piece. What counts as a string or a comment is the
connection's engine's rule: on MySQL `#` starts a comment and a backslash
escapes inside `'…'`, only Postgres nests `/* */`, and MySQL's executable
comments (`/*!40101 SET NAMES utf8mb4 */;`, as a dump writes them) are
statements. The `;` inside a body is not an end either: a trigger's,
procedure's, function's or event's `BEGIN … END` (SQLite and MySQL triggers,
MySQL routines, Postgres `BEGIN ATOMIC`) and a Postgres rule's `( … ; … )`.
On MySQL the client's `DELIMITER` command works as it does in the `mysql`
client — from a `DELIMITER //` line on, only `//` ends a statement, until
`DELIMITER ;` — and its lines are never sent. Format leaves the stretches
under such a delimiter as written.

Editor runs share one pinned database session per connection, just like a
headless multi-statement buffer: `BEGIN` in one `Ctrl+R` and `COMMIT` in a
later one bracket a real transaction, and `SET`, `PRAGMA`, and temp tables
persist between runs. Switching connections releases the session at once —
along with any transaction it had open, which is rolled back, and a warning in
the log if it had one. If the server drops the session's connection (an idle
timeout, a restart), a session that ran `BEGIN`, `SET`, or other statements
fails the run with "session lost", so a `COMMIT` is never replayed on a fresh
connection outside the transaction it was meant to end. A query that leaves
something on the session counts too: `SELECT set_config(…)`,
`SELECT pg_advisory_lock(…)`, MySQL's `SELECT GET_LOCK(…)` and
`SELECT @v := …`, `SELECT … INTO`, SQLite's `PRAGMA foreign_keys = ON`. A
session that has only run plain queries is quietly replaced and the statement
retried — when the driver can tell it never reached the server; if it may
have, its error is shown as-is rather than risk running it twice. Either way
the next run starts on a new session.

While a transaction is open, dbc says so: **transaction open** in the TUI's
status bar (click it, or press `⌥E`, for *Commit* and *Rollback*) and in the
browser's top bar, with the two buttons beside it. They end the transaction on
the tab's session and leave the result on screen as it is. A statement that
fails inside a Postgres or bytdb transaction fails the whole transaction; it
then reads **transaction failed**, and only *Rollback* is offered.

This is what the engine reports after each statement, not a reading of your
SQL. A write that committed by itself shows nothing, a DDL statement that
MySQL commits implicitly takes it down, and under MySQL's `autocommit = 0` it
appears with the first statement that opens one. dbc asks before closing a
tab, switching its connection, disconnecting or quitting (the TUI) only when
the session has a transaction open, or settings, locks or temp tables of its
own, and the question says which.

Other than the editor's pinned session, pooled connections that sit idle for
`conn_idle_timeout` (default `"1h"`; `"0"` = never) are closed and reopened on
demand.

### Query tabs

As in `dbc web`, the editor can hold several **query tabs**, each its own
workspace: its own pinned session (a `BEGIN` in one does not leak into
another), its own console, result, plan and Tables list. `⌥T` (`Alt+T`) opens
a tab on the connection you are on, `⌥W` closes the tab (asking first when its
session has a transaction open or settings to lose; the last tab
stays), and `⌥1`…`⌥9` switch. The connections list, the log and the assistant
are shared; the assistant always talks about the tab on screen.

With two or more tabs, the editor's top border becomes a strip of them:

```
╭ Query 1 · console ● ─ wip • ─ Query 3 ◆ ─ + ──────────────╮
```

Click a tab to switch, double-click it to rename it, right-click it for
rename, close, a new tab and its database's consoles; `+` opens one. A tab
left running keeps running: `●` marks it while it runs and `•` once it has
finished (in the error color if it failed), and its result is drawn when you
come back to it. `◆` marks a tab whose session has a transaction open. In the connections list, `●` is the tab's connection
and `○` one another tab is on; a connection a tab is on cannot be removed or
re-pointed until that tab moves off it. Those two marks are the connections
the tabs hold open: switching a tab away from a connection no other tab is
on, closing the tab, or disconnecting closes its connection to the server
(an in-memory SQLite database excepted, since its data lives there), and
switching back dials afresh.

#### Tab groups

Tabs can be gathered into **groups**, as in `dbc web`: a short coloured chip
in the strip with its tabs behind it, their titles underlined in the group's
colour, and foldable to the chip alone (`prod +2` — two tabs hidden; the tab
on screen is never folded away).

```
╭─ prod ─Query 1─Query 3─ wip +2 ─Query 4─ Query 2 ─[lite]─ + ─────╮
```

- A **connection group** is a rule: every tab on its connection (or on one of
  its other databases, `prod/analytics`) belongs, including a tab that
  switches onto it later. A tab can be taken out by hand.
- An **ad-hoc group** is a hand-picked set; a new tab opened from one of its
  tabs joins it.

Tabs are **grouped by connection automatically**: once there are two tabs,
each connection with a tab on it gets a connection group, named with a short
abbreviation of the connection's name. Names of five letters or digits or
fewer are kept whole (`prod`, `pg16`). Longer ones take the first word's first
three letters and each later word's initial, keeping any number whole
(`reporting-mysql` → `repm`, `local-pg` → `locp`, `postgres16` → `pos16`). An
automatic group goes away when no tab is left on its connection, and all of
them go when one tab is left. **Rename** it (its chip's menu → *Rename
group…*) to keep it: a renamed group stays, like one made by hand.
**Ungroup** (or *Make ad-hoc group*) turns automatic grouping off for that
connection, and it stays off across restarts. *Add to group… → New
connection group* turns it back on.

Right-click a tab (or press `⌥G`) → *Add to group…* to start one, or to move
the tab into an existing one. Click a group's chip to fold or unfold it;
right-click it for its menu: a new tab in the group (on the group's
connection), rename, make ad-hoc, close the group's tabs (not one with a
transaction open or settings to lose), ungroup, and its tabs. A connection group with no open
tab stays as a hollow `[name]` chip after the tabs — click it to open a tab
on its connection. The `+` wears the colour of the group `⌥T` would put the
new tab in (hover it to read which), and right-click on `+` opens a tab in
any group. Names are up to 8 letters or digits. Groups are saved with the
tabs and follow a renamed connection. A tab whose connect fails before it
has ever connected — a Postgres in Docker while Docker is still starting —
is on no connection but stays in the group it was opened in, is saved
there, and tries again each time it comes back on screen.

Two tabs on one database get two consoles, never one file written by both: a
new tab takes a console no other tab shows (or a new one), `⌥C` skips the
ones other tabs show, and the console menu sends you to the tab that has one.

Tabs are kept between sessions with the pane sizes, in
`~/.config/dbc/tui-layout.json` — each tab's title, connection and console. On
the next start only the tab on screen connects; the others connect the first
time you look at them, so ten saved tabs do not dial ten connections.

### Result tabs and the log, per connection

Each query tab keeps a **result set per connection** it has been on. Switch
the tab to another connection and the results pane shows that connection's
results — nothing, the first time — and switching back shows the old
connection's again, as you left them: the same result tabs, each with its
sort, hidden columns, widths and scroll, and the same plan. The assistant
follows along: "the last result", "the last error" and the plan it is told
about are the connection's on screen. Each tab's sets are its own, as its
session is: two tabs on one connection keep separate results. Results are
kept in memory for as long as dbc (or the `dbc web` page's tab) runs.

A set holds **result tabs**, drawn on the results pane's bottom border in
the terminal and on the results bar in `dbc web`:

```
╰─ 1⚑ select * from orders · 2✦ columns cats · 3 select count(*) … ↻ ── { } switch · r rerun · P pin · S share · x close ─╯
```

A run **replaces the result in the tab it started from**, unless that tab
is **pinned** (`⚑`, `P` or the tab's right-click menu): then it opens a new
tab. So the edit-the-WHERE-and-run-again loop keeps one tab, and a result
worth keeping is one key from kept. The tab a run lands in is picked when it
starts, so you can look through the other tabs while a slow query runs
without its result landing on the one you are reading. A tab is named after
its statement (or `preview cats`, `columns cats`, `script x.go`). A script's
`s.Show` results all land in one tab, where "Result 1 · 2 · 3" steps through
them.

In `dbc web` you can **rename** a result tab: double-click it, press `F2` in
the results, or pick **Rename…** on its right-click menu, then type a name
and press `Enter` (`Esc` leaves it as it was). The name is for the result
in the tab, so a rerun (`r`, **↻**) keeps it, and another query run into the
tab clears it. Empty the box to name the tab after its query again. The
tab's tooltip still shows the statement.

**Rerun** a tab (`r`, a click on the **↻** beside the tab on screen, or
**↻ Rerun query** on its right-click menu) to bring its result up to
date: its statement runs again, on the same session,
and the fresh result goes back **into that same tab** — a pinned one
included, which stays pinned, in its place in the strip, with its name (a
shared tab stays shared). The pin keeps a result from being replaced by
*other* runs; rerunning the tab is how you ask for that result again. The
tab comes on screen with its hidden columns, its widths and its sort kept
(a statement edited and run into the tab starts unsorted). A rerun is a run:
one at a time, `Ctrl+K` stops it, and if it fails the tab keeps its old
result. A tab whose statement may write (an `INSERT`'s "n affected") asks
before running it again, and a script's tab has no statement to rerun — run
the script again instead. A rerun is not added to the history again.
**⧉ Copy query**, just below it on the menu, puts the tab's whole statement
on the clipboard, as it was run.

A run of **several statements** (Run all, or a selection of several) opens
a tab per statement that returns rows, as DBeaver and DataGrip do; an
`INSERT`, `UPDATE` or DDL statement gets none, and when no statement
returns rows the last one's result lands alone. The log has a line for each
write instead (`statement 2/3: 4 affected — UPDATE …`, or `done` for DDL,
a `DO` block or a `CALL`, whose counts mean nothing; none for `BEGIN`,
`SET` or `COMMIT`); past five, the rest fold into one
line with their total (`… 495 more writes, to statement 500: 495 affected
in all`), so a script of INSERTs does not flood it. The last
tab filled is the one on screen. Those tabs stay together, and running the
buffer again **refills them in order** instead of piling up more — a rerun
with fewer row-returning statements closes the tabs it has nothing for,
while a pinned (or shared) tab is left out and keeps its result. Running
one statement with one of those tabs on screen replaces just that tab. When
a statement fails, the results of the ones before it still land.

**One statement can return several result sets**: a MySQL
`CALL monthly_report()` whose procedure runs three `SELECT`s returns three.
Each gets a tab, titled `CALL monthly_report() · 1/3` and so on, with the
last on screen, and the log says how many there were. Running the `CALL`
again, or rerunning any one of its tabs, refills those tabs in order. Sets
past `max_result_sets` (51 by default, the first included) — a `SELECT`
inside a procedure's loop — are dropped, with a warning in the log; `1`
keeps the first set alone.

Whether a statement shows rows or a count is read from its result where its
verb does not say. `CALL`, `EXECUTE`, `FETCH` and MySQL's
`CHECK`/`ANALYZE`/`OPTIMIZE`/`REPAIR TABLE` show the rows they return, and
`n affected` when they return none: an `EXECUTE` of a prepared `INSERT`, a
`CALL` of a procedure that only writes.

`result_tabs` (default 10, at most 50) caps the tabs of one connection's
set. When a run needs a new tab and the set is full, the oldest tab that is
neither pinned nor shared is dropped — another run's before one of this
run's own, so a run with more results than the cap keeps its last ones (the
log says how many did not fit). If every tab is pinned, the run is
refused before it starts, and the log says to unpin or close one. `{` / `}`
step through the tabs, `x` closes the one on screen (its right-hand
neighbour takes its place), and the strip's right-click menu also closes
every unpinned tab at once. A tab shared with the assistant (`✦`, see
[Sharing a result](#ai-assistant)) is kept like a pinned one.

The **log** is per connection too: the log pane shows the messages of the
connection the tab on screen is on — its runs, notices, connects and the
`s.Print` lines of scripts run on it — under the title `Log · <connection>`.
Two tabs on one connection share its log. A line goes to the log of the
connection on screen when it is written. A run or explain that finishes
after you switched away keeps its lines (and its result or plan) for its
own connection, and the log on screen gets one line saying so.
Lines written while the tab is on no connection (after a Disconnect, say)
are moved into the next connection's log when it connects, so none is left
where it can't be seen. `⧉ copy` on the log's title puts the connection's
log on the clipboard (one `HH:MM:SS message` line each), and `✕ clear`
empties it; in the terminal, `y` and `x` do the same with the log focused.
In `dbc web` a script tab, which is on no connection, has a log of its own.
It is the script's log, kept by its name: close the tab and open the script
again, and its earlier lines are there; rename the script and the log moves
with it. Logs are kept while the page is open in `dbc web` (a reload starts
them empty) and while dbc runs in the terminal; neither is saved.

### Stopping a long query

While a query or script runs, the status bar shows a live elapsed time and a
**■ Stop** button appears at its right edge. `Ctrl+K` or a click on the button
cancels it: the statement is aborted on the server (Postgres, MySQL) or
interrupted in process (SQLite, bytdb), and the run is reported as stopped
rather than failed.

The results pane keeps the last result while the next one runs, drawn dim,
under a line with the time so far and a **■ Stop** of its own. After a run
that failed or was stopped, that line says what happened, and the rows below
it stay dim: they are the *previous* result. They still sort, copy and export
as ever. `Esc` in the grid, or the line's `✕`, takes the line down. So does
the next run that works, or picking a result tab.

A connection that could not be opened says so in the status bar, and wears a
red `✖` in the connections list until the next try.

What a stop costs the editor's session depends on the engine:

- **Postgres** keeps the session, as psql's Ctrl-C does: dbc sends a cancel
  request and the connection carries on, with its `SET`s, temp tables and
  prepared statements. A stop inside a transaction aborts the transaction,
  as any error there would (its work is undone and its locks freed). It
  stays open, refusing every statement until `ROLLBACK`, and the run says
  so. If the server has not stopped the statement within two seconds (a
  pooler that does not forward cancel requests, say), dbc closes the
  connection instead.
- **MySQL**: the driver closes the connection to stop the statement, and dbc
  sends the `KILL` that ends it on the server. The session goes with it. A
  session that held nothing is replaced without a word; one with an open
  transaction or `SET`s is reported lost, and its transaction is rolled back.

A stopped `EXPLAIN ANALYZE` of a write leaves nothing behind either way. On
Postgres its savepoint is rolled back and your own open transaction is as it
was — a read's too, since every analyze there runs inside one.

A canceled script unwinds through its own error handling — the query in flight
is aborted and every later `s.Query`/`s.Exec` fails immediately. A script that
loops without touching the database can still check `s.Canceled()`, and
`sdb.IsCanceled(err)` tells a stop apart from a real failure:

```go
r, err := s.Query("demo-sqlite", bigQuery)
if err != nil {
	if sdb.IsCanceled(err) {
		return nil // stopped by the user, not a failure
	}
	return err
}
```

## The browser workbench: `dbc web`

```sh
dbc web                      # serve on 127.0.0.1:8450 and open the browser
dbc web --no-open            # print the sign-in link instead
dbc web --listen 127.0.0.1:9000
```

`dbc web` is the TUI's workbench in a browser: connections and tables on
the left, a Monaco SQL editor, the results grid, the plan view, the log, and
the AI assistant. It runs statements through the same code the TUI does, so
the run slot, pinned sessions, cancel, history, explain and the assistant's
data rules behave the same in both. Beside query tabs it has
[script tabs](#script-tabs-in-dbc-web), which edit and run Go scripts, and
[pipeline tabs](#pipeline-tabs-in-dbc-web), which draw pipelines on a
canvas and preview and run them, and
[job tabs](#job-tabs-and-the-runs-view-in-dbc-web), which draw jobs — DAGs
of pipelines — beside the **Runs** view (`Alt+R`), every run drilled into,
and [design tabs](#the-query-designer), where a query is built on a canvas
and checked for correctness and speed as it grows. New to SQL? **✎ Learn**
(`Alt+L`) opens [an interactive SQL course](#learning-sql-in-dbc-web) beside
the editor.

**The top bar** is in groups: **▶ Run** with a **▾** for the other ways to run
(every statement, explain, explain analyze) and **■ Stop**; **+ New ▾** for a
query tab, a design, a Go script, a pipeline or a job, and for opening saved
ones; **⟲ History** and **◷ Runs**; then the **✦ Assistant**, **✎ Learn** and
light or dark. In a window of 1100 px or less the last two groups are rows of
**⋯**. Every row shows its key.

**Layout.** A draggable bar separates every pair of neighbouring sections:
the sidebar and the work column, Connections and Tables, the editor and the
results, the results and the log, and the work column and the assistant.
Double-click a bar to go back to the default size. `‹` beside Connections
(or `Ctrl+B` / `⌘B`, or dragging the sidebar's edge shut) folds the sidebar
away; the `›` tab left on the window's edge brings it back. Sizes and the
fold are saved with the layout. In a window under 700 px the sidebar is a
drawer instead: `☰` (or `Ctrl+B`) opens it over the editor, and a table's
preview, `Esc` or a press beside it closes it.

**Access.** It listens on loopback, and only a browser holding this launch's
secret can use it: dbc opens `…/login?s=<secret>` (and prints it), which
trades the secret for a session cookie. A restart signs every browser out;
use the new link. Scripts can send `Authorization: Bearer <secret>` (set it
with `--secret` or `DBC_WEB_SECRET`). Its API answers only dbc's own page
and clients that are not browsers: a call from any other page — another
site, or another port on this machine — is refused, even in a signed-in
browser. A `--listen` address off loopback is
allowed, with a warning — it is a local tool, not a team server. The port is
8450, or a free one when 8450 is taken.

**Query tabs.** (The TUI has them too — see [Query tabs](#query-tabs).) Each tab is its own workspace with its own pinned session,
so a `BEGIN` in one does not leak into another. `Alt+T` opens a tab, `Alt+W`
closes it (asking first when its session has a transaction open or settings
to lose), `Alt+1`…`Alt+9` switch, and a double-click renames.
A tab keeps its result tabs, each with its grid view (sort, hidden columns,
widths), and its plan while another is on screen — per connection, as in
the terminal (see
[Result tabs and the log](#result-tabs-and-the-log-per-connection)); a run
left going in the background marks its tab (● running, • done) and names its
log lines.

**Tab groups** gather tabs behind a short coloured chip, as ced's do.
With two or more tabs, the tabs are grouped by connection automatically,
each group named with an abbreviation of its connection's name
(`reporting-mysql` → `repm`; see the TUI's [Tab groups](#tab-groups) for
the rule). Rename an automatic group to keep it after its last tab leaves
the connection. Ungroup it to stop grouping that connection's tabs, until
you make a connection group for it by hand.
Right-click a tab → *Add to group…* to start one: an **ad-hoc** group
holds the tabs you put in it (a tab opened from one joins it), and a
**connection** group holds every tab on its connection or on one of its
other databases, including tabs that switch to it later. Click a chip to
fold its group down to the chip (`wip +2`), and right-click it to rename,
ungroup, close the group's tabs, or jump to one of them. Names are up to 8
letters or digits. Groups are saved with the layout and follow a
renamed connection. A tab whose first connect fails — a Postgres in Docker
while Docker is still starting — says it is not connected but stays in the
group it was opened in (and is saved there); showing it again, or a click
on the connection, tries again.

A tab's text is one of its database's **consoles** — the TUI's files (see
[Consoles](#consoles-and-multi-statement-buffers)), so the terminal and the
browser share each database's running SQL. The tab names its console after
its title. When the tab's connection lands on another database, the tab
saves its console and shows one of the new database's that no other tab of
the window is showing, or a new one, so two tabs on one database get two
consoles. `Alt+N` gives the tab a new console of its database, `Alt+C` moves
to the next one, **New query console** in a connection's right-click menu
opens a new tab on that connection with a new, empty console (the tab you
are in stays where it is), and right-clicking the tab lists the database's consoles
(and which tab shows each) with new, rename and delete. A rename or a delete
reaches every window; tabs showing a deleted console move to another. Saves
are checked against the file: if it changed since this tab loaded it (another
window, the TUI, an editor), it is not overwritten. The tab shows the file's
text instead and says so in the log, and `Ctrl+Z` brings your text back to
save over it. Another window's save shows up at once in a tab with no unsaved
edits to that console. A console keeps its caret, scroll and undo history in
the window for as long as the page is open, even while no tab shows it, so a
tab that comes back to it finds it as it was left. On the first start with consoles, each saved tab's
text moves into a console of its database (without overwriting one that
exists). The tab keeps its own copy too, so an older dbc still opens it.

Tabs, their connection and console, the pane sizes and light/dark are saved in
`~/.config/dbc/web.bytdb`; a reload keeps every tab's session, and its log:
dbc web keeps a window's last thousand log lines and the page draws them
again, each at its own time. They are also how the page catches up after
its event stream drops (a sleeping laptop, a burst of output it fell behind
on): the lines it missed are drawn once the stream is back. A saved tab
is shown by one browser tab of dbc web at a time: a second browser tab gets
the saved tabs the first is not showing, or a fresh one, with sessions of its
own. Closing a browser tab frees its tabs for the next one opened.

A browser tab with no page attached keeps its sessions for
`conn_idle_timeout` (an hour by default). After that its sessions are
released, rolling back any open transaction. If the page comes back and a
session held a transaction or other state, the log says what was lost.
If the browser tab was closed, rather than asleep or offline,
its result rows are released at the same time, to free their memory. The
result tabs stay, with their titles, pins and statements. If the tab is
brought back (reopen closed tab, a restored browser session), each shows
*Released* in place of its grid, and `r` (or `↻`) reruns it into the same
tab. Everything is forgotten after a day.

**Postgres in Docker…**, under **+** or in a connection's right-click menu,
starts a local PostgreSQL in a container and adds its connection; see
[Postgres in Docker](#postgres-in-docker).

**Dump database…** in a Postgres connection's right-click menu dumps it with
`pg_dump` from a dialog, as the TUI does; see
[Dumping a database](#dumping-a-database). The dump runs on the server in
the background, so the dialog closes once it starts. Its progress and outcome
reach every window's log over the event stream, and a reload doesn't lose
them.

**Adding connections.** The **+** beside *Connections* opens a menu:
**Add a connection…** and **Postgres in Docker…**. The first opens a form: name,
driver, the connection itself, [TLS](#tls), a **Label** and a **Color**
(see [Marking a connection](#marking-a-connection)), **Read-only**
(see [Read-only connections](#read-only-connections)), **Ask before**
(see [Asking before a risky statement](#asking-before-a-risky-statement)),
**Introspect** (how much of the
database dbc reads unasked: see
[Levels of introspection](#levels-of-introspection)), and whether the
assistant may see result rows (`ai_rows`). *Enter as* switches between **Fields** (host, port,
user, password, database and extra options, or a file for SQLite and bytdb)
and the whole **DSN** as text. From fields, dbc writes the DSN for you and
handles the quoting and escaping, so a password with `@`, `/` or spaces
needs nothing special. Options are `key=value` pairs separated by spaces
or `&` (for example `application_name=dbc` or `parseTime=true`). The password
may be a `${VAR}`; a `$` that is part of the password itself is typed `$$`. The TLS section shows for Postgres and MySQL, and its file
fields appear once a mode other than *disable* is picked. A relative path
there is relative to `~/.config/dbc`.
**Test connection** opens the DSN, pings it within `connect_timeout` and
closes it again, so nothing is saved until you choose to. It reports how long
the connect took, or the driver's error. For a SQLite or bytdb file that does
not exist yet, it says so rather than creating one. **Save** adds the
connection and switches the tab to it, whether or not it was tested. The
connection is kept in `~/.config/dbc/connections.toml`, not in your config
file, which dbc never rewrites. Every dbc reads it after the config file,
so the TUI, headless runs (`dbc -c name …`), `script`, `migrate` and
`explain` see these connections too. If the config file later defines the
same name, the config file's wins, with a warning. `connections.toml` uses
the same `[[connection]]` tables as the config file, so an entry can be
copied across (a Postgres or MySQL one with its `dsn` written out again: in
`connections.toml` it is encrypted, see below; `migrations` is a config-file
key only, and an entry carrying it is skipped there). You may edit it by hand, but dbc rewrites it whole on the
next change from the browser, so comments are not kept. A running `dbc web`
reads it only at startup. A DSN is stored as typed: write `${PGPASS}` and the
password stays in the environment instead of the file. Each dbc expands it
from its own environment, so set the variable wherever you run the TUI too.
A Postgres or MySQL DSN — inline password and all — is stored encrypted
(AES-256-GCM, `dsn = "enc:v1:…"`), with the key in
`~/.config/dbc/connections.key`, made on first use; both files are readable
only by you (`0600`). That keeps the passwords out of the file when it is
backed up, synced or shared on its own; it does not stop something running
as you, which can read the key too. Copy both files to move the connections
to another machine. Lose the key, and those DSNs have to be typed in again.
A SQLite or bytdb DSN is a file path and stays readable. A plain `dsn` (from
an older dbc, or written by hand) is encrypted the next time dbc starts.
The same key opens a config file's `enc:v1:` DSNs (see `dbc encrypt` under
[Configure connections](#configure-connections)): moving one without the
other leaves those unreadable too.
A DSN is never sent back to the browser. Connections that
an older `dbc web` kept in `web.bytdb` are moved to `connections.toml` the
first time it starts. Connections added this way show a muted `✎` before their
driver (the tab's connection is marked by the bar on its left; a dimmer bar
marks one another query tab, here or in another browser window, is on — hover
it to see which; those are the connections the tabs hold open on their
servers), and any
connection with TLS on says `· tls` beside its driver. To change one,
right-click it and pick *Edit…*: the same form, filled in. In fields, every
part of the saved DSN comes back except the password (a `${VAR}` password
does come back, since it names the secret rather than being it). Leave the
password empty to keep the saved one. If a DSN can't be split into fields
(several Postgres hosts, a MySQL unix socket), the form opens on the DSN
text instead and says why. As text, the DSN field starts empty. Leave it
empty to keep the saved DSN (for a test too), or type a new one; changing
the driver needs a new DSN. A rename keeps
the connection's place in the list and moves the saved query tabs that were
on it. To remove one, pick *Remove…*. *Disconnect*, on the row the tab is
on, takes the tab off the connection and keeps the connection in the list.
If the session has a transaction open, or settings or temp tables of its own,
it asks first, because disconnecting loses them; so does switching the tab to
another connection. The connection to the server closes when no other tab is
on it, and so does switching the tab to another connection, or closing the
tab: one no tab is on holds nothing on the server, and switching back to it
dials afresh (the log says "closed the connection to …"). Another of a
server's databases (`pg/analytics`) keeps the server's own connection open
until no tab is on any of its databases. A connection a tab is still on can't
be removed, renamed or given a new DSN until you switch that tab away;
whether the assistant may see its rows can be changed at any time. The
file's connections are changed in the file. The TUI has the same form —
`a` in its Connections pane (see
[Adding connections in the terminal](#adding-connections-in-the-terminal)).

**Keys.** The TUI's, bent where a browser keeps the chord for itself:

| Key | Does |
|---|---|
| `Ctrl+Enter` (`Ctrl+R`) | run the statement under the caret, or the selection |
| `Ctrl+Shift+Enter` | run every statement |
| `Ctrl+X` (nothing selected) · `Ctrl+Shift+X` | explain · explain analyze |
| `Ctrl+K` | stop the run (in the assistant: stop the answer) |
| `Shift+Alt+F` | format the selection, or the whole buffer (see [Formatting a query](#formatting-a-query)) |
| *name* `Tab` · `Alt+S` | expand the snippet of that name (SQL in a query tab, Go in a script tab) · the snippets dialog (see [Live snippets](#live-snippets)) |
| `Ctrl+P` · `Ctrl+E` · `Ctrl+O` | history · export · scripts |
| `Ctrl+S` | in a script tab, save the script |
| `Ctrl+I` | the assistant, and back (`Ctrl+A` stays select-all) |
| `Ctrl+Space` | suggestions (they also open as you type — see [Completion](#completion)) |
| `F8` | after a failed run: the caret to where the statement went wrong; in a script tab, the next finding |
| `F12` · `Shift+F12` · `F2` | on an alias, a CTE name or a column the query names: go to its declaration · list its uses · rename it (see [Go to definition, usages and rename](#go-to-definition-usages-and-rename)) |
| `Ctrl+Shift+[` · `Ctrl+Shift+]` | fold · unfold at the caret: each statement that spans lines folds to its first line of code (a comment above it stays, as its label), and so does each multi-line `(…)` inside it — a subquery, a CTE body opened on a later line. Also the gutter's arrows (hover the line numbers). The statements are the splitter's, so a folded statement is exactly what `Ctrl+Enter` on it runs. On a Mac `⌘⌥[` · `]` work too |
| right-click · `Shift+F10` | the editor's menu, the TUI's: **▶ Run** (labelled with what it runs — *statement 2/4*, *selection*), **▶ Run all**, **■ Stop**, **◈ Explain** and explain analyze; cut, copy, paste, select all, undo, redo; format; insert (or surround with) a snippet; history, suggest, ✦ ask; go to definition, usages, rename; fold, unfold, fold the other statements (all but the one clicked), unfold all; Monaco's command palette; the tab's consoles. A row that cannot run now is dim and says why |
| `Alt+T` · `Alt+W` · `Alt+1`…`9` | new tab · close tab · go to tab |
| `Alt+N` · `Alt+C` | new console · next console of the tab's database |
| `Alt+R` | every run of a job or a pipeline, drilled into (see [Job tabs and the Runs view](#job-tabs-and-the-runs-view-in-dbc-web)) |
| `Alt+D` · `Alt+Shift+D` | a new design tab: [the query designer](#the-query-designer) · the saved designs, to reopen one |
| `{` · `}` · `P` · `r` · `S` · `x` | in the results: previous · next result tab · pin · rerun its query into it · share with the assistant · close |
| `F2` · double-click a result tab | rename it (↻ keeps the name, another query run into the tab clears it; an empty name gives back its query's) |
| `Enter` · `y` · `Y` · `c` | in the grid: inspect the value · copy the value or range · the row · the copy menu |
| `/` · `n` / `N` | in the grid: find a cell by its text, any case, in every row and not only those drawn; `Enter` / `Shift+Enter` step, `Esc` closes · the next / previous match |
| `f` | in the grid: filter the rows in hand by a text; `Enter` keeps the filter, `Esc` clears it |
| `d` | in the grid: go to the row that a foreign key's value (`↗`) points to, in a result tab of its own |
| `→` · `←` · click its `▸` | on a table in the sidebar: open it to its columns, with their types and keys · fold it. `Enter` or a click on a column puts its name in the editor |
| `z` · double-click the results bar | give the results the whole column, but for three lines of the editor, and back. Dragging the bar under the editor, or `Alt+M` for the log, ends it too |
| `t` · `s` · `-` · `+` · `=` · `p` | in the grid: transpose · sort by the column · hide it · show every hidden one · fit it · over to the plan |
| `e` · `a` · `y` · `Y` · `m` · `s` · `b` · `A` · `p` | in the plan: explain again · analyze · copy as text · the engine's own output · as Mermaid · save as an image or PDF · open as a page · ask the assistant · back to the results |
| `Ctrl+Z` · `Ctrl+Shift+Z` · `Ctrl+A` | in the editor: undo · redo · select all |
| `Alt+L` · `Ctrl+B` | the Learn SQL pane · hide the sidebar, and back |
| `F6` · `Shift+F6` | the next · previous pane: the sidebar, the editor, the results, the log. The one reached is ringed until the next key; a folded one is passed over |
| `Alt+M` | fold the log to one line, its newest message, and back. In a window 600 px tall or less it starts folded, and an error opens it until a run succeeds |
| `F1` or `?` | the palette, as in the TUI: type what to do (`transp`, `docker`, `light`) or the name of a table, a connection, a console or a script, and `Enter` does it; what cannot run now is dim and says why. With nothing typed it is every key, and typing finds those too: what a key does (`copy`), the key itself (`ctrl+e`) or a heading (`plan`) |

On a Mac, `⌘` works wherever `Ctrl` is listed.

**What a browser adds.** Copy puts a real HTML table on the clipboard (the
browser writes `text/html` itself, so "copy for Teams" works over SSH too);
exports are downloads. Each is said in one line at the right of the status bar
(`copied 3×4 cells`, `downloaded result.csv`), which goes by itself; a failed
one stays until its ✕ or the next. The log has them all. The plan view is the interactive page's own, with
before/after comparison when you explain again (its header is one row here:
**▸ SQL** opens the statement and the `EXPLAIN` dbc sent); findings' SQL goes
into the editor with ⤓ Insert.

The grid's rows are compact, 22 px each. **Comfortable rows**, in its
right-click menu and in the command palette, makes them 28 px, which is easier
to read across and to hit with a finger; **Compact rows** puts them back. The
choice is kept for every result and the next visit. The buttons of the bars
around it take a click 24 px wide and tall in both.

**The assistant** (`Ctrl+I`, or ✦ Assistant) is the TUI's: the same agent,
the same data rule — rows only on connections with `ai_rows = true`, in the
grid's sort order, without its hidden columns — and the same conversation
archive, so a conversation had in either is offered in both. "✦ Ask" in the
grid's menu, the value inspector, the editor's right-click menu and the plan
drafts a question about what you are looking at; the plan's **✦ Send to
chat** (`A`) also sends the plan with every question until **✕ Stop
sending**, as the TUI's ✦ Chat does. Copilot sign-in runs in the
pane: dbc shows the device code, with buttons to copy it and open GitHub's
page.

**Scripts** (`Ctrl+O`, or **+ New ▾** → *Scripts, pipelines and jobs*) open the scripts browser: run, make,
rename or trash a script, or copy one of the built-in examples. Editing a
script opens a script tab — Go in Monaco, errors marked as you type, `sdb`
completion, `Ctrl+S` to save, and Run saves first. `s.Print` lines reach the
log and `s.Show` results the grid as they happen. See
[The scripts browser](#the-scripts-browser) and
[Script tabs in dbc web](#script-tabs-in-dbc-web).

`Ctrl+C` in the terminal stops the server; every tab's run is stopped and
its session released — anything left open is rolled back.

### The query designer

**+ New ▾** → **◇ Query design** (`Alt+D`), or a table's right-click **Design
a query from it**, opens a design tab: a query built on a canvas rather than
typed.
Tables come from the list on its left, with the tables one foreign key
from the design listed first. A click adds one, and a drag places it.
A table added is **joined by its foreign key** to what is already there,
and the edge says what the join does to the rows: `⋈ 1:N` is one customer
to many orders. A join can also be drawn by hand, by dragging a column
onto another table's column. Tick columns to show them. Click a column
for its menu: aggregates, *filter on it*, *sort by it*.

It is still a query tab. The SQL the design writes is the tab's editor
text, so `Ctrl+Enter` runs it into the grid, `Ctrl+X` explains it, and the
assistant and the history see it. **⇪ Query** opens it in a query tab, to
edit by hand. The design is saved with the tab.

**Saved designs.** A design kept only in its tab goes when the tab closes,
so closing one asks first. **⤓ Save as…** keeps it under a name instead.
The tab takes that name as its title, and every change is saved there as
you go, with no Ctrl+S to forget. **⤒ Open…** (`Alt+Shift+D`, or the tab
menu) lists the saved designs, with the connection, tables and SQL of
each. Enter opens one, on the connection it was designed on, and `Alt+D`
deletes one. Renaming the tab renames the design. Saved designs are kept
in `web.bytdb`, beside the tabs. If another window saves over or deletes
the design a tab keeps, that tab's next save is refused rather than
overwriting it. The tab then keeps its copy, unnamed, and the log says so.

**Opening a query as a design.** Right-click in a query tab and pick
**◇ Open as a design**. The statement Run would run (the selection, or
the statement under the caret) opens on the canvas in a new design tab,
where the guide and the story judge it. The import is faithful or it
refuses: the design it opens writes a statement that returns the same
rows. Some spellings are read in the designer's own terms, and the log
says so: `[NOT] EXISTS` over one table becomes *has any* or *has none*,
`x IN (SELECT …)` becomes *has any*, `a.x = b.y` in WHERE becomes a join,
`>= a AND < b` on dates becomes a range, year or day, and a GROUP BY with
no aggregate becomes DISTINCT. A *summarize* join opens back as one, so
its SQL can be edited by hand and reopened: a
`LEFT JOIN (SELECT key, aggregates FROM t … GROUP BY key) s ON s.key = …`
whose GROUP BY is exactly the key it joins on, with its columns read in the
forms the designer writes them (`s.sum_x` and `COALESCE(s.count, 0)` per
row, `sum(s.sum_x)` and the like when the query is grouped). With no
columns ticked, a design with a summary writes the other tables' stars
(`o.*`), never `*`, which would show the summary's key and count as well.
Those stars open back as no columns ticked, and a `*` over a summary is
refused. Anything a
design cannot express is refused, with the reason and its line. That
covers CTEs, UNIONs, window functions, any other derived table, CASE,
functions of a column, a column compared with an expression,
`NOT IN (SELECT …)` (a single NULL empties it, which *has none* would
not), and a RIGHT or FULL JOIN the designer would have to reorder.

**What it gets right by construction.** The SQL is regenerated from the
design on every edit and is never edited directly, so the design rules out
the usual hand-written slips:

- GROUP BY is exactly the plain columns whenever something is aggregated.
- A filter on an aggregate goes to HAVING.
- "Any of" filter groups are parenthesized.
- A value is checked against its column's type.
- A LIKE value's own `%` and `_` are escaped.
- *Contains*, *starts with* and *ends with* can **ignore case**, which
  means the same on every engine: `ILIKE` on Postgres and bytdb,
  `lower(x) LIKE lower(…)` on MySQL and SQLite. Unticked, a plain `LIKE`
  follows the engine's own rule: case matters on Postgres, SQLite ignores
  A–Z, and MySQL goes by the column's collation.
- Date filters are written as ranges an index can serve
  (`d >= '2024-01-01' AND d < '2025-01-01'`, never `EXTRACT(year …)`).
- "Count of orders" means the right thing through the joins:
  `count(DISTINCT o.id)` where a join repeats orders, and `count(o.id)`
  after a left join, where `count(*)` would count a missing order as one.

**Join kinds beyond SQL's four.** A join's label opens its inspector:

| kind | written as | for |
|---|---|---|
| ⋈ inner · ⟕ left · ⟗ full | `JOIN` · `LEFT JOIN` · `FULL JOIN` | the usual |
| ∃ has any | `WHERE EXISTS (…)` | "customers who ordered" — each customer once, however many orders; the table's filters go inside |
| ∄ has none | `WHERE NOT EXISTS (…)` | "customers who never ordered" — and unlike `NOT IN`, a NULL cannot empty it |
| Σ summarize | `LEFT JOIN (SELECT key, sum(…) … GROUP BY key)` | a child's totals beside its parent without repeating the parent's rows; a count with no children is 0 |

**The guide** checks the design as it changes, and every finding says
what the database will do and why that matters. Many findings come with a
fix you can apply (`Ctrl+Z` on the canvas takes it back) or a `CREATE INDEX`
to copy; dbc never runs one for you.

- *Is it right?*
  - **Fan-out**: `sum(o.total)` after joining payments adds each order's
    total once per payment. The fix summarizes payments, or tests for them
    instead of joining.
  - **Two one-to-many branches** that multiply each other (the chasm trap).
  - **A one-to-many join used only to filter**, which repeats rows. The
    fix is *has any*.
  - **A WHERE filter that silently turns a left join into an inner one.**
    The fix makes it inner, or moves the filter into the join.
  - **The hand-written anti-join**, `LEFT JOIN … IS NULL`. The fix is
    *has none*.
  - **Tables nothing joins**: every row pairs with every row. The fix finds
    the shortest path of foreign keys between them, bridge tables included.
  - **A limit without a sort**, or a sort that leaves ties for the limit to
    cut through. The fix adds the key as a tie-breaker.
  - **`<>` dropping NULLs**, **`BETWEEN` a day on a timestamp** missing
    most of the last day, **joined columns of different types**, and
    **joins on no key**.
- *Is it fast?*
  - **A big table read whole to filter it**, with the index to make.
    Equality columns go first, then the range. On Postgres a *starts with*
    needs an index in byte order: an ordinary index finds it only under
    the C collation, so in any other (the usual `en_US.UTF-8`) the index
    to make is `(col text_pattern_ops)`. That index cannot serve a range
    or a sort on the column, and the rules count it that way. On SQLite,
    whose LIKE ignores the case of A–Z, only a `COLLATE NOCASE` index
    serves a *starts with* (an index on a column declared `COLLATE NOCASE`
    is one already). SQLite keeps no row estimates, so there the ⚡ says
    it rather than this rule. An index that keeps a column in another
    collation than its own, like `(ref COLLATE NOCASE)` on a plain `ref`
    or `(ref COLLATE "C")` on an `en_US` one, serves only that *starts
    with*. `=`, ranges, sorts and joins compare in the column's own
    collation, so they still need an index without the `COLLATE`.
  - **A join to a big table with no index on its columns.** Postgres never
    indexes a foreign key's columns by itself.
  - **A leading-wildcard LIKE**, or a *starts with* that ignores case,
    which an index on the column cannot serve either. On Postgres the fix
    is a trigram index, and the rule is quiet when a GIN or GiST index
    already covers the column. On MySQL the fix is an index on
    `lower(x)`, or matching case when the column's collation already
    ignores it.
  - **A top-N with no index in that order.**
  - **A deep OFFSET**, where keyset paging is the alternative.
  - **"Any of" across columns**, and **a result that is a whole big
    table**.

These rules speak only on evidence. Index rules need the engine's index
list, which bytdb lacks. Size rules need its row estimates, which SQLite and
bytdb lack. On such engines those rules stay quiet rather than guess.

**The engine's own view.** When the design is valid, dbc asks the engine to
plan it. This is EXPLAIN without ANALYZE, so the statement is planned and
never run. Each card shows how the plan reads that table (*full scan
~1.2M* or *index orders_pkey*), the bar shows the estimated rows and
cost, and the explain package's findings join the guide. The plan is
written from the design, never taken from the request, so the route cannot
be used to EXPLAIN ANALYZE, that is to run, anything else.

**The story** (its own tab) tells the query back in plain words, from the
same plan the SQL is written from:

> Start from `customers` (`c`). Join each `c` row to its `orders` (`o`) —
> possibly many each, so from here on there is a row per `o`; `c` rows with
> none are left out. Summarize `payments` (`p`) per `o` first — the total of
> `p.amount` — and attach it as one row per `o`, so nothing is repeated.

The cards say the same at a glance: ★ is the table the query starts from,
◆ is "each result row is one of these", × is "its rows repeat", and ⚡
marks a column an index starts with. A dimmed ⚡ means that index serves
only some filters. On Postgres, an ordinary index cannot serve a *starts
with* and a `text_pattern_ops` index cannot serve a range. On SQLite, only
a `COLLATE NOCASE` index can serve a *starts with*. On either engine, an
index in another collation than the column's own serves no `=` or range.
Its tooltip says which filters it serves.

The rules, the SQL and the story live in the `designer` package (pure Go,
tested without a database). The page only draws and edits; it decides
nothing about the query.

### Learning SQL in dbc web

**✎ Learn** in the toolbar (`Alt+L`) opens **Learn SQL**, an interactive SQL
course, in a pane beside the editor (where the assistant goes: one of the
two at a time). It runs from a first `SELECT` through filtering, sorting,
aggregates and `GROUP BY`, joins, subqueries, set operations, `CASE` and the
string, date, number and JSON functions, CTEs (recursive ones too), window
functions, `INSERT`/`UPDATE`/`DELETE`, upserts and `RETURNING`, tables
and how to design them, views, indexes and triggers, and transactions, then ends with mixed problems. That is
14 chapters, 42 lessons and 161 exercises.

```
┌ ☰ Learn SQL ─────────── 12 / 161 ✓ ✕ ┐
│ 2.1 Filtering rows with WHERE        │
│ prose, and examples: ▶ Try ⤓ Insert  │
│ ┌ Exercise 2.1.1 ──────── ✓ solved ┐ │
│ │ ✎ Open in editor ✓ Check Hint …  │ │
│ │ ✗ Expected 5 rows, got 7. …      │ │
│ └──────────────────────────────────┘ │
├ ‹ Prev     ⟲ Reset the shop   Next › ┤
```

Every lesson queries the same small shop, **Bean & Leaf**: categories,
products, customers, orders, order items, employees and reviews, with NULLs,
self references and unmatched rows where the lessons need them. Opening the
pane adds a SQLite connection for it, `learn-sql`. Its file is in the OS
cache directory (`learn-sql.db` beside the bytdb demo). It lives in memory
only, never in `connections.toml`, so the TUI doesn't list it. Once the
file exists, `dbc web` lists it from the start, so a Learn SQL tab
reconnects after a restart.

How an exercise goes:

1. **✎ Open in editor** switches to the **Learn SQL** query tab (made the
   first time) on `learn-sql`, with the exercise as a comment in its editor.
   It is dbc's own editor, so completion, Explain, history and the grid all
   work as on any connection.
2. Write the query and run it with `Ctrl+Enter`. The result lands in the
   grid as usual.
3. **✓ Check** grades what the editor holds. dbc runs it on a **fresh
   in-memory copy** of the shop, runs the exercise's solution on another,
   and compares the two results. Columns are compared by count, and by name
   only where the exercise says names count. Rows are compared as a set
   unless the order counts. Numbers compare by value, so `3` matches
   `3.0`. A mismatch says what differs: the row or column count, rows
   missing or not expected, the right rows in the wrong order, the
   database's error with a word on what it usually means. *Your result* and
   *Expected* unfold below it. An exercise about changing data (an
   `UPDATE`, a `CREATE TABLE`) is graded on the change: queries run after
   your SQL and after the solution must agree, and a change you never
   `COMMIT` doesn't count. Where the order counts, the query has to ask for
   it: rows that come out right with no `ORDER BY`, or with ties it leaves
   open, are refused as luck. Some exercises want a construct (`LEFT JOIN`,
   a window function), and their prompts say so.

**Hint** shows the next hint, **Expected result** shows the rows to aim for,
and **Show solution** asks first. **▶ Try** on an example runs it in the
Learn SQL tab without touching your editor. **⤓ Insert** puts it in the
editor for you to change. Moving to another exercise keeps what you wrote
for the last one, and coming back brings it back.

On `learn-sql` and in a check, `"USA"` in double quotes is a column's name
and never text, as in Postgres. SQLite normally lets it pass for `'USA'`,
which hides the mistake (the connection is opened with `_dqs=0`).

A check never reads or changes `learn-sql`, so an experiment can't fail a
right answer. When you've broken the shop anyway (a table dropped, every row
deleted), **⟲ Reset the shop** drops whatever is there and seeds it again,
in one transaction. A tab with a transaction open on it makes the reset
wait briefly, then refuse, naming the cure (`COMMIT` or `ROLLBACK` there).

Progress (each exercise's ✓ and your last answer) is kept in `web.bytdb`
with the tabs. **☰ Learn SQL** lists the course with ✓ solved, ○ tried and
· not yet per exercise. **Forget my progress…** at its foot starts over.

The lessons are Markdown files with TOML front matter in
`learn/content/lessons/`, ordered by `learn/content/course.toml`.
`learn/AUTHORING.md` describes the format, and `go test ./learn/` checks
every lesson: each solution passes its own check, each example runs, and
each ordered exercise's order is total.

### As a macOS app

```sh
./mac-install.sh     # from a checkout: builds it, installs ~/Applications/dbc.app
curl -fsSL https://raw.githubusercontent.com/rohanthewiz/dbc/main/mac-install.sh | bash
```

`dbc.app` is `dbc web` in a window of its own rather than a browser tab: a
small Swift/WebKit shell ([`macapp/DbcApp.swift`](macapp/DbcApp.swift))
around a bundled dbc. It needs the Xcode Command Line Tools
(`xcode-select --install`) for `swiftc`; Go comes from your `PATH`, or the
script fetches the version `go.mod` asks for into `~/.local/go`. Run from a
checkout, the script builds that checkout as it is. Piped from curl, it
keeps a clone of `main` in `~/.dbc-src` and resets it on every run. The app
is built on your Mac and signed ad hoc, not downloaded, so there is nothing
to notarize. Re-run the script to update it. `DBC_APP_DIR` and
`DBC_APP_NAME` change where it goes and what it is called (the script's
header lists the rest).

Each launch starts its own `dbc web` on a free loopback port with a secret
of its own, waits for `/api/v1/health`, and signs its window in, so a
`dbc web` in a terminal keeps working beside it. The server gets your login
shell's environment (`$SHELL -il`), as a terminal would. That makes the
assistant's agents findable on `PATH`, and `${PGPASS}` in a DSN and
`ANTHROPIC_API_KEY` resolve as they do there. It starts in your home
directory, so `~/dbc.toml`, then `~/.config/dbc/config.toml`, is the config.
Everything else (connections, history, conversations, tabs and layout) is
the same `~/.config/dbc` every dbc uses. Only one `dbc web` can save tabs
at a time, though: whichever of the app or the terminal starts second warns
in its log and does not save them.

Downloads go to `~/Downloads`. The plan's standalone page opens in a second
window, and links off the workbench (GitHub's Copilot sign-in page, say)
open in your browser. **View ▸ Open in Browser** signs your browser in to
the same server. **View ▸ Show Log** opens `~/Library/Logs/dbc/dbc-web.log`,
the server's console (the previous launch's is `dbc-web.log.1`). ⌘Q stops
the server as `Ctrl+C` would. If the app crashes or is force-quit, the
server notices its stdin close and shuts down the same way. The app never
leaves a server behind.

## Scripting in Go

> New to scripts, pipelines and jobs? [The scripting and ETL tutorial](docs/scripting-and-etl-tutorial.md)
> builds a small warehouse load end to end, one layer at a time. To follow it
> interactively, `dbc tutorial init` makes a workspace for it; then
> `dbc tutorial step N` shows lesson N, `--run` does it for you, and
> `dbc tutorial check N` says whether it worked (with a hint when it didn't).

A script is a plain Go file defining one function:

```go
//go:build ignore

// Count the cats at each minimum age.
package main

import "github.com/rohanthewiz/dbc/sdb"

func Run(s *sdb.S) error {
	for _, minAge := range []int{1, 3, 5} {
		r, err := s.Query("demo-sqlite",
			"SELECT id, name, breed, age FROM cats WHERE age >= ? ORDER BY age", minAge)
		if err != nil {
			return err
		}
		s.Print("min age %d → %d cats", minAge, len(r.Rows))
		s.Show(r) // lands in the TUI results table
	}
	return nil
}
```

Scripts live in `~/.config/dbc/scripts`, beside the consoles and the
history, unless the config sets `scripts_dir`. A relative `scripts_dir` is
relative to the config file that sets it, not to the directory dbc starts
in, so the TUI from any directory, `dbc web` and dbc.app all read the same
scripts. `~` and `${VAR}`s are expanded. The directory is made on the first
save. `dbc scripts` prints the directory and lists what is in it, and the
scripts browser names it in its title.

Scripts are interpreted at runtime (via yaegi) — no compile step, edit and
re-run. The full Go standard library is available. `os.Getenv` sees the
environment of the dbc that runs the script (the shell's for headless and
the TUI, `dbc web`'s own for a script run in the browser), copied when the
script starts: a script's `os.Setenv` changes only its own copy. The same
holds for `go.*` nodes and plugins. The `//go:build ignore`
line just keeps `go build` from compiling script files if they live inside a
Go module; dbc runs them regardless.

A script is an ordinary file, so it can be written anywhere: in dbc web's
script tabs, in your own editor from the TUI, or in vim and committed to a
repo of its own. Every save is revision-checked against the file, so a
change made elsewhere (another window, the TUI, an editor) is a conflict to
resolve, never silently overwritten.

### The scripts browser

`Ctrl+O` (or ƒ Scripts on the TUI's toolbar, **+ New ▾** in dbc web) opens it,
in the TUI and in dbc web alike:

```
┌ Scripts · ~/.config/dbc/scripts ─────────────────────── [+ New] ┐
│ ⌕ filter                                                         │
│ copy_mytable.go   Copy myschema.mytable from ProdDr to dev   2h  │
│ nightly_report.go Export yesterday's orders as HTML          3d  │
│ ─ Examples ───────────────────────────────────────────────────── │
│ copy_table.go     Copy a Postgres table from one connection…     │
│ loop_params.go    …                                              │
│ ─ Trash (2) ▸ ────────────────────────────────────────────────── │
└──────────────────────────────────────────────────────────────────┘
```

- **Scripts** — yours, by name, each with its description (the comment
  above `package main`, to its first sentence) and age. With none yet,
  the section lists the **templates** instead: blank, query and show, a loop
  over parameters, copying a table, exporting a report. A template's
  connection names are filled in from your config, the current connection
  first.
- **Examples** — the samples in the repo's [`scripts/`](scripts/), built
  into the binary, so a fresh install has them with no checkout. They are
  read-only: Enter makes your own copy, which opens for editing. Headless,
  `dbc script loop_params` runs the built-in copy as it is.
- **Trash** — folded. Trashing asks nothing, because it moves the file into
  `<scripts_dir>/.trash/` (the newest 50 are kept), and Enter on a trashed
  script restores it, offering another name if the old one has been taken
  since.

Enter on a script runs it, as Ctrl+O always has. New, duplicate and
copying an example ask for a name, write the file, then open it for
editing. The rest:

| | TUI | dbc web |
|---|---|---|
| run · edit | `Enter` · `e` (or double-click) | `Enter` · `Shift+Enter` (or ▶ · ✎) |
| new from a template | `n` (or `+ New`) | `Alt+N` (or `+ New ▾`) |
| duplicate · rename | `d` · `r` / `F2` | ⋯ Duplicate… · `F2` |
| trash | `Del` / `x` | `Ctrl+Delete` (`⌘⌫`) |
| copy the path | `y` | ⋯ Copy path |
| filter | `/` (Esc or Tab back to the list) | type — the filter has the focus |
| unfold the trash | `t` (or click its heading) | click its heading |

In the TUI a right-click on a row has these as a menu; in the web, ⋯ on a
script's row does. The keys differ because the web's filter keeps the focus,
so bare letters would type into it, and a terminal does not reliably pass
`Shift+Enter` or `Ctrl+Delete` through.

### Script tabs in dbc web

Edit (or New) opens the script in a **script tab**: the editor in Go mode,
with the grid and the log beside it as for a query.

- **Run** (`Ctrl+Enter`, ▶ Run) saves first, then runs the file, so what
  runs is what is on disk and what `dbc script` would run. A save that does
  not land stops the run. `■ Stop` / `Ctrl+K` stops it as any run.
- **Save** is explicit: `Ctrl+S` or ⤓ Save. A script never autosaves, but
  unsaved edits are kept in the browser, so a reload does not lose them.
  Each browser tab keeps its own: two tabs editing one script never take
  each other's unsaved text, and a tab that was closed with unsaved edits
  hands them to the next tab that opens the script. The
  tab reads `▷ name.go ●` while it has unsaved changes, and closing it asks
  whether to save, discard or keep it open. If the file changed on disk
  meanwhile, the save is a conflict: the file's text loads as one undoable
  edit, and `Ctrl+Z` brings yours back to save over it.
- **Errors as you type.** 600 ms after you stop typing, the unsaved text is
  checked (as `dbc script --check` does) and the errors are marked on their
  lines; the header adds `· 1 error`. ✓ Check also lists them in the log.
- **Completion and hover** for the `sdb` API (`s.`, `sdb.`, the fields of a
  `Result`, `CopyOpts` or `WriteOpts`), with signatures and doc comments,
  and connection names inside a connection argument (`s.Query("…`).
- **Go snippets.** A [snippet](#live-snippets) saved as Go expands here:
  type its name and `Tab` (`iferr⇥`, `qry⇥`), or `Alt+S` to pick one. The
  completion list offers them as you type a word, as in a query tab.
- A script names its own connections, so a script tab is never connected:
  a click on a connection in the sidebar puts its name in at the caret (in
  the script itself: while the tab is still opening the click only says so,
  and a query tab's console is never typed into), and Run's ▾ menu (run
  all, explain) and the rows box are hidden.
- **Several results.** Each `s.Show` is kept (the newest 20 of a run) in
  the one result tab the run lands in (see
  [Result tabs](#result-tabs-and-the-log-per-connection)), and
  "Result 1 · 2 · 3" on the results bar switches between them. Copies,
  exports and the assistant follow the one shown.
- **The assistant** is asked about the script: it gets the whole file as
  Go, the configured connection names and drivers, the tables its SQL names,
  and the last run's error or shown result when that run was this script.
  The first script question of a conversation also sends a summary of the
  `sdb` API (signatures and one line each), so answers call the real
  methods. Go in answers gets ⤓ insert, into the script at the caret.

Double-click the tab to rename the script. One script has one tab; opening
it again goes to that tab.

### Editing scripts from the TUI

`e` in the browser suspends the TUI and opens the script in `$VISUAL`, else
`$EDITOR`, else `vi`. The value is split on spaces, so `EDITOR="code -w"`
works (the editor must wait until the file is closed). When it exits, the
TUI comes back, logs whether the file changed, checks it and logs each
problem as `~/…/name.go:6:9: undefined: x`. The browser then reopens on the
script, so Enter runs it. An editor that is not on `PATH` is said in the log,
and nothing is suspended. As in dbc web, a script that shows several
results keeps them (the newest 20): "Result 1 · 2 · 3" on the results
title switches between them, by a click or `[` / `]` in the grid.

After a script run the assistant is asked about that script, as a dbc web
script tab asks: the file's source as Go, the connection names and drivers,
the tables its SQL names, the run's error or shown result, and on the
conversation's first script question the `sdb` API summary. This lasts until
you are back in the editor — an edit or a caret move there, or a run of a
statement, makes the statement under the caret the subject again. The chip
above the assistant's input says which one goes.

### Checking without running

`dbc script --check NAME` checks a script without running any of it (not
`Run`, not `init()`): syntax, that it is `package main` with a
`func Run(s *sdb.S) error`, and the interpreter's compile pass (undefined
names, type mismatches, an import other than the standard library and
`sdb`). It also warns about the map-assignment quirk below. It is the same
check both UIs run after an edit. yaegi is not the Go compiler, though: only
the first compile error is reported, and an unused variable or import
passes. See [Scripts headless](#scripts-headless).

### The `sdb.S` API

| Method | Purpose |
| --- | --- |
| `s.Conns() []string` | Configured connection names |
| `s.Query(conn, sql, args...) (*sdb.Result, error)` | Run a query with params |
| `s.Exec(conn, sql, args...) (int64, error)` | Run a statement, get rows affected (its rows, if any, are dropped) |
| `s.DB(conn) (*sql.DB, error)` | Raw `database/sql` handle — transactions, prepared stmts, anything |
| `s.Explain(conn, sql, analyze) (*sdb.Plan, error)` | The plan, as `Ctrl+X` sees it: `p.Text(sdb.PlanText{Insights: true})`, `p.Insights`, `p.Root` — see [`scripts/plan_check.go`](scripts/plan_check.go) |
| `s.Show(r)` | Push a result to the results table (stdout when headless), every result set of it |
| `s.Print(format, args...)` | Log to the TUI log pane (stdout when headless) |
| `s.Export(r, format, path)` | Export a result (that one set, not `r.More`); empty path → clipboard; a relative path is in `files_dir` |
| `s.Path(p) string` | Where file `p` is: a relative path in `files_dir`, `~/` and absolute as written — open your own files through it |
| `s.Canceled() bool` | True once the user has stopped this run |
| `s.Ctx() context.Context` | The run's context, for `select` on `Done()`. A script run in the TUI or dbc web that never looks at it, nor passes it to a call, cannot be stopped: a minute after Stop its tab is freed and the run lands as stopped, while the script runs on in the background, holding what it holds, until it returns or dbc exits |
| `sdb.IsCanceled(err) bool` | Tells a stop apart from a real query failure |

`sdb.Result` gives you `Columns []string`, `Rows [][]string`, `Raw [][]any`,
`Duration`, and `Affected`. Use the placeholder style of the target driver
(`$1` postgres/bytdb, `?` mysql/sqlite).

A statement can return several result sets: a MySQL `CALL monthly_report()`
whose procedure runs three `SELECT`s returns three. The Result is the first,
`r.More` holds the rest, and `r.Sets()` is all of them in order. `s.Show(r)`
shows every set, each as a result of its own, the way a run from the editor
lands them in tabs. Don't loop over `r.Sets()` to show them: the first pass
(`r` itself) already shows them all, so the loop shows the rest twice. To
show one set, show `r.More[i]`, which has no sets of its own. `s.Export`
writes only the result it is given, so export the sets one by one:

```go
r, err := s.Query("my", "CALL monthly_report()")
if err != nil {
	return err
}
s.Show(r) // all three
for i, set := range r.Sets() {
	if err := s.Export(set, "csv", fmt.Sprintf("report-%d.csv", i+1)); err != nil {
		return err
	}
}
```

`s.Exec` is for a statement's effect. It returns the rows affected and
drops any rows the statement returns, so a `SELECT` gives 0. The exception
is a statement whose rows Postgres counts in its command tag: `FETCH 10
FROM cur` gives the rows it fetched, even past `max_rows`, and an `EXECUTE`
of a prepared `SELECT` gives its row count.

#### Files

Open every file a script reads or writes through `s.Path`:

```go
f, err := os.Create(s.Path("exports/orders.csv"))
```

A relative path is in `files_dir`: your home directory unless the config
sets it, the same directory a pipeline's file nodes use. Whatever runs the
script, `dbc script` in a shell, the TUI, dbc web, a schedule (a
`go.action` or `script.run` node) or dbc.app, `"exports/orders.csv"` is the
same file. A bare `os.Create("orders.csv")` would land in that process's
working directory instead: the shell's, or wherever dbc web was started.
`~/…` and absolute paths are left alone. In a `go.action` or `script.run`
node, `files_dir` is the run's: a script that runs a pipeline with
`sdb.PipelineOpts{FilesDir: …}` sends the node's own files there too,
with the run's file nodes'. `s.Export` already goes through
`s.Path`, so `s.Export(r, "csv", "orders.csv")` writes to `files_dir`;
print `s.Path("orders.csv")` to show where. `s.Export` creates missing
directories, as `csv.write` does. `s.Path` only names the file, so before
writing into a directory that may not exist yet, make it with
`os.MkdirAll(filepath.Dir(p), 0o755)`. That includes `files_dir` itself
when the config names one that hasn't been made. A host that sets no
`files_dir` (a test's bare session) leaves relative paths relative to the
working directory.

#### The DDL log

Every DDL statement a script runs is logged where `s.Print` lines go (the
connection's log in the TUI and dbc web; stdout or stderr headless) just
before it runs, verbatim. That means `CREATE`, `ALTER`, `DROP`, `TRUNCATE`,
`RENAME`, `COMMENT`, `GRANT` and `REVOKE`. It is always on, and a script
cannot turn it off:

```
DDL local: CREATE TABLE IF NOT EXISTS staging (id int PRIMARY KEY, body text)
DDL local: DROP TABLE nope
DDL local failed: SQL logic error: no such table: nope (1)
```

It covers `s.Query` and `s.Exec`, and each statement of a multi-statement
`Exec`. It also covers what `s.Copy` and `s.Writer` run to prepare a
destination: a `Create`'s `CREATE TABLE`, a `Truncate`, and a Writer's
`Setup`. A `Query` or `Exec` that fails adds a `failed` line, because a
script may carry on past the error. Logging before the statement rather than
after it means a long `CREATE INDEX`, or an `ALTER` waiting on a lock, shows
up while it is still running. It has limits:

- It works from each statement's first keyword, so DDL inside a function
  body or a Postgres `DO` block is not seen.
- Statements run through the raw `s.DB` handle are not logged.
- On SQLite and MySQL a `Truncate` runs as a `DELETE`, which is not DDL, so
  it adds no line.
- `dbc copy` is not a script and logs nothing.

Sample scripts live in [`scripts/`](scripts/): parameter loops, multi-host
sweeps, CSV/HTML report generation, and copying tables between connections.
They are the browser's Examples.

### ETL across connections

Scripts can move rows between connections, on the same engine or different
ones (Postgres, MySQL, SQLite, bytdb, in any pairing). Copying a table from
one Postgres to another is one call:

```go
st, err := s.Copy("prod-pg", "local-pg", "public.orders", sdb.CopyOpts{
	Create: true, Truncate: true, ProgressEvery: 250_000,
})
s.Print("%s", st) // copied 500000 rows prod-pg:public.orders → local-pg:public.orders in 886ms at 564334 rows/s (direct COPY)
```

`"prod-pg"` and `"local-pg"` are connection **names**, not DSNs: the same
names as in the connections list, from the config file's `[[connection]]`
entries (see [Configure connections](#configure-connections)) or from
`~/.config/dbc/connections.toml` (connections added in the TUI or dbc web).
The DSN, its `${VAR}` expansion and the TLS settings all come from that
entry. A script has no way to define a connection of its own. The name
also gives the driver, which decides how the rows move (below). Each
connection's pool opens on first use, and a name dbc doesn't know fails with
`unknown connection`.

On Postgres and MySQL, `<conn>/<database>` names another database on the
same server, with the connection's credentials and TLS settings. For example,
`s.Copy("prod-pg/reporting", "local-pg", …)` reads from the `reporting`
database through `prod-pg`. A configured connection whose name matches
exactly always wins.

| Method | Purpose |
| --- | --- |
| `s.Copy(src, dst, table, sdb.CopyOpts{…}) (sdb.CopyStats, error)` | Copy a table (or query) from one connection to another |
| `s.Reader(conn, sql, args...) (*sdb.Reader, error)` | Stream a query's rows: `for rd.Next() { row := rd.Row() }`, then `rd.Err()` |
| `s.Writer(conn, table, cols, sdb.WriteOpts{…}) (*sdb.Writer, error)` | Load rows in one transaction: `w.Write(row)` …, `w.Close()` commits, `defer w.Abort()` |

`sdb.CopyOpts` fields: `To` (destination table, default the same name),
`Columns`, `Where` + `Args`, or a whole `Query` instead of a table; `Create`
(make the destination when missing), `Truncate` (empty it first);
`Transform func(row []any) ([]any, error)` to edit each row in Go (return
`nil` to skip it); `ProgressEvery` (print the running count) or `Progress`
(your own callback); `BatchSize`. `sdb.WriteOpts` has `Setup` (statements
run first, in the load's transaction), `Truncate` and `BatchSize`.

How it moves the rows:

- **Postgres → Postgres** with no `Transform` and no `Args` streams
  `COPY (SELECT …) TO STDOUT` straight into `COPY … FROM STDIN`. The rows are
  never decoded, so it is lossless for every type both servers know (arrays,
  jsonb, ranges, enums) and runs at the speed of the servers and the network.
  `COPY` cannot take bind parameters, so `Args` goes row by row.
- **Into Postgres** otherwise: `COPY … FROM STDIN` in text format, so the
  server parses each value as it would a literal — `"42"` from MySQL loads
  into an `integer`. Besides what a `Reader` yields, a `Transform` or a
  `Writer` may hand over a Go slice (an array: `[]string` into `text[]`,
  `[][]int` into `int[][]`), a map or struct (JSON, for `jsonb`), a
  `time.Duration` (an `interval`), a pointer (`nil` is NULL), or an
  `sql.NullString` or other `driver.Valuer`.
- **Into MySQL, SQLite or bytdb**: multi-row `INSERT` batches (500 rows,
  fewer for wide tables), the full-batch statement prepared once.

The destination loads in **one transaction**, together with `Create` and
`Truncate`. A failed, stopped (`Ctrl+K`) or panicking copy leaves it as it
was: the old rows still there, a table it was creating not created. Two
engines can't do DDL that way: on bytdb and MySQL the `CREATE TABLE` runs
just before the load, so a failure there can leave an empty new table, but
never a partial one. MySQL's `Truncate` is a `DELETE`, since its `TRUNCATE`
commits on the spot. So is Postgres's when source and destination are the
same database (one connection, or two names for it): `TRUNCATE`'s lock
would stall the copy's own read of the table, so a table copied onto itself
to rewrite it through a `Transform` works — at `DELETE`'s speed on a big
table.

A `Query` may be a write with `RETURNING`, which makes the copy a move:

```go
st, err := s.Copy("prod-pg", "archive-pg", "", sdb.CopyOpts{
	Query: "DELETE FROM jobs WHERE finished_at < now() - interval '90 days' RETURNING *",
	To:    "jobs_archive", Create: true,
})
```

From Postgres, the source's change commits only after the destination's load
has. A copy that fails, even at the load's final commit, leaves the rows
where they were. MySQL, SQLite and bytdb commit the write as it runs, before
the load. A write without `RETURNING` has nothing to copy and is refused
before it runs.

Reading from Postgres pins the settings that shape a value's text —
`DateStyle` to ISO, `IntervalStyle` to `postgres`, `extra_float_digits` to
exact — for that read only. A copy between two servers configured
differently (one with `DateStyle = 'SQL, DMY'`, say) then moves dates,
intervals and floats unchanged rather than swapping day and month. A
`Query` may end in `;` or a comment, but holds one statement.

`Create` copies a Postgres table to Postgres with its exact column types,
`NOT NULL`s and primary key. Between other engines each column gets a broad
type (integer, float, numeric, boolean, date, timestamp, bytes, or text) and
the source's primary key, where it can be read. A Postgres `Query` copied
to Postgres keeps each column's type name but not its length or precision
(`varchar(80)` becomes `varchar`), and a user type — an enum, a
composite — becomes `text`, since it may not exist on the destination.
Defaults, sequences, other indexes and constraints are not copied. bytdb requires a primary key, so to
copy a query into bytdb, create the table first. bytdb has no exact decimal
type, so a numeric column created there is `double precision`: values with
more than about 15 significant digits get rounded. To keep every digit,
create the table yourself with a `text` column. That works from Postgres
and MySQL, whose numerics arrive as text, but not from SQLite.

A `Reader` that is closed or aborted before its last row stops its query
on the server. Without that, a loop that breaks after 50 rows would still
wait for the whole table. This also covers a pipeline Preview and
`rows.limit`. A query that writes (`DELETE … RETURNING`) is the one
exception: it is read to the end and committed, so its work is kept.

A `Reader` has no `max_rows` cap and keeps values typed: `int64`,
`float64`, `bool`, `string`, `time.Time`, `[]byte` for binary columns, `nil`
for NULL. Postgres `numeric`, `uuid`, intervals, arrays and ranges arrive
in their text form, the same from every server (ISO dates, exact floats). A
`Reader` or `Writer` a script leaves open is closed, or rolled back, when
`Run` returns. A Writer is never committed unless the script calls `Close`.
[`scripts/copy_table.go`](scripts/copy_table.go) shows all three levels, up
to a join across two connections. To copy a single table, with no script,
use [`dbc copy`](#copy-headless).

One interpreter quirk: yaegi silently drops a two-value assignment into a map
element. `m[k], _ = v.(string)`, `m[k], _ = other[k]` and `m[k], _ = f()`
store nothing, and `m[k], _ = <-ch` panics. Assign to a variable first, then
store it in the map. Present in yaegi v0.16.1 and on master as of 2026-10;
tracked upstream in
[traefik/yaegi#1655](https://github.com/traefik/yaegi/issues/1655).

### Pipelines

A pipeline is the ETL above as data: **fragments** in order, each a tree of
**nodes** — one source, transforms along the way, sinks at the leaves — or
a single rowless action. Inside a fragment rows move in **batches** (1000
by default): the source yields one, each transform reshapes it, each sink
loads it, and the sinks commit together at the fragment's end, so a
fragment is all-or-nothing per sink. Nothing passes between fragments but
what the sinks committed and a few named values, which is what makes a
fragment restartable on its own and a pipeline readable from any SQL
console. Pipelines live in `~/.config/dbc/pipelines/<name>.json` (or
`pipelines_dir` in the config, resolved like `scripts_dir`):

```json
{
  "name": "clean-and-load",
  "params": { "min_age": { "default": "2", "doc": "The youngest cat to take" } },
  "fragments": [
    { "name": "clean", "batch": 500,
      "nodes": [
        { "id": "src",  "plugin": "sql.read",     "cfg": { "conn": "demo-sqlite",
            "query": "SELECT id, name, breed, age FROM cats WHERE age >= ${min_age}" } },
        { "id": "tidy", "plugin": "go.transform", "cfg": { "code": "func Apply(b *sdb.Batch) (*sdb.Batch, error) { … }" } },
        { "id": "dst",  "plugin": "sql.write",    "cfg": { "conn": "demo-sqlite", "table": "cats_clean", "create": "true", "truncate": "true" } },
        { "id": "peek", "plugin": "preview",      "cfg": { "rows": "20" } }
      ],
      "edges": [ ["src", "tidy"], ["tidy", "dst"], ["tidy", "peek"] ] },
    { "name": "stamp",
      "nodes": [ { "id": "log", "plugin": "sql.exec", "cfg": { "conn": "demo-sqlite",
          "sql": "INSERT INTO pipeline_log VALUES ('clean', ${frag.clean.rows}, datetime('now'))" } } ] }
  ]
}
```

A node is a **plugin** with a config; every value is a string, and `${…}`
in one is a parameter (`${min_age}`) or a value an earlier fragment
published (`${frag.clean.rows}`; `sql.exec` publishes `affected`). The
plugins, and the fields each takes, are listed by `dbc plugins`:

| Plugin | Kind | Does |
| --- | --- | --- |
| `sql.read` | source | A query on a connection, streamed and uncapped; `args` bind its placeholders |
| `sql.table` | source | A table, with `columns`, `where` and `order` |
| `csv.read` · `jsonl.read` | source | A file (a relative `path` is in `files_dir`, below): CSV (`delimiter`, `header`, `columns`, `empty_null`) or one JSON object per line (keys in the order written; nested values as JSON text). Every CSV value is text until `cols.cast` types it |
| `go.source` | source | `func Next(e *sdb.Env) (*sdb.Batch, error)` until it returns nil |
| `cols.select` | transform | `keep`, `drop`, `rename` (one `old=new` per line) |
| `cols.cast` | transform | One `column type [layout]` per line — `int`, `float`, `bool`, `text`, `time`, `date` (a Go layout: `born date 02/01/2006`); a value that will not cast fails the fragment, or becomes NULL (`on_error: null`) |
| `cols.add` | transform | One `name = value` per line: `now()` (one instant per run), `uuid()`, `row()`, `null`, a number, `true`, `'text'`; `${param}` and `${run.id}` work |
| `text.clean` | transform | `trim`, `collapse` spaces, `case` lower/upper, `empty_null`, on the `columns` named (or every text column) |
| `rows.filter` | transform | Rules, one per line: `age >= 3`, `breed in Tabby,Siamese`, `name like %kit%`, `x notnull` |
| `rows.dedupe` | transform | The first row of each `key` (or whole row) across the fragment; the keys are held in memory |
| `rows.limit` | transform | The first N rows, then the source stops |
| `lookup` | transform | A side query on any connection, read once and held in memory (`max_rows`): rows matched on `key` = `match` (compared as text) get its `add` columns; no match is NULL, dropped or a failure (`missing`) |
| `go.transform` | transform | `func Apply(b *sdb.Batch) (*sdb.Batch, error)`, per batch |
| `sql.write` | sink | A table, by COPY on Postgres and batched INSERT elsewhere, in one transaction; `create`, `truncate`, `key`, `setup`, and `mode: upsert` (Postgres and SQLite: a row whose `key` is there updates it, the last of a repeated key wins). With `truncate`, a run in which no rows reach it still empties the table, transforms or not — a reload from an empty source leaves an empty table, not yesterday's rows (a table that does not exist yet is left for the first run with rows to create) |
| `csv.write` · `jsonl.write` | sink | A file, written beside its path and renamed into place when the fragment commits — a failed run leaves the old file alone; publishes `rows` and `path` |
| `preview` | sink | The first N rows to the results view; nothing written |
| `discard` | sink | Counts the rows and writes nothing: for timing a source or a transform |
| `go.sink` | sink | `func Write(e *sdb.Env, b *sdb.Batch) error` per batch; optional `Open`, `Commit`, `Abort` |
| `sql.exec` | action | Statements on a connection; publishes `affected` |
| `pipeline.check` | action | A gate: a query's first value against a rule (`>= 1000`, `= 0`, `notnull`) — a failure stops the pipeline before the fragments after it; publishes `value` |
| `go.action` | action | `func Run(s *sdb.S) error` — a script, inline |
| `script.run` | action | A saved script by name: every script written so far is a valid fragment |

Plugins of your own — Go files in `plugins_dir` — join this list, the
canvas's palette and the check: [Plugins of your own](#plugins-of-your-own).

A file node's `path` may start with `~/`, or be absolute; a **relative
path is in `files_dir`** — your home directory unless the config sets it
(resolved like `scripts_dir`, so `files_dir = "."` in a checkout's
`./dbc.toml` means that checkout). It is the same directory whichever
process runs the pipeline: `dbc pipeline run` in a shell, the TUI, dbc
web, its scheduler, dbc.app, a script's `s.RunPipeline`. So
`"exports/${run.date}.csv"` is one file from all of them, rather than one
under each process's working directory, and a pipeline that works from a
shell writes the same file when scheduled. A `go.action` or `script.run`
node's own files follow it through `s.Path` ([Files](#files)), a plugin's
through `e.Path`. A relative path that is not
there fails saying so: `… no such file or directory (a relative path is
in files_dir, /Users/you)`. On the command line, a path given as a param
from the current directory wants `$PWD`: `-p in=$PWD/orders.csv`.

A `go.*` node's code is interpreted by the same engine scripts are, with
the standard packages it uses by name imported for it, and called once
per **batch**: the row loop inside `Apply` runs at the interpreter's
speed (about 15× slower than compiled Go for a lower-case-and-trim of one
column — half a millisecond per thousand rows, or some two million rows a
second, where the built-in `text.clean` does the same at some 27 million),
but nothing crosses the interpreter boundary per row. One interpreter quirk
to know: an operator's result stored straight into a row —
`b.Rows[i][c] = s + "!"`, `b.Rows[i][c] = n * 2` — is mis-stored (the row
keeps its value and the batch variable is overwritten, so `Apply` returns
nil and the rows are dropped). Put it in a variable first
(`v := s + "!"; b.Rows[i][c] = v`); a call's result (`strings.ToLower(s)`)
is fine. The check warns at such a line, and a run says once when a
transform hands back no batch. A fragment
that is exactly `sql.read` or `sql.table` on Postgres into `sql.write` on
Postgres, nothing between, runs as `s.Copy`'s direct COPY and says so.

A Postgres source commits **last**, as a copy's does: its read stays open
until every sink of the fragment has committed, so a `sql.read` of a
`DELETE … RETURNING` that moves rows keeps them in the source if a sink
fails or the run is stopped. When a sink loads into the source's own
database, the same rules as a copy's apply: `truncate` is a `DELETE`
there (a table read and loaded back through a transform works), and a
query source and the sink each give up on a lock after 30 seconds rather
than wait on each other for good — moving rows back into the table they
came from, say. A preview rolls the source back: a `DELETE … RETURNING`
shows its rows and deletes nothing. On MySQL, SQLite and bytdb, which
commit such a write as it runs, a preview refuses it instead.

A script runs a pipeline by name, or builds one with its own funcs as
nodes — the one thing the JSON cannot say:

```go
st, err := s.RunPipelineNamed("clean-and-load", sdb.PipelineOpts{Params: sdb.Params{"min_age": "5"}})

p := sdb.NewPipeline("adhoc")
f := p.Fragment("cats").Batch(2000)
f.Node("sql.read", sdb.Cfg{"conn": "prod", "query": "SELECT id, email FROM users"})
f.ThenFunc(func(b *sdb.Batch) (*sdb.Batch, error) {
	c := b.Col("email")
	for i := range b.Rows {
		if e, ok := b.Rows[i][c].(string); ok {
			b.Rows[i][c] = strings.ToLower(e)
		}
	}
	return b, nil
})
f.Then("sql.write", sdb.Cfg{"conn": "local", "table": "users_copy", "create": "true", "truncate": "true"})
st, err = s.RunPipeline(p, sdb.PipelineOpts{})
s.Print("%s", st) // pipeline adhoc: 1 fragment, 48213 rows in 1.4s (succeeded)
```

`sdb.Batch` is `Cols []sdb.Col` and `Rows [][]any`, with `Col(name)`,
`Get`, `Set`, `AddCol`, `Drop`, `Keep`, `Rename`, `Filter` and `Clone`.
The stats name every fragment and node with rows in and out, batches and
time, and `dbc pipeline export NAME` writes any pipeline file as the
script above, to run or edit as one. Three examples are built in
(`dbc pipelines` lists them): `copy-cats`, `clean-and-load` and
`cats-report`, all on the demo connections, and a fourth, `breed-counts`,
for the example job. `dbc web` draws and edits pipelines on a canvas
([below](#pipeline-tabs-in-dbc-web)), the TUI lists, runs and watches them
([`Ctrl+J`](#pipelines-and-jobs-in-the-tui)); [jobs](#jobs) put pipelines
in a dependency graph, on a schedule.

### Pipeline tabs in dbc web

`Ctrl+O` lists your pipelines and the examples beside the
scripts. Copy an example, or **+ New ▾ → Pipeline**, and it opens in a
**pipeline tab**: a canvas in the editor's place, the grid and the log
below it as for a query.

```
┌ ⛓ clean-and-load.json ●   rows [50] ◎ Preview ⊡ Fit { } JSON ⇪ Go ⋯ ┐
├ palette ──┬ canvas ──────────────────────────────────────┬ inspector ┤
│ SOURCES   │ ✓ clean · batch 500 · 5 rows        ◎ ▶ ⋯   │ sql.write │
│ ⇥ sql.read│ ┌─────┐   ┌──────┐   ┌──────┐   ┌──────┐     │ dst       │
│ TRANSFORMS│ │ src ●──►● tidy ●──►● keep ●┬─►● dst  │     │ conn  […] │
│ ƒ go.trans│ └─────┘   └──────┘   └──────┘│  └──────┘     │ table […] │
│ SINKS     │                              └─►● peek │     │ create[x] │
│ ⇤ preview │ ✓ stamp                                     │           │
└───────────┴──────────────────────────────────────────────┴───────────┘
```

- **Build it by dragging.** Drag a plugin from the palette onto a lane to
  add a node there (onto the empty canvas: a new fragment holding it); a
  click adds it after the selected node, wired. Drag a card's output ● to
  another card to wire them — rows flow from one into the other; a node
  takes one input, so a new wire replaces the old one, and a loop is
  refused. Click a card, a wire or a lane to select it; `Delete` removes
  it, `Ctrl+D` duplicates a node. Drag the background (or use the wheel)
  to pan, `Ctrl`+wheel (or pinch) to zoom, `f` or ⊡ Fit to fit. Drag a
  lane by its header to move the fragment up or down (a bar marks where it
  lands); a lane's ⋯ also moves, adds or deletes fragments.
- **The inspector** is drawn from the plugin's own fields: a connection
  field offers the configured connections (a click on one in the sidebar
  sets it on the selected node), a columns field the columns a preview
  saw, a table field the tables of the node's connection. SQL and Go
  fields are small editors: SQL coloured in the dialect of the node's
  connection and completed against it (tables, columns, functions, as in
  a query tab), Go with the script tab's `sdb` completion and
  hover (`b.` in `func Apply(b *sdb.Batch)` lists Batch's methods), its
  `F12` / `Shift+F12` / `F2` within the field (the node's entry points,
  `Apply` and the like, are not renamed: dbc calls them by name) and the
  check's errors marked on their lines. Ctrl+S and Ctrl+Enter work from
  inside them as from the canvas. With nothing selected it edits the
  pipeline's name, description and parameters. Drag its left edge to
  widen it for a long line of Go (double-click the edge for the default
  width); the width is kept, and job tabs share it.
- **Checked as you edit.** Half a second after a change the canvas is
  checked as `dbc pipeline check` would: what is wrong is marked ⚠ on the
  card, the lane or the header (`· 1 error`) and listed in the inspector;
  ✓ Check logs every finding.
- **◎ Preview** runs the canvas as it is — unsaved edits too — on real
  data, writing nothing: every sink becomes a preview, the source stops
  after `rows` and is rolled back (a `DELETE … RETURNING` deletes nothing;
  off Postgres a preview refuses one), actions are skipped. Each branch's rows land in the grid
  ("Result 1 · 2" for two). A lane's ◎ previews that fragment alone.
- **▶ Run** (`Ctrl+Enter`) saves, then runs the file — what `dbc pipeline
  run` would run. Runs belong to dbc web, not to the tab: the tab is
  marked busy while one it started runs, and its ■ Stop rolls the
  fragment in flight back, but the tab is never blocked, and two
  pipelines run at once (one run of a pipeline at a time). Each card
  counts rows in → out as it goes, each lane shows its state (○ queued,
  ● running, ✓, ✗, ↷ skipped, ■ stopped), and the run's lines — fragments
  starting and ending, `e.S.Print` in a Go node, the DDL log — go to the
  pipeline's log. A parameter without a default is asked for; "Run with
  parameters…" (the tab's menu) asks for all of them.
- **Saving** is the script tab's: explicit (`Ctrl+S`, ⤓ Save, or Run),
  `⛓ name.json ●` while unsaved, the unsaved text kept in the browser
  across a reload (each browser tab its own, as a script's), and a file
  changed on disk meanwhile is not written over — you choose to keep yours
  or load the file's. A canvas edit writes
  the file the way `dbc` does (two-space indent, keys sorted, edges on one
  line), so it diffs well in git.
- **{ } JSON** shows the same pipeline as JSON in the editor (with the
  check's findings marked on their lines), to edit by hand; ⊞ Canvas goes
  back once it parses. **⇪ Go** exports it as a dbc script in a script
  tab — the builder form `dbc pipeline export` writes.
- **The assistant** is asked about the pipeline (a job tab's, the job):
  it gets the spec as JSON, the configured connection names and drivers,
  the tables its SQL names, and the error of the run the canvas shows, or
  a preview's rows on screen. The first such question of a conversation
  also sends the plugins and the `sdb` API, as a script's does. Answers
  suggest JSON; SQL in them is copied into a node's field, not inserted
  (the tab's editor holds the spec).

Double-click the tab to rename the pipeline. One pipeline has one tab.

### Jobs

A **job** is pipelines in a dependency graph with one root: a pipeline
starts when every pipeline it waits for (`after`) has succeeded, so one
root fans out to several pipelines at once and several fan back in to
one. It runs by hand, on a **schedule** while `dbc web` is up, from a
**webhook**, from cron through `dbc job run`, or from a script. Jobs live
in `~/.config/dbc/jobs/<name>.json` (`jobs_dir`):

```json
{
  "name": "nightly",
  "root": "copy",
  "params": { "min_age": { "default": "2" } },
  "pipelines": [
    { "id": "copy",   "pipeline": "copy-cats" },
    { "id": "clean",  "pipeline": "clean-and-load", "after": ["copy"], "params": { "min_age": "${min_age}" } },
    { "id": "breeds", "pipeline": "breed-counts",   "after": ["copy"] },
    { "id": "report", "pipeline": "cats-report",    "after": ["clean", "breeds"] }
  ],
  "triggers": { "schedule": ["0 2 * * *"], "tz": "Europe/Paris", "catch_up": false, "webhook": true },
  "policy": { "on_failure": "finish_branches", "max_parallel": 2, "overlap": "skip", "timeout": "2h" }
}
```

```
        copy                 copy runs first; clean and breeds side by side
       ╱    ╲                (max_parallel 2); report when both succeeded
   clean    breeds
       ╲    ╱
       report
```

- **Steps** name a pipeline (`pipelines_dir`, then the examples; `.json`
  optional) and may set its params. A step's param values may use the
  job's own params (`${min_age}`) and the run's values: `${run.date}`
  (`YYYY-MM-DD`), `${run.time}`, `${run.started}`, `${run.id}`,
  `${run.trigger}`, `${run.job}` — which any pipeline node may use too.
  `${run.id}` is the run record's id; a pipeline a script runs
  (`s.RunPipeline…`) gets a fresh one of its own, unique per run but in no
  record, and `${run.trigger}` `script`.
- **policy.on_failure**: `finish_branches` (the default) skips everything
  downstream of a failed pipeline and lets the other branches finish; the
  job ends failed. `stop` cancels the run at once.
- **policy.max_parallel** (default 2): how many pipelines run at once. A
  running fragment holds a reader and a writer connection, so a fan-out
  wider than the pool waits rather than fails.
- **policy.overlap**: a start while the job is running is `skip`ped (the
  default; a scheduled one is logged as skipped) or `queue`d to run when
  that one ends (one waits at most). One run of a *pipeline* at a time
  holds everywhere: a job step whose pipeline is already running fails,
  and a pipeline tab's ▶ Run is refused while a job's step runs it.
  "Everywhere" is every process on the machine that shares the
  `runs_dir`: dbc web, the TUI, and `dbc job run` / `dbc pipeline run`
  from a shell or cron each take a lock per job and pipeline name in
  `runs_dir/.held`, which the OS drops when the process ends, however it
  ends. So a cron's `dbc job run nightly` that fires while the last one
  (or dbc web's) still runs is refused under `skip` (exit 1) or waits under
  `queue`, and a refusal names the process and the run in the way.
- **policy.timeout** cancels the run after so long; the job ends failed.

A stop (■ Stop, `Ctrl+C`, a timeout, `on_failure: stop`) asks each node to
end, and a well-behaved one does at once. Go code in a node can keep going,
though: a retry loop that swallows the cancel's error, or a call that never
returns. A run still going a minute after its stop is **abandoned**. Its
record ends failed and says so, its pipelines and its job's overlap slot are
free again, and whoever waits on it moves on. The stuck code itself runs on
(Go cannot stop it from outside), and its connection and any lock or
transaction it holds stay busy until it returns or dbc exits.
- **triggers.schedule** is cron lines — `minute hour day-of-month month
  day-of-week`, with `*`, lists, ranges, `*/15`, `jan`–`dec`, `sun`–`sat`
  and `@daily`, `@hourly`, `@weekly`, `@monthly`, `@yearly` — in `tz` (the
  machine's zone when left out). When both day fields are set, either
  matches, as in crontab. On a daylight-saving day a time the clocks skip
  fires as they jump (`30 2 * * *` at 03:00) and a time they repeat fires
  once. Only a running `dbc web` fires schedules, and only for the jobs
  in `jobs_dir` (never an example); two of them on one machine (dbc.app
  and a terminal's) fire each time once between them. A fire it was down or asleep for is
  not run late unless `catch_up` is on; then it runs once, as soon as dbc
  web sees it.
- **triggers.webhook** opens `POST /api/v1/jobs/<name>.json/run` to a
  caller with the launch secret (`dbc web --secret …`):
  `curl -X POST -H "Authorization: Bearer $SECRET" -d '{"params":{"min_age":"3"}}' http://127.0.0.1:7777/api/v1/jobs/nightly.json/run`.
  A job that does not set it answers 403; the page's own Run needs nothing.
- **From a script**, `run, err := s.RunJob("nightly", sdb.Params{"min_age": "3"})`
  runs the job and waits for it; `run.Pipelines` has each step's stats. In
  `dbc web` it runs on the server's engine, beside its other runs. Its
  preview sinks' rows are the script's own shown results, as `s.Show`'s
  are, wherever the script runs.

**Run records.** Every run of a job or a pipeline (not a preview) leaves
`~/.config/dbc/runs/<job|pipeline>/<name>/<run id>.json` (`runs_dir`):
who started it, every step's, fragment's and node's state and counters,
its log, and the first 50 rows of what each preview sink showed (a run's
page shows them under their fragment, a scheduled run's too, which had
no tab to land them in). It is rewritten every two seconds while the run goes, so a
crash leaves a record the next dbc reads as **interrupted**, and the
newest `runs_keep` (200) per name are kept. Any process reads them —
`dbc runs` from a shell sees what `dbc web`'s schedule ran, and the
other way round. In dbc web they are the [Runs view](#job-tabs-and-the-runs-view-in-dbc-web).

**Resuming a run.** A job that failed half-way need not run again from its
root: `dbc job run nightly --resume last` (or a run's id) starts a new run
that takes over the steps the earlier one finished and runs the rest.
Steps hand each other nothing in memory — each pipeline reads and writes
tables and files — so a step that succeeded has left its output where the
next step reads it. A taken-over step is **reused** (`↻`): not run, no
rows counted (they are the earlier run's), and its record names the run
it last ran in (`reused_from`); the new run's record names the run it
resumes (`resumes`, and `by`: `cli (resumes 20261125-020000-7f3a)`).

```
job nightly: resuming run 20261125-020000-7f3a: reusing copy, breeds; running clean, report, from clean (2 at a time, cli)
[copy] ↻ copy: reused from run 20261125-020000-7f3a
…
job nightly succeeded in 1.02s: copy ↻ reused, clean ✓ 7 rows, breeds ↻ reused, report ✓ 1 row
```

- **Only what has not changed is reused.** A step is reused when the
  earlier run finished it, its pipeline is the same one, unedited (each
  step's record keeps a hash of its pipeline, `spec_hash`), and its params
  substitute to what they were — and every step it waits for is reused
  too. Anything else runs, and so does every step after it; the log says
  why (`clean runs again: pipeline clean-and-load was edited since`). A
  record from before resumes has no hash, so its steps run again. A
  succeeded run can be resumed too: what was edited since runs, the rest
  is reused; one with nothing left to run is refused.
- **Its run values are the earlier run's.** `${run.id}`, `${run.date}`,
  `${run.time}` and `${run.started}` are the first run's (down a chain of
  resumes too), so `orders_${run.date}` or a batch column stamped
  `'${run.id}'` names what the reused steps wrote, even the next day.
  `${run.trigger}` is the resume's own — a step whose params hold it runs
  again when the trigger differs.
- **Its params are the earlier run's**, under any `-p` given; a step whose
  params an override changes runs again, with everything after it.
- **A reused step's output is not checked.** A file someone cleaned up, a
  staging table another job dropped: name the step in `--rerun copy,clean`
  and it runs again, with everything after it.

### Job tabs and the Runs view in dbc web

`Ctrl+O` lists your jobs (with when each fires next and how its last run
ended) and the examples beside the scripts and pipelines. Copy an
example, or **+ New ▾ → Job**, and it opens in a **job tab**: its DAG on a
canvas in the editor's place, a palette of your pipelines and the
examples on the left, an inspector on the right.

```
┌ ⧉ nightly.json ●                       ⊞ Design ◷ Runs ⊡ Fit { } JSON ⋯ ┐
├ pipelines ┬ canvas ─────────────────────────────────────────┬ inspector ─┤
│ YOURS     │ ┌ copy ◉ ───┐     ┌ clean ─────┐   ┌ report ──┐ │ job        │
│ orders    │ │⛓ copy-cats●┼──┬─►●⛓ clean-and…●┼─┬►●⛓ cats-re… │ │ schedule   │
│ EXAMPLES  │ └───────────┘  │  └────────────┘ │ └──────────┘ │ 0 2 * * *  │
│ copy-cats │                │  ┌ breeds ────┐ │              │ next: Fri… │
│ …         │                └─►●⛓ breed-co…●┼─┘              │ policy …   │
└───────────┴──────────────────────────────────────────────────┴────────────┘
```

- **The cards are placed for you**, left to right by how far downstream
  each step is, ordered to keep the dependencies from crossing — the same
  layout the ERD uses, worked out by dbc web. There is nothing to arrange:
  a step's place says what it waits for.
- **Build it by dragging.** Drag a pipeline from the palette onto a card
  to add a step that waits for that card's; onto the canvas, a step after
  the selected one (the first step is the job's root, `◉`); a click adds
  it after the selected step. Drag a card's output ● to another card to
  make that one wait for this one too — a loop is refused. Click a card or
  a dependency to select it; `Delete` removes it, `Ctrl+D` duplicates a
  step. The canvas pans, zooms and fits as a pipeline's does.
- **The inspector**, with nothing selected, edits the job: its name,
  description and params; its **schedule** — each cron line shows its next
  five fire times as you type, so you see what you wrote — its time zone,
  catch-up and **webhook** (with its URL and a ⧉ curl command); and its
  policy. A step's inspector sets its pipeline (↗ opens it), what it
  waits for, and the pipeline's params, each with its default and doc.
  Its left edge drags to resize it, as a pipeline tab's does.
- **Checked as you edit**, as `dbc job check` would: every step's pipeline
  is found and checked too, and what is wrong is marked ⚠ on its card.
- **▶ Run** (`Ctrl+Enter`) saves, then runs the job in dbc web's engine.
  The tab turns to its **◷ Runs** face, on the new run's page, live; ■ Stop
  stops it. The results fold away while the Runs face is up, so the page
  has the whole column (the log stays below). A preview sink in one of its
  pipelines lands its rows in the tab's grid, which ◎ Open preview (or
  ⊞ Design) brings back. Back on **⊞ Design**, each card shows its step's
  state in the job's newest run — this tab's, a scheduled one, another
  window's.
- Saving, drafts, `{ } JSON` and rename are the pipeline tab's.

**The Runs view** — `Alt+R` or ◷ Runs on the top bar, for every run; a job
tab's ◷ Runs for that job's — lists the run records (any process's: a
cron's `dbc job run` too), newest first, filtered by job or pipeline,
status and age, with live rows for what runs now. A click opens a **run
page** that drills down:

```
‹ Runs  ✓ succeeded nightly · job · manual · 02:00:00 · 3m 12s · 1,204 rows   ⧉ id ↗
┌ the DAG: each step coloured by its state, its time and rows; the ──────┐
│ critical path (the chain that set when the run ended) drawn bold      │
├ ⛓ clean · clean-and-load ✓ — its fragments as bars on the run's ──────┤
│   time axis, so the wait before a step and its fragments' order show │
├ ▤ load — its nodes: rows in and out, batches, rows/s, time, the error ┤
│   pinned to the node that raised it                                   │
├ log · clean/load — the run's log, narrowed to what is picked ─────────┤
└───────────────────────────────────────────────────────────────────────┘
```

A running run's page moves with it (one another process runs is read
again every two seconds); ■ Stop stops it; ↗ opens its job or pipeline;
◎ Open preview goes to the tab whose grid holds a preview sink's rows.
A job run that has ended offers **↻ Resume** ([Resuming a run](#jobs)):
the job as saved now runs again from where that run stopped, and its page
opens in place of this one — the steps it took over drawn ↻ with a dashed
edge, each linking to the run that ran it, and the run it resumes linked
under the header (the list marks a resume ↻ by its trigger). The job's
tab, when open, is its origin, as its ▶ Run would make it. The API is the
run route's: `POST /api/v1/jobs/<name>.json/run` with `{"resume": "last"}`
(or a run id, and `"rerun": ["step"]`).
`Backspace` goes back to the list.

### Pipelines and jobs in the TUI

The TUI has everything but the drawing. `Ctrl+J` opens the **pipelines &
jobs browser** — the scripts browser's twin, with the same keys — listing
your jobs, your pipelines, the built-in examples and the trash (the
scripts browser's ⇉ chip goes there too, and its ƒ chip back):

| Key | Does |
|---|---|
| `Enter` | run it — after asking for each parameter that has no default (a spec whose parameters all have defaults starts at once). An example runs as it is |
| `p` | run it, asking for every parameter, each offered with its default |
| `e` · double-click | edit the JSON in `$VISUAL` / `$EDITOR` (else `vi`); when the editor exits it is checked as `dbc pipeline check` / `dbc job check` would, and each finding is logged as `path:line:col: where: what`, the form an editor jumps to. On an example: make your own copy first |
| `n` · `d` | a new pipeline (a source into a preview, on the connection you are on) or job (one step) · duplicate (an example: copy it into yours). The spec's own `name` is set to its file's |
| `r` · `F2` · `Del` · `x` | rename · rename · move to the trash · the same (`t` shows the trash; `Enter` there restores) |
| `h` · `Alt+J` | the row's runs · every run |
| `y` · `/` | copy its path · filter by name and description |

A run goes to the TUI's own engine, beside the query tabs — never in a
tab's run slot, so a tab is not busy while a job loads — and opens its
**run monitor**: the run as a tree, live —

```
╭ Run 20261009-020000-7f3a ───────────────────────────────────────── ✕ ╮
│ job nightly · manual (terminal) · started 02:00:00     ■ Stop ^K    │
│ ▾ ● running                      3.21s     8 rows                   │
│   ▾ ✓ copy    copy-cats           22ms     8 rows                   │
│     ▾ ✓ cats                      22ms     8 rows                   │
│           src  sql.table          2ms      0 → 8  1 batch           │
│           dst  sql.write         14ms      8 → 8  1 batch           │
│   ▸ ● clean   clean-and-load      1.2s     5 rows  after copy       │
│   ▸ ○ report  cats-report                          after clean      │
│ ── log · clean ──────────────────────────────────────────────────── │
│ 02:00:01 ▶ clean: pipeline clean-and-load                           │
╰─────────────────────────────────────────────────────────────────────╯
```

— the job, its steps, each step's fragments, each fragment's nodes with
rows in and out, batches and time, the state glyphs `dbc run show` prints
(`○ ● ✓ ✗ ■ ↷ ⚠`, and `↻` for a step a resume reused). `↑↓` move, `Enter`
folds, `←` `→` fold and unfold; the
row under the cursor narrows the log below it (a step's lines, a
fragment's) and pins its error above it in full. `Ctrl+K` stops the run —
every fragment in flight rolls back — `y` copies its id, `Y` the run as
text. `r` on a job run that has ended **resumes** it
([Resuming a run](#jobs)): the job as saved now runs again from where
that run stopped, its finished steps reused, and the new run's monitor
opens. `Esc` leaves it running.

While a run goes, its lines go to the log too, tagged with whose they are
(`[nightly › clean] …`), and the status bar's right end says
**`● nightly 3m12s`** — a click opens it (`+2` when more run). A preview
sink's rows land in the grid of the tab the run was started from. `Ctrl+C`
does not quit over a run (it says where it is); `Ctrl+Q` does, and stops
it, rolling back. A script's `s.RunJob` runs on the same engine, and shows
the same way; its preview sinks' rows join the script's own results.

`Alt+J` (or ◷ Runs in the browser) lists **the runs**: this TUI's, and the
records in `runs_dir` — `dbc web`'s, a cron's `dbc job run` — newest
first, filtered by typing (a resume reads `↻ resumes ID`); `Enter` opens
one in the monitor, `Backspace` comes back, `r` resumes the run under the
cursor. A run another process runs is read again while it goes; a
`dbc job run`'s on this machine can be stopped from here too (it is
interrupted, as Ctrl+C there would), another dbc web's only there. The
TUI does not schedule: a job's cron lines fire
while [`dbc web`](#jobs) runs.

### Plugins of your own

A plugin is a kind of node. Beside the built-ins, every Go file in
`~/.config/dbc/plugins/` (`plugins_dir`) is one: a descriptor and plain
funcs, interpreted by the engine scripts use — no interface to implement,
no build step:

```go
//go:build ignore

// Masks an e-mail column: the part before the @ becomes a short hash.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/rohanthewiz/dbc/sdb"
)

var Plugin = sdb.Plugin{
	Name: "mask.email", Kind: sdb.KindTransform, Label: "Mask e-mail",
	Fields: []sdb.Field{
		{Name: "column", Type: sdb.FieldString, Required: true, Doc: "The column holding the addresses."},
	},
}

func Apply(e *sdb.Env, b *sdb.Batch) (*sdb.Batch, error) {
	c := b.Col(e.Cfg.Str("column", ""))
	for i := range b.Rows {
		if s, ok := b.Rows[i][c].(string); ok {
			local, domain, _ := strings.Cut(s, "@")
			sum := sha256.Sum256([]byte(local))
			masked := hex.EncodeToString(sum[:5]) + "@" + domain
			b.Rows[i][c] = masked
		}
	}
	return b, nil
}
```

`Plugin` names the node (`mask.email`, as a spec's `"plugin"` writes it),
its kind, and its **fields**: what the canvas's inspector draws as a form,
what `"cfg"` sets, and what the check validates (`Required`, an `int` that
parses, an `enum`'s values). The doc comment above `package` is the
plugin's description when `Plugin.Doc` is empty. The funcs a kind calls,
by name (optional in brackets):

| Kind | Funcs |
| --- | --- |
| `sdb.KindSource` | `Next(e) (*sdb.Batch, error)` until nil · [`Open(e) error`, `Close() error` or `Close(ok bool) error`] |
| `sdb.KindTransform` | `Apply(e, b) (*sdb.Batch, error)` (or `Apply(b)`) · [`Open(e)`, `Flush(e) (*sdb.Batch, error)`, `Close()`] |
| `sdb.KindSink` | `Write(e, b) error` · [`Open(e, cols []sdb.Col) error`, `Commit(e) (sdb.Stats, error)`, `Abort() error`] |
| `sdb.KindAction` | `Run(e) error` or `Run(e) (sdb.Stats, error)` — `Stats.Vars` become `${frag.<fragment>.<name>}` |
| any | [`Check(cfg sdb.Cfg) []string`: what is wrong with a node's settings, for the check — no database here] |

`e.Cfg` is the node's settings (`e.Cfg.Str`, `Int`, `Bool`, `Duration`,
`List`, `Lines`), with `${…}` substituted and the fields' defaults filled
in; `e.S` is the session (`e.S.Query`, `e.S.Print`), `e.Params` the
pipeline's parameters, `e.Logf` a line in the run's log, and
`e.Path(p)` a file path as the built-ins take theirs (`~/`, and a relative
one in `files_dir`). Package-level
vars are a plugin's state: **every node gets an interpreter of its own**,
so two nodes of one plugin — in one fragment, or in two runs at once —
never share them (and never share an interpreter across goroutines). A
file is compiled once when it is loaded, to read `Plugin` and check its
funcs against its kind; each node then compiles its own copy, which costs
milliseconds per node per run, as a `go.transform` does.

A file that does not compile, lacks its kind's func, or claims a name a
built-in or another file has, is **listed with why and cannot be placed**:
`dbc plugins` says so on stderr, the palette shows it under *Yours* with
⚠, and a spec naming its plugin fails its check with the file and the
reason rather than "no plugin". Files load when dbc starts and whenever
`plugins_dir` changes — dbc web looks every two seconds, so an edit in
your own editor reaches the palette by itself; the TUI and the CLI look
when they are about to check or run.

Four examples ship in the binary, one per kind — `mask_email.go`
(transform), `gen_series.go` (source), `webhook_post.go` (a sink that
posts the rows as JSON when the fragment commits) and `wait_file.go` (an
action that waits for a file) — copied into `plugins_dir` from the
browser to load and change. A copy whose `Name` another plugin already
has (an example copied twice, a file duplicated) is renamed after its
file as it is written (`mask_email-2.go` → `mask.email-2`, when `Name` is
a plain string), and the log says so: as written it would not load.

- **dbc web**: `Ctrl+O` lists your plugin files under *Plugins* (each with
  what it loaded as, or ⚠ and why), the examples to copy, and the trash; +
  New ▾ starts one from an example. A plugin file opens in a script tab
  (◈): Monaco with the sdb completion, the plugin check as you type (the
  descriptor, its kind's funcs and their signatures, a compile), and
  `Ctrl+S` saves and loads it — the log says as what — after which the
  pipeline palette lists it under *Yours* at the top.
- **The TUI**: the same section in the `Ctrl+O` browser; `Enter` edits a
  plugin file in `$EDITOR`, and when the editor exits it is checked
  (`path:line:col` findings), loaded, and the log says what it became.
- **Headless**: `dbc plugins` lists yours beside the built-ins with the
  file each came from; `dbc plugins --check [FILE…]` checks them for CI.
- **The assistant** is sent the plugins with a script question — names,
  kinds, fields, yours included — and the plugin file's shape, so "write a
  plugin that …" gets this form.

## Headless mode

Everything works without the TUI, for cron jobs and shell pipelines:

```sh
./dbc "SELECT * FROM cats"                       # aligned text table
./dbc -c local-pg -t csv "SELECT * FROM users"   # any format to stdout
./dbc -t html -o report.html "SELECT ..."        # straight to a file
./dbc "INSERT ...; SELECT ..."                   # several statements, in order
./dbc -f report.sql                              # the SQL in a file
./dbc -c local-pg < report.sql                   # … or piped to stdin
./dbc script scripts/loop_params.go              # run a Go script
./dbc script copy_mytable                        # … one from scripts_dir, by name
./dbc script --check copy_mytable                # check it without running it
./dbc scripts                                    # list scripts_dir (and say where it is)
./dbc copy --from prod --to local --create orders # copy a table across connections
./dbc dump -c prod -t split -j 4 -o prod-sql     # dump a Postgres database, a file per table
```

| Flag | |
| --- | --- |
| `-f`, `--file FILE` | read the SQL from a file; `-f -` reads stdin |
| `-t`, `--format FORMAT` | `text` (default), `csv`, `tsv`, `markdown`, `html`, `json` |
| `-o`, `--out FILE` | write the output to a file instead of stdout |
| `--max-rows N` | fetch at most `N` rows per result (`0`: no cap), over the config's `max_rows` (1,000 by default), for this run |
| `-c`, `--conn NAME` | which connection to run on |
| `--tx` | run the statements in one transaction: all commit, or none do |
| `-k`, `--keep-going` | go on past a failed statement instead of stopping there |
| `--config FILE` | config file (default `./dbc.toml`, then `~/.config/dbc/config.toml`) |
| `--demo bytdb\|sqlite` | which demo starts active when there is no config (also `$DBC_DEMO`) |
| `--driver NAME --dsn STRING` | a one-off connection that is in no config file; the DSN may be an `enc:v1:` one from [`dbc encrypt`](#configure-connections) |
| `--tls MODE` (`--tls-ca`, `--tls-cert`, `--tls-key FILE`, `--tls-key-password '${VAR}'`) | [TLS](#tls) for the `--dsn` connection, overriding the DSN's own |

`dbc --help` lists them all. Long names take one dash or two (`-dsn` works),
and flags may go before or after the SQL. With no SQL argument and no `-f`,
dbc reads the SQL from stdin when stdin is a pipe or a file, and otherwise
opens the TUI. Give the SQL as one quoted argument: more than one argument is
an error rather than a silently shortened query. Use `--` before SQL that
starts with a comment, so the flag parser leaves it alone. `Ctrl+C` cancels a
running query or script and exits 130; bad usage exits 2. A second `Ctrl+C`
(or `SIGTERM`) exits at once, without waiting for the run to stop: for a
script or a pipeline node that does not heed the first. Two seconds after
the first, if the run has not stopped, dbc says so.

A result cut at `max_rows` says so on stderr (`note: result truncated at 1000
rows`), so a CSV export that looks complete is not quietly short; `--max-rows
0` exports all of it. A single statement in `csv` or `tsv` streams: each row
is written as the database sends it and none is held, so a table of any size
exports in the memory of one row. So does a single query in `json` — a
SELECT, WITH or VALUES, whose document is one array of rows whatever comes;
a `CALL`, which may return several sets (each an envelope), is held, as are
the other formats and a run of several statements. A streamed export that
fails part way, by a statement error or a `Ctrl+C`, has already written its
first rows to stdout (a JSON array closed after them), and exits non-zero.
`-o` always writes beside the file and renames it into place when the output
is complete, so a run that fails leaves the old file as it was. A write that
fails, such as a full disk under `> file.csv`, exits 1. With no config file,
a run on a built-in demo connection says on stderr where dbc looked
(`note: no config file found (looked for …)`), so cron under another `HOME`
does not reach the demo silently. Naming the connection (`-c`), `--dsn` or
`--demo` says it was meant.

`-f` was the output format before it was the SQL file; `dbc -f csv …` now
says to use `-t csv` rather than looking for a file named `csv`.

### Copy headless

`dbc copy` is `s.Copy` without the script, for a cron job or a shell
pipeline:

```sh
./dbc copy --from prod --to local public.orders                  # into an existing table
./dbc copy --from prod --to local --create public.orders         # … created when missing
./dbc copy --from prod --to local --truncate public.orders       # … emptied first
./dbc copy --from prod --to local public.orders archive.orders   # … under another name
./dbc copy --from prod --to local --truncate \
    --where "created_at >= now() - interval '1 day'" orders      # only some rows
./dbc copy --from prod --to local --columns id,email users       # only some columns
./dbc copy --from prod --to local --create \
    --query "SELECT customer_id, sum(total) AS spent FROM orders GROUP BY 1" spend
                                                                 # a query's rows, into spend
./dbc copy --from prod --to mysql --batch 2000 orders            # bigger INSERTs off Postgres
./dbc copy --from prod --to local --create \
    --tables customers,orders,items                              # several tables, in this order
```

| Flag | |
| --- | --- |
| `--from NAME`, `--to NAME` | source and destination connections (both required; may be the same one, copying to a different table). A `<conn>/<database>` name works as it does in `s.Copy` |
| `--create` | create the destination table when it does not exist (see `Create` under [ETL](#etl-across-connections)) |
| `--truncate` | empty the destination first, in the load's transaction |
| `--dry-run` | write nothing: print the source query, its columns and row count, whether the destination exists, the `CREATE TABLE` `--create` would run and the statement `--truncate` would empty it with; exit 1 when the copy would fail before its first row (a missing table without `--create`) |
| `--where CONDITION` | copy only the source rows that match, written in the source's SQL |
| `--columns COLS` | copy only these source columns, in this order (comma-separated, or repeated). They are column names, not expressions; the destination's have the same names |
| `--query SQL` | copy the rows one statement returns instead of a table. The one argument is then the destination table. It replaces `--where` and `--columns`, which belong in the query. A write with `RETURNING` moves rows, as `Query` does under [ETL](#etl-across-connections) |
| `--batch N` | rows per `INSERT` into a destination that is not Postgres (default 500, lowered to stay under the engine's bind-parameter limit). Refused into Postgres, which loads with `COPY` |
| `--tables T1,T2,…` | copy several tables (comma-separated, or repeated), each under its own name, in this order, in place of a table argument. The other flags apply to each. `-k` goes on past a table that fails |

A second table name is the destination table; without it, the destination
has the source's name. The copy is the same as `s.Copy` in a script:
Postgres to Postgres streams `COPY` to `COPY`, and the destination loads in
one transaction, so a failed or interrupted (`Ctrl+C`, exit 130) copy leaves
it as it was. On success it prints one line to stdout
(`copied 179982 rows pg1:public.orders → pg2:public.orders in 405ms at 444400 rows/s (direct COPY)`).
The rate is left out of a copy that took less than a tenth of a second.

When stderr is a terminal, a progress line goes there every 100,000 rows.
It shows the rate and, once the source's rows are counted, how far along
the copy is and the time left:

```
  pg1:big → pg2:big: 2000000 rows to copy
  pg1:big → pg2:big: 300000 of 2000000 rows (15%), 846946 rows/s, ~2s left
```

The count runs beside the copy, so the copy does not wait for it; the
percentage joins the lines when the count is in (within 30 s, as for
`--dry-run`). A table under 100,000 rows gets no progress lines. A query
that writes (`--query "DELETE … RETURNING *"`) is never counted, since
counting it would run it. A cron job gets only the summary line, and its
source is read once, with no count. Exit status: 0
copied, 1 failed, 2 bad usage, including an unknown connection name or a
table copied onto itself. `-c`, `-f`, `--tx`, `-t` and `-o` are
refused, because a copy has no use for them, and so is `-k` without
`--tables`.

With `--tables`, the tables are copied one after another, each in its own
transaction. Each table's summary line is printed as it ends, and a total
line comes last:

```
copied 179982 rows pg1:public.orders → pg2:public.orders in 405ms at 444400 rows/s (direct COPY)
dbc: copy of items failed: … (on stderr)
copied 1 of 3 tables, 179982 rows in 590ms at 305054 rows/s; failed: items; not tried: refunds
```

A table that fails is rolled back alone. The tables before it stay
copied, and the ones after it are not tried unless `-k` is given (a
connection that cannot be opened stops it either way). The total line
names what failed and what was not tried, so a re-run can list just
those. The exit status is 1 when any table failed, 4 when the first
failure was a connection that could not be opened, and 130 on `Ctrl+C`
(the table being copied rolls back). A `--dry-run` plans every table and
exits 1 if any plan has a problem. The tables must be on two different
connections, since each keeps its name.

### Explain headless

```sh
./dbc explain "SELECT * FROM orders WHERE user_id = 42"   # tree + findings
./dbc explain -a -f slow.sql                              # analyze
./dbc -c pg explain -t json "SELECT …" | jq .insights     # for tooling
./dbc explain -t html -o plan.html "SELECT …"             # the interactive page
./dbc explain --open "SELECT …"                           # … straight into the browser
./dbc explain -t pdf -o plan.pdf "SELECT …"               # graph + findings, to send
./dbc explain -t jpeg -o plan.jpg "SELECT …"              # … as a picture (png too)
./dbc explain -t pdf --theme light -o plan.pdf "SELECT …"  # … on paper, to print
./dbc explain -t mermaid "SELECT …" | pbcopy              # a chart for a PR or a wiki
```

`--fail-on warn` (or `crit`) exits **3** when the plan has a finding that
severe, which turns the findings into a CI gate: keep the queries that matter
in a folder and fail the build when one of them starts scanning a big table.

```sh
for q in queries/*.sql; do ./dbc -c staging explain --fail-on warn -f "$q" || exit 1; done
```

`explain` takes one statement. `-t` is `text` (colored on a terminal, unless
`NO_COLOR` is set), `markdown`, `json`, `html`, `pdf`, `jpeg`, `png`, or
`mermaid`. The PDF and pictures are bytes: write them with `-o`, or pipe
them — dbc refuses to print them on a terminal. They are dark unless
`--theme light` (or `plan_theme = "light"` in the config) asks for paper.

### Diagrams headless

```sh
./dbc erd                                       # Mermaid erDiagram source for the whole connection
./dbc erd -t markdown >> docs/schema.md         # … in a ```mermaid fence, which GitHub draws
./dbc -c pg erd -t png -o schema.png            # the diagram as a picture (jpeg too)
./dbc erd --open                                # … straight into your image viewer
./dbc erd --table orders -t png -o orders.png   # orders and the tables one key away
./dbc erd --table orders --depth 2 …            # … two hops out (-1: all it connects to)
./dbc erd --views …                             # views too
./dbc erd -t png --theme light -o schema.png    # on paper rather than slate
```

`-t` is `mermaid` (the default), `markdown`, `png` or `jpeg`. The pictures
are bytes: write them with `-o`, or pipe them. dbc refuses to print them on
a terminal. `--table` takes a name as the sidebar shows it (`schema.name`
on a connection with several schemas), and can be repeated or
comma-separated. A table that isn't there is a usage error (exit 2).

### Dumps headless (Postgres)

`dbc dump` runs PostgreSQL's own `pg_dump` against a configured connection,
so you don't have to restate its host, credentials and TLS settings for
`pg_dump`. The TUI and `dbc web` do the same from a form
([Dumping a database](#dumping-a-database)):

```sh
./dbc dump -c prod -o prod.sql                          # plain SQL, for psql
./dbc dump -c prod | gzip > prod.sql.gz                 # … to stdout
./dbc dump -c prod -t custom -o prod.dump               # one archive, for pg_restore
./dbc dump -c prod -t directory -j 4 -o prod.d          # a file per table, 4 tables at once
./dbc dump -c prod -t split -j 4 -o prod-sql            # plain SQL, a file per table
./dbc dump -c prod/analytics --schema-only -o s.sql     # another database on that server
./dbc dump -c prod --table 'sales.*' --exclude-table-data audit_log -o sales.sql
./dbc dump -c prod -o x.sql -- --no-comments --lock-wait-timeout=10s   # any other pg_dump option
./dbc dump -c prod -t split -o out --dry-run            # print the commands, run nothing
```

`-t` picks the format:

| `-t` | writes | restore with |
| --- | --- | --- |
| `plain` (default) | one SQL file, or stdout without `-o` | `psql -X -d TARGET -f prod.sql` |
| `custom` | one compressed archive (binary: `-o` or a pipe) | `pg_restore -d TARGET prod.dump` |
| `tar` | one tar archive (binary: `-o` or a pipe) | `pg_restore -d TARGET prod.tar` |
| `directory` | a directory: a file per table plus `toc.dat` | `pg_restore -j 4 -d TARGET prod.d` |
| `split` | a directory of plain SQL, a file per table | `psql -X -d TARGET -f prod-sql/restore.sql` |

`directory` and `split` write several files and dump several tables at once
with `-j N`. They need `-o` naming a directory that doesn't exist yet or is
empty. The `split` layout is dbc's own:

```
prod-sql/
  restore.sql          \ir's the rest in order; psql runs it from any directory
  1-pre-data.sql       schemas, types, tables, functions, sequences
  2-data/
    public.cats.sql    one table's rows each
    sales.orders.sql
  2-data-other.sql     sequence positions, large objects (when there are any)
  3-post-data.sql      indexes, constraints, foreign keys, triggers, matview refresh
  archive/             only with --keep-archive: the directory dump it was made from
```

It is made from **one** `pg_dump -Fd` run, which `pg_restore` then writes
out as SQL a part at a time. So every table comes from the same snapshot, as
in any single pg_dump. Separate `pg_dump -t` runs per table would each see
the data at a different moment. Table names that would collide as file names
(`Cats` and `cats` on a case-insensitive disk) get the entry's id appended. A
failed or canceled split removes what it wrote.

| Flag | pg_dump's | |
| --- | --- | --- |
| `-j`, `--jobs N` | `--jobs` | tables at once (`directory`, `split`), sharing one snapshot |
| `--schema-only` / `--data-only` | same | definitions only / rows only |
| `--schema`, `--exclude-schema PATTERN` | `-n`, `-N` | repeatable; pg_dump's patterns (`'sales*'`) |
| `--table`, `--exclude-table PATTERN` | `-t`, `-T` | repeatable (`-t` is dbc's format flag, hence the long names). As in pg_dump, `--table` dumps just the tables, not their schema: restore into a database that has it |
| `--exclude-table-data PATTERN` | same | keep the table, not its rows |
| `--clean`, `--if-exists`, `--create` | same | `plain`; `split` only with `--create` (drop and recreate the database) |
| `--no-owner`, `--no-privileges` | same | no `ALTER … OWNER`; no `GRANT`/`REVOKE` |
| `--inserts`, `--column-inserts` | same | rows as `INSERT`s instead of `COPY` |
| `--compress L` | same | `6`, or `zstd:3`/`lz4`/`gzip:9` with pg_dump 16+ |
| `--encoding ENC` | same | |
| `--keep-archive` | | `split`: keep `archive/` too |
| `--pg-bin DIR` | | where `pg_dump` and `pg_restore` are (also `$DBC_PG_BIN`) |
| `--dry-run` | | print the command(s); connects to nothing |

dbc refuses flags `pg_dump` would quietly ignore. For example, `--clean` or
`--no-owner` with an archive format: those are `pg_restore` options for that
format. Anything else goes to `pg_dump` after `--`, except the options dbc
sets itself (`--file`, `--format`, `--dbname`, `--host`, `--jobs`, …).

**Which `pg_dump`.** `pg_dump` refuses a server newer than itself. dbc asks
the server for its version and uses the first `pg_dump` that is new enough. It
tries `--pg-bin`, `$DBC_PG_BIN` or the config's `pg_bin` if you set one, then `PATH`, then the
usual install directories: Homebrew's keg-only `libpq` and `postgresql@N`,
Postgres.app, Debian's `/usr/lib/postgresql/N/bin` and RHEL's
`/usr/pgsql-N/bin`. When none of those is new enough (or there is none) and
you named no directory, dbc runs the server's own `pg_dump` in Docker,
when Docker is running: `postgres:N` for a PostgreSQL N server (pulled the
first time, about 150 MB), one container per tool run, removed after. The
output's directory, the service file and any TLS files are mounted at their
own paths, and a server on this machine's loopback is reached through
`host.docker.internal` (on Linux, the host's network). A Unix-socket
connection is refused there, and Windows is left out. Otherwise
`brew install libpq` (macOS) or `apt install postgresql-client` provides
the tools. An archive (custom, tar, directory) dumped that way needs a
`pg_restore` as new as the server, which the closing line says.

**The connection.** dbc passes the connection to `pg_dump` the way dbc would
open it: the DSN (URL or `key=value`), the connection's [TLS](#tls) keys, and a
`NAME/otherdb` database. These go in a libpq service file only you can read,
and the password goes in `PGPASSWORD`. Neither appears on `pg_dump`'s command
line, where `ps` would show it. A `tls_key_password` becomes libpq's
`sslpassword`. `verify-full` with no CA named uses the system trust store
(`sslrootcert=system`, libpq 16+), as dbc does. DSN keys libpq doesn't take
(session settings like `search_path`) are left out with a note. pgx's pool
settings are left out silently.

`pg_dump`'s messages go to stderr as they come. With `-o`, a summary line
saying how to restore goes to stdout. `Ctrl+C` interrupts `pg_dump` and exits
130. A connection that isn't Postgres is a usage error (exit 2).

### Scripts headless

`-t` and `-o` apply to scripts too (`-f` does not, since a script is its own
input; neither do `--tx` and `-k`, since a script runs its statements itself):

```sh
./dbc -t json script scripts/loop_params.go        # one JSON array on stdout
./dbc -t csv -o report.csv script scripts/loop.go  # straight to a file
./dbc script nightly_report                        # by name, from scripts_dir
./dbc script loop_params                           # a built-in example, by name
./dbc scripts -t json                              # the scripts and examples, as JSON
./dbc script --check nightly_report                # check, don't run (exit 1 on an error)
./dbc script --check -t json ~/scripts/*.go        # several, diagnostics as JSON
```

The argument is a file path, as it always was. If no such file exists and
the argument has no `/`, it is looked up in `scripts_dir`, with `.go`
optional, and then among the built-in examples (`./dbc script loop_params`
works in a fresh install). A file in the current directory wins over a
script of the same name, and your own script wins over an example of the
same name. Running an example says so on stderr. `dbc scripts` lists name,
modified time, size, description (the comment above `package main`, to its
first sentence) and kind: your scripts (`script`), then the examples no
script of yours shadows (`example`, with no modified time; `null` in JSON).
The directory and the counts go to stderr, so `-t json` stays one document.
`--check` finds names the same way, and names an example
`example:loop_params.go` in its output.

`--check` takes one or more scripts (names or paths) and runs none of them.
It prints one line per problem on stdout, as a compiler does
(`file:line:col: message`, with `warning:` before a warning), and nothing for
a clean script. It exits 1 when any script has an error and 0 when there are
only warnings, so it can gate a scripts repo in CI. `-t json` prints one JSON
array of `{file, line, col, severity, msg}` instead (`[]` when clean). Only
the config is read; nothing is connected.

On stdout, in a block format (`text`, `markdown`, `csv`, `tsv`), each result a
script pushes with `s.Show` is written the moment it is shown, so it lands in
order among the `s.Print` lines around it. A script can show any number of
results, so their banners count up without a total — `#1`, `#2` — where a
multi-statement query's read `2/5`; a script that shows one result still
gets its `#1`, and one that shows a `CALL`'s three result sets gets `#1` to
`#3`. With `-o`, or in `json` or `html`, the results are collected
and rendered together when the script finishes — so `-t json` yields one
array rather than a run of separate documents. A block format written with
`-o` holds exactly what the stream would have written.

`s.Print` output is progress, not data, and streams as it happens. It shares
stdout with a `text` table, but moves to stderr when a machine-readable format
has stdout to itself, so `./dbc -t json script … | jq` parses.

### Pipelines headless

```sh
./dbc pipelines                                   # pipelines_dir and the examples
./dbc pipeline run clean-and-load -p min_age=5    # a path, a name, or an example; -p sets a param
./dbc pipeline run clean-and-load --preview 20    # the first 20 source rows through, shown, nothing written
./dbc pipeline run nightly --fragment merge       # one fragment only
./dbc pipeline run nightly -t json | jq .status   # the run's stats as the document
./dbc pipeline check nightly.json other.json      # diagnostics; exit 1 on an error
./dbc pipeline export nightly -o nightly.go       # the pipeline as a dbc script
./dbc plugins                                     # the node kinds and their fields; yours say their file
./dbc plugins --check                             # check every file in plugins_dir (or those named); exit 1 on an error
```

The log (fragments starting and ending, DDL, a node's own lines) streams
as a script's `s.Print` does; what a `preview` sink shows goes out as a
script's `s.Show` results do; in `text`, one line per fragment follows,
with every node's rows in and out. In `json`, stdout is one document, the
run's stats: what the preview sinks showed is inside it under `results`
(the rows of one as an array of objects, several as an array of
envelopes, as `-t json script` writes them), or in the `-o` file, and the
log goes to stderr either way — so `json.load` reads stdout whole. Names resolve as scripts do: a file
here, then `pipelines_dir`, then an example. Exit 0, 1 on failure, 130
when interrupted — a stop during a load rolls it back first. The run
leaves a record in `runs_dir`, as every run does ([Jobs](#jobs)). A file
node's relative path is in `files_dir`, as from dbc web — not the shell's
current directory: `-p in=$PWD/orders.csv` for a file there.

A preview writes nothing, earlier fragments included: their sinks become
previews and their actions are skipped. So on a fresh database a later
fragment that reads a table an earlier one creates or fills fails ("no
such table"); the error then carries a hint naming the fragments that
would have written. Run the pipeline once, or preview the later fragment
on its own (`--fragment`, or the lane's ◎).

### Jobs headless

```sh
./dbc jobs                                        # jobs_dir and the examples: schedule, next fire, last run
./dbc job run nightly -p min_age=3                # run it here and wait; a path, a name, or an example
./dbc job run nightly -t json | jq .status        # the whole run record as the document
./dbc job run nightly --wait=false                # start it, print its id, return: it runs on, detached
./dbc job run nightly --resume last               # take over the steps the last run finished, run the rest
./dbc job run nightly --resume 20261125-020000-7f3a --rerun copy   # …and run copy (and what follows) again
./dbc job check nightly                           # the job and every pipeline it runs; exit 1 on an error
./dbc runs                                        # the run records, newest first (any process's)
./dbc runs --job nightly --status failed --since 7d
./dbc run show 20261009-020000-7f3a               # one run as a tree: job → pipelines → fragments → nodes
./dbc runs --sql "SELECT step, avg(seconds) FROM pipelines GROUP BY step ORDER BY 2 DESC"
./dbc run cancel 20261009-020000-7f3a --secret S  # stop a run of a running dbc web (its schedule's, the browser's)
```

`dbc job run` runs the job in its own process: lines stream with their
step (`[clean] fragment clean done: 7 rows in 3ms`), preview sinks' rows
go out as a script's do, and the run's tree follows. In `json` the record
is stdout's one document, preview rows inside it under `results` (or in
the `-o` file), as a pipeline run's. Exit 0 when the job
succeeded, 1 when not, 130 when interrupted (the run is stopped and every
load in flight rolled back first). It is how a crontab drives a job
without `dbc web`: `0 2 * * * /usr/local/bin/dbc job run nightly`.
A run that outlasts the cron interval is no problem: the job's overlap
policy holds across processes ([Jobs](#jobs)), so the next fire is refused
or waits rather than loading the same tables at once.
`--wait=false` is for a trigger that should not wait (a CI step, another
scheduler): it checks the job, starts the run in a detached copy of dbc,
and prints its id once the run has started (`-t json`: `{"id", …}`), so
`dbc run show ID` follows it and `dbc run cancel ID` stops it.
`--resume RUN` (an id, or `last`: the job's newest run) resumes a run
that has ended — see [Resuming a run](#jobs): the steps it finished,
unchanged since, are reused, and `--rerun STEPS` names ones to run again.
A resume that is refused (another job's run, one still going, nothing
left to run) exits 1 before anything starts, `--wait=false` included.
`dbc runs` shows a resume's trigger as `cli (resumes ID)`.
`--sql` loads the records as four tables — `runs`, `pipelines`
(`run_id`, `step`, …), `fragments` and `nodes`, each with its status,
times, `seconds` and rows — into a throwaway bytdb and runs the query in
any `-t` format.

`dbc run cancel` asks a running `dbc web` to stop a run, through its API:
`--url` (default `http://127.0.0.1:8450`, or `$DBC_WEB_URL`) and the
secret dbc web was started with (`--secret`, or `$DBC_WEB_SECRET` for
both — dbc web keeps a fresh one in memory only otherwise). It waits for
the run to roll back and says how it ended. A run a `dbc job run` or
`dbc pipeline run` is running on this machine (from a shell or cron) needs
no dbc web: its record names its process, and `dbc run cancel` — as dbc
web's ■ Stop and the TUI's do — interrupts it, as Ctrl+C there would, so
it rolls back and ends canceled. A run another dbc web is running is
stopped there.

### Multi-statement runs

The SQL argument may hold several statements, split the same way the editor
splits them — semicolons inside strings, comments, `$$` bodies and trigger or
routine `BEGIN … END` bodies don't count, and MySQL's `DELIMITER` works (see
[Consoles and multi-statement buffers](#consoles-and-multi-statement-buffers)).
They run in order on one connection, and every result is rendered:

```sh
./dbc "INSERT INTO cats (id, name, breed, age) VALUES (9, 'Zed', 'Tabby', 4);
       SELECT breed, count(*) AS n FROM cats GROUP BY breed ORDER BY n DESC, breed"
```

```
-- 1/2 │ demo-bytdb │ 1 row affected in 3.73ms
-- INSERT INTO cats (id, name, breed, age) VALUES (9, 'Zed', 'Tabby', 4)
rows_affected
-------------
1

-- 2/2 │ demo-bytdb │ 5 rows in 80µs
-- SELECT breed, count(*) AS n FROM cats GROUP BY breed ORDER BY n DESC, b…
breed       n
----------  -
Tabby       3
Maine Coon  2
Siamese     2
Bengal      1
Sphynx      1
```

In `text`, `markdown`, `csv` and `tsv` on stdout, each result is written as
soon as its statement finishes, so a long run shows its progress. `html` and
`json` are one document around every result, and `-o` writes one file, so
those wait for the run to end. Either way the output is the same.

A run stops at the first statement that fails — later statements are skipped —
but the results before it are still written, and the error names the one that
broke (`statement=2/3`). Exit status is 1 for a failure, 4 when the
connection could not be opened (the server unreachable or refusing, a bad
DSN or TLS file, a SQLite or bytdb file in use) — so a script can tell
"could not reach the database" from "the statement failed" — and 130 for a
Ctrl+C.

`dbc conns` lists the connections `-c` can name: the config file's, those
added in dbc web or the TUI, `--dsn`'s and the built-in demos, with the
default marked and no DSN shown (`-t json` for a script). `$DBC_CONN`
picks the connection when `-c` does not, ahead of `default_connection`,
and `$DBC_CONFIG` names the config file as `--config` does. `dbc
completion bash|zsh|fish|pwsh` prints the shell's completion script for
the subcommands and flags; for zsh, `source <(dbc completion zsh)` in
`~/.zshrc`.

A failure is one plain line on stderr — what failed, the error, then the
error's own fields in brackets:

```text
$ dbc "selec 1"
dbc: query failed: SQL logic error: near "selec": syntax error (1) [conn=lite]
```

The logs of the TUI and of dbc web say an error the same way. A Postgres
server that cannot be reached is one line there and here, each address tried
named once.

`DBC_LOG_ERRORS=1` prints the structured log line instead (`time=…
level=error msg=… error=…`, with the call locations), for a log collector or
a bug report, and puts the call locations back in the UIs' logs. A `-c` name the config does not have is a usage error (exit
2) that lists the names it does have, and a lone word that is neither a
command nor SQL (`dbc wbe`) is refused with the nearest command
(`did you mean "dbc web"?`) rather than sent to the database; end it with a
`;` to run it as SQL anyway.

With `-k` (`--keep-going`) a failed statement is reported on stderr as it
happens and the run goes on to the next. Each result keeps its statement's
number (`-- 3/3` after a failed `2/3`), and the run exits 1 at the end if any
statement failed. A Ctrl+C or a lost connection still stops it.

The statements share one pinned database session, so session-scoped SQL means
what it says across them: nothing is committed until you say so in

```sh
./dbc "BEGIN; UPDATE cats SET age = age + 1; SELECT * FROM cats; COMMIT"
```

and `SET`, `PRAGMA`, and temp tables set up by one statement are still there
for the next. Nothing is wrapped in a transaction for you — without a `BEGIN`
each statement commits on its own — unless you ask with `--tx`:

```sh
./dbc --tx -f backfill.sql
```

dbc then runs `BEGIN` first and `COMMIT` after the last statement, and on the
first failure (or a Ctrl+C) it runs `ROLLBACK` instead and says so on stderr. The
results that ran are still shown, but none of their changes are kept. `--tx`
refuses a buffer that manages its own transaction (`BEGIN`, `COMMIT`,
`ROLLBACK`, `START TRANSACTION`, …) and does not mix with `-k`. On MySQL, DDL
(`CREATE`, `ALTER`, `DROP`, …) commits implicitly, so keep it out of a `--tx`
run there.

Each format keeps its own shape across statements:

| Format | Multi-statement output |
| --- | --- |
| `text`, `markdown` | a banner per statement (position, connection, rows, time) above each table |
| `csv`, `tsv` | blocks separated by a blank line, each with its own header row — no banners to break parsing |
| `html` | one page, a section per statement |
| `json` | an array of envelopes: `{"statement", "conn", "duration", "columns", "rows"}`, or `"rows_affected"` for a non-query; `"set"` and `"sets"` on one of a statement's several result sets |

A single statement renders exactly as it always did, in every format — with
one exception: a statement that returns several result sets (a MySQL `CALL`
whose procedure runs several `SELECT`s) renders each as a block of its own,
at the statement's position and named by its set: banners `1/1 · set 1/2`
and `1/1 · set 2/2`, headings `Query Result · set 2 of 2` in `html`, and in
`json` an envelope each with `"set": 2, "sets": 2`. A statement among others
does the same (`2/5 · set 1/3`), and one that returns a single set is never
named. A result that hit `max_rows` is noted on stderr, so a truncated export
cannot pass for the full set while the data stream stays clean. In `json`, duplicate
column names are suffixed (`a`, `a_2`) rather than silently collapsed.

Postgres server notices (`RAISE NOTICE`, `RAISE WARNING`, "table … does not
exist, skipping") go to stderr as each statement returns, one line each
(`NOTICE: …`), as psql prints them. A notice from a failing statement comes
before its error, and a deferred trigger's notice comes when `--tx` commits.

## Migrations

`dbc migrate` applies versioned SQL migrations in the goose file format, with
goose's `goose_db_version` table — so a database goose has been migrating
carries straight over, and the goose binary stops being a thing to install.

```sh
./dbc -c local-pg migrate status                  # each file, applied or pending
./dbc -c local-pg migrate pending                 # the SQL up would run, not run
./dbc -c local-pg migrate up                      # apply everything pending
./dbc -c local-pg migrate down                    # roll back the latest
./dbc -c local-pg migrate create add_users_table  # new timestamped file
./dbc -c local-pg -t json migrate version         # for scripts
```

Verbs: `status`, `version`, `pending`, `up`, `up-by-one`, `up-to VERSION`,
`down`, `down-to VERSION`, `redo`, `create NAME`. `pending` is `up`'s dry run:
the statements of every migration `up` would apply, file by file (a NO
TRANSACTION one marked), with `up`'s own refusal of an older unapplied
migration; it writes nothing, not even goose's version table, and `-t json`
lists each migration's statements.

The migrations directory is `--dir`, else the connection's `migrations` setting
in the config, else the working directory:

```toml
[[connection]]
name       = "church-dev"
driver     = "postgres"
dsn        = "postgres://devuser:secret@localhost:5432/church_development?sslmode=disable"
migrations = "db/migrate"
```

With no config file at all, `--driver` and `--dsn` name the database on the
command line — goose's whole invocation, one flag longer:

```sh
./dbc --driver postgres --dsn "$DATABASE_URL" --dir db/migrate migrate up
```

A migration file is `NNN_name.sql` with `-- +goose Up` and `-- +goose Down`
sections. Statements are split by the same scanner the editor uses, so a
`$$`-quoted function body is one statement without help; the goose
`StatementBegin`/`StatementEnd` block and `NO TRANSACTION` annotations are
honored too. Each migration runs in a transaction with its version row, so a
failure leaves neither behind. `up` refuses a pending migration older than the
current version — the merge-of-two-branches case — unless `--allow-missing` is
given, exactly as goose does.

Works on all four engines. bytdb runs DDL outside transactions, so there each
statement commits on its own. MySQL commits DDL as it runs, so a rollback
cannot undo a `CREATE` or `ALTER` that came before the failing statement (nor
anything after one: the session is back in autocommit). When that happens the
run says which statements stayed, on a `PARTIAL` line and in the error's
`partly_applied` field — e.g. `statements 1-2 of 3 stay applied` — since
re-running `up` would only fail on the first of them. The same report comes
from a `NO TRANSACTION` migration on any engine.

Two runs at once — two deploys, a deploy and a terminal — take turns: every
command that writes holds a lock for the database while it reads the version
table and runs, and a run that has to wait says who holds it:

```
waiting for the migration lock: another run holds it (pid 4242)
```

On Postgres it is an advisory lock with goose's key, so a dbc run and a goose
run (with its session locker) exclude each other too; it is polled, not
waited on, so a `CREATE INDEX CONCURRENTLY` in the running migration does not
deadlock with the waiter. A transaction-mode pooler (PgBouncer
`pool_mode=transaction`) cannot hold a session lock: migrate directly or
through a session-mode pool. On MySQL it is `GET_LOCK` on
`goose_db_version:<database>`. SQLite has no lock that outlives a
transaction, so each migration starts with `BEGIN IMMEDIATE` and re-reads its
version row, skipping (`SKIP … (another run applied it)`) what another run
did meanwhile; a `NO TRANSACTION` migration there is checked just before it
runs but not locked. bytdb needs none: only one process can open its file.
`status` and `version` take no lock, so they show a run's progress.

## Export formats

`csv`, `tsv`, `markdown`, `html` (styled standalone page), `json`
(array of objects), `text` (aligned table) — from the `Ctrl+E` dialog
(clipboard or file), from scripts via `s.Export`, or headless via `-t`.

To the **clipboard**, `html` is not the page but a self-styled `<table>`
offered as the clipboard's HTML flavor, so it pastes into Teams, Outlook and
Docs as a table (see *Copying results* above). That holds for a script's
`s.Export(r, "html", "")` too.

How values are written, in every format and in the grid: a timestamp keeps
its fraction of a second (`2026-11-10T12:00:00.25Z`) and a `date` column is
the date alone (`2026-11-10`); a float is plain decimal (`1234567`, not
`1.234567e+06`) between 1e-7 and 1e21 and has an exponent outside that, and
a Postgres `real` reads as stored (`0.1`); `NaN`, `Infinity` and
`-Infinity` take Postgres's spelling, and in JSON they are strings (JSON has
no number for them); bytes that are not UTF-8 (a `bytea`, a binary `BLOB`)
are hex as psql shows them (`\xff00`). A SQL NULL is an empty field in CSV
and TSV — the text `NULL` there would be the same as the string `'NULL'` —
`null` in JSON, and `NULL` in the grid, text and Markdown.

Two config keys change what a CSV or TSV file holds, for files headed to a
spreadsheet. Both are off by default, because both change the bytes:

```toml
csv_bom = true            # a UTF-8 byte order mark first, so Excel reads é as é, not Ã©
csv_formula_guard = true  # a ' before a text cell starting with = + - @ (or a tab or CR)
```

The guard keeps Excel and Sheets from running a cell like
`=HYPERLINK(…)` from an export of text people typed. Numbers are never
touched, `-5` included, even when a driver sends them as text. Both keys
apply to every export to a file or stdout: `-t csv`, the export dialogs and
`s.Export`. They never apply to a copy to the clipboard.

The HTML page wears the same muted green as the TUI, surface for surface.
Both read the palette from [`theme/`](theme/theme.go), so a change to those
constants reaches the app and its exports together.

## License

MIT. See [LICENSE](LICENSE).
