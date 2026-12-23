// Package userdata is the state dbc keeps for the user between sessions:
// the query history, the editor's per-database SQL consoles (and the single
// editor buffer they replaced), the assistant's conversations and the
// terminal UI's schema picks, all under ~/.config/dbc.
//
// It started life inside the former tview UI (package ui, since removed),
// and kept that UI's on-disk format — same paths, same JSON-lines shape — so
// history and the scratchpad written by older dbc builds still load.
package userdata

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/rohanthewiz/serr"
)

const (
	// histMax bounds the history file. It is read whole at startup and shown
	// in one list, so keeping everything ever run is neither useful nor free;
	// the oldest entries fall off the front.
	histMax = 500

	// histMaxLine caps how much of one line the loader will read back; a
	// longer line is skipped and the reading goes on past it (readHistory).
	// It used to cap a bufio.Scanner whose error nobody checked, so one
	// line over it — a 2 MB generated INSERT run once — stopped the load
	// there, and every entry after it never loaded again (N-256).
	histMaxLine = 1 << 20

	// histMaxSQL caps the SQL an entry keeps (cutSQL), well under
	// histMaxLine even after JSON's escaping, so a new entry is never one
	// the loader skips. History is for finding and re-running a statement;
	// the head of a statement this long is what tells it apart.
	histMaxSQL = 256 << 10
)

// Entry is one statement the user ran — one line of the history file.
type Entry struct {
	At   time.Time `json:"at"`
	Conn string    `json:"conn"`
	SQL  string    `json:"sql"`
	// DB is the database the statement ran on, as ConsoleDB.Key — the same
	// host ─► database identity the consoles are kept by, so "this
	// database's history" and "this database's consoles" agree, and two
	// connection names onto one database share both. It is a key rather
	// than the connection's name because a name is only a label (renaming
	// "prod" must not orphan its history) and one server holds many
	// databases.
	//
	// omitempty leaves entries written before the field existed as they
	// were, and an older dbc reading a new line ignores the unknown field.
	// "" means "database unknown": such an entry shows only under "all
	// databases", never under a database it might not belong to.
	DB string `json:"db,omitempty"`
	// Values are what the statement's parameters were given, by name, so
	// that running it again is running the same (workspace/params.go).
	Values map[string]string `json:"values,omitempty"`
	// Result is how it ended, nil for a statement that has not (or whose dbc
	// died under it) and for one recorded before this field.
	Result *HistoryResult `json:"result,omitempty"`
	// Star keeps the statement: the trim passes over it.
	Star bool `json:"star,omitempty"`
}

// The states a run ends in.
const (
	RanOK      = "ok"
	RanFailed  = "failed"
	RanStopped = "stopped"
	NotRun     = "not run" // refused, or after the one its run failed on
)

// HistoryResult is how a statement's last run ended.
type HistoryResult struct {
	State string        `json:"state"`
	Took  time.Duration `json:"took,omitempty"` // nanoseconds
	Rows  int64         `json:"rows,omitempty"` // read, or with Exec changed
	Exec  bool          `json:"exec,omitempty"`
	Cut   bool          `json:"cut,omitempty"` // there were more rows than were read
	Err   string        `json:"err,omitempty"`
	// At is when that run was, if it was not the first: a statement run over
	// and over is one entry (Record), and says how the last time went.
	At time.Time `json:"at,omitzero"`
}

// histMaxErr caps the error an entry keeps: the start is what tells one error
// from another.
const histMaxErr = 500

// Ran is when the entry's last run was.
func (e Entry) Ran() time.Time {
	if e.Result != nil && !e.Result.At.IsZero() {
		return e.Result.At
	}
	return e.At
}

// cutNote starts the comment cutSQL leaves.
const cutNote = "\n-- … cut here: the statement was "

// Whole reports whether the entry has all of its statement. One that cutSQL cut
// must not be run: what is left of an UPDATE may well end before its WHERE.
func (e Entry) Whole() bool { return !strings.Contains(e.SQL, cutNote) }

// EntryID names an entry: when it was recorded, and on which connection. It is
// what an entry's line in the file has always had, so old ones have a name too.
type EntryID struct {
	At   time.Time `json:"at"`
	Conn string    `json:"conn"`
}

