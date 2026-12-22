package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/rohanthewiz/btypedb"
	"github.com/rohanthewiz/serr"
)

// Saved connections: the ones added in dbc web's browser UI or the TUI's
// connection form (package connedit has the logic both share), kept in a file
// of their own, ~/.config/dbc/connections.toml, so that every way of running
// dbc — the TUI, a headless run, script, migrate, explain, and dbc web
// itself — sees them.
//
// WHY A FILE OF ITS OWN. The config file is the user's: the TOML encoder
// would drop its comments and layout, so dbc never writes it back. This one
// is dbc's, written whole every time, so nothing in it is lost that dbc did
// not put there (the header says comments are not kept).
//
// WHY NOT web.bytdb, WHERE THEY WERE. A running dbc web holds that file's
// lock for as long as it runs, so the TUI could not open it beside it. A
// plain file needs no lock to read.
//
// WHY TOML AND NOT A bytdb FILE OF ITS OWN. Every dbc start reads this file,
// and a bytdb one would mean opening an engine (and its exclusive lock) for
// each — contending with a dbc web in the middle of a write. It is also a
// list of a few entries a person may want to read, fix or copy into
// config.toml, which is what TOML is for.
//
// Reading and writing:
//
//	readers (every start) ──► read the file; no lock
//	                           the rename below means a reader sees the old
//	                           file or the new one, never half of one
//
//	writers (dbc web, TUI) ─► AcquireLock(file) — the sidecar connections.toml.lock
//	                           read ─► change ─► write a temp file ─► fsync ─► rename over
//	                           release
//
// The lock is only for writers: a read-modify-write by two dbc webs at once
// would otherwise lose one's change. It is btypedb's sidecar lock (flock on
// Unix, a share mode on Windows), which the OS drops if the holder dies, so
// a crash never leaves the file stuck. It is held for a few milliseconds, so
// a writer that finds it taken waits briefly (lockWait) rather than failing.
//
// PASSWORDS. A DSN is stored as typed: a ${VAR} reference stays unexpanded
// and is expanded by each process as it merges the entry (ExpandDSN), so a
// password kept in the environment never lands in the file. One typed inline
// is stored too, but a database server's DSN is encrypted on its way to the
// file and decrypted on its way back, with a key kept beside it in
// connections.key (secret.go). Both files are created 0600 in the 0700
// ~/.config/dbc.

// SavedConn is one connection in the saved-connections file.
type SavedConn struct {
	Name   string `toml:"name"`
	Driver string `toml:"driver"`
	DSN    string `toml:"dsn"` // as typed: ${VAR}s unexpanded
	// TLSOpts is Connection.TLSOpts, with its paths as typed too: ${VAR}s
	// unexpanded and a relative path left relative (to SavedDir). Each
	// process resolves them as it merges the entry, as it does the DSN.
	TLSOpts
	// AIRows is Connection.AIRows: the assistant may see result rows.
	AIRows bool `toml:"ai_rows"`
	// Introspect is Connection.Introspect: how much of the database is
	// read unasked, "" for the global default. Left out of the file when
	// unset, so an entry that never chose a level keeps following the
	// config file's introspect rather than pinning today's.
	Introspect string `toml:"introspect,omitempty"`
	// Care is Connection.Care: label, color and read_only, left out when unset.
	Care
	// Added orders the sidebar in dbc web (after the config file's). It is
	// kept across an edit so an edited entry does not move.
	Added time.Time `toml:"added"`
}

// savedDoc is the file's shape: [[connection]] tables, like config.toml's,
// so an entry can be copied from one file to the other as it is — all but
// a config entry's migrations, which a saved one does not take and is
// skipped for (strict.go); a saved entry's added goes into a config file
// unremarked (copiedSavedKeys).
type savedDoc struct {
	Connections []SavedConn `toml:"connection"`
}

