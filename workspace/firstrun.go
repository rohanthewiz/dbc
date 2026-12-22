package workspace

import "github.com/rohanthewiz/dbc/commands"

// The first run (N-361). With nothing ever run, the results pane is where a
// new user looks next, and "results appear here" tells them nothing to do. It
// offers a few ways to start instead:
//
//	Nothing has been run yet. A few ways to start:
//
//	  Run a sample query        on the demo's cats table
//	  Add a connection…         PostgreSQL, MySQL, SQLite or bytdb
//	  Postgres in Docker…       a database of your own, started for you
//	  Learn SQL                 a course, with a shop to query    (dbc web)
//
// What is offered, and in what words, is here, so both UIs offer the same.
// Each carries a row out itself: every id but "sample" is a command's.

// StartersHead is the line over the starters.
const StartersHead = "Nothing has been run yet. A few ways to start:"

// SampleID is the starter that is no command: it writes SampleSQL in the
// editor and runs it, so that the query is there to change next.
const SampleID = "sample"

// SampleSQL is a query on the demo's table, which the TUI's editor also opens
// with there.
const SampleSQL = "SELECT id, name, breed, age, adopted FROM cats ORDER BY age"

// Starter is one of the ways to start.
type Starter struct {
	ID    string `json:"id"` // SampleID, or a command's (commands.All)
	Label string `json:"label"`
	Note  string `json:"note"`
	SQL   string `json:"sql,omitempty"` // the sample's
}

// Starters is what to offer in ui's empty results pane: nothing once the
// history has an entry, which a run that failed leaves too. The sample is only
// for a demo connection: elsewhere there is no telling what tables there are,
// and those that there are are listed in the sidebar.
func (w *Workspace) Starters(ui commands.UI) []Starter {
	if !w.hist.Empty() {
		return nil
	}
	var out []Starter
	if cc, ok := w.cfg.ConnByName(w.Active()); ok && cc.Demo && w.Connected() {
		out = append(out, Starter{ID: SampleID, Label: "Run a sample query", Note: "on the demo's cats table", SQL: SampleSQL})
	}
	for _, s := range []Starter{
		{ID: "add-conn", Note: "PostgreSQL, MySQL, SQLite or bytdb"},
		{ID: "docker", Label: "Postgres in Docker…", Note: "a database of your own, started for you"},
		{ID: "learn", Note: "a course, with a shop to query"},
	} {
		c, ok := commands.Get(ui, s.ID)
		if ok {
			s.Label = c.Name // as the palette has it
		} else if s.Label == "" {
			continue // ui has no way to do it: Learn SQL in the TUI, so far
		}
		// the TUI has Docker without a command of its own: it is in the
		// connection list's + menu, whose command is "add-menu"
		out = append(out, s)
	}
	return out
}