// ID is e's name.
func (e Entry) ID() EntryID { return EntryID{At: e.At, Conn: e.Conn} }

// amendment is a line of the file about an entry before it, by its name: how it
// ended, or its star. The file is appended to and never
// rewritten in between, so what is learnt later has a line of its own; the trim
// folds them together. It has no SQL, for which an older dbc skips the line.
type amendment struct {
	EntryID
	Result *HistoryResult `json:"result,omitempty"`
	Star   *bool          `json:"star,omitempty"`
}

// apply writes a's news into e.
func (a amendment) apply(e *Entry) {
	if a.Result != nil {
		e.Result = a.Result
	}
	if a.Star != nil {
		e.Star = *a.Star
	}
}

// find is the index of id's entry in es, -1 for none. The one asked for is
// nearly always among the last.
func find(es []Entry, id EntryID) int {
	for i := len(es) - 1; i >= 0; i-- {
		if es[i].At.Equal(id.At) && es[i].Conn == id.Conn {
			return i
		}
	}
	return -1
}

// History is the statements the user has run, oldest first, backed by a
// JSON-lines file: one object per line carries the multi-line SQL that a
// plain-text history would have to escape, and appending one entry costs one
// write rather than a rewrite of the file.
//
// It is safe for concurrent use. The TUI touches it from one goroutine, but
// `dbc web` gives every browser tab its own workspace over ONE shared
// History (so a query run in any tab, or in the terminal's history file,
// is recallable from all of them), and those tabs record from their own
// request goroutines. mu also serializes the file appends, so two tabs
// recording at once cannot interleave half-lines.
type History struct {
	mu      sync.Mutex
	path    string
	entries []Entry
}

// HistoryFile is where the history persists, beside the editor buffer. It
// returns "" when no home directory is known, and history lives only for the
// session.
func HistoryFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "dbc", "history.jsonl")
}

// LoadHistory reads the history file, skipping lines it cannot parse — a
// half-written last line from a killed process must not cost the whole
// history. An over-long file is trimmed back to histMax here, which is the
// only point at which the file is rewritten rather than appended to.
func LoadHistory(path string) *History {
	h := &History{path: path}
	if path == "" {
		return h
	}
	entries, skipped, amended := readHistory(path)
	h.entries = entries
	// past the cap, or holding a line too long to load, or as many amendments
	// as entries can be: rewrite the file as what loaded, so the next start
	// reads none of them
	if len(trimmed(entries)) < len(entries) || skipped || amended > histMax {
		h.trim()
	}
	return h
}

// readHistory reads the entries of the history file at path, skipping lines
// that do not parse, hold no SQL, or run past histMaxLine; skipped reports
// whether it skipped one for its length, which the file is then rewritten
// without (LoadHistory). amended counts the lines about an entry before them,
// which are applied to it.
func readHistory(path string) (out []Entry, skipped bool, amended int) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, 0
	}
	defer f.Close()

	r := bufio.NewReaderSize(f, 64<<10)
	for {
		line, long, err := nextLine(r, histMaxLine)
		skipped = skipped || long
		if !long && len(line) > 0 {
			var e Entry
			var a amendment
			if json.Unmarshal(line, &e) == nil && strings.TrimSpace(e.SQL) != "" {
				out = append(out, e)
			} else if json.Unmarshal(line, &a) == nil && (a.Result != nil || a.Star != nil) {
				amended++
				if i := find(out, a.EntryID); i >= 0 {
					a.apply(&out[i])
				}
			}
		}
		if err != nil {
			return out, skipped, amended // io.EOF, or a read error: what was read stands
		}
	}
}

// nextLine reads r's next line, without its newline. A line longer than
// max is read through to its end but not kept: long is true and line nil,
// so the caller goes on with the line after it. err is io.EOF after the
// last line (which may lack a newline, a killed process's half line).
func nextLine(r *bufio.Reader, max int) (line []byte, long bool, err error) {
	for {
		frag, ferr := r.ReadSlice('\n')
		if !long {
			if len(line)+len(frag) > max+1 { // +1: the newline
				long, line = true, nil
			} else {
				line = append(line, frag...)
			}
		}
		if ferr == bufio.ErrBufferFull {
			continue // the line goes on
		}
		return bytes.TrimSuffix(line, []byte("\n")), long, ferr
	}
}

