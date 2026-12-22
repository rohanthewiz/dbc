package commands

import "encoding/json"

// PageCommand is a Command as dbc web's page gets it: with its chords, and
// the first of them as a menu shows it.
type PageCommand struct {
	Command
	Chords []string `json:"chords,omitempty"`
	Key    string   `json:"key,omitempty"`
}

// PageTable is all the page's scripts need of the table
// (web/static/js/commands.js): the commands, why each need stops one, and
// the keys list.
type PageTable struct {
	Commands []PageCommand   `json:"commands"`
	Why      map[Need]string `json:"why"`
	Keys     []KeySection    `json:"keys"`
}

// PageJSON is the PageTable as JSON, made once: the table is the program's
// own. json.Marshal writes < > and & as \u escapes, so the text cannot end
// the <script> block it is put in.
var PageJSON = func() string {
	t := PageTable{Why: why, Keys: KeyList(Web)}
	for _, c := range Of(Web) {
		t.Commands = append(t.Commands, PageCommand{Command: c, Chords: c.Chords(Web), Key: Key(Web, c.ID)})
	}
	b, err := json.Marshal(t)
	if err != nil {
		panic(err) // strings and slices of them: it cannot fail
	}
	return string(b)
}()
