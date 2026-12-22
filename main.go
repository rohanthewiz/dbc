// dbc — a TUI database client with Go scripting.
//
//	dbc                            launch the TUI
//	dbc "SELECT * FROM cats"       run one query headless (uses -c / default conn)
//	dbc "INSERT …; SELECT …"       run several statements in order, on one conn
//	dbc -f report.sql              run the SQL in a file headless
//	dbc -f - < report.sql          … or from stdin, spelled out
//	dbc < report.sql               … or from stdin, when it is a pipe or a file
//	dbc script scripts/loop.go     run a Go script headless
//	dbc script --check NAME        check a script without running it (see scriptcheck.go)
//	dbc copy --from a --to b t     copy a table between connections (see copycmd.go)
//	dbc migrate up                 apply pending migrations (see migrate.go)
//	dbc explain -a "SELECT …"      show a statement's plan and findings (see explain.go)
//	dbc dump -c pg -o db.sql       dump a Postgres database with pg_dump (see dumpcmd.go)
//	dbc web                        the workbench in a browser (see webcmd.go)
//	dbc version                    print the version (same as --version / -v)
//
// Headless runs are cancelable with Ctrl+C, which aborts the statement on the
// server and exits 130.
//
// Flags (github.com/urfave/cli/v3, so a long name takes one dash or two, and
// flags may come before or after the SQL):
//
//	--config path      config file (default: ./dbc.toml, ~/.config/dbc/config.toml)
//	-c, --conn name    connection name for a one-off query
//	-f, --file path    read the SQL to run headless from a file ("-" = stdin)
//	-t, --format fmt   headless output format: text|csv|tsv|markdown|html|json
//	-o, --out file     write headless output to a file instead of stdout
//	--max-rows n       fetch at most n rows per result (0: no cap); overrides
//	                   max_rows in the config, for this run only
//	--tx               run a headless query's statements in one transaction:
//	                   all of them commit, or none do
//	-k, --keep-going   go on past a failed statement instead of stopping there
//	--demo engine      which built-in demo starts active: bytdb (default) | sqlite
//	                   (also $DBC_DEMO; only applies when there is no config file)
//	--driver name      with --dsn: run against an ad-hoc connection instead of a
//	--dsn string       configured one (no config file needed)
//	--tls mode         with --dsn: TLS for it — disable|prefer|require|verify-ca|
//	                   verify-full (a config file sets the same per connection)
//	--tls-ca path      with --tls: CA certificate(s) to verify the server against
//	--tls-cert path    with --tls: client certificate, and --tls-key its key
//	--tls-key path
//	--tls-key-password '${VAR}'
//	                   with --tls-key: the environment variable holding an
//	                   encrypted key's passphrase (single-quoted, so the shell
//	                   leaves it for dbc to read)
//	--dir path         migrations directory for `dbc migrate`
//	--allow-missing    let `migrate up` apply out-of-order migrations
//
// --format and --out apply to scripts and migrate too: the results they show
// are rendered in the chosen format, to the chosen destination. --file is SQL
// input for a headless query only; script and migrate refuse it.
//
// With no config file, dbc starts on two seeded demo connections — demo-bytdb
// (embedded bytdb, a file in the OS cache directory) and demo-sqlite (in-memory
// SQLite) — so the same query can be run against both engines. --demo picks
// which one starts active; the other is still there in the connection list.
package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rohanthewiz/logger"
	"github.com/rohanthewiz/serr"
	"github.com/urfave/cli/v3"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/script"
	"github.com/rohanthewiz/dbc/sdb"
	"github.com/rohanthewiz/dbc/sqlsplit"
	"github.com/rohanthewiz/dbc/tui"
	"github.com/rohanthewiz/dbc/version"
)

// The flag values. Each cli flag writes into one of these through its
// Destination, so the rest of the file reads plain variables rather than
// threading *cli.Command through every helper — the headless paths and their
// tests predate the cli package and only ever needed the values.
var (
	flagConfig string
	flagConn   string
	flagFile   string
	flagFormat = "text"
	flagOut    string
	flagCheck  bool // dbc script --check
	flagDemo   string
	flagDriver string
	flagDSN    string
	// --tls and friends: the ad-hoc connection's config.TLSOpts
	flagTLS     string
	flagTLSCA   string
	flagTLSCert string
	flagTLSKey  string
	flagTLSPass string // --tls-key-password: a ${VAR} reference, not the passphrase
	flagDir     string
	flagMissing bool
	flagTx      bool
	flagKeep    bool
	// --max-rows: flagMaxRowsSet says it was given (applyMaxRows)
	flagMaxRows    int
	flagMaxRowsSet bool
)

func main() {
	// warn level keeps informational logger chatter out of headless pipelines
	logger.InitLog(logger.LogConfig{Formatter: "text", LogLevel: "warn"})
	defer logger.CloseLog()

	// The actions exit on their own (fail, canceled, usage), so what reaches
	// here is a parse error the cli package has already printed along with
	// the help text. 2 is the conventional status for bad usage, and what
	// Go's flag package exited with before.
	if err := newCLI().Run(context.Background(), os.Args); err != nil {
		logger.CloseLog()
		os.Exit(2)
	}
}