// cutSQL keeps the head of a statement longer than histMaxSQL, cut on a
// rune boundary, with a comment saying what was dropped, so the entry
// reads as cut rather than as the statement it was.
func cutSQL(sql string) string {
	if len(sql) <= histMaxSQL {
		return sql
	}
	n := histMaxSQL
	for n > 0 && !utf8.RuneStart(sql[n]) {
		n--
	}
	return sql[:n] + fmt.Sprintf(cutNote+"%d bytes, and history keeps the first %d", len(sql), n)
}

// Add records a statement, unless it repeats the one just recorded — running
// the same query twice while watching a table change should not bury the rest
// of the history. The entry is kept in memory whether or not the file write
// works, so a read-only config directory costs persistence, not the session.
func (h *History) Add(conn, sql string, at time.Time) error {
	return h.AddEntry(Entry{At: at, Conn: conn, SQL: sql})
}

// AddEntry is Add with the whole entry given — the database (Entry.DB)
// included, which the workspace knows and Add's callers need not.
//
// The repeat check compares the database too: the same query run on one
// database and then on another is two entries, or the second database's
// scoped history would be missing a statement that ran on it.
func (h *History) AddEntry(e Entry) error {
	_, err := h.Record(e)
	return err
}

// Record is AddEntry, returning the entry's name; for a repeat, the name of the
// entry it repeats. The values are part of what is repeated: the same statement
// of another customer is another question.
func (h *History) Record(e Entry) (EntryID, error) {
	e.SQL = cutSQL(strings.TrimSpace(e.SQL))
	if e.SQL == "" {
		return e.ID(), nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if n := len(h.entries); n > 0 {
		if l := h.entries[n-1]; l.SQL == e.SQL && l.DB == e.DB && maps.Equal(l.Values, e.Values) {
			return l.ID(), nil
		}
	}
	// two in one tick of the clock would have one name
	for find(h.entries, e.ID()) >= 0 {
		e.At = e.At.Add(time.Nanosecond)
	}
	h.entries = append(h.entries, e)
	return e.ID(), h.appendLines(e)
}

// Finished is how the run of one entry ended.
type Finished struct {
	ID     EntryID   // from Record
	Ran    time.Time // when this run began
	Result HistoryResult
}

// Finish records how entries' runs ended, in one write: a run of a thousand
// statements ends once.
func (h *History) Finish(fs ...Finished) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	var lines []any
	for _, f := range fs {
		i := find(h.entries, f.ID)
		if i < 0 {
			continue
		}
		r := f.Result
		if r.State == NotRun && h.entries[i].Result != nil {
			continue // a repeat that was refused: it did run before
		}
		r.Err = cutErr(r.Err)
		if e := h.entries[i]; f.Ran.Sub(e.At) > time.Second { // a repeat, not the moment between the two
			r.At = f.Ran
		}
		a := amendment{EntryID: f.ID, Result: &r}
		a.apply(&h.entries[i])
		lines = append(lines, a)
	}
	return h.appendLines(lines...)
}

// SetStar stars id's entry, or takes its star away; false when there is none.
func (h *History) SetStar(id EntryID, on bool) (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	i := find(h.entries, id)
	if i < 0 {
		return false, nil
	}
	a := amendment{EntryID: h.entries[i].ID(), Star: &on}
	a.apply(&h.entries[i])
	return true, h.appendLines(a)
}

// Find is id's entry.
func (h *History) Find(id EntryID) (Entry, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if i := find(h.entries, id); i >= 0 {
		return h.entries[i], true
	}
	return Entry{}, false
}

// cutErr keeps the head of a long error, on a rune boundary.
func cutErr(s string) string {
	if len(s) <= histMaxErr {
		return s
	}
	n := histMaxErr
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}

