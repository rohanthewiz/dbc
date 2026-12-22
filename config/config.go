package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/rohanthewiz/serr"

	// sqlsplit for its format options (FormatKeywords). It imports nothing
	// but the standard library, so it can never close a cycle back to
	// config, and the format_keywords spellings stay in one place
	// (sqlsplit.ParseKeywordCase) rather than being repeated here.
	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

const (
	defaultMaxRows = 1000

	// DefaultAIContextRows mirrors ai.DefaultContextRows. It is repeated
	// rather than imported so config stays a leaf package that every other
	// one can depend on.
	DefaultAIContextRows = 10

	// defaultMaxDisplayRows sits above defaultMaxRows on purpose: at the stock
	// max_rows the display cap never bites, and it only starts doing anything
	// once someone raises max_rows for an export.
	defaultMaxDisplayRows = 2000

	// DefaultResultTabs is how many result tabs one connection's result set
	// holds when result_tabs is not set (see Config.ResultTabs), and
	// MaxResultTabs the most it may be set to. Each tab keeps a whole
	// result — up to max_rows rows — alive for as long as its query tab
	// lives, per connection that tab has visited, so the ceiling is there
	// to keep a typo (1000) from quietly pinning a lot of memory.
	DefaultResultTabs = 10
	MaxResultTabs     = 50

	// DefaultResultSets is how many result sets one statement keeps when
	// max_result_sets is not set (see Config.MaxResultSets): the first and
	// 50 more. A procedure written to report several things returns a
	// handful; one that SELECTs inside a loop returns a set per iteration,
	// and this is where such a runaway stops filling memory. There is no
	// ceiling, unlike result_tabs: each set is already cut at max_rows, so
	// a large value costs only what the procedure really sends.
	DefaultResultSets = 51

	// DefaultConnIdleTimeout is how long a pooled connection may sit unused
	// before the pool closes it (conn_idle_timeout). database/sql's own
	// default is forever, which keeps server-side backends — their memory and
	// a slot in the server's max_connections — alive for hours after the
	// last query. An hour is long enough that interactive use (run, read,
	// think, run again) never pays a reconnect, and short enough that a dbc
	// left open overnight gives its connections back. It is a ceiling, not a
	// keepalive: a server or proxy that cuts idle connections sooner still
	// does, and the drivers' liveness checks on checkout replace those
	// transparently (for Postgres, with db.pgShouldPing's help: pgx alone
	// skips the check within a second of the last checkout). The editor's
	// pinned session is checked out, never idle,
	// so this never expires it.
	DefaultConnIdleTimeout = time.Hour

	// DefaultConnectTimeout bounds opening a connection (connect_timeout):
	// the dial, the handshake and the first ping together. Without it an
	// unreachable host fails only at the OS's TCP connect timeout — over a
	// minute — while the UI shows "connecting…". Five seconds is ample for
	// any reachable server, including one across a VPN, and short enough that
	// a wrong host or a down VPN is reported while the user is still looking.
	DefaultConnectTimeout = 5 * time.Second

	// DefaultCatalogTimeout bounds the sidebar's table list (catalog_timeout)
	// — the read a connect, a refresh or a schema pick makes of the
	// catalog — and the routine list and definitions read beside it. It was
	// a fixed 10s, which a production database with a large catalog (tens of
	// thousands of relations, partitions included) behind a VPN could
	// exceed, leaving the sidebar empty with "context deadline exceeded".
	// A minute is generous for any catalog worth listing, and costs nothing
	// on a small one (the budget is a ceiling, not a wait); the connect stays
	// cancelable throughout (Ctrl+K), so a long budget never traps the user.
	DefaultCatalogTimeout = time.Minute
)

// Names of the built-in demo connections. Both are registered when no config
// file is found, so the two embedded engines can be queried side by side
// without writing a config first.
const (
	// DemoBytdb is the bytdb-backed demo, and the one active by default.
	DemoBytdb = "demo-bytdb"

	// DemoSQLite is the in-memory SQLite demo. It was plain "demo" before the
	// bytdb demo arrived; the engine suffix now names both the same way. The
	// shipped scripts name it directly — their ? placeholders are SQLite's, so
	// they could not run on the bytdb demo ($1) under any name.
	DemoSQLite = "demo-sqlite"
)

// DemoEngine names which built-in demo connection starts out active. Both
// connections exist either way — this only picks the default.
type DemoEngine string

const (
	DemoDefault      DemoEngine = "" // same as DemoEngineBytdb
	DemoEngineBytdb  DemoEngine = "bytdb"
	DemoEngineSQLite DemoEngine = "sqlite"
)

// ParseDemoEngine resolves a -demo flag or $DBC_DEMO value. An empty string is
// the default (bytdb); anything unrecognized is an error rather than a silent
// fallback, because silently ignoring it would leave the user staring at the
// engine they just asked not to use.
func ParseDemoEngine(s string) (DemoEngine, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return DemoDefault, nil
	case "bytdb":
		return DemoEngineBytdb, nil
	case "sqlite", "sqlite3":
		return DemoEngineSQLite, nil
	}
	return DemoDefault, serr.New("unknown demo engine (use bytdb or sqlite)", "demo", s)
}