// newCLI builds the command tree. The root command is both the TUI and a
// headless query: which one depends on whether any SQL arrived (argument,
// --file, or piped stdin). script and migrate are subcommands.
//
// Every flag lives on the root and is persistent (the cli default), so it may
// come before or after a subcommand: `dbc -t json migrate version` and
// `dbc migrate version -t json` mean the same. --dir and --allow-missing are
// migrate-only but stay on the root, so goose's word order
// (`dbc --dir db/migrate migrate up`) keeps working.
func newCLI() *cli.Command {
	return &cli.Command{
		Name:  "dbc",
		Usage: "a TUI database client with Go scripting",
		// Setting Version makes the cli package add --version / -v, which
		// prints "dbc version x.y.z" and exits before any config is read.
		Version:   version.Version,
		ArgsUsage: `["SQL"]`,
		// `dbc completion bash|zsh|fish|pwsh` prints the shell's completion
		// script for the subcommands and flags (N-287); the README says how
		// to load it
		EnableShellCompletion: true,
		Description: "With no SQL, dbc opens the TUI. SQL given as the argument, with --file, " +
			"or piped to stdin runs headless: statements run in order on one connection " +
			"and the results go to stdout (or --out) in --format.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "config", Sources: cli.EnvVars("DBC_CONFIG"),
				Usage:       "config `FILE` (default: ./dbc.toml, then ~/.config/dbc/config.toml)",
				Destination: &flagConfig},
			// $DBC_CONN is not this flag's Source: an env var would read as
			// a -c given, which copy and script --check refuse. pickConn
			// takes it as the default instead.
			&cli.StringFlag{Name: "conn", Aliases: []string{"c"},
				Usage:       "connection `NAME` for a headless run (default: $DBC_CONN, else default_connection; dbc conns lists them)",
				Destination: &flagConn},
			&cli.StringFlag{Name: "file", Aliases: []string{"f"}, Usage: "read the SQL to run from `FILE` (- for stdin)",
				Destination: &flagFile},
			&cli.StringFlag{Name: "format", Aliases: []string{"t"}, Value: "text",
				Usage: "headless output `FORMAT`: text|csv|tsv|markdown|html|json", Destination: &flagFormat},
			&cli.StringFlag{Name: "out", Aliases: []string{"o"}, Usage: "write headless output to `FILE` instead of stdout",
				Destination: &flagOut},
			// --max-rows is the cap the config's max_rows sets, for one run:
			// an export of a whole table should not need a config file
			// edited first (and with --dsn and no config file there was no
			// way past 1,000 rows at all — N-267). Set marks it given, since
			// 0 is a value here (no cap) and cannot be the "not given" one.
			&cli.IntFlag{Name: "max-rows", Usage: "fetch at most `N` rows per result (0: no cap), over max_rows in config",
				Destination: &flagMaxRows,
				Action: func(_ context.Context, cmd *cli.Command, n int) error {
					if n < 0 {
						// said here: the cli package prints a parse error,
						// not one a flag's Action returns, and main exits 2
						// on either without a word of its own
						err := fmt.Errorf("--max-rows takes 0 (no cap) or more, not %d", n)
						w := cmd.Root().ErrWriter
						if w == nil {
							w = os.Stderr
						}
						fmt.Fprintln(w, err)
						return err
					}
					flagMaxRowsSet = true
					return nil
				}},
			&cli.BoolFlag{Name: "tx",
				Usage:       "run the statements in one transaction: all commit, or on the first failure none do",
				Destination: &flagTx},
			&cli.BoolFlag{Name: "keep-going", Aliases: []string{"k"},
				Usage:       "go on past a failed statement; exit 1 at the end if any failed",
				Destination: &flagKeep},
			&cli.StringFlag{Name: "demo", Sources: cli.EnvVars("DBC_DEMO"),
				Usage: "built-in demo `ENGINE` to start on when no config exists: bytdb|sqlite", Destination: &flagDemo},
			&cli.StringFlag{Name: "driver", Category: "ad-hoc connection",
				Usage: "with --dsn: `DRIVER` of an ad-hoc connection (postgres|mysql|sqlite|bytdb)", Destination: &flagDriver},
			&cli.StringFlag{Name: "dsn", Category: "ad-hoc connection",
				Usage: "ad-hoc connection `DSN`, used instead of any configured connection", Destination: &flagDSN},
			&cli.StringFlag{Name: "tls", Category: "ad-hoc connection",
				Usage:       "with --dsn: TLS `MODE` (disable|prefer|require|verify-ca|verify-full), overriding the DSN's own",
				Destination: &flagTLS},
			&cli.StringFlag{Name: "tls-ca", Category: "ad-hoc connection",
				Usage: "with --tls: PEM `FILE` of CA certificates to verify the server against", Destination: &flagTLSCA},
			&cli.StringFlag{Name: "tls-cert", Category: "ad-hoc connection",
				Usage: "with --tls: PEM client certificate `FILE` (needs --tls-key)", Destination: &flagTLSCert},
			&cli.StringFlag{Name: "tls-key", Category: "ad-hoc connection",
				Usage: "with --tls: PEM private key `FILE` of the client certificate", Destination: &flagTLSKey},
			&cli.StringFlag{Name: "tls-key-password", Category: "ad-hoc connection",
				Usage: "with --tls-key: '${`VAR`}', the environment variable holding an encrypted key's passphrase " +
					"(single-quoted, so the shell leaves it to dbc)", Destination: &flagTLSPass},
			&cli.StringFlag{Name: "dir", Category: "migrate",
				Usage: "migrations `DIR` (default: the connection's migrations, else .)", Destination: &flagDir},
			&cli.BoolFlag{Name: "allow-missing", Category: "migrate",
				// no backticks here: the cli package reads a `quoted` word in
				// Usage as the flag's value placeholder, even on a bool flag
				Usage: "let migrate up apply migrations older than the current version", Destination: &flagMissing},
		},
		Action: rootAction,
		Commands: []*cli.Command{
			{
				Name:      "script",
				Usage:     "run a Go script headless: a file, or a NAME from scripts_dir",
				ArgsUsage: "<file.go|NAME>",
				Flags: []cli.Flag{
					// one or more scripts with --check (see scriptcheck.go)
					&cli.BoolFlag{Name: "check",
						Usage:       "check the scripts (parse, Run's signature, compile) without running them; exit 1 on an error",
						Destination: &flagCheck},
				},
				Action: scriptAction,
			},
			scriptsCommand(),
			pipelineCommand(),
			pipelinesCommand(),
			pluginsCommand(),
			jobCommand(),
			jobsCommand(),
			runsCommand(),
			runCommand(),
			copyCommand(),
			explainCommand(),
			erdCommand(),
			dumpCommand(),
			webCommand(),
			tutorialCommand(),
			encryptCommand(),
			connsCommand(),
			{
				// A subcommand as well as the --version / -v flag the cli
				// package adds, since `dbc version` is what people type first.
				// Without it the bare word would fall through to the root
				// action and run headless as the SQL "version". It shares the
				// cli's VersionPrinter, handed the root because the default
				// printer reads Name and Version off the command it is given,
				// so both spellings print the same "dbc version x.y.z" line.
				// Like --version, it reads no config and opens nothing.
				Name:   "version",
				Usage:  "print the dbc version",
				Action: versionAction,
			},
			{
				Name:      "migrate",
				Usage:     "apply or inspect goose-format migrations (dbc migrate help)",
				ArgsUsage: "<command> [VERSION|NAME]",
				// migrate parses its own verbs (see migrate.go); the cli's
				// help command would otherwise claim `migrate help`
				HideHelpCommand: true,
				Action:          migrateAction,
			},
		},
	}
}

// rootAction is either the TUI or a headless query, decided by sqlInput.
func rootAction(ctx context.Context, cmd *cli.Command) error {
	sql, headless, err := sqlInput(cmd.Args().Slice(), flagFile, os.Stdin, stdinHasInput())
	if err != nil {
		usage(err.Error())
	}
	// `dbc wbe` reaches here as the SQL "wbe": refuse a lone bare word
	// before any config is read or connection opened (checkBareWord).
	if cmd.Args().Len() == 1 {
		if err = checkBareWord(cmd.Args().First(), cmd.Root().Commands); err != nil {
			usage(err.Error())
		}
	}
	demos := demoForRun
	if !headless {
		demos = demoAll
	}
	cfg, mgr := setup(demos)
	defer mgr.Close()

	if !headless {
		if err = tui.Run(cfg, mgr); err != nil {
			fail(err, "UI error")
		}
		return nil
	}
	warnConfig(cfg)
	runQueryHeadless(cfg, mgr, sql, outFormat())
	return nil
}

func scriptAction(ctx context.Context, cmd *cli.Command) error {
	if flagCheck {
		scriptCheckAction(cmd.Args().Slice())
		return nil
	}
	refuseQueryFlags("script")
	if cmd.Args().Len() != 1 {
		usage("usage: dbc script [--check] <file.go|NAME>")
	}
	// A script names its own connections, so nothing is opened for it up
	// front: each demo it uses seeds on first use.
	cfg, mgr := setup(demoLazy)
	defer mgr.Close()
	warnConfig(cfg)
	// A file path runs as it always has; a bare NAME (copy_mytable, or
	// copy_mytable.go) that is not a file here is looked up in scripts_dir,
	// then among the built-in examples.
	ref, err := cfg.FindScript(cmd.Args().First())
	if err != nil {
		mgr.Close() // usage exits; the deferred Close would not run
		usage(err.Error())
	}
	if ref.Example != nil {
		// stderr whatever the format: stdout may be the data. Said because
		// the name could as well have been a typo for one of the user's
		// own scripts, and running the sample instead would be a surprise.
		fmt.Fprintf(os.Stderr, "running the built-in example %s (none of that name in %s)\n",
			ref.Example.Name, cfg.ScriptsDir)
	}
	runScriptHeadless(cfg, mgr, ref, outFormat())
	return nil
}

// versionAction prints the version the same way --version does. It takes no
// arguments, so a stray one is a usage error rather than silently ignored.
func versionAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Present() {
		usage("usage: dbc version")
	}
	cli.VersionPrinter(cmd.Root())
	return nil
}

func migrateAction(ctx context.Context, cmd *cli.Command) error {
	refuseQueryFlags("migrate")
	cfg, mgr := setup(demoForRun)
	defer mgr.Close()
	warnConfig(cfg)
	runMigrate(cfg, mgr, cmd.Args().Slice(), outFormat())
	return nil
}