// savedHeader starts every write. The file is rewritten whole, so it says
// what that costs a hand edit.
const savedHeader = `# Connections added in dbc web or the TUI. Every dbc (the TUI, headless runs,
# dbc web) reads them after config.toml's; a name config.toml also defines is
# skipped. dbc rewrites this file whole when either adds, edits or removes one:
# hand edits to entries are kept, comments are not. A DSN may reference
# ${VAR}s, expanded from the environment of each dbc that reads it; so may
# tls_ca, tls_cert and tls_key, where a relative path is relative to this file.
# tls_key_password is only ever a ${VAR}: an encrypted key's passphrase stays
# in the environment, never in this file. A literal $ is written $$.
# An entry with a key dbc does not know is skipped, and the file is not
# rewritten until it is fixed (a rewrite would drop the key).
#
# A postgres or mysql dsn is kept encrypted ("enc:v1:…"), with the key in
# connections.key beside this file: copy both to move them, and keep the key
# out of anything you share. Without the key those DSNs cannot be read back.
# A plain dsn written here by hand is read as is and encrypted by dbc.

`

// SavedFile is where saved connections live, beside config.toml; "" when no
// home directory is known, and they then last only as long as a dbc web.
func SavedFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "dbc", "connections.toml")
}

// ReadSaved reads the saved connections at path, in file order, their DSNs
// decrypted (secret.go). A missing file, or path == "", is none and no
// error: most users never add one.
//
// Every entry is listed, one with a key dbc does not know (strict.go)
// included: dbc web's edit form reads an entry through it, and the file is
// the user's to fix. LoadSaved is what keeps such an entry out of the
// running config.
func ReadSaved(path string) ([]SavedConn, error) {
	f, err := readSaved(path)
	return f.list, err
}

// savedRead is what readSaved found in the file beyond the list.
type savedRead struct {
	list []SavedConn
	// plain: a DSN that belongs encrypted was not (see openSaved), which
	// only LoadSaved acts on
	plain bool
	// stray: keys nothing decoded (strayKeys), which keep an entry out of
	// the config (usable) and the file from being rewritten (strayErr)
	stray []strayKey
}

// readSaved is ReadSaved, with what LoadSaved and edit also need to know.
func readSaved(path string) (savedRead, error) {
	if path == "" {
		return savedRead{}, nil
	}
	bs, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return savedRead{}, nil
		}
		return savedRead{}, serr.Wrap(err, "path", path)
	}
	var doc savedDoc
	md, err := toml.Decode(string(bs), &doc)
	if err != nil {
		return savedRead{}, serr.Wrap(err, "path", path)
	}
	plain, err := openSaved(path, doc.Connections)
	if err != nil {
		return savedRead{}, err
	}
	return savedRead{list: doc.Connections, plain: plain, stray: strayKeys(md)}, nil
}

// name is the name of entry i, for a message; "" when there is none.
func (f savedRead) name(i int) string {
	if i < len(f.list) {
		return f.list[i].Name
	}
	return ""
}

// usable is the list less the entries holding a key dbc does not know,
// with a warning for each of those and for each unknown top-level key.
//
// Skipped rather than merged without the key, MergeSaved's reasoning for a
// bad tls: the key may be the one that was meant to protect the
// connection (ssl = "verify-full" for tls). An unknown key in an inline
// array, whose entry cannot be told, keeps every entry of it out: none of
// them can be known to be the one it was not in.
func (f savedRead) usable(path string) ([]SavedConn, []string) {
	var warns []string
	skip := map[int][]string{}
	skipAll := false
	for _, s := range f.stray {
		switch {
		case !s.Conn:
			warns = append(warns, fmt.Sprintf("%s: unknown key %s is ignored", path, s.describe(nil)))
		case s.Entry < 0:
			skipAll = true
			skip[-1] = append(skip[-1], s.describe(savedConnKeys))
		default:
			skip[s.Entry] = append(skip[s.Entry], s.describe(savedConnKeys))
		}
	}
	if len(skip) == 0 {
		return f.list, warns
	}
	var keep []SavedConn
	for i, sc := range f.list {
		keys, bad := skip[i]
		if !bad && !skipAll {
			keep = append(keep, sc)
			continue
		}
		if skipAll {
			keys = append(keys, skip[-1]...)
		}
		warns = append(warns, fmt.Sprintf(
			"saved connection %q skipped: unknown key %s — fix it in %s (a saved connection takes %s)",
			sc.Name, strings.Join(keys, ", "), path, strings.Join(savedConnKeys, ", ")))
	}
	return keep, warns
}

