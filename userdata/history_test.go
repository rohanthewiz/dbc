package userdata

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func tempHistory(t *testing.T) *History {
	t.Helper()
	return LoadHistory(filepath.Join(t.TempDir(), "history.jsonl"))
}

// The history survives a restart, newest last on disk and newest first in the
// list the recall modal shows.
func TestHistoryRoundTrips(t *testing.T) {
	h := tempHistory(t)
	at := time.Date(2026, 7, 31, 19, 30, 0, 0, time.UTC)
	for i, sql := range []string{"SELECT 1", "SELECT 2", "SELECT 3"} {
		if err := h.Add("demo", sql, at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatalf("add: %v", err)
		}
	}

	reloaded := LoadHistory(h.path)
	got := make([]string, 0, 3)
	for _, e := range reloaded.Recent() {
		got = append(got, e.SQL)
	}
	if want := []string{"SELECT 3", "SELECT 2", "SELECT 1"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("recent() = %v, want newest first %v", got, want)
	}
	if e := reloaded.Recent()[0]; e.Conn != "demo" || !e.At.Equal(at.Add(2*time.Minute)) {
		t.Errorf("entry lost its connection or time: %+v", e)
	}
}

// A multi-line statement is exactly what a line-oriented history file would
// mangle, so it is the one that has to come back verbatim.
func TestHistoryKeepsMultiLineSQL(t *testing.T) {
	h := tempHistory(t)
	sql := "SELECT name,\n       age\nFROM cats\nWHERE breed = 'Tabby'"
	if err := h.Add("demo", sql, time.Now()); err != nil {
		t.Fatalf("add: %v", err)
	}
	if got := LoadHistory(h.path).Recent()[0].SQL; got != sql {
		t.Errorf("recalled %q, want %q", got, sql)
	}
}

// Re-running the same query while watching a table change must not bury the
// rest of the history.
func TestHistorySkipsConsecutiveDuplicates(t *testing.T) {
	h := tempHistory(t)
	at := time.Now()
	for _, sql := range []string{"SELECT 1", "SELECT 1", "  SELECT 1  ", "SELECT 2", "SELECT 1"} {
		if err := h.Add("demo", sql, at); err != nil {
			t.Fatalf("add: %v", err)
		}
	}
	if got := len(h.entries); got != 3 {
		t.Errorf("kept %d entries, want 3 — %v", got, h.entries)
	}
	// but a repeat that is not consecutive is a real recurrence
	if last := h.entries[len(h.entries)-1].SQL; last != "SELECT 1" {
		t.Errorf("last entry = %q, want the re-run SELECT 1", last)
	}
	if err := h.Add("demo", "   ", at); err != nil {
		t.Fatalf("add blank: %v", err)
	}
	if got := len(h.entries); got != 3 {
		t.Errorf("a blank statement was recorded: %v", h.entries)
	}
}

// The file is bounded: an over-long history is trimmed to the newest histMax
// entries at load, and the trim is written back rather than re-done forever.
func TestHistoryTrimsAtLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	h := &History{path: path}
	at := time.Now()
	for i := range histMax + 20 {
		if err := h.Add("demo", "SELECT "+strconv.Itoa(i), at); err != nil {
			t.Fatalf("add: %v", err)
		}
	}

	trimmed := LoadHistory(path)
	if got := len(trimmed.entries); got != histMax {
		t.Fatalf("loaded %d entries, want the cap of %d", got, histMax)
	}
	if got := trimmed.Recent()[0].SQL; got != "SELECT "+strconv.Itoa(histMax+19) {
		t.Errorf("newest entry = %q, want the last one written", got)
	}
	// the trim reached the file, so it does not have to happen again
	bs, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read history: %v", err)
	}
	if got := strings.Count(strings.TrimSpace(string(bs)), "\n") + 1; got != histMax {
		t.Errorf("file holds %d lines, want %d", got, histMax)
	}
}