// sqlInput decides where the SQL for a run comes from, and whether there is
// any (headless) or not (the TUI):
//
//	SQL argument     --file        stdin piped    →  source
//	───────────────  ────────────  ─────────────     ──────────────────
//	one              —             any               the argument
//	—                path | -      any               the file | stdin
//	—                —             yes               stdin
//	—                —             no                none: open the TUI
//	one              path | -      any               error: two sources
//	two or more      any           any               error: quote the SQL
//
// Piped stdin can safely mean "run this": the TUI needs a terminal on stdin,
// so a pipe or file there was never a TUI launch. More than one argument is
// almost always unquoted SQL (`dbc SELECT * FROM t`, with * globbed by the
// shell); it used to run just the first word and drop the rest silently.
func sqlInput(args []string, file string, stdin io.Reader, stdinPiped bool) (string, bool, error) {
	// -f used to be the output format. `dbc -f csv …` from old habits or old
	// scripts would otherwise fail with a puzzling "no such file: csv", so a
	// format name that is not also a real file gets pointed at -t instead.
	if _, err := export.ParseFormat(file); err == nil && file != "" {
		if _, statErr := os.Stat(file); statErr != nil {
			return "", false, fmt.Errorf("-f now reads SQL from a file — for the output format use -t %s", file)
		}
	}
	switch {
	case len(args) > 1:
		return "", false, fmt.Errorf("got %d arguments — pass the SQL as one quoted argument", len(args))
	case len(args) == 1 && file != "":
		return "", false, errors.New("give the SQL as an argument or with --file, not both")
	case len(args) == 1:
		return args[0], true, nil
	case file == "-", file == "" && stdinPiped:
		bs, err := io.ReadAll(stdin)
		if err != nil {
			return "", false, fmt.Errorf("reading SQL from stdin: %w", err)
		}
		return string(bs), true, nil
	case file != "":
		bs, err := os.ReadFile(file)
		if err != nil {
			return "", false, fmt.Errorf("--file: %w", err)
		}
		return string(bs), true, nil
	}
	return "", false, nil
}

// stdinHasInput reports whether stdin is a pipe or a redirected file — the
// two shapes that mean "here is SQL". A terminal, /dev/null (a character
// device, as when launched by a GUI or cron) or a closed stdin all read as no
// input, so they still open the TUI or fall through to its own error.
func stdinHasInput() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	m := fi.Mode()
	return m&os.ModeNamedPipe != 0 || m.IsRegular()
}

// refuseQueryFlags rejects the headless-query flags on the subcommands, which
// would otherwise ignore them silently: --file, since they read their own
// input (a script file, migration files), and --tx and --keep-going, since
// they run their own statements their own way (goose-format migrations bring
// their own per-file transactions; a script calls s.Exec itself).
func refuseQueryFlags(sub string) {
	switch {
	case flagFile != "":
		usage(fmt.Sprintf("--file is SQL for a headless query; `dbc %s` does not read it", sub))
	case flagTx:
		usage(fmt.Sprintf("--tx wraps a headless query; `dbc %s` does not use it", sub))
	case flagKeep:
		usage(fmt.Sprintf("--keep-going is for a headless query; `dbc %s` does not use it", sub))
	}
}

// demoOpen is how much of the built-in demo a command opens up front, when
// there is no config and the app runs on the demos. Opening a demo seeds it
// (db.Manager seeds a demo on first open), so this is also how much seeding a
// launch pays for — and the bytdb demo is a file, so opening it is a write to
// the cache directory that a run which never uses it should not make.
type demoOpen int

const (
	// demoAll opens every demo, dropping any that cannot be opened. The TUI
	// lists every connection, so it has to know up front which ones work.
	demoAll demoOpen = iota
	// demoForRun opens only the active demo, and only when the run will use
	// it (no -c, no --dsn); if it cannot be opened the other demo takes over
	// as the default, with a warning, as it does in the TUI. A run that names
	// a connection opens just that one, on first use.
	demoForRun
	// demoLazy opens nothing: every demo seeds on first use, if at all.
	demoLazy
)

// setup loads the config, builds the connection manager and opens as much of
// the built-in demo as demos asks for (see demoOpen). It runs inside the
// actions, not before cli parsing, so `dbc --help` and a usage error cost
// nothing and touch no database. The caller owns mgr.Close.
func setup(demos demoOpen) (*config.Config, *db.Manager) {
	demo, err := config.ParseDemoEngine(flagDemo)
	if err != nil {
		fail(err, "bad --demo engine")
	}
	cfg, err := config.LoadDemo(flagConfig, demo)
	if err != nil {
		fail(err, "could not load config")
	}
	applyMaxRows(cfg)
	if err = addAdHocConn(cfg); err != nil {
		fail(err, "bad ad-hoc connection flags (--dsn, --driver, --tls*)")
	}
	// The connections added in dbc web, for every command alike, so one
	// added in the browser is there in the TUI and for `dbc -c name`. Last,
	// so the config file's and the ad-hoc --dsn one keep their names: a
	// saved one that clashes is the one skipped, with a warning.
	cfg.LoadSaved(config.SavedFile(), func(driver string) bool {
		_, err := db.Driver(driver)
		return err == nil
	})
	mgr := db.NewManager(cfg)
	if !cfg.Demo {
		return cfg, mgr
	}

	// With no config the app runs on the built-in demos — one per embedded
	// engine — and each gets the same seed data, when it is first opened.
	// Both open paths below prune a demo that cannot be opened, so one bad
	// demo does not stop the launch.
	switch {
	case demos == demoAll:
		err = db.SeedDemos(mgr, cfg)
	case demos == demoForRun && flagConn == "" && flagDSN == "":
		err = db.OpenDefaultDemo(mgr, cfg)
	}
	if err != nil {
		mgr.Close()
		fail(err, "could not open the demo connection")
	}
	return cfg, mgr
}

// applyMaxRows puts --max-rows, when given, over the config's max_rows. 0
// lifts the cap: the fetch loop (db.Manager) stops at MaxRows rows, so the
// largest int is "never". The whole result is still held in memory before
// it is written, as with a large max_rows in the config.
func applyMaxRows(cfg *config.Config) {
	if !flagMaxRowsSet {
		return
	}
	if flagMaxRows == 0 {
		cfg.MaxRows = math.MaxInt
		return
	}
	cfg.MaxRows = flagMaxRows
}

// demoNoted keeps noteDemo to one line a run: pickConn, which calls it,
// runs more than once in some commands (connDialect asks it too). The
// commands run one at a time on main's goroutine, so a plain bool will do.
var demoNoted bool

// noteDemo says on stderr, once, what demoNote has to say.
func noteDemo(cfg *config.Config, conn string) {
	if msg := demoNote(cfg, conn); msg != "" && !demoNoted {
		demoNoted = true
		fmt.Fprintln(os.Stderr, msg)
	}
}

// demoNote is the line a run going to a built-in demo connection gets
// because no config file was found, naming where dbc looked; "" when there
// is nothing to say. A run meant for a real database — cron with another
// HOME, a script started from another directory — otherwise reached the
// demo without a word, and the first sign was "relation does not exist"
// (N-267). Nothing is said when the demo is what was asked for: --demo (or
// $DBC_DEMO), -c naming a connection, or --dsn (the ad-hoc connection is no
// demo).
func demoNote(cfg *config.Config, conn string) string {
	if !cfg.Demo || flagDemo != "" || flagConn != "" || flagDSN != "" || os.Getenv(connEnv) != "" {
		return ""
	}
	if cc, ok := cfg.ConnByName(conn); !ok || !cc.Demo {
		return ""
	}
	return fmt.Sprintf("note: no config file found (looked for %s) — running on the built-in demo "+
		"connection %q; --config FILE names one", strings.Join(cfg.Searched, ", "), conn)
}

// usage reports bad command-line usage and exits 2, the status Go's flag
// package used and that scripts can tell apart from a failed query (1).
func usage(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	logger.CloseLog()
	os.Exit(2)
}

// outFormat resolves the --format flag, failing before any work starts when the name
// is not one we render. Both headless paths render through it.
func outFormat() export.Format {
	f, err := export.ParseFormat(flagFormat)
	if err != nil {
		fail(err, "bad --format")
	}
	return f
}

// warnConfig prints load-time config warnings for the headless paths; the TUI
// shows them in its log pane instead. Being the one call every headless
// path makes once its config is loaded, it also takes the config's CSV
// options for the output writers (csvOut).
func warnConfig(cfg *config.Config) {
	for _, w := range cfg.Warnings {
		fmt.Fprintln(os.Stderr, "warning: "+w)
	}
	csvOut = cfg.CSVOptions()
}

// csvOut is the config's CSV options (csv_bom, csv_formula_guard; N-334)
// for a headless command's CSV or TSV output, stdout and --out alike: set
// by warnConfig as the output flags (flagFormat, flagOut) are set by
// parsing. The zero value, for a path that loads no config, is the output
// as it always was.
var csvOut export.CSVOptions