// appendLines writes lines to the file, creating it user-only: a query
// history accumulates real values as surely as the scratchpad does.
//
// The append holds the file's lock (lockFile), which another process's
// trim holds too: without it, a dbc web appending while a TUI starts up and
// trims would write into the file the trim is about to rename away, and
// the entry would be gone.
func (h *History) appendLines(lines ...any) error {
	if h.path == "" || len(lines) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o755); err != nil {
		return serr.Wrap(err, "path", h.path)
	}
	lock, err := lockFile(h.path)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	f, err := os.OpenFile(h.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return serr.Wrap(err, "path", h.path)
	}
	defer f.Close()

	var out []byte
	for _, l := range lines {
		bs, err := json.Marshal(l)
		if err != nil {
			return serr.Wrap(err)
		}
		out = append(append(out, bs...), '\n')
	}
	if _, err = f.Write(out); err != nil {
		return serr.Wrap(err, "path", h.path)
	}
	return nil
}

// trimmed is es without the oldest past histMax, but for those starred, which
// are not counted either: a star is to keep a statement.
func trimmed(es []Entry) []Entry {
	n := 0
	for _, e := range es {
		if !e.Star {
			n++
		}
	}
	if n <= histMax {
		return es
	}
	out := make([]Entry, 0, len(es)-(n-histMax))
	for _, e := range es {
		if e.Star {
			out = append(out, e)
		} else if n--; n < histMax {
			out = append(out, e)
		}
	}
	return out
}

// trim cuts the file back to its newest histMax entries — at load time,
// the one point the file is rewritten rather than appended to — and the
// entries in memory with it.
//
// It holds the file's lock and reads the file again under it, so an entry
// another process appended since this one's load is kept rather than
// overwritten, and the rewrite is atomic (writeAtomic): it used to write
// the file in place, unlocked, so a crash mid-write truncated the history
// and a running dbc web's append could land in the old file and be lost
// (N-255). If the lock or the write fails, the file is left long; the
// next start trims it.
func (h *History) trim() {
	if h.path == "" {
		return
	}
	h.entries = trimmed(h.entries)
	lock, err := lockFile(h.path)
	if err != nil {
		return
	}
	defer func() { _ = lock.Close() }()
	again, _, _ := readHistory(h.path)
	h.entries = trimmed(again)
	var sb strings.Builder
	for _, e := range h.entries {
		bs, err := json.Marshal(e)
		if err != nil {
			continue
		}
		sb.Write(bs)
		sb.WriteByte('\n')
	}
	_ = writeAtomic(h.path, []byte(sb.String()), 0o600)
}

// Recent returns the entries newest first — the order they are picked in.
func (h *History) Recent() []Entry {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]Entry, len(h.entries))
	for i, e := range h.entries {
		out[len(h.entries)-1-i] = e
	}
	return out
}

// Empty reports whether nothing has been recorded.
func (h *History) Empty() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.entries) == 0
}

// MatchHistory keeps the entries that hold every word of q, case-insensitively,
// each anywhere in the SQL, the connection's name, a parameter's value, the
// error, or the word for how it ended: "orders failed" is the statements on
// orders that did. An empty query keeps everything.
func MatchHistory(entries []Entry, q string) []Entry {
	words := strings.Fields(strings.ToLower(q))
	if len(words) == 0 {
		return entries
	}
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		in := []string{e.SQL, e.Conn}
		for _, v := range e.Values {
			in = append(in, v)
		}
		if e.Result != nil {
			in = append(in, e.Result.State, e.Result.Err)
		}
		all := strings.ToLower(strings.Join(in, "\n"))
		if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(all, w) }) {
			out = append(out, e)
		}
	}
	return out
}

// HistoryStarred keeps the starred entries.
func HistoryStarred(entries []Entry) []Entry {
	return slices.DeleteFunc(slices.Clone(entries), func(e Entry) bool { return !e.Star })
}

// HistoryIn keeps the entries recorded on database key (Entry.DB). An empty
// key keeps everything: with no database to scope to (no connection,
// consoles off), "this database" can only mean all of them. Entries with no
// DB — written before the field existed — are in no database's scope; they
// show under "all".
func HistoryIn(entries []Entry, key string) []Entry {
	if key == "" {
		return entries
	}
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.DB == key {
			out = append(out, e)
		}
	}
	return out
}