// strayErr is edit's refusal to rewrite a file that holds keys dbc does not
// know, nil when it holds none. The rewrite encodes SavedConn, which would
// drop them without a word — and an entry skipped for one (usable) would
// come back on the next start without it.
func (f savedRead) strayErr(path string) error {
	if len(f.stray) == 0 {
		return nil
	}
	var keys []string
	for _, s := range f.stray {
		k := s.describe(nil)
		if s.Conn {
			k = entryName(s, f.name) + ": " + k
		}
		keys = append(keys, k)
	}
	return serr.New(fmt.Sprintf(
		"%s has keys dbc does not know (%s), which saving would drop: fix or remove them in the file first",
		path, strings.Join(keys, "; ")), "path", path)
}

// LoadSaved merges the saved connections at path into c, after what c
// already holds, recording anything skipped in c.Warnings. A file that
// cannot be read or parsed is a warning too, not a failure: the config
// file's connections still work, and refusing to start over a stray
// character in a file dbc wrote would be out of proportion. See MergeSaved
// for knownDriver.
//
// A DSN found plain in the file that belongs encrypted — the file was
// written by a dbc from before encryption, or by hand — is encrypted here,
// by rewriting the file through the usual locked edit, rather than left
// until the next add or edit, which may be months away. A rewrite that
// fails is a warning, and the next start tries again; the connections are
// listed either way.
//
// An entry holding a key dbc does not know is skipped, with a warning
// naming it (savedRead.usable); the rest of the file is merged as usual.
//
// Call it once c is complete (after Load, the demos and any ad-hoc
// connection), before anything else can see c.
func (c *Config) LoadSaved(path string, knownDriver func(string) bool) {
	f, err := readSaved(path)
	if err != nil {
		c.Warnings = append(c.Warnings, fmt.Sprintf(
			"connections added in dbc web could not be read, so they are not listed: %v", err))
		return
	}
	saved, warns := f.usable(path)
	c.Warnings = append(c.Warnings, warns...)
	// With a stray key in the file the rewrite is refused (strayErr), so
	// the passwords stay plain until it is fixed, and the warning says so
	// with edit's reason.
	if f.plain {
		// an edit that changes nothing: edit re-reads the file under the
		// lock and writeSaved encrypts on the way out
		err = OpenSaved(path).edit(func(all []SavedConn) ([]SavedConn, error) { return all, nil })
		if err != nil {
			c.Warnings = append(c.Warnings, fmt.Sprintf(
				"the passwords in %s could not be encrypted, so they are still in plain text there: %v",
				path, err))
		}
	}
	c.Warnings = append(c.Warnings, c.MergeSaved(saved, knownDriver)...)
}