// runQueryHeadless runs the SQL buffer given on the command line. It may hold
// several statements: they run in order on one connection, stopping at the
// first failure (or, with --keep-going, going on past it), and every result
// that made it is still rendered.
//
// Rendering takes one of two shapes (see streamsResults):
//
//	streamed   each result is written to stdout as its statement finishes,
//	           so a long run shows progress — block formats on stdout only
//	collected  every result is held until the run ends and rendered as one
//	           document — HTML, JSON, -o, and any single statement
//
// With --tx the run is bracketed by dbc's own BEGIN and COMMIT (see
// checkTx and endTx):
//
//	BEGIN ─► stmt 1 ─► stmt 2 ─► … ─► stmt n ─► COMMIT   all kept
//	            └──────── any failure, or Ctrl+C ─► ROLLBACK   none kept
//
// Either way the results that ran are still shown — in a rolled-back run
// they are what the statements saw, not what the database now holds, and a
// note on stderr says so.
func runQueryHeadless(cfg *config.Config, mgr *db.Manager, sql string, f export.Format) {
	conn := pickConn(cfg)
	stmts := connDialect(cfg).Split(sql)
	if len(stmts) == 0 {
		usage("nothing to run — the SQL holds no statement")
	}
	if err := checkRunFlags(stmts); err != nil {
		usage(err.Error())
	}
	ctx, stop := interruptible()
	defer stop()

	// one pinned session for the whole buffer, so BEGIN/COMMIT, SET, and temp
	// tables mean what they say across statements
	sess, err := mgr.Session(ctx, conn)
	if err != nil {
		fail(err, "could not open connection")
	}
	defer sess.Close()

	if flagTx {
		if _, err = sess.Run(ctx, "BEGIN"); err != nil {
			if errors.Is(err, db.ErrCanceled) {
				canceled("query")
			}
			fail(err, "could not begin the transaction")
		}
		printNotices(os.Stderr, sess.Notices())
	}

	hooks := runHooks{keepGoing: flagKeep, onFail: reportFailed,
		onNotice: func(_ int, n db.Notice) { printNotices(os.Stderr, []db.Notice{n}) }}
	var stream *blockStream
	if streamsResults(f, len(stmts)) {
		stream = &blockStream{out: os.Stdout, notes: os.Stderr, f: f, total: len(stmts)}
		hooks.onResult = stream.add
	}
	// A lone CSV/TSV statement hands its rows to rows as they are read
	// (rowStreams). Only the statement runs under runCtx: BEGIN and COMMIT
	// above and below keep ctx, so nothing of theirs reaches the sink.
	var rows *rowStream
	runCtx := ctx
	if rowStreams(f, len(stmts)) || jsonStreams(cfg, conn, f, stmts) {
		rows = newRowStream(openOut(), f)
		runCtx = db.StreamRows(ctx, rows)
	}
	run, runErr := runStatements(runCtx, sess, stmts, hooks)

	// Settle the transaction before anything can exit: fail and canceled
	// call os.Exit, which skips the deferred Close. (Were it skipped anyway,
	// the connection closing with the process makes the server roll back.)
	var txErr error
	if flagTx {
		txErr = endTx(ctx, sess, runErr == nil && (stream == nil || stream.err == nil))
		// COMMIT can raise notices of its own — a deferred constraint
		// trigger's RAISE NOTICE runs at commit, not at its statement
		printNotices(os.Stderr, sess.Notices())
	}

	if stream != nil && stream.err != nil {
		// the run stopped because output did, not because a statement failed
		fail(stream.err, "render failed")
	}
	switch {
	case rows != nil && rows.err != nil:
		// the statement stopped because output did (a full disk), not
		// because it failed
		rows.o.failed(rows.err, "write failed")
	case rows != nil && runErr != nil:
		// the rows that went out before the failure stay out on stdout;
		// the --out file is dropped, and the old one kept. A JSON array
		// on stdout is closed first, so what went out parses (the exit
		// status says the run failed)
		if rows.jrows != nil && rows.o.file == nil {
			_ = rows.jrows.End()
		}
		rows.o.abort()
	case rows != nil:
		rows.end(run, f)
	case stream == nil && len(run.results) > 0:
		// output first: a failing statement 3 does not invalidate results 1
		// and 2. A streamed run already wrote them, one at a time.
		emitRun(run.results, run.at, len(stmts), f)
	}
	switch {
	case runErr != nil && errors.Is(runErr, db.ErrCanceled):
		canceled("query")
	case runErr != nil:
		fail(runErr, "query failed")
	case txErr != nil:
		fail(txErr, "commit failed")
	case run.failed > 0:
		// every failure was reported as it happened (reportFailed); this is
		// the count, and the exit status a script can test
		fail(serr.New(fmt.Sprintf("%d of %d statements failed", run.failed, len(stmts))),
			"query failed")
	}
}

// checkRunFlags refuses the --tx and --keep-going runs that could not do what
// they promise. It runs before a connection is opened, so a refusal costs
// nothing and changes nothing.
//
//   - --tx with --keep-going: the pair contradicts itself. --tx means all or
//     nothing, so the first failure has to end the run. And going on would not
//     even work everywhere: after an error Postgres refuses every statement
//     until the transaction ends ("current transaction is aborted").
//   - --tx with a transaction statement in the buffer: dbc's BEGIN is already
//     open, and a second one is an error on SQLite, only a warning on
//     Postgres, and on MySQL an implicit COMMIT of everything so far — so the
//     run would be neither the user's transaction nor dbc's. A buffer that
//     manages its own transaction does not need --tx.
func checkRunFlags(stmts []sqlsplit.Stmt) error {
	if !flagTx {
		return nil
	}
	if flagKeep {
		return errors.New("--tx and --keep-going do not mix: a transaction is all or nothing, so the first failure ends it")
	}
	for i, st := range stmts {
		if txControl(st.Text) {
			return fmt.Errorf("--tx opens its own transaction, but statement %d/%d (%s) manages one — drop --tx, or the statement",
				i+1, len(stmts), strings.ToUpper(sqlsplit.FirstKeyword(st.Text)))
		}
	}
	return nil
}

// txControl reports whether stmt begins or ends a transaction, by its leading
// keyword — the statements that would fight --tx for control of the one it
// opens:
//
//	BEGIN, START TRANSACTION           open one (MySQL: commit the open one first)
//	COMMIT, END                        commit (END is Postgres's COMMIT)
//	ROLLBACK, ABORT                    roll back (ABORT is Postgres's ROLLBACK)
//	PREPARE TRANSACTION                Postgres two-phase: ends the transaction
//
// SAVEPOINT, RELEASE and ROLLBACK TO work inside a transaction without ending
// it, so they are fine under --tx. MySQL also commits implicitly before DDL
// (CREATE, ALTER, DROP …); that cannot be read off the SQL reliably and is
// left to the --tx documentation rather than guessed at here.
func txControl(stmt string) bool {
	switch sqlsplit.FirstKeyword(stmt) {
	case "begin", "commit", "end", "abort":
		return true
	case "rollback":
		return !sqlsplit.HasKeyword(stmt, "to")
	case "start", "prepare":
		return sqlsplit.HasKeyword(stmt, "transaction")
	}
	return false
}

// endTx commits the --tx transaction when the run succeeded (ok), and rolls
// it back otherwise. It returns only a COMMIT failure: a commit that fails
// (a deferred constraint, a serialization failure) has kept nothing, and the
// run must fail with it.
//
// The rollback runs under a context of its own. The run's context is dead
// after Ctrl+C, which is exactly when a rollback matters most. If the
// rollback itself fails, the deferred Session.Close still discards the
// connection, and a server rolls back whatever a closed connection left
// open — so the note says "rolled back" either way.
func endTx(ctx context.Context, sess *db.Session, ok bool) error {
	if ok {
		if _, err := sess.Run(ctx, "COMMIT"); err != nil {
			return err
		}
		return nil
	}
	rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if _, err := sess.Run(rbCtx, "ROLLBACK"); err != nil {
		reportErr(err, "rollback failed — the connection is being dropped, which rolls back too")
	}
	fmt.Fprintln(os.Stderr, "note: transaction rolled back — nothing this run changed was kept")
	return nil
}

// printNotices writes server notices to w (stderr in a headless run), one per
// line as Notice.String draws them ("NOTICE: …", the same line the editor's
// log shows). Stderr, not stdout, for the same reason psql uses it: stdout
// carries the results, which may be piped into a file or another tool as
// CSV or JSON, and a notice line there would corrupt them. Off Postgres
// there are never any notices, so this writes nothing.
func printNotices(w io.Writer, ns []db.Notice) {
	for _, n := range ns {
		fmt.Fprintln(w, n.String())
	}
}