// Connection describes one database host connection.
type Connection struct {
	Name   string `toml:"name"`
	Driver string `toml:"driver"` // postgres | mysql | sqlite | bytdb
	DSN    string `toml:"dsn"`    // env vars are expanded, e.g. ${PGPASS}

	// TLSOpts holds the tls, tls_ca, tls_cert and tls_key keys: TLS for
	// postgres and mysql, one spelling for both — see tls.go. Embedded
	// untagged so the keys sit flat beside dsn. Load leaves the paths
	// absolute (ExpandTLS), so the db package never has to know which file
	// they were written in.
	TLSOpts

	// Migrations is the directory `dbc migrate` reads for this connection,
	// relative to the working directory. Per connection rather than global
	// because a config typically lists several databases and each has its
	// own schema. Empty means the -dir flag (or ".") decides.
	Migrations string `toml:"migrations"`

	// AIRows lets the AI assistant see this connection's result ROWS (up to
	// ai_context_rows of them). Off by default and per connection, because
	// rows are the database's contents and sending them to a hosted model is
	// a decision about that data: fine for a scratch database, not
	// something a production connection should do because a global switch
	// was flipped. The query text and errors go regardless — see package ai.
	AIRows bool `toml:"ai_rows"`

	// Introspect is how much of this connection's database dbc reads
	// unasked — "full", "names" or "off" (introspect.go) — and "" for the
	// global default (Config.Introspect). Per connection for AIRows's
	// reason turned around: it is a decision about one database (a
	// production catalog too big to count on every connect), which a global
	// switch would impose on the scratch databases beside it. Read it
	// through Config.IntrospectFor, which settles the default.
	Introspect string `toml:"introspect"`

	// Care holds the keys that say how careful to be with this connection:
	// label, color and read_only (care.go). Embedded untagged, as TLSOpts is.
	Care

	// Demo marks a built-in demo connection, the only kind db.Manager seeds
	// with the demo cats table when it opens it. Set by demoFallback alone,
	// never read from a file: seeding runs CREATE TABLE and DELETE FROM cats,
	// so it must not be possible to switch on for a real database. It is a
	// per-connection flag rather than Config.Demo because a demo config can
	// also carry the ad-hoc --dsn connection, which is the user's database.
	Demo bool `toml:"-"`

	// Web marks a connection added from inside dbc — dbc web's browser UI
	// or the TUI's connection form (package connedit) — and kept in the
	// saved-connections file (connections.toml, see SavedStore), not in the
	// config file. Never read from a file's key — MergeSaved sets it — so
	// both UIs can tell which ones they may edit or remove: the config file's
	// connections are the file's to change. Every dbc merges the saved ones,
	// so the TUI and headless runs list them too.
	Web bool `toml:"-"`

	// Base and Database describe a connection derived from a configured
	// one: the same server, credentials and TLS, opened on another database
	// of that server. ConnByName makes one up for a name of the form
	// "<base>/<database>" (see DatabaseSep); none is ever stored, in the
	// config or the saved-connections file. Database overrides whatever
	// database the DSN names when the pool is opened (db.openPool); "" keeps
	// the DSN's. Both are "" on a configured connection.
	Base     string `toml:"-"`
	Database string `toml:"-"`
}

// DatabaseSep joins a configured connection's name to one of its server's
// databases, in a derived connection's name: "ProdDr/analytics".
//
// A Postgres connection is bound to one database — every catalog the
// server has is per database, and there is no USE to move a session to
// another — so reaching a second database on the same host means opening a
// second pool. A MySQL pool is opened the same way, on the database its
// sidebar lists (see SupportsDatabases). Naming that pool "<base>/<database>" lets everything keyed by
// connection name (the Manager's pools and row counts, the pinned session,
// history, saved tabs, the web layout's per-connection keys) keep working
// with no second key, and a tab saved on a derived connection reopens on it
// after a restart, because the name alone says how to rebuild it.
const DatabaseSep = "/"

// DerivedName is the name of base's connection to database.
func DerivedName(base, database string) string { return base + DatabaseSep + database }

// SupportsDatabases reports whether a driver's connections can be derived
// onto another database of their server: Postgres, and MySQL (MariaDB
// too). Both tie what a connection's sidebar lists to the database its DSN
// names — Postgres because every catalog is per database, MySQL because
// dbc scopes its catalog queries to DATABASE() — so on both another
// database is another connection. MySQL could USE its way across instead,
// but a pool's connections are interchangeable and a USE would stick to
// only one of them; setting the database the pool dials with keeps every
// connection of it on the same one. SQLite and bytdb open one file, with
// no server to hold a second database.
//
// db.HasDatabases (the database pickers) is this same set, so a picker
// never offers a database ConnByName could not derive.
func SupportsDatabases(driver string) bool {
	switch strings.ToLower(driver) {
	case "postgres", "postgresql", "pg", "pgx", "mysql", "mariadb":
		return true
	}
	return false
}

