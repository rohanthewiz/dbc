package commands

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// A command is one per UI, a chord gives one command where it works, and a
// pane's own key never hides one that works everywhere.
func TestTableIsSound(t *testing.T) {
	for _, ui := range []UI{TUI, Web} {
		ids, chords := map[string]bool{}, map[chordKey]string{}
		for _, c := range Of(ui) {
			if ids[c.ID] {
				t.Errorf("ui %d has %s twice", ui, c.ID)
			}
			ids[c.ID] = true
			for _, ch := range c.Chords(ui) {
				k := chordKey{ui, c.In, ch}
				if was := chords[k]; was != "" {
					t.Errorf("ui %d: %s in %q gives both %s and %s", ui, ch, c.In, was, c.ID)
				}
				chords[k] = c.ID
				if got := For(ui, c.In, ch); got != c.ID {
					t.Errorf("For(%d, %q, %q) = %q, want %s", ui, c.In, ch, got, c.ID)
				}
			}
			for _, n := range c.Needs {
				if n.Why() == "" {
					t.Errorf("%s needs %s, which has no words", c.ID, n)
				}
			}
		}
		for k, id := range chords {
			if any := chords[chordKey{ui, Anywhere, k.chord}]; k.in != Anywhere && any != "" {
				t.Errorf("ui %d: %s is %s in %s and %s anywhere", ui, k.chord, id, k.in, any)
			}
		}
	}
}

// The keys list names every command that has a key, and only commands its UI
// has: a key added to the table and not to the list fails here.
func TestKeyListNamesEveryKey(t *testing.T) {
	for _, ui := range []UI{TUI, Web} {
		named := map[string]bool{}
		for _, s := range KeyList(ui) {
			if len(s.Rows) == 0 {
				t.Errorf("ui %d: %s has no rows", ui, s.Name)
			}
			for _, r := range s.Rows {
				if r.Keys == "" || r.What == "" || strings.Contains(r.Keys, "{}") {
					t.Errorf("ui %d, %s: %+v", ui, s.Name, r)
				}
				for _, id := range r.IDs {
					named[id] = true
					if Key(ui, id) == "" {
						t.Errorf("ui %d, %s: %q names %s, which has no key there", ui, s.Name, r.What, id)
					}
				}
			}
		}
		for _, c := range Of(ui) {
			if len(c.Chords(ui)) > 0 && !named[c.ID] {
				t.Errorf("ui %d: the keys list has no row for %s (%s)", ui, c.ID, Keys(ui, c.ID))
			}
		}
	}
}

// The README's Keys table has every key of the TUI's, in its own spelling.
func TestReadmeHasEveryKey(t *testing.T) {
	b, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, keys, ok := strings.Cut(string(b), "\n### Keys\n")
	if !ok {
		t.Fatal("the README has no Keys section")
	}
	keys, _, _ = strings.Cut(keys, "\n## ")
	_, page, ok := strings.Cut(string(b), "\n**Keys.** The TUI's, bent")
	if !ok {
		t.Fatal("the README has no Keys table for dbc web")
	}
	page, _, _ = strings.Cut(page, "\nOn a Mac,")
	for ui, table := range map[UI]string{TUI: keys, Web: page} {
		for _, c := range Of(ui) {
			if ch := c.Chords(ui); len(ch) > 0 && !strings.Contains(table, "`"+Spell(Web, ch[0])+"`") {
				t.Errorf("the README's Keys (%s) has no `%s` (%s)", map[UI]string{TUI: "TUI", Web: "web"}[ui], Spell(Web, ch[0]), c.ID)
			}
		}
	}
}

func TestSpell(t *testing.T) {
	for _, c := range []struct{ chord, tui, web string }{
		{"ctrl+shift+r", "^⇧R", "Ctrl+Shift+R"}, {"alt+shift+f", "⌥⇧F", "Alt+Shift+F"},
		{"ctrl+space", "^Space", "Ctrl+Space"}, {"f12", "F12", "F12"}, {"shift+f12", "⇧F12", "Shift+F12"},
		{"y", "y", "y"}, {"Y", "Y", "Y"}, {"+", "+", "+"}, {"enter", "Enter", "Enter"}, {"ctrl+shift+[", "^⇧[", "Ctrl+Shift+["},
	} {
		if a, b := Spell(TUI, c.chord), Spell(Web, c.chord); a != c.tui || b != c.web {
			t.Errorf("%s is spelled %q and %q, want %q and %q", c.chord, a, b, c.tui, c.web)
		}
	}
	if got := Keys(Web, "run"); got != "Ctrl+Enter · Ctrl+R" {
		t.Errorf("run's keys are %q", got)
	}
}

// Score's rules as numbers. The page's own score (web/static/js/palette.js)
// is held to the same file by web/e2e, so the two cannot drift apart.
func TestScores(t *testing.T) {
	b, err := os.ReadFile("testdata/scores.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Also, Q string
		Score         int
	}
	if err := json.Unmarshal(b, &cases); err != nil || len(cases) < 10 {
		t.Fatalf("%d cases: %v", len(cases), err)
	}
	for _, c := range cases {
		if got := Score(c.Name, c.Also, c.Q); got != c.Score {
			t.Errorf("Score(%q, %q, %q) = %d, want %d", c.Name, c.Also, c.Q, got, c.Score)
		}
	}
}

// What is typed finds the command meant, first.
func TestFind(t *testing.T) {
	for _, c := range []struct{ q, want string }{
		{"transp", "transpose"}, {"csv", "export"}, {"undo", "undo"}, {"cancel", "stop"}, {"new tab", "new-tab"},
		{"format", "format"}, {"roll back", "rollback"}, {"history", "history"}, {"pin", "pin"}, {"docker", "add-menu"},
		{"slow", "analyze"}, {"describe", "columns"}, {"quit", "quit"}, {"hide col", "hide-col"},
	} {
		best, top := "", 0
		for _, cmd := range Of(TUI) {
			if s := Score(cmd.Name, cmd.Also, c.q); s > top {
				best, top = cmd.ID, s
			}
		}
		if best != c.want {
			t.Errorf("%q finds %s first, want %s", c.q, best, c.want)
		}
	}
	if Score("Transpose the result", "", "transpose xyz") != 0 {
		t.Error("a word that is nowhere still matches")
	}
	if a, b := Score("orders", "", "orders"), Score("orders_old", "", "orders"); a <= b {
		t.Errorf("a whole name scores %d, one it starts %d", a, b)
	}
	if Score("audit_log", "", "log") <= Score("catalog", "", "log") {
		t.Error("a part of a name counts no more than letters inside one")
	}
}