// reportFailed logs a statement that failed in a --keep-going run, as it
// happens, in the same shape fail uses for the one that ends a run. The
// error already carries the statement's position.
func reportFailed(_ int, err error) {
	reportErr(err, "statement failed")
}

// pickConn decides which connection a headless run uses: -c, else the
// config default, else the only one there is. An ad-hoc --dsn connection is
// the default whenever one was given, since typing a DSN is as explicit as a
// name gets.
func pickConn(cfg *config.Config) string {
	conn := flagConn
	if conn == "" && flagDSN != "" {
		conn = adHocConnName
	}
	if conn == "" {
		// $DBC_CONN: a shell's or a CI job's choice of connection, between
		// the command line's and the config's (N-287)
		conn = strings.TrimSpace(os.Getenv(connEnv))
	}
	if conn == "" {
		conn = cfg.DefaultConnection
	}
	if conn == "" && len(cfg.Connections) == 1 {
		conn = cfg.Connections[0].Name
	}
	if conn == "" {
		usage("multiple connections configured — pick one with -c <name>")
	}
	// A name the config does not have is a usage error (exit 2), checked
	// here, before anything opens: the manager's own "unknown connection"
	// would be a run failure (exit 1) that names none of the connections
	// there are. A default_connection is checked when the config loads.
	if _, ok := cfg.ConnByName(conn); !ok {
		usage(unknownConn(cfg, conn))
	}
	noteDemo(cfg, conn)
	return conn
}

// connDialect is how the connection a headless command runs on (pickConn)
// reads SQL — where its strings end (sqlsplit.Dialect) — for splitting the
// SQL it was given: the statements -f runs are the ones the engine would
// see, a 'a\' on Postgres closing at its quote. A connection missing from
// the config (pickConn's name, which the run then reports) is Generic.
func connDialect(cfg *config.Config) sqlsplit.Dialect {
	cc, _ := cfg.ConnByName(pickConn(cfg))
	return sqlsplit.DialectOf(cc.Driver)
}

// adHocConnName is the connection --dsn registers under.
const adHocConnName = "dsn"

// addAdHocConn appends the -dsn/-driver connection to the config so it runs
// through the same manager as configured ones. It exists so a CI job or a
// fresh server can `dbc --driver postgres --dsn "$DATABASE_URL" migrate up`
// with no config file — goose's whole command line, one flag longer.
func addAdHocConn(cfg *config.Config) error {
	tlsOpts := config.TLSOpts{TLS: flagTLS, TLSCA: flagTLSCA, TLSCert: flagTLSCert, TLSKey: flagTLSKey,
		TLSKeyPassword: flagTLSPass}
	if flagDSN == "" && flagDriver == "" {
		// The --tls flags describe the ad-hoc connection only; a configured
		// one takes its TLS from the config file. Ignoring them silently
		// would leave the user believing a -c run was encrypted.
		if tlsOpts.Set() {
			return serr.New("--tls, --tls-ca, --tls-cert, --tls-key and --tls-key-password go with --dsn " +
				"(a configured connection sets tls in the config file)")
		}
		return nil
	}
	if flagDSN == "" || flagDriver == "" {
		return serr.New("--dsn and --driver go together")
	}
	if _, err := db.Driver(flagDriver); err != nil {
		return err
	}
	if _, taken := cfg.ConnByName(adHocConnName); taken {
		return serr.New("a configured connection already uses the reserved name", "name", adHocConnName)
	}
	if err := tlsOpts.Check(); err != nil {
		return serr.Wrap(err, "op", "--tls flags")
	}
	// An "enc:v1:" --dsn is one `dbc encrypt` printed, so a script or a cron
	// line can carry it instead of the password; it opens with the key the
	// config file's envelopes use. Last of the checks, so a usage mistake
	// above is reported without reading the key. Unlike a config file's
	// envelope, what comes out is not ${VAR}-expanded: a --dsn never is —
	// the shell expands it, and an envelope's contents are out of its reach
	// only because the user chose to seal them as they are.
	dsn, err := config.OpenDSN(config.SavedFile(), "--dsn", flagDSN)
	if err != nil {
		return err
	}
	// base "": paths typed in the shell are relative to where it stands
	tlsOpts, warns := config.ExpandTLS(adHocConnName, tlsOpts, "")
	cfg.Warnings = append(cfg.Warnings, warns...)
	cfg.Connections = append(cfg.Connections, config.Connection{
		Name: adHocConnName, Driver: flagDriver, DSN: dsn, TLSOpts: tlsOpts,
	})
	return nil
}

// runHooks is how a caller shapes a run of statements. The zero value runs
// every statement in order and stops at the first failure.
type runHooks struct {
	// onResult, when not nil, is handed each result (with its statement's
	// 0-based index) as soon as its statement finishes, which is what lets
	// a headless run stream. A statement that returned several result sets
	// hands each in turn, with set saying which (the zero SetPos for a
	// statement's only set), so a banner can name it as the collected
	// document does. An error from it stops the run before the next
	// statement and comes back as is — it is the caller's failure, not the
	// statement's, so it is not tagged with a position.
	onResult func(i int, r *model.Result, set export.SetPos) error
	// keepGoing goes on past a failed statement instead of stopping there
	// (--keep-going). It still stops for a failure that says the rest cannot
	// run: a cancel (Ctrl+C means stop) or a dead connection (see
	// Session.Classify) — every later statement would fail too, or worse, run
	// on a fresh connection without the state the earlier ones set up.
	keepGoing bool
	// onFail, when not nil, is told of each failure keepGoing passes over,
	// with the error already tagged with the statement's position.
	onFail func(i int, err error)
	// onNotice, when not nil, is handed each server notice (Postgres's RAISE
	// NOTICE and friends) statement i raised, in order. It is called right
	// after the statement returns and before its result or failure is
	// handled, so a notice lands ahead of the error it led up to, as in
	// psql. The session buffers a statement's notices only until its next
	// Run (Session.Run resets the buffer), so they are drained here, per
	// statement, rather than once at the end.
	onNotice func(i int, n db.Notice)
}

// runOutcome is what a run of statements produced.
type runOutcome struct {
	results []*model.Result
	at      []int // at[i] is results[i]'s 1-based position among the statements
	failed  int   // statements that failed and were passed over (keepGoing)
}

// runStatements executes stmts in order on one session, as h says (see
// runHooks). It returns the results that completed, with their positions,
// and the error that stopped the run, so the caller can still report the
// work that got done. A failure in a multi-statement run is tagged with the
// statement's position.
func runStatements(ctx context.Context, sess *db.Session, stmts []sqlsplit.Stmt,
	h runHooks) (runOutcome, error) {

	out := runOutcome{
		results: make([]*model.Result, 0, len(stmts)),
		at:      make([]int, 0, len(stmts)),
	}
	for i, st := range stmts {
		res, err := sess.Run(ctx, st.Text)
		if h.onNotice != nil {
			for _, n := range sess.Notices() {
				h.onNotice(i, n)
			}
		}
		if err != nil {
			if len(stmts) > 1 {
				err = serr.Wrap(err, "statement", fmt.Sprintf("%d/%d", i+1, len(stmts)))
			}
			if !h.keepGoing || errors.Is(err, db.ErrCanceled) || sess.Classify(err) != db.FaultNone {
				return out, err
			}
			out.failed++
			if h.onFail != nil {
				h.onFail(i, err)
			}
			continue
		}
		// A statement that answered with several result sets (a MySQL
		// CALL whose procedure runs several SELECTs: model.Result.More)
		// puts each in the output as a result of its own, all at the
		// statement's position, and the banners name the set: "2/5 · set
		// 1/3", "2/5 · set 2/3" … (export.SetPositions reads the same off
		// out.at for the collected document).
		sets := res.Sets()
		for k, set := range sets {
			out.results = append(out.results, set)
			out.at = append(out.at, i+1)
			if h.onResult != nil {
				var sp export.SetPos
				if len(sets) > 1 {
					sp = export.SetPos{K: k + 1, N: len(sets)}
				}
				if err = h.onResult(i, set, sp); err != nil {
					return out, err
				}
			}
		}
	}
	return out, nil
}