// Config is the application configuration.
type Config struct {
	// ScriptsDir is where Go scripts live. Load leaves it absolute (see
	// ResolveScriptsDir in scripts.go): as written it is relative to the
	// config file, and absent it is ~/.config/dbc/scripts.
	ScriptsDir string `toml:"scripts_dir"`
	// PipelinesDir is where pipelines live (pipelines.go): absolute after
	// Load, ~/.config/dbc/pipelines when the file does not say.
	PipelinesDir string `toml:"pipelines_dir"`
	// JobsDir is where jobs live (jobs.go: DAGs of pipelines with
	// triggers), RunsDir where each run of a job or a pipeline leaves its
	// record; both absolute after Load, beside the scripts when the file
	// does not say.
	JobsDir string `toml:"jobs_dir"`
	RunsDir string `toml:"runs_dir"`
	// PluginsDir is where the user's pipeline plugins live (plugins.go:
	// Go files, each one kind of node), absolute after Load, beside the
	// scripts when the file does not say.
	PluginsDir string `toml:"plugins_dir"`
	// FilesDir is where a relative path in a pipeline's file node — and in
	// a script's s.Export or s.Path — resolves (files.go), whichever
	// process runs it: absolute after Load, the home directory when the
	// file does not say.
	FilesDir string `toml:"files_dir"`
	// RunsKeep is how many records of each job and of each pipeline are
	// kept, the oldest pruned after a run ends; 0 means DefaultRunsKeep.
	RunsKeep int `toml:"runs_keep"`
	MaxRows  int `toml:"max_rows"` // rows fetched from the server

	// MaxResultSets caps the result sets kept from one statement
	// (model.Result and its More): a MySQL CALL whose procedure runs
	// several SELECTs answers with a set for each. Sets past the cap are
	// read off the wire and dropped, and the run says so
	// (model.Result.MoreCut). Unset, or 0 or less, is DefaultResultSets, as
	// max_rows' is its default; 1 keeps the first set alone. Read it
	// through ResultSetLimit, which also covers a Config built in code.
	MaxResultSets int `toml:"max_result_sets"`

	// PGBin is the directory holding PostgreSQL's client tools (pg_dump,
	// pg_restore) for dumps — `dbc dump` and both UIs' "Dump database…".
	// Empty means look for them (pgdump.Locate). Resolved like scripts_dir:
	// absolute after Load, relative to the config file as written.
	PGBin string `toml:"pg_bin"`

	// MaxDisplayRows caps how many of those rows the TUI table renders. It is
	// separate from MaxRows because the two are limited by different things:
	// fetching more is a question of memory and patience, rendering more costs
	// a widget per value and shows up as a sluggish scroll. Raising max_rows
	// for the sake of an export should not make the table crawl. Zero means no
	// display cap.
	MaxDisplayRows int `toml:"max_display_rows"`

	// ResultTabs caps the tabs in one connection's result set: each query
	// tab keeps a result set per connection it has been on, and a run
	// lands in the set's current tab, or in a new one when that tab is
	// pinned. Past the cap the oldest unpinned tab is dropped. Unset is
	// DefaultResultTabs; Load keeps it within 1…MaxResultTabs. Read it
	// through ResultTabLimit, which also covers a Config built in code.
	ResultTabs int `toml:"result_tabs"`

	// The AI assistant (package ai). AIAgent picks the ACP backend —
	// "copilot" (the default), "claude" or "gemini"; AIModel is a preferred
	// model id, applied when the agent offers it. AIEffort is a preferred
	// reasoning-effort level ("low" … "max", as the agent names them),
	// applied likewise and again after each model switch — not validated
	// here, since which levels exist is the agent's and the model's to say.
	// AIContextRows caps how many result rows go with a question on
	// connections that allow rows at all (ai_rows); 0 sends none, and unset
	// means ai.DefaultContextRows.
	AIAgent       string `toml:"ai_agent"`
	AIModel       string `toml:"ai_model"`
	AIEffort      string `toml:"ai_effort"`
	AIContextRows int    `toml:"ai_context_rows"`

	// ConnIdleTimeout is how long a pooled connection may sit idle before it
	// is closed; see DefaultConnIdleTimeout. Written as a duration string in
	// the file ("30m", "2h"); 0 keeps idle connections open indefinitely, as
	// database/sql does by default. It applies to every connection — it is a
	// question of how long dbc sits idle, not of which database it talks to.
	ConnIdleTimeout time.Duration `toml:"conn_idle_timeout"`

	// ConnectTimeout caps opening a connection; see DefaultConnectTimeout.
	// A duration string in the file ("10s"); 0 sets no limit of dbc's own,
	// leaving it to the driver (a DSN's own connect_timeout, say) and the OS.
	// A DSN-level timeout still applies either way — whichever is shorter
	// wins. Global for the same reason as ConnIdleTimeout.
	ConnectTimeout time.Duration `toml:"connect_timeout"`

	// CatalogTimeout caps reading the sidebar's table list (and routines);
	// see DefaultCatalogTimeout. A duration string in the file ("1m"); 0
	// sets no limit, leaving only a cancel (Ctrl+K) to stop a slow read.
	// Global, like ConnectTimeout: a statement_timeout on the server still
	// applies, whichever is shorter.
	CatalogTimeout time.Duration `toml:"catalog_timeout"`

	// Introspect is the default level of introspection — how much of a
	// database is read unasked: "full" (the default), "names" or "off"; see
	// introspect.go. A connection's own introspect overrides it. Load
	// normalizes it to one of the three, warning on anything else; read it
	// through IntrospectFor (or IntrospectDefault), which also cover a
	// Config built in code.
	Introspect string `toml:"introspect"`

	// PlanTheme is the palette of the plan pictures the shell and the TUI
	// draw — `dbc explain -t pdf|jpeg|png` and the TUI's Save as PDF /
	// JPEG, and the schema diagrams of `dbc erd -t png|jpeg` and the TUI's
	// Diagram items: "dark" (the default, dbc's own slate) or "light" (paper, kinder
	// to a printer). Load normalizes it to one of the two, so readers can
	// hand it to theme.ByName without a second error to handle. dbc web
	// ignores it: its files follow the light or dark the view is wearing.
	// A string rather than a theme.Palette so config stays a leaf package.
	PlanTheme string `toml:"plan_theme"`

	// FormatKeywords is the case Format SQL writes keywords in, in the TUI
	// (⌥⇧F) and dbc web (Shift+Alt+F) alike: "upper" (the default),
	// "lower", or "keep" for each keyword as it was typed. Only keywords are
	// ever re-cased; identifiers, strings and comments keep theirs in any
	// case. A config key rather than a second Format menu row because it is
	// a house style — one who writes lower-case SQL wants it kept so every
	// time, not picked per format. Load normalizes it to one of the three
	// names, warning on anything else; read it through FormatOptions.
	FormatKeywords string `toml:"format_keywords"`

	// CSVBOM and CSVFormulaGuard are a CSV or TSV export's two options
	// (export.CSVOptions, N-334): a UTF-8 byte order mark first, so Excel
	// reads the file as UTF-8, and a ' before a text cell a spreadsheet
	// would read as a formula. Both change the bytes written, so both are
	// off unless set. They apply to every export dbc writes to a file or
	// stdout — the CLI's -t csv, the TUI's and dbc web's export dialogs, a
	// script's s.Export — never to a copy: read them through CSVOptions.
	// Config keys rather than a choice per export because they follow who
	// the files are for, which is the same from one export to the next.
	CSVBOM          bool `toml:"csv_bom"`
	CSVFormulaGuard bool `toml:"csv_formula_guard"`

	DefaultConnection string `toml:"default_connection"`

	// Connections is written freely while the config is being built (Load,
	// the demo pruning, an ad-hoc --dsn), when nothing else can see it. Once
	// something may run beside a change — dbc web adding a connection while
	// its tabs connect and run — the change goes through AddConn/RemoveConn/
	// ReplaceConn and every reader through Conns/ConnByName, which take connMu.
	//
	// The writers are copy-on-write: AddConn, RemoveConn and ReplaceConn
	// build a new slice rather than edit the old one in place, so a slice a
	// reader got from Conns (or a range over the field that began before the
	// change) never sees an element change under it.
	Connections []Connection `toml:"connection"`
	connMu      sync.RWMutex

	Path string `toml:"-"` // file the config was loaded from ("" if none)
	Demo bool   `toml:"-"` // true when running with the built-in demo connection
	// Searched is where a config file was looked for, when none was found
	// (Demo): the paths, absolute, in the order tried
	Searched []string `toml:"-"`

	// Warnings are load-time findings worth telling the user about but not
	// worth refusing to start over, e.g. a DSN referencing an unset env var.
	Warnings []string `toml:"-"`
}

