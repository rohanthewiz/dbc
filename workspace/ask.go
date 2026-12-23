package workspace

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/db"
)

// Ask is the question before a run that would be regretted (N-356,
// confirm_writes): what it says, which statements it is about, and the Key
// that answers it. The workspace decides and words it, once for both UIs;
// they draw it, with Cancel focused, and on a yes run the same thing again
// with the Key:
//
//	RunAsked(ed, all, {}) ── nothing risky ──────────────► runs
//	      │ risky
//	      ▼
//	Refusal{NeedsOK, Ask} ─► the UI asks ─► Cancel: nothing was recorded or run
//	                                    └► yes: RunAsked(ed, all, {OK: Ask.Key})
//	                                              │ same connection and statements?
//	                                              ├ yes ─► runs
//	                                              └ no ──► asks again, about these
//
// The Key is why a yes cannot run something else: it is taken over the
// connection and the exact statements, so a buffer edited in another
// window, a caret moved or a connection switched under the dialog is a new
// question.
//
// Only what a person runs from the editor is asked about. A rerun of a
// write asks already, in its own words (RerunResultTab's callers). A
// script, a pipeline and a job are not asked about, started from a UI or
// not: what a Go script will run is not known before it does, a question
// in the middle of a run would hold its transaction open while nobody is
// looking, and a file that empties a table was written to. read_only is
// the setting that covers those. Headless runs do not come through here.
type Ask struct {
	Title string    `json:"title"`          // "Run this on ProdDr (prod)?"
	Items []AskItem `json:"items"`          // the statements asked about, at most maxAskItems
	More  int       `json:"more,omitempty"` // how many more there are
	Yes   string    `json:"yes"`            // the button that runs it
	Hint  string    `json:"hint"`           // what decides whether this asks
	Key   string    `json:"key"`
}

// AskItem is one statement the question is about.
type AskItem struct {
	Why string `json:"why"` // "DELETE with no WHERE", with "3 of 5: " before it in a run of several
	SQL string `json:"sql"` // its first words (Preview)
}

// maxAskItems bounds the list: past a handful it is not read, and the
// terminal's menu has to fit on 24 lines.
const maxAskItems = 5

// askFor is the question stmts raise on the active connection, nil when
// none does, or when ok already answers it. It asks nothing about a run
// that will be refused anyway (no connection, one in flight, a write on a
// read-only connection): the refusal is the answer to give.
//
// vals are the values its parameters were given: the question shows them, and
// a yes is to them too.
func (w *Workspace) askFor(stmts []string, vals []stmtValues, ok string) *Ask {
	w.mu.Lock()
	conn, idle, d := w.active, !w.busy, w.dialectLocked()
	w.mu.Unlock()
	if conn == "" || !idle {
		return nil
	}
	care := w.cfg.CareFor(conn)
	if care.ReadOnly {
		return nil
	}
	about := stmts
	for i := range vals {
		about = append(about[:len(about):len(about)], vals[i].String())
	}
	a := &Ask{Key: askKey(conn, about)}
	if ok == a.Key {
		return nil
	}
	for i, st := range stmts {
		why := db.AskFirst(st, d, care.ConfirmWrites)
		if why == "" {
			continue
		}
		if len(a.Items) == maxAskItems {
			a.More++
			continue
		}
		if len(stmts) > 1 {
			why = fmt.Sprintf("%d of %d: %s", i+1, len(stmts), why)
		}
		a.Items = append(a.Items, AskItem{Why: why, SQL: Preview(st) + withValues(valuesAt(vals, i))})
	}
	if len(a.Items) == 0 {
		return nil
	}
	on := conn
	if care.Label != "" {
		on += " (" + care.Label + ")"
	}
	a.Title, a.Yes = "Run this on "+on+"?", "Run it"
	if n := len(stmts); n > 1 {
		a.Title, a.Yes = fmt.Sprintf("Run these %d statements on %s?", n, on), fmt.Sprintf("Run all %d", n)
	}
	level := care.ConfirmWrites
	if level == "" {
		level = config.ConfirmRisky
	}
	a.Hint = fmt.Sprintf("asked because confirm_writes is %q on this connection", level)
	return a
}

// askKey names a connection and the exact statements on it. Each part has
// its length before it, so no two lists of statements join to one text.
func askKey(conn string, stmts []string) string {
	h := sha256.New()
	for _, s := range append([]string{conn}, stmts...) {
		fmt.Fprintf(h, "%d:%s", len(s), s)
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// refusal is a as the error RunAsked returns. The words are for a caller
// that does not know the question: it was not run, and why.
func (a *Ask) refusal() *Refusal {
	var why []string
	for _, it := range a.Items {
		why = append(why, it.Why)
	}
	r := refuse(NeedsOK, Warn, "not run, it needs a yes first: %s", strings.Join(why, "; "))
	r.Ask = a
	return r
}