// streamsResults decides whether a headless query writes each result as it
// arrives rather than all of them at the end. All three must hold:
//
//   - more than one statement: a single result has nothing to stream ahead
//     of, and it renders bare (no banner), which a stream could not know to
//     do until the run was over
//   - stdout, not -o: the file is written whole, and its "wrote N rows" line
//     is a total
//   - a block format (export.Streamable): HTML and JSON are one document
//     wrapped around every result, so they cannot close until the last one
//
// A streamed document is byte for byte what the collected one would be: both
// number each result by its statement's place in the whole run ("2/5"), so a
// run that stops early or passes over a failure reads the same either way.
func streamsResults(f export.Format, stmts int) bool {
	return stmts > 1 && flagOut == "" && export.Streamable(f)
}

// blockStream writes the results of a multi-statement run one block at a
// time, as export.RenderAll would lay them out: a banner (where the format
// has one) and the result, blocks joined by export.BlockSep. Each write goes
// straight to out — os.Stdout is unbuffered — so a block shows as soon as its
// statement finishes. The truncation note for a block goes to notes (stderr)
// right after it, so it lands next to the result it is about.
//
// A script's results stream too (show), with total 0: a script shows as many
// results as it likes, so its banners read "#2" rather than "2/5", and the
// document is export.RenderOpen's rather than RenderAll's.
type blockStream struct {
	out, notes io.Writer
	f          export.Format
	// total is the statements in the run, which the banners count against;
	// 0 means open-ended (a script), numbering blocks "#i"
	total int
	wrote int // blocks written so far, to know when a separator is due
	// err is the render or write failure that stopped the stream, kept so the
	// caller can tell it from the statement failure runStatements returns
	err error
}

// add writes result i (0-based), set set of its statement's (the zero
// SetPos for its only one). Its signature fits runStatements' onResult.
func (b *blockStream) add(i int, r *model.Result, set export.SetPos) error {
	noun, pos := b.where(i + 1)
	// the block, after the separator from the one before — or, first, the
	// document's BOM when csv_bom asks for one; csv_formula_guard in each
	// block (csvOut)
	var sb strings.Builder
	if b.wrote > 0 {
		sb.WriteString(export.BlockSep)
	} else {
		_ = export.WriteBOM(&sb, b.f, csvOut) // a strings.Builder does not fail
	}
	o := csvOut
	o.BOM = false
	if err := export.WriteSetBlockWith(&sb, r, b.f, i+1, b.total, set, o); err != nil {
		b.err = serr.Wrap(err, noun, pos)
		return b.err
	}
	block := sb.String()
	b.wrote++
	if _, err := io.WriteString(b.out, block); err != nil {
		b.err = serr.Wrap(err, noun, pos)
		return b.err
	}
	noteSetTruncatedAt(b.notes, r, noun+" "+pos, set, len(r.Rows))
	return nil
}

// show writes a script's next result — the one s.Show just pushed — as the
// block after the last. sdb's show callback has no error to return, so a
// failed write is kept on b.err, reported once through stop (the caller
// cancels the script with it), and every later result is dropped: a stream
// that lost a block must not go on as if the numbering still held.
func (b *blockStream) show(r *model.Result, stop func()) {
	if b.err != nil {
		return
	}
	// a shown result is a result of its own, never one of a statement's
	// sets: s.Show hands each set over as a show (sdb.Show), numbered "#i"
	if b.add(b.wrote, r, export.SetPos{}) != nil && stop != nil {
		stop()
	}
}

// where names block i (1-based) for errors and notes: the statement it came
// from in a query run ("statement", "2/5"), or its place among a script's
// results ("result", "#2").
func (b *blockStream) where(i int) (noun, pos string) {
	if b.total <= 0 {
		return "result", export.Pos(i, 0)
	}
	return "statement", export.Pos(i, b.total)
}

// emit renders the results to stdout, or to the --out file when one was given.
func emit(results []*model.Result, f export.Format) {
	emitRun(results, export.Seq(len(results)), len(results), f)
}

// emitRun is emit for a run of total statements in which not every one
// produced a result: at[i] is results[i]'s 1-based position, so the banners
// and notes name the statement they are about (see export.RenderRun).
//
// The document is written as it is rendered (export.WriteRun), not held
// as a string and then copied for os.WriteFile (N-282). The truncation
// notes follow it on stderr: a note printed first scrolls away above a
// long output, and a streamed one can only come after.
func emitRun(results []*model.Result, at []int, total int, f export.Format) {
	o := openOut()
	if err := export.WriteRunWith(o.w, results, at, total, f, csvOut); err != nil {
		o.failed(err, "render failed")
	}
	warnTruncated(os.Stderr, results, at, total)
	o.finish(os.Stderr, len(results), countRows(results))
}

// countRows is the rows the results hold, for the "wrote N rows" line.
func countRows(results []*model.Result) int {
	rows := 0
	for _, r := range results {
		rows += len(r.Rows)
	}
	return rows
}

// headlessOut is where a headless document goes as it is written: stdout,
// or with -o an export.File, which takes the --out path's place only when
// the document is whole (finish); a run that fails leaves the old file.
//
//	writer ─► w (64 KB bufio) ─► dest (keeps its first error) ─► os.Stdout
//	                                                         └─► export.File ─► rename onto --out
//
// dest remembers its own write error, so a failure can be reported as the
// write's ("write failed": a full disk, a read-only stdout) rather than the
// render's, which is all the renderer's returned error could say.
type headlessOut struct {
	w    *bufio.Writer
	dest *errWriter
	file *export.File // nil for stdout
}

// errWriter passes writes through and keeps the first error.
type errWriter struct {
	w   io.Writer
	err error
}

func (e *errWriter) Write(p []byte) (int, error) {
	n, err := e.w.Write(p)
	if err != nil && e.err == nil {
		e.err = err
	}
	return n, err
}

// openOut opens the run's destination: stdout, or the --out file's
// temporary twin, before anything runs — so a directory that is not there
// fails the run before a statement is sent.
func openOut() *headlessOut {
	o := &headlessOut{}
	var to io.Writer = os.Stdout
	if flagOut != "" {
		f, err := export.Create(flagOut)
		if err != nil {
			fail(err, "write failed")
		}
		o.file, to = f, f
	}
	o.dest = &errWriter{w: to}
	o.w = bufio.NewWriterSize(o.dest, 64<<10)
	return o
}

// name is the destination for an error's fields.
func (o *headlessOut) name() string {
	if o.file != nil {
		return flagOut
	}
	return "stdout"
}

// failed ends the run on a render or write failure: the --out file is
// dropped (the old one stays), and the message names the write when it
// was the destination that failed. On stdout what is still buffered is
// dropped, not flushed: after a render failure it is more of a document
// that cannot be finished, and after a write failure it cannot be written.
func (o *headlessOut) failed(err error, what string) {
	if o.file != nil {
		o.file.Abort()
	} else {
		o.w.Reset(io.Discard)
	}
	if o.dest.err != nil {
		fail(serr.Wrap(o.dest.err, "to", o.name()), "write failed")
	}
	fail(err, what)
}

// abort is a run's end without its document, when a statement failed or
// was stopped: the --out file's temporary twin removed, path untouched. On
// stdout what was written stays written — rows that went out as they
// arrived cannot be taken back — and what is still buffered goes after it,
// so the reader has every row that was read.
func (o *headlessOut) abort() {
	if o.file != nil {
		o.file.Abort()
		return
	}
	_ = o.w.Flush()
}

// finish writes out the rest and, for -o, puts the file in place and says
// so on note: "wrote 3 rows to x.csv", or "wrote 2 results (5 rows) to
// x.csv" for a run of several.
func (o *headlessOut) finish(note io.Writer, results, rows int) {
	if err := o.w.Flush(); err != nil {
		o.failed(err, "write failed")
	}
	if o.file == nil {
		return
	}
	if err := o.file.Commit(); err != nil {
		fail(err, "write failed")
	}
	noteWrote(note, results, rows)
}

// noteWrote is the line -o prints once the file is in place.
func noteWrote(note io.Writer, results, rows int) {
	if results > 1 {
		fmt.Fprintf(note, "wrote %d results (%s) to %s\n", results, model.CountRows(rows), flagOut)
		return
	}
	fmt.Fprintf(note, "wrote %s to %s\n", model.CountRows(rows), flagOut)
}