// Load reads the config from an explicit path, or searches ./dbc.toml then
// ~/.config/dbc/config.toml. With no config anywhere, it falls back to the
// built-in demo connections so the app is usable immediately.
func Load(explicit string) (*Config, error) {
	return LoadDemo(explicit, DemoDefault)
}

// LoadDemo is Load with a say in which built-in demo connection starts out
// active. The choice only matters when there is no config file: a real config
// names its own default_connection.
func LoadDemo(explicit string, demo DemoEngine) (*Config, error) {
	cfg := &Config{MaxRows: defaultMaxRows, MaxResultSets: DefaultResultSets,
		MaxDisplayRows: defaultMaxDisplayRows, AIContextRows: DefaultAIContextRows,
		ResultTabs:      DefaultResultTabs,
		ConnIdleTimeout: DefaultConnIdleTimeout, ConnectTimeout: DefaultConnectTimeout,
		CatalogTimeout: DefaultCatalogTimeout, PlanTheme: "dark",
		Introspect:     IntrospectFull,
		FormatKeywords: sqlsplit.UpperKeywords.String()}

	path := explicit
	if path == "" {
		for _, p := range searchPaths() {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}

	if path == "" {
		// where it looked, for a headless run to say (main.go noteDemo): a
		// run meant for a real database that lands on the demo instead —
		// cron with another HOME — is told why. Absolute, so the working
		// directory that ./dbc.toml was looked for in is plain.
		for _, p := range searchPaths() {
			if abs, err := filepath.Abs(p); err == nil {
				p = abs
			}
			cfg.Searched = append(cfg.Searched, p)
		}
		cfg.demoFallback(demo)
		cfg.resolveScripts("")
		return cfg, nil // Introspect is the default set above: no file to say otherwise
	}

	// The defaults above survive decoding for keys the file leaves out, which
	// is what makes an explicit ai_context_rows = 0 ("send no rows")
	// distinguishable from an absent key without a pointer field.
	md, err := toml.DecodeFile(path, cfg)
	if err != nil {
		return nil, serr.Wrap(err, "config_path", path)
	}
	// Keys nothing decoded (strict.go): a warning at the top level, a
	// failed load inside a [[connection]]. Before the value checks below,
	// so a misspelled key's warning comes first, beside the defaults it
	// left in place.
	if err = cfg.checkStray(md, path); err != nil {
		return nil, err
	}
	cfg.Path = path
	if cfg.AIContextRows < 0 {
		cfg.AIContextRows = DefaultAIContextRows
	}

	if cfg.MaxRows <= 0 {
		cfg.MaxRows = defaultMaxRows
	}
	if cfg.MaxResultSets <= 0 {
		cfg.MaxResultSets = DefaultResultSets
	}
	if cfg.MaxDisplayRows < 0 {
		cfg.MaxDisplayRows = defaultMaxDisplayRows
	}
	cfg.checkResultTabs()
	cfg.checkDuration("conn_idle_timeout", &cfg.ConnIdleTimeout, DefaultConnIdleTimeout)
	cfg.checkDuration("connect_timeout", &cfg.ConnectTimeout, DefaultConnectTimeout)
	cfg.checkDuration("catalog_timeout", &cfg.CatalogTimeout, DefaultCatalogTimeout)
	cfg.checkPlanTheme()
	cfg.checkFormatKeywords()
	cfg.checkIntrospect()
	cfg.checkCare()
	if len(cfg.Connections) == 0 {
		return nil, serr.New("config has no [[connection]] entries", "config_path", path)
	}
	// Relative tls_* paths are relative to the config file (see ExpandTLS).
	// Made absolute here so a later chdir — none today, but a script may
	// one day — cannot move what they point at.
	cfgDir := filepath.Dir(path)
	if abs, err := filepath.Abs(path); err == nil {
		cfgDir = filepath.Dir(abs)
	}
	cfg.resolveScripts(cfgDir)
	seen := make(map[string]bool, len(cfg.Connections))
	// An "enc:v1:" dsn is one `dbc encrypt` made; see configKey in secret.go.
	keys := &configKey{savedPath: SavedFile()}
	for i := range cfg.Connections {
		cn := &cfg.Connections[i]
		if seen[cn.Name] {
			return nil, serr.New("duplicate connection name — ConnByName would always pick the first",
				"name", cn.Name, "config_path", path)
		}
		seen[cn.Name] = true
		// Opened before ExpandDSN, so an envelope may hold ${VAR}s like any
		// dsn: what was encrypted is the dsn as it would have been written.
		dsn, err := keys.open(fmt.Sprintf("connection %q in %s", cn.Name, path), cn.DSN)
		if err != nil {
			return nil, err
		}
		var warns []string
		cn.DSN, warns = ExpandDSN(cn.Name, cn.Driver, dsn)
		cfg.Warnings = append(cfg.Warnings, warns...)
		// A bad TLS setting fails the load, as a duplicate name does, rather
		// than becoming a warning: carrying on would mean connecting with
		// less protection than the file asked for.
		if err := cn.TLSOpts.Check(); err != nil {
			return nil, serr.Wrap(err, "connection", cn.Name, "config_path", path)
		}
		cn.TLSOpts, warns = ExpandTLS(cn.Name, cn.TLSOpts, cfgDir)
		cfg.Warnings = append(cfg.Warnings, warns...)
	}
	if cfg.DefaultConnection != "" && !seen[cfg.DefaultConnection] {
		return nil, serr.New("default_connection names no configured connection",
			"default_connection", cfg.DefaultConnection, "config_path", path)
	}
	return cfg, nil
}

// copiedSavedKeys are keys a connections.toml entry has that a config
// file's [[connection]] takes and ignores: savedDoc's comment promises an
// entry can be copied from one file to the other as it is, and every saved
// entry carries its "added" time, which orders dbc web's sidebar and means
// nothing in a config file. Refusing it would break that copy over a key
// that cannot change how anything connects.
var copiedSavedKeys = []string{"added"}

// checkStray reports the keys the config file at path holds that decoded
// into nothing (strict.go): a top-level one is a warning; any inside a
// [[connection]] fails the load, all of them named in the one error so they
// can be fixed together.
func (c *Config) checkStray(md toml.MetaData, path string) error {
	var bad []string
	for _, s := range strayKeys(md) {
		if !s.Conn {
			c.Warnings = append(c.Warnings, fmt.Sprintf("%s: unknown key %s is ignored",
				path, s.describe(configKeys)))
			continue
		}
		if !s.Table && slices.Contains(copiedSavedKeys, s.Key) {
			continue
		}
		bad = append(bad, entryName(s, func(i int) string {
			if i < len(c.Connections) {
				return c.Connections[i].Name
			}
			return ""
		})+": "+s.describe(connectionKeys))
	}
	if len(bad) == 0 {
		return nil
	}
	// The message carries the whole story because a load error is all the
	// user sees: what is wrong, why it is not just skipped, and what a
	// connection does take — which is where the tls they meant is listed.
	return serr.New(fmt.Sprintf(
		"unknown key in a [[connection]] of %s — %s. dbc does not connect with a setting it would ignore "+
			"(an ssl or tls_mode in place of tls would connect unverified); a connection takes %s",
		path, strings.Join(bad, "; "), strings.Join(connectionKeys, ", ")),
		"config_path", path)
}

// resolveScripts settles ScriptsDir (see scripts.go) and PGBin against the
// config file's directory, "" for the demo fallback, and adds the warnings:
// unset ${VAR}s, and scripts left behind in a ./scripts dbc no longer reads.
func (c *Config) resolveScripts(cfgDir string) {
	var warns []string
	c.ScriptsDir, warns = ResolveScriptsDir(c.ScriptsDir, cfgDir)
	var pw []string
	c.PipelinesDir, pw = ResolvePipelinesDir(c.PipelinesDir, cfgDir)
	warns = append(warns, pw...)
	c.JobsDir, pw = ResolveJobsDir(c.JobsDir, cfgDir)
	warns = append(warns, pw...)
	c.RunsDir, pw = ResolveRunsDir(c.RunsDir, cfgDir)
	warns = append(warns, pw...)
	c.PluginsDir, pw = ResolvePluginsDir(c.PluginsDir, cfgDir)
	warns = append(warns, pw...)
	c.FilesDir, pw = ResolveFilesDir(c.FilesDir, cfgDir)
	warns = append(warns, pw...)
	if c.RunsKeep <= 0 {
		c.RunsKeep = DefaultRunsKeep
	}
	c.Warnings = append(c.Warnings, warns...)
	if strings.TrimSpace(c.PGBin) != "" {
		c.PGBin, warns = resolvePath("pg_bin", c.PGBin, cfgDir)
		c.Warnings = append(c.Warnings, warns...)
	}
	if w := legacyScriptsWarning(c.ScriptsDir); w != "" {
		c.Warnings = append(c.Warnings, w)
	}
}

// checkDuration falls back to def, with a warning, for a duration setting
// that cannot be what was meant. key is the TOML key, for the message.
//
// The TOML decoder reads a duration string with time.ParseDuration (a typo
// there fails the load outright), but it reads a bare integer as nanoseconds:
// conn_idle_timeout = 3600 is 3.6 microseconds, which would close every
// connection the moment it went idle; connect_timeout = 5 is 5ns, which would
// fail every connect. Neither setting has a sensible sub-second value, so
// anything that short is taken as that mistake. A negative value is likewise
// not a timeout at all. 0 is left alone: it is the documented "no limit".
func (c *Config) checkDuration(key string, d *time.Duration, def time.Duration) {
	if *d == 0 || *d >= time.Second {
		return
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s = %s is not a usable timeout (write a duration string such as \"30s\" or \"1h\", or 0 for no limit); using %s",
		key, *d, def))
	*d = def
}

// checkPlanTheme normalizes plan_theme to "dark" or "light". An unknown
// value falls back to dark with a warning rather than failing the load: a
// misspelled cosmetic setting is not a reason to refuse to start, and the
// warning names the fix.
func (c *Config) checkPlanTheme() {
	switch v := strings.ToLower(strings.TrimSpace(c.PlanTheme)); v {
	case "", "dark":
		c.PlanTheme = "dark"
	case "light":
		c.PlanTheme = "light"
	default:
		c.Warnings = append(c.Warnings, fmt.Sprintf(
			"plan_theme = %q is not a theme (use \"light\" or \"dark\"); using dark", c.PlanTheme))
		c.PlanTheme = "dark"
	}
}

// checkFormatKeywords normalizes format_keywords to "upper", "lower" or
// "keep". Anything else formats upper-case, with a warning, for
// checkPlanTheme's reason: a typo in a cosmetic key is no reason to refuse
// to start, and the warning names the fix.
func (c *Config) checkFormatKeywords() {
	k, ok := sqlsplit.ParseKeywordCase(c.FormatKeywords)
	if !ok {
		c.Warnings = append(c.Warnings, fmt.Sprintf(
			"format_keywords = %q is not a case (use \"upper\", \"lower\" or \"keep\"); using upper",
			c.FormatKeywords))
	}
	c.FormatKeywords = k.String()
}

// FormatOptions are the options Format SQL runs with, from format_keywords.
// A nil Config, or one that never went through Load (a test's, an ad-hoc
// one), gets the defaults: keywords upper-cased, as Format always did.
func (c *Config) FormatOptions() sqlsplit.FormatOptions {
	if c == nil {
		return sqlsplit.FormatOptions{}
	}
	k, _ := sqlsplit.ParseKeywordCase(c.FormatKeywords)
	return sqlsplit.FormatOptions{Keywords: k}
}

// CSVOptions are the options a CSV or TSV export to a file or stdout runs
// with, from csv_bom and csv_formula_guard. A nil Config gets none: the
// export as it always was.
func (c *Config) CSVOptions() export.CSVOptions {
	if c == nil {
		return export.CSVOptions{}
	}
	return export.CSVOptions{BOM: c.CSVBOM, FormulaGuard: c.CSVFormulaGuard}
}

// checkResultTabs keeps result_tabs within 1…MaxResultTabs, saying so when
// it had to: a set of no tabs could hold no result at all, and one past the
// ceiling is more likely a typo than a wish.
func (c *Config) checkResultTabs() {
	switch {
	case c.ResultTabs < 1:
		c.Warnings = append(c.Warnings, fmt.Sprintf(
			"result_tabs = %d is too few (at least 1); using %d", c.ResultTabs, DefaultResultTabs))
		c.ResultTabs = DefaultResultTabs
	case c.ResultTabs > MaxResultTabs:
		c.Warnings = append(c.Warnings, fmt.Sprintf(
			"result_tabs = %d is more than %d; using %d", c.ResultTabs, MaxResultTabs, MaxResultTabs))
		c.ResultTabs = MaxResultTabs
	}
}

// ResultTabLimit is how many tabs one connection's result set may hold:
// ResultTabs, or DefaultResultTabs for a Config that never went through
// Load (a test's, an ad-hoc one) and so left it zero.
func (c *Config) ResultTabLimit() int {
	if c == nil || c.ResultTabs < 1 {
		return DefaultResultTabs
	}
	return min(c.ResultTabs, MaxResultTabs)
}

// ResultSetLimit is how many result sets one statement keeps:
// MaxResultSets, or DefaultResultSets for a Config that never went through
// Load (a test's, an ad-hoc one such as `dbc runs query`'s) and so left it
// zero.
func (c *Config) ResultSetLimit() int {
	if c == nil || c.MaxResultSets < 1 {
		return DefaultResultSets
	}
	return c.MaxResultSets
}

// demoFallback fills cfg with the built-in demo connections, used when there
// is no config file anywhere.
//
// Both embedded engines are registered so they can be compared side by side —
// the same seed data lands in each — and `demo` keeps its historical name and
// DSN so the shipped scripts still work. Only which one starts out active
// changes with the demo argument.
//
// bytdb has no in-memory mode, so unlike the SQLite demo it needs a real file.
// It goes in the OS cache directory: somewhere the OS already understands as
// disposable, out of the user's working directory, and persistent enough that
// edits made in the demo survive a restart. If that directory cannot be
// prepared the bytdb demo is dropped with a warning rather than failing the
// launch — a broken cache dir should not stop the app from starting.
func (c *Config) demoFallback(demo DemoEngine) {
	c.Demo = true

	sqliteConn := Connection{
		Name: DemoSQLite, Driver: "sqlite",
		DSN: "file:dbcdemo?mode=memory&cache=shared", Demo: true,
	}

	path, err := DemoBytdbPath()
	if err != nil {
		c.Warnings = append(c.Warnings, fmt.Sprintf(
			"could not prepare the bytdb demo file (%v) — starting with the sqlite demo only", err))
		c.Connections = []Connection{sqliteConn}
		c.DefaultConnection = DemoSQLite
		return
	}
	bytdbConn := Connection{Name: DemoBytdb, Driver: "bytdb", DSN: path, Demo: true}

	// active connection first: several call sites treat Connections[0] as the
	// stand-in when a default cannot be resolved, and the TUI lists them in
	// this order
	if demo == DemoEngineSQLite {
		c.Connections = []Connection{sqliteConn, bytdbConn}
		c.DefaultConnection = DemoSQLite
		return
	}
	c.Connections = []Connection{bytdbConn, sqliteConn}
	c.DefaultConnection = DemoBytdb
}

// DemoBytdbPath returns the file backing the built-in bytdb demo, creating its
// parent directory. It prefers the OS cache directory and falls back to the
// temp directory on systems where the cache directory is undefined (a bare
// container with no $HOME, say).
func DemoBytdbPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "dbc")
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", serr.Wrap(err, "dir", dir)
	}
	return filepath.Join(dir, "demo.bytdb"), nil
}