// MergeSaved adds saved connections to c, marked Web, and returns warnings
// for the ones it skips; it does not add them to c.Warnings (dbc web also
// merges the entries it moves from its old store, and logs them itself).
//
// Skipped, and left in the file for the user to sort out:
//   - an entry with no name or no driver (a hand edit gone wrong);
//   - a name c already has — the config file's word wins, it being the
//     user's deliberate one where this is only what was once typed in a
//     form; so does the first of two saved entries by one name;
//   - a driver knownDriver rejects. config cannot know the drivers itself
//     (it is a leaf; db registers them), so the caller passes db's check.
//     nil accepts every driver, and an unknown one fails at connect;
//   - TLS settings TLSOpts.Check refuses. Skipped rather than merged
//     without them: a connection that was meant to verify its server must
//     not quietly connect in plaintext instead.
func (c *Config) MergeSaved(saved []SavedConn, knownDriver func(string) bool) []string {
	var warns []string
	for _, sc := range saved {
		switch {
		case strings.TrimSpace(sc.Name) == "" || strings.TrimSpace(sc.Driver) == "":
			warns = append(warns, fmt.Sprintf(
				"saved connection %q skipped: it needs both a name and a driver", sc.Name))
			continue
		case knownDriver != nil && !knownDriver(sc.Driver):
			warns = append(warns, fmt.Sprintf(
				"saved connection %q skipped: unknown driver %q", sc.Name, sc.Driver))
			continue
		}
		if err := sc.TLSOpts.Check(); err != nil {
			warns = append(warns, fmt.Sprintf("saved connection %q skipped: %v", sc.Name, err))
			continue
		}
		dsn, w := ExpandDSN(sc.Name, sc.Driver, sc.DSN)
		tlsOpts, tw := ExpandTLS(sc.Name, sc.TLSOpts, SavedDir())
		// A level that is none (a hand edit's typo) follows the default,
		// said below once the entry is known to be merged: it decides how
		// much is read, not whether the connection works (checkIntrospect).
		level, levelOK := ParseIntrospect(sc.Introspect)
		if !levelOK {
			w = append(w, fmt.Sprintf(
				"saved connection %q: introspect = %q is not a level (use %s); using the default (%s)",
				sc.Name, level, quotedLevels(), c.IntrospectDefault()))
			level = ""
		}
		care := sc.Care
		w = append(w, care.settle(sc.Name)...)
		if err := c.AddConn(Connection{Name: sc.Name, Driver: sc.Driver, DSN: dsn,
			TLSOpts: tlsOpts, AIRows: sc.AIRows, Introspect: level, Care: care, Web: true}); err != nil {
			warns = append(warns, fmt.Sprintf(
				"saved connection %q skipped: a connection by that name is already defined "+
					"(rename one of them, in the config file or in dbc web)", sc.Name))
			continue
		}
		// only a merged entry's unset ${VAR}s are worth a word
		warns = append(warns, w...)
		warns = append(warns, tw...)
	}
	return warns
}

// lockWait bounds how long a writer waits for another's lock. A write
// holds it for milliseconds, so running out means something is wrong (a
// process wedged mid-write) and saying so beats hanging the request.
const lockWait = 3 * time.Second

// SavedStore is the writer of the saved-connections file, for dbc web: each
// change is a locked read-modify-write of the whole file, so it always
// starts from what is on disk — another dbc web's change, or a hand edit,
// included — rather than from what this process read at startup.
//
// With path == "" (no home directory) it keeps the list in memory, lasting
// as long as the process, and callers do not branch on which kind they have.
type SavedStore struct {
	path string

	mu  sync.Mutex  // orders this process's writers; the file lock orders processes
	mem []SavedConn // path == "" only
}

// OpenSaved returns the store for path. Nothing is read or created until
// the first call.
func OpenSaved(path string) *SavedStore { return &SavedStore{path: path} }

// Persistent reports whether changes reach a file.
func (s *SavedStore) Persistent() bool { return s.path != "" }

// Path is the file; "" for a memory-only store.
func (s *SavedStore) Path() string { return s.path }

// List returns the saved connections, in file order.
func (s *SavedStore) List() ([]SavedConn, error) {
	if s.path == "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		return slices.Clone(s.mem), nil
	}
	return ReadSaved(s.path)
}

// Get finds one saved connection by name.
func (s *SavedStore) Get(name string) (SavedConn, bool, error) {
	all, err := s.List()
	if err != nil {
		return SavedConn{}, false, err
	}
	for _, sc := range all {
		if sc.Name == name {
			return sc, true, nil
		}
	}
	return SavedConn{}, false, nil
}

// Add appends a connection. A name the file already has is ErrConnExists —
// another dbc web may have added it since this one started — rather than a
// replacement. A zero Added is now.
func (s *SavedStore) Add(c SavedConn) error {
	if c.Added.IsZero() {
		c.Added = time.Now()
	}
	// whole seconds: the file is for reading, and nothing orders finer
	c.Added = c.Added.UTC().Truncate(time.Second)
	return s.edit(func(all []SavedConn) ([]SavedConn, error) {
		if slices.ContainsFunc(all, func(x SavedConn) bool { return x.Name == c.Name }) {
			return nil, serr.Wrap(ErrConnExists, "name", c.Name)
		}
		return append(all, c), nil
	})
}