// rowStreams decides whether a headless query streams its rows: written as
// the driver reads them (db.StreamRows), never held, so `--max-rows 0`
// exports a table of any size in the memory of one row (N-282). Both must
// hold:
//
//   - one statement: several are written a result at a time already
//     (streamsResults), each whole; a statement's rows need not be
//   - CSV or TSV: a row is a line, and a statement's several result sets
//     (a MySQL CALL) are blocks with nothing between them but BlockSep —
//     the document export.WriteRun makes, whatever the sets turn out to
//     be. JSON is not: one set is a bare array of rows, several are an
//     array of envelopes, and which it is is known only after the first
//     set's rows have gone. Markdown and text need every row first, for a
//     banner's count or a column's width.
//
// To stdout and -o alike: -o writes into the file's temporary twin.
func rowStreams(f export.Format, stmts int) bool {
	return stmts == 1 && (f == export.CSV || f == export.TSV)
}

// rowStream is the db.RowSink of a streamed statement: each row is a CSV
// (or TSV) record on o as it arrives. It writes what export.WriteRun would
// write of the same result (TestRowStreamMatchesCollected): a header per
// set, the sets a BlockSep apart.
type rowStream struct {
	o      *headlessOut
	cw     *csv.Writer // CSV/TSV; nil for JSON
	json   bool
	jrows  *export.JSONRows // JSON: the one set's array, once it starts
	rec    []string         // the record a row is written from, reused (NULLs empty)
	counts []int            // rows per set, for the notes
	err    error            // the write failure that stopped the stream
}

// jsonStreams is rowStreams for -t json (N-332): one statement known to
// return one set of rows (db.OneRowSet: a query, not a CALL), so the
// document is a bare array of rows whatever arrives, and it can be written
// as the rows are read rather than held — 704 MB of RSS for a million rows
// of six columns, where CSV streamed in 42. A statement that may return
// several sets, or none, is collected as before: one set is an array,
// several are envelopes, and which is known only at the end.
func jsonStreams(cfg *config.Config, conn string, f export.Format, stmts []sqlsplit.Stmt) bool {
	if f != export.JSON || len(stmts) != 1 {
		return false
	}
	cc, ok := cfg.ConnByName(conn)
	return ok && db.OneRowSet(stmts[0].Text, cc.Driver)
}

func newRowStream(o *headlessOut, f export.Format) *rowStream {
	if f == export.JSON {
		return &rowStream{o: o, json: true}
	}
	// the document's BOM, when csv_bom asks for one, before anything: a
	// write error surfaces at the first row's, as any later one does
	_ = export.WriteBOM(o.w, f, csvOut)
	// csv.NewWriter takes o.w as its buffer (a bufio.Writer at least its
	// default size is used as it is), so there is one buffer, not two
	cw := csv.NewWriter(o.w)
	if f == export.TSV {
		cw.Comma = '\t'
	}
	return &rowStream{o: o, cw: cw}
}

// Set starts a result set: the BlockSep after the last one, and its header.
// For JSON, the one set's array (jsonStreams allows no other).
func (s *rowStream) Set(cols []string) error {
	if s.json {
		if s.jrows != nil {
			s.err = errors.New("a second result set from a statement streamed as one JSON array")
			return s.err
		}
		s.jrows = export.NewJSONRows(s.o.w, cols)
		s.counts = append(s.counts, 0)
		return nil
	}
	if len(s.counts) > 0 {
		s.cw.Flush() // the record before goes first
		if _, err := s.o.w.WriteString(export.BlockSep); err != nil {
			s.err = err
			return err
		}
	}
	s.counts = append(s.counts, 0)
	return s.write(cols)
}

// Row writes one row, as its display text with a NULL as an empty field
// (export.DelimitedRecord, as a collected CSV writes it), and with
// csv_formula_guard a formula-like text cell quoted (export.GuardRecord).
func (s *rowStream) Row(disp []string, raw []any) error {
	s.counts[len(s.counts)-1]++
	if s.json {
		if err := s.jrows.Row(raw); err != nil {
			s.err = err
			return err
		}
		return nil
	}
	s.rec = export.DelimitedRecord(s.rec, disp, raw)
	if csvOut.FormulaGuard {
		export.GuardRecord(s.rec, raw)
	}
	return s.write(s.rec)
}

func (s *rowStream) write(rec []string) error {
	if err := s.cw.Write(rec); err != nil {
		s.err = err
		return err
	}
	return nil
}

// end writes out the rest of a streamed run once its statement has
// returned: a result the statement did not stream (an INSERT's rows
// affected, a SELECT with neither columns nor rows) rendered as it would
// have been, the truncation notes, and the --out file put in place.
func (s *rowStream) end(run runOutcome, f export.Format) {
	if s.json {
		if s.jrows != nil && s.err == nil {
			if err := s.jrows.End(); err != nil {
				s.err = err
			}
		}
	} else {
		s.cw.Flush()
		if err := s.cw.Error(); err != nil && s.err == nil {
			s.err = err
		}
	}
	if s.err != nil {
		s.o.failed(s.err, "write failed")
	}
	if len(s.counts) == 0 {
		if len(run.results) > 0 {
			// the BOM, if any, went out when the stream began
			o := csvOut
			o.BOM = false
			if err := export.WriteRunWith(s.o.w, run.results, run.at, 1, f, o); err != nil {
				s.o.failed(err, "render failed")
			}
		}
		warnTruncated(os.Stderr, run.results, run.at, 1)
		s.o.finish(os.Stderr, len(run.results), countRows(run.results))
		return
	}
	rows := 0
	sets := export.SetPositions(run.at)
	for i, r := range run.results {
		n := len(r.Rows)
		if i < len(s.counts) {
			n = s.counts[i]
		}
		rows += n
		noteSetTruncatedAt(os.Stderr, r, "", sets[i], n)
	}
	s.o.finish(os.Stderr, len(run.results), rows)
}

// writeOut sends a rendered document to stdout, or to the --out file with a
// line saying how much went there. results are what out was rendered from,
// for that count.
func writeOut(out string, results []*model.Result) { writeOutTo(os.Stdout, out, results) }

// writeOutTo is writeOut with the "wrote …" line on note: a pipeline or
// job run under -t json keeps stdout for its own document
// (runJSONResults).
func writeOutTo(note io.Writer, out string, results []*model.Result) {
	if flagOut == "" {
		// checked: `dbc -t csv … > /full/disk/x.csv` used to exit 0 with a
		// short file (N-267). A closed pipe (| head) never gets here: Go
		// ends the process on SIGPIPE for a write to stdout.
		if _, err := io.WriteString(os.Stdout, out); err != nil {
			fail(serr.Wrap(err, "to", "stdout"), "write failed")
		}
		return
	}
	// beside the path and renamed into place, as every -o is (export.File),
	// rather than a []byte copy of out for os.WriteFile
	if err := export.WriteFile(flagOut, func(w io.Writer) error {
		_, err := io.WriteString(w, out)
		return err
	}); err != nil {
		fail(serr.Wrap(err, "path", flagOut), "write failed")
	}
	noteWrote(note, len(results), countRows(results))
}

// warnTruncated notes on w (stderr) every result that hit the max_rows cap.
// Multi-statement banners and JSON envelopes carry the flag themselves, but a
// single-statement CSV/TSV/text export would otherwise look complete while
// quietly missing rows — and stderr keeps the note out of the data stream.
//
// at and total place each result in its run, as for emitRun; a result
// that is one of its statement's several sets is named as such
// (export.SetPositions), so "result truncated" says which set it was.
func warnTruncated(w io.Writer, results []*model.Result, at []int, total int) {
	sets := export.SetPositions(at)
	for i, r := range results {
		what := ""
		if total > 1 {
			what = "statement " + export.Pos(at[i], total)
		}
		noteSetTruncatedAt(w, r, what, sets[i], len(r.Rows))
	}
}

// noteTruncated writes warnTruncated's note for one result, if it hit the
// cap. what names the result — "statement 2/5", a script's "result #2" — or
// is "" for a lone result, which needs no name.
//
// It also says when the statement's result sets were themselves cut short
// (model.Result.MoreCut, which only a statement's first set carries): the
// ones dropped are in no output at all, so nothing else would say so.
func noteTruncated(w io.Writer, r *model.Result, what string) {
	noteTruncatedAt(w, r, what, len(r.Rows))
}