// ConnByName finds a connection config by name. A name no connection has
// exactly, of the form "<base>/<database>" where base is a Postgres or
// MySQL connection (SupportsDatabases), is that connection derived onto
// database (see DatabaseSep): a copy with Name set to name and Base and
// Database filled in.
//
// The exact match is tried first, so a configured connection whose own
// name contains a "/" is still found as itself. Then the name is matched
// against each such connection's name plus the separator, rather than
// split at a "/": a quoted Postgres database name may contain one, and so
// may a connection's name. Of two bases that both match ("a" and "a/b" for
// "a/b/c"), the longer wins, as the more specific.
func (c *Config) ConnByName(name string) (Connection, bool) {
	c.connMu.RLock()
	defer c.connMu.RUnlock()
	for _, cn := range c.Connections {
		if cn.Name == name {
			return cn, true
		}
	}
	best := -1
	for i, cn := range c.Connections {
		prefix := cn.Name + DatabaseSep
		if cn.Base == "" && SupportsDatabases(cn.Driver) && len(name) > len(prefix) &&
			strings.HasPrefix(name, prefix) && (best < 0 || len(cn.Name) > len(c.Connections[best].Name)) {
			best = i
		}
	}
	if best < 0 {
		return Connection{}, false
	}
	cn := c.Connections[best]
	cn.Base, cn.Database = cn.Name, name[len(cn.Name)+len(DatabaseSep):]
	cn.Name = name
	// a demo is seeded on open; a database derived from one is the user's
	// own pick, and must not be
	cn.Demo = false
	return cn, true
}