// A process killed mid-write leaves a half-written last line. That costs one
// entry, not the whole history.
func TestHistorySurvivesACorruptLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	good, err := json.Marshal(Entry{At: time.Now(), Conn: "demo", SQL: "SELECT 1"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	body := string(good) + "\n" + `{"at":"2026-07-31T19:` + "\n" + string(good) + "\n"
	if err = os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := len(LoadHistory(path).entries); got != 2 {
		t.Errorf("kept %d entries, want the 2 readable ones", got)
	}
}

// A history with nowhere to live still works for the session.
func TestHistoryWithoutAFile(t *testing.T) {
	h := LoadHistory("")
	if err := h.Add("demo", "SELECT 1", time.Now()); err != nil {
		t.Fatalf("add: %v", err)
	}
	if got := len(h.Recent()); got != 1 {
		t.Errorf("in-memory history kept %d entries, want 1", got)
	}
}

// The history file collects real values, so it is nobody else's business.
func TestHistoryFileIsUserOnly(t *testing.T) {
	h := tempHistory(t)
	if err := h.Add("demo", "SELECT 'hunter2'", time.Now()); err != nil {
		t.Fatalf("add: %v", err)
	}
	fi, err := os.Stat(h.path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("history file mode is %o, want 600", perm)
	}
}

func TestMatchHistory(t *testing.T) {
	entries := []Entry{
		{SQL: "SELECT * FROM cats", Conn: "demo"},
		{SQL: "UPDATE dogs SET good = 1", Conn: "prod"},
		{SQL: "SELECT count(*) FROM DOGS", Conn: "demo"},
	}
	cases := []struct {
		q    string
		want int
	}{
		{"", 3},
		{"  ", 3},
		{"dogs", 2},   // case-insensitive, both spellings
		{"DOGS", 2},   //
		{"prod", 1},   // the connection name matches too
		{"select", 2}, //
		{"nothing here", 0},
	}
	for _, c := range cases {
		if got := len(MatchHistory(entries, c.q)); got != c.want {
			t.Errorf("MatchHistory(%q) kept %d, want %d", c.q, got, c.want)
		}
	}
	// filtering must not disturb the entries it was given
	if len(entries) != 3 {
		t.Errorf("MatchHistory clobbered its input: %v", entries)
	}
}

// The database rides along in the file and back (N-101); an entry written
// before the field existed loads with none, and HistoryIn keeps it out of
// every database's scope while "" keeps everything. The same statement on
// two databases is two entries, not a repeat.
func TestHistoryScopedByDatabase(t *testing.T) {
	h := tempHistory(t)
	old := `{"at":"2026-07-31T19:30:00Z","conn":"demo","sql":"SELECT 'old'"}` + "\n"
	if err := os.WriteFile(h.path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	h = LoadHistory(h.path)
	at := time.Now()
	for _, e := range []Entry{
		{At: at, Conn: "a", SQL: "SELECT 1", DB: "localhost_5432/app"},
		{At: at, Conn: "b", SQL: "SELECT 1", DB: "localhost_5432/other"},
		{At: at, Conn: "a2", SQL: "SELECT 1", DB: "localhost_5432/other"}, // a repeat on the same database
	} {
		if err := h.AddEntry(e); err != nil {
			t.Fatal(err)
		}
	}
	all := LoadHistory(h.path).Recent()
	if len(all) != 3 {
		t.Fatalf("reloaded %d entries, want 3: %+v", len(all), all)
	}
	if all[2].DB != "" || all[0].DB != "localhost_5432/other" {
		t.Errorf("databases did not round-trip: %+v", all)
	}
	if got := HistoryIn(all, "localhost_5432/app"); len(got) != 1 || got[0].Conn != "a" {
		t.Errorf("HistoryIn(app) = %+v", got)
	}
	if got := HistoryIn(all, ""); len(got) != 3 {
		t.Errorf("HistoryIn(\"\") kept %d, want all", len(got))
	}
	// the file stays readable as before: no "db" on an entry without one
	bs, _ := os.ReadFile(h.path)
	if first := strings.SplitN(string(bs), "\n", 2)[0]; strings.Contains(first, `"db"`) {
		t.Errorf("an entry with no database grew a db field: %s", first)
	}
	if (ConsoleDB{}).Key() != "" || ConsoleDBOf("h:1", "app").Key() != "h_1/app" {
		t.Errorf("Key: %q, %q", (ConsoleDB{}).Key(), ConsoleDBOf("h:1", "app").Key())
	}
}

// TestHistoryReadsPastAnOverLongLine is N-256: one line past histMaxLine —
// a 2 MB generated INSERT, written before entries were cut — no longer
// stops the load. Entries after it load, the file is rewritten without it,
// and so the next start does not read it again.
func TestHistoryReadsPastAnOverLongLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	line := func(sql string) string {
		bs, _ := json.Marshal(Entry{At: time.Now(), Conn: "demo", SQL: sql})
		return string(bs) + "\n"
	}
	huge := "INSERT INTO t VALUES " + strings.Repeat("(1, 'x'), ", 200_000) + "(2, 'y')"
	text := line("SELECT 'before'") + line(huge) + line("SELECT 'after'") + line("SELECT 'last'")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	h := LoadHistory(path)
	var got []string
	for _, e := range h.Recent() {
		got = append(got, e.SQL)
	}
	if strings.Join(got, "|") != "SELECT 'last'|SELECT 'after'|SELECT 'before'" {
		t.Errorf("loaded %d entries: %.80q", len(got), got)
	}
	if fi, err := os.Stat(path); err != nil || fi.Size() > 1000 {
		t.Errorf("the file was not rewritten without the long line (size %v, %v)", fi.Size(), err)
	}
	// a new one, past the loader's limit as written, is cut to a head
	// that loads, saying so
	if err := h.Add("demo", huge, time.Now()); err != nil {
		t.Fatal(err)
	}
	back := LoadHistory(path).Recent()[0].SQL
	if len(back) > histMaxSQL+200 || !strings.HasPrefix(back, "INSERT INTO t VALUES (1, 'x')") ||
		!strings.Contains(back, "-- … cut here: the statement was") {
		t.Errorf("a %d-byte statement came back as %d bytes ending %q", len(huge), len(back), back[len(back)-80:])
	}
}

// TestNextLine reads lines of any length, skipping only the long ones,
// and a last line with no newline.
func TestNextLine(t *testing.T) {
	r := bufio.NewReaderSize(strings.NewReader("ab\n"+strings.Repeat("x", 100)+"\ncd\nlast"), 16)
	var got []string
	for {
		line, long, err := nextLine(r, 10)
		if long {
			got = append(got, "<long>")
		} else {
			got = append(got, string(line))
		}
		if err != nil {
			break
		}
	}
	if strings.Join(got, ",") != "ab,<long>,cd,last" {
		t.Errorf("lines: %v", got)
	}
}

// How a run ended and a star are lines of their own, folded into their entry on
// loading, and skipped by a dbc from before them, for they have no SQL.
func TestHistoryAmended(t *testing.T) {
	h := LoadHistory(filepath.Join(t.TempDir(), "history.jsonl"))
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	rec := func(sql string, at time.Time, vals map[string]string) EntryID {
		t.Helper()
		id, err := h.Record(Entry{At: at, Conn: "a", DB: "h/x", SQL: sql, Values: vals})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	one := rec("SELECT 1", now, nil)
	two := rec("SELECT nope", now, nil) // the same tick: its name differs
	if one == two {
		t.Fatal("two entries of one name")
	}
	if again := rec("SELECT nope", now.Add(time.Minute), nil); again != two {
		t.Errorf("a repeat is %v, want %v", again, two)
	}
	five := rec("SELECT :id", now.Add(2*time.Minute), map[string]string{":id": "5"})
	six := rec("SELECT :id", now.Add(3*time.Minute), map[string]string{":id": "6"})
	if five == six {
		t.Error("other values are the same entry")
	}
	long := strings.Repeat("é", histMaxErr)
	if err := h.Finish(Finished{ID: one, Ran: one.At, Result: HistoryResult{State: RanOK, Took: time.Millisecond, Rows: 1}},
		Finished{ID: two, Ran: now.Add(time.Minute), Result: HistoryResult{State: RanFailed, Err: long}},
		Finished{ID: EntryID{At: now, Conn: "nobody"}, Result: HistoryResult{State: RanOK}}); err != nil {
		t.Fatal(err)
	}
	for id, on := range map[EntryID]bool{one: true, five: true} {
		if ok, err := h.SetStar(id, on); !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
	if ok, _ := h.SetStar(five, false); !ok {
		t.Fatal("not unstarred")
	}
	if ok, _ := h.SetStar(EntryID{}, true); ok {
		t.Error("starred nothing")
	}
	for name, h := range map[string]*History{"in memory": h, "loaded": LoadHistory(h.path)} {
		es := h.Recent()
		if len(es) != 4 {
			t.Fatalf("%s: %d entries", name, len(es))
		}
		a, b := es[3], es[2]
		if !a.Star || a.Result == nil || a.Result.State != RanOK || a.Result.Rows != 1 || !a.Ran().Equal(now) {
			t.Errorf("%s: the first: %+v %+v", name, a, a.Result)
		}
		if b.Result == nil || b.Result.State != RanFailed || len(b.Result.Err) > histMaxErr+3 || !utf8.ValidString(b.Result.Err) || !b.Ran().Equal(now.Add(time.Minute)) {
			t.Errorf("%s: the second: %+v", name, b.Result)
		}
		if es[1].Star || es[1].Values[":id"] != "5" || es[0].Result != nil {
			t.Errorf("%s: the rest: %+v", name, es[:2])
		}
		if got := MatchHistory(es, "nope FAILED"); len(got) != 1 {
			t.Errorf("%s: found %d by their end", name, len(got))
		}
		if got := HistoryStarred(es); len(got) != 1 || got[0].SQL != "SELECT 1" {
			t.Errorf("%s: starred: %+v", name, got)
		}
	}
	// what an older dbc makes of the lines
	bs, _ := os.ReadFile(h.path)
	n := 0
	for _, l := range strings.Split(strings.TrimSpace(string(bs)), "\n") {
		var old struct{ SQL string }
		if err := json.Unmarshal([]byte(l), &old); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		if old.SQL != "" {
			n++
		}
	}
	if n != 4 {
		t.Errorf("%d lines have SQL", n)
	}
}

// The trim passes over what is starred, and folds the amendments in.
func TestHistoryTrimKeepsStars(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	h := LoadHistory(path)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range histMax + 5 {
		id, err := h.Record(Entry{At: start.Add(time.Duration(i) * time.Minute), Conn: "a", SQL: fmt.Sprintf("SELECT %d", i)})
		if err == nil && i == 1 {
			_, err = h.SetStar(id, true)
		}
		if err == nil {
			err = h.Finish(Finished{ID: id, Ran: id.At, Result: HistoryResult{State: RanOK}})
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	for range 2 { // the second reads what the first wrote
		es := LoadHistory(path).Recent()
		if len(es) != histMax+1 || es[len(es)-1].SQL != "SELECT 1" || !es[len(es)-1].Star || es[len(es)-2].SQL != "SELECT 5" || es[7].Result == nil {
			t.Fatalf("%d entries, the oldest %+v", len(es), es[len(es)-1])
		}
	}
	if _, _, amended := readHistory(path); amended != 0 {
		t.Errorf("%d amendments after a trim", amended)
	}
}