// noteTruncatedAt is noteTruncated for a result whose rows were streamed
// rather than held (rowStream): rows is how many went out.
func noteTruncatedAt(w io.Writer, r *model.Result, what string, rows int) {
	noteSetTruncatedAt(w, r, what, export.SetPos{}, rows)
}

// noteSetTruncatedAt is noteTruncatedAt for a result that is set set of its
// statement's several (the zero SetPos: its only one). The two notes are
// about different things, so they are named differently:
//
//   - the dropped sets are the statement's: "statement 2/5: the statement
//     returned more than 51 result sets …", on its first set, which alone
//     carries MoreCut
//   - a cut at max_rows is one set's: "statement 2/5 · set 2/3: result
//     truncated …", or "set 2/3: …" for a lone statement, whose what is ""
func noteSetTruncatedAt(w io.Writer, r *model.Result, what string, set export.SetPos, rows int) {
	stmt := what
	if stmt != "" {
		stmt += ": "
	}
	if r.MoreCut {
		fmt.Fprintf(w, "note: %sthe statement returned more than %d result sets — the rest were dropped — max_result_sets in config for more\n",
			stmt, 1+len(r.More))
	}
	if !r.Truncated {
		return
	}
	one := what
	if s := set.String(); s != "" {
		if one != "" {
			one += " · "
		}
		one += s
	}
	if one != "" {
		one += ": "
	}
	fmt.Fprintf(w, "note: %sresult truncated at %d rows — --max-rows N (0: no cap) or max_rows in config for more\n",
		one, rows)
}

// runScriptHeadless runs a Go script, a file or a built-in example. The
// results it pushes with s.Show go out one of two ways:
//
//   - streamed, in a block format on stdout (scriptStreams): each result is
//     written the moment it is shown, so it lands in order with the s.Print
//     lines around it instead of after all of them. A script's result count
//     is open-ended, so each block's banner reads "#2", not "2/5" — and a
//     lone result carries one too, since the stream could not know it would
//     stay alone.
//   - collected, for -o, HTML, and JSON: rendered together when the script
//     returns, so -t json yields one array rather than a run of separate
//     documents, and -o writes one file. A block format collected is
//     export.RenderOpen's document — the bytes the stream would have written,
//     so `> file` and `-o file` agree.
func runScriptHeadless(cfg *config.Config, mgr *db.Manager, ref config.ScriptRef, f export.Format) {
	ctx, stop := interruptible()
	defer stop()
	// a script may build or run a pipeline placing the user's plugins
	loadPlugins(cfg)

	var results []*model.Result
	show := func(r *model.Result) { results = append(results, r) }
	var stream *blockStream
	if scriptStreams(f) {
		// total 0: open-ended, "#i" banners. A failed write cancels the
		// script's context, so its next query fails and it unwinds rather than
		// computing results nobody will see.
		stream = &blockStream{out: os.Stdout, notes: os.Stderr, f: f}
		show = func(r *model.Result) { stream.show(r, stop) }
	}
	logOut := scriptLog(f)

	s := sdb.New(mgr, show,
		func(msg string) { fmt.Fprintln(logOut, msg) },
	).WithContext(ctx).WithPaths(sdb.Paths{ScriptsDir: cfg.ScriptsDir, PipelinesDir: cfg.PipelinesDir,
		JobsDir: cfg.JobsDir, RunsDir: cfg.RunsDir, FilesDir: cfg.FilesDir}).WithCSV(cfg.CSVOptions())

	var err error
	if ref.Example != nil {
		// a sample runs from the binary's copy; nothing is written to disk
		err = script.RunSource(ref.Label(), ref.Example.Text, s)
	} else {
		err = script.Run(ref.Path, s)
	}
	if stream != nil && stream.err != nil {
		// checked before err: the script was canceled because output failed,
		// and "script canceled" would hide why
		fail(stream.err, "render failed")
	}
	// output first: a script that failed on its third query still showed two.
	// A streamed script already wrote them, one at a time.
	if len(results) > 0 {
		emitScript(results, f)
	}
	if err != nil {
		// sdb.IsCanceled, not db.ErrCanceled alone: a stop during a Copy,
		// Reader or Writer carries context.Canceled (the etl package does
		// not know db), and used to exit 1 as a failure
		if sdb.IsCanceled(err) {
			canceled("script")
		}
		fail(err, "script failed")
	}
}

// scriptStreams decides whether a headless script writes each result as it
// is shown: on stdout (-o writes one file, with a total in its "wrote" line)
// and in a block format (HTML and JSON are one document around every result).
// Unlike streamsResults there is no count to check — a script's is not known
// until it returns, and the "#i" banners do not need it.
func scriptStreams(f export.Format) bool {
	return flagOut == "" && export.Streamable(f)
}

// emitScript renders a script's collected results. A block format gets
// export.RenderOpen's "#i" document, the one a stream to stdout would have
// written; HTML and JSON render as a run of that many results, as they always
// have — collected, their count is known.
func emitScript(results []*model.Result, f export.Format) {
	if !export.Streamable(f) {
		emit(results, f)
		return
	}
	out, err := export.RenderOpenWith(results, f, csvOut)
	if err != nil {
		fail(err, "render failed")
	}
	for i, r := range results {
		noteTruncated(os.Stderr, r, "result "+export.Pos(i+1, 0))
	}
	writeOut(out, results)
}

// scriptLog picks where a script's s.Print output goes. It is progress, not
// data, so it streams as it happens — but it can only share stdout with the
// results when they are a human-readable table. Interleaved in csv or json it
// would corrupt the stream, so there it goes to stderr instead.
func scriptLog(f export.Format) io.Writer {
	if flagOut == "" && f != export.Text {
		return os.Stderr
	}
	return os.Stdout
}

// interruptible returns a context canceled by Ctrl+C or SIGTERM, so a long
// headless query is aborted on the server rather than orphaned.
//
// A SECOND signal exits at once (N-268). The first only asks the run to
// stop, and stopping is cooperative: a script's Go code or a pipeline
// node that ignores the ask runs on. signal.NotifyContext kept catching
// the signals after the first, so every later Ctrl+C was swallowed and
// only SIGKILL ended the process. Now:
//
//	signal ─► the context canceled (the run rolls back and ends as usual)
//	   │  still going 2 s later ─► "still stopping — Ctrl+C again to exit at once"
//	   ▼
//	signal again ─► exit 130 now; the server rolls back what the closed
//	                connections held, and a run's record reads interrupted
func interruptible() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	over := make(chan struct{})
	go func() {
		select {
		case <-sigs:
		case <-over:
			return
		}
		cancel()
		hint := time.NewTimer(2 * time.Second)
		defer hint.Stop()
		for {
			select {
			case <-sigs:
				fmt.Fprintln(os.Stderr, "interrupted again — exiting without waiting for the run to stop")
				logger.CloseLog()
				os.Exit(130)
			case <-hint.C:
				fmt.Fprintln(os.Stderr, "still stopping — Ctrl+C again to exit at once")
			case <-over:
				return
			}
		}
	}()
	var once sync.Once
	return ctx, func() {
		once.Do(func() {
			signal.Stop(sigs)
			close(over)
		})
		cancel()
	}
}

func canceled(what string) {
	fmt.Fprintf(os.Stderr, "%s canceled\n", what)
	logger.CloseLog()
	os.Exit(130) // conventional exit status for an interrupt
}

// fail reports err (see errLine: one plain line on stderr, or the
// structured log line under DBC_LOG_ERRORS) and exits 1 — or exitConnect
// when the error is a connection that could not be opened (db's
// connectErr), so a script can tell "could not reach the database" from
// "the statement failed" (N-287).
func fail(err error, msg string) {
	reportErr(err, msg)
	logger.CloseLog()
	if db.IsConnectErr(err) {
		os.Exit(exitConnect)
	}
	os.Exit(1)
}

// exitConnect is the exit status of a run whose connection could not be
// opened: unreachable, refused, a bad DSN or TLS file, a file in use. 3 is
// explain's --fail-on.
const exitConnect = 4

// connEnv names the environment variable that picks a headless run's
// connection when -c does not (pickConn).
const connEnv = "DBC_CONN"