// Update replaces the connection named old with c, in place (the file's
// order is the sidebar's), keeping old's Added. c may carry a new name;
// one another entry has is ErrConnExists. A missing old is
// ErrConnNotFound: it was removed meanwhile, and writing c would bring it
// back.
func (s *SavedStore) Update(old string, c SavedConn) error {
	return s.edit(func(all []SavedConn) ([]SavedConn, error) {
		at := -1
		for i, x := range all {
			switch {
			case x.Name == old:
				at = i
			case x.Name == c.Name:
				return nil, serr.Wrap(ErrConnExists, "name", c.Name)
			}
		}
		if at < 0 {
			return nil, serr.Wrap(ErrConnNotFound, "name", old)
		}
		c.Added = all[at].Added
		all[at] = c
		return all, nil
	})
}

// Delete removes a connection. A missing one is success: the caller wanted
// it gone.
func (s *SavedStore) Delete(name string) error {
	return s.edit(func(all []SavedConn) ([]SavedConn, error) {
		return slices.DeleteFunc(all, func(x SavedConn) bool { return x.Name == name }), nil
	})
}

// edit runs one read-modify-write. change gets a list it may modify and
// returns the list to write; an error from it writes nothing.
//
// A file that cannot be parsed fails the edit rather than being replaced:
// it is most likely a hand edit with a typo, and overwriting it would throw
// away every entry in it. So does one holding a key dbc does not know
// (strayErr), which a rewrite would throw away.
func (s *SavedStore) edit(change func([]SavedConn) ([]SavedConn, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.path == "" {
		next, err := change(slices.Clone(s.mem))
		if err != nil {
			return err
		}
		s.mem = next
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return serr.Wrap(err, "path", s.path, "op", "mkdir")
	}
	lock, err := lockSaved(s.path)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()

	f, err := readSaved(s.path)
	if err != nil {
		return serr.Wrap(err, "op", "read saved connections before a change")
	}
	// A key dbc does not know fails the edit as a parse error does, and for
	// the same reason: writing the file back would lose what is in it.
	if err = f.strayErr(s.path); err != nil {
		return err
	}
	next, err := change(f.list)
	if err != nil {
		return err
	}
	return writeSaved(s.path, next)
}

// lockSaved takes the writers' lock on path, waiting up to lockWait for
// another writer to finish. btypedb.AcquireLock does not wait itself (it is
// made for failing fast on a database left open elsewhere), hence the poll;
// at 10ms a waiting writer is late by at most that much.
func lockSaved(path string) (io.Closer, error) {
	deadline := time.Now().Add(lockWait)
	for {
		lock, err := btypedb.AcquireLock(path)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, btypedb.ErrLocked) || time.Now().After(deadline) {
			return nil, serr.Wrap(err, "op", "lock saved connections")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// writeSaved replaces the file with list, its server DSNs encrypted
// (sealSaved; list itself is left plain), atomically (writeAtomic). It is
// only called under the writers' lock, which sealSaved relies on when it
// makes the key.
func writeSaved(path string, list []SavedConn) error {
	list, err := sealSaved(path, list)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString(savedHeader)
	if len(list) > 0 {
		if err := toml.NewEncoder(&buf).Encode(savedDoc{Connections: list}); err != nil {
			return serr.Wrap(err, "op", "encode saved connections")
		}
	}
	return writeAtomic(path, buf.Bytes())
}

// writeAtomic replaces the file at path with data, atomically: a temp file
// in the same directory (so the rename stays on one filesystem, where it is
// atomic), synced, then renamed over the old one. A reader without the lock
// thus sees the whole old file or the whole new one. os.CreateTemp makes it
// 0600, which the rename carries over: the saved-connections file holds
// passwords, encrypted, and the key file is what decrypts them.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return serr.Wrap(err, "path", path, "op", "create temp")
	}
	// removes the temp file on any failure below; after the rename it names
	// nothing, and the error is ignored
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return serr.Wrap(err, "path", tmp.Name(), "op", "write")
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return serr.Wrap(err, "path", tmp.Name(), "op", "sync")
	}
	if err = tmp.Close(); err != nil {
		return serr.Wrap(err, "path", tmp.Name(), "op", "close")
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return serr.Wrap(err, "path", path, "op", "rename")
	}
	return nil
}