// Conns is the connection list as it stands, for a reader that may run
// beside AddConn/RemoveConn. The slice is the one the writers replace
// wholesale, never edit, so it is safe to keep and range without the lock —
// callers must not modify it.
func (c *Config) Conns() []Connection {
	c.connMu.RLock()
	defer c.connMu.RUnlock()
	return c.Connections
}

// ConnOrder lists the connection names in the order a new script's template
// wants them (scripts.Fill puts the first in "{{conn}}" and the second in
// "{{conn2}}"): first, when it names a connection (the tab's own, say); the
// default connection; then the rest in config order. Each name once. dbc web
// and the TUI both fill templates through it, so a script started from
// either names the same connections.
func (c *Config) ConnOrder(first string) []string {
	var out []string
	add := func(n string) {
		if n != "" && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	if _, known := c.ConnByName(first); known {
		add(first)
	}
	if _, known := c.ConnByName(c.DefaultConnection); known {
		add(c.DefaultConnection)
	}
	for _, cn := range c.Conns() {
		add(cn.Name)
	}
	return out
}

// ErrConnExists is AddConn refusing a name already in use: ConnByName would
// always find the first of two, so the second could never be reached.
var ErrConnExists = errors.New("a connection by that name already exists")

// AddConn appends a connection at runtime. The name must be new.
func (c *Config) AddConn(cn Connection) error {
	c.connMu.Lock()
	defer c.connMu.Unlock()
	for _, x := range c.Connections {
		if x.Name == cn.Name {
			return serr.Wrap(ErrConnExists, "name", cn.Name)
		}
	}
	// copy-on-write: see Connections. append alone could write into spare
	// capacity a reader's slice shares.
	next := make([]Connection, len(c.Connections), len(c.Connections)+1)
	copy(next, c.Connections)
	c.Connections = append(next, cn)
	return nil
}

// RemoveConn drops a connection at runtime, reporting whether there was one
// by that name. A default_connection naming it is left alone: the lookups
// that honor it (workspace.New, dbc web's defaultConn) already fall back to
// the first connection when it names nothing.
func (c *Config) RemoveConn(name string) bool {
	c.connMu.Lock()
	defer c.connMu.Unlock()
	next := make([]Connection, 0, len(c.Connections))
	for _, x := range c.Connections {
		if x.Name != name {
			next = append(next, x)
		}
	}
	if len(next) == len(c.Connections) {
		return false
	}
	c.Connections = next
	return true
}

// ErrConnNotFound is ReplaceConn finding no connection by the old name —
// removed (in another window, say) since the caller looked it up.
var ErrConnNotFound = errors.New("no connection by that name")

// ReplaceConn swaps the connection named old for cn, in place: the entry
// keeps its position, so an edit does not move it down the sidebar. cn may
// carry a new name; ErrConnExists refuses one another connection already
// has. Doing the lookup, the clash check and the swap under one lock is
// what makes two windows editing (or one editing while another removes)
// safe: the second of them fails here instead of leaving two entries by
// one name or resurrecting a removed one.
func (c *Config) ReplaceConn(old string, cn Connection) error {
	c.connMu.Lock()
	defer c.connMu.Unlock()
	at := -1
	for i, x := range c.Connections {
		switch {
		case x.Name == old:
			at = i
		case x.Name == cn.Name:
			return serr.Wrap(ErrConnExists, "name", cn.Name)
		}
	}
	if at < 0 {
		return serr.Wrap(ErrConnNotFound, "name", old)
	}
	// copy-on-write: see Connections
	next := slices.Clone(c.Connections)
	next[at] = cn
	c.Connections = next
	return nil
}

// ExpandDSN expands ${VAR} and $VAR in a DSN from the environment, as Load
// does for the file's connections, and "$$" to a literal "$" (expandEnv). It
// does this itself rather than via os.ExpandEnv so that a typo'd ${PGPASS}
// comes back as a warning naming it instead of silently becoming "" and
// surfacing later as a baffling auth failure. name is the connection's, for
// the warning.
//
// Each value is escaped for where it lands in the DSN of driver (any alias
// db.Driver accepts): inside a quoted Postgres value, in a URL's password,
// in a MySQL param — see dsnexpand.go. So a password kept in the environment
// may hold any character, as one typed into the DSN form's field may.
func ExpandDSN(name, driver, dsn string) (string, []string) {
	warns := braceWarnings(fmt.Sprintf("connection %q: DSN", name), dsn)
	lookup := func(key string) string {
		v, ok := os.LookupEnv(key)
		if !ok {
			warns = append(warns, unsetWarning(fmt.Sprintf("connection %q: DSN", name), key))
		}
		return v
	}
	if strings.Contains(dsn, "\x00") {
		// the markers below could not be told from the DSN's own text; no
		// real DSN holds a NUL, so plain expansion loses nothing real
		return expandEnv(dsn, lookup), warns
	}
	// A "$$" becomes its "$" in this first pass, as DSN text rather than a
	// reference: it is what the user wrote, already escaped for its spot as
	// the rest of their text is, so it gets no marker and fillRefs leaves
	// it alone.
	var vals []string
	marked := expandEnv(dsn, func(key string) string {
		vals = append(vals, lookup(key))
		return refMark(len(vals) - 1)
	})
	if len(vals) == 0 {
		return marked, warns
	}
	return fillRefs(shapeOf(driver, marked), marked, vals), warns
}

func searchPaths() []string {
	paths := []string{"dbc.toml"}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "dbc", "config.toml"))
	}
	return paths
}
