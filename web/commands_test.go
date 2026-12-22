package web

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/commands"
	"github.com/rohanthewiz/dbc/web/pages"
)

// js reads one of the page's modules.
func js(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("static/js/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// between is s from the first from after at, up to the next to: the block of
// a module a test looks at. Both must be there.
func between(t *testing.T, s, at, from, to string) string {
	t.Helper()
	i := strings.Index(s, at)
	if i < 0 {
		t.Fatalf("no %q any more: this test looks at nothing in its place", at)
	}
	s = s[i:]
	j := strings.Index(s, from)
	if j < 0 {
		t.Fatalf("no %q after %q", from, at)
	}
	s = s[j+len(from):]
	k := strings.Index(s, to)
	if k < 0 {
		t.Fatalf("no %q after %q", to, from)
	}
	return s[:k]
}

// names is what re's groups catch in s: one group of each match's, since they
// are the two ways to write one thing, quoted and not.
func names(re, s string) []string {
	var out []string
	for _, m := range regexp.MustCompile(re).FindAllStringSubmatch(s, -1) {
		out = append(out, strings.Join(m[1:], ""))
	}
	return out
}

// The table's commands, the page's acts and the panes' key switches hold
// each other up (N-358): a command of the page is carried out by an act or
// by its pane's key, an act is a command's, and a letter a pane answers is a
// command's or moves about.
func TestPageCarriesOutEveryCommand(t *testing.T) {
	acts := names(`(?m)^    (?:"([a-z-]+)"|([a-z]+)):`, between(t, js(t, "commands.js"), "const acts = {", "\n", "\n  };"))
	grid := names(`case "([^"]+)":`, between(t, js(t, "grid.js"), `root.addEventListener("keydown"`, "switch (k) {", "default: done = false;"))
	tab := names(`(?:"([^"]+)"|\b([A-Za-z0-9]+)): [a-zA-Z(]`, between(t, js(t, "app.js"), `els.results.addEventListener("keydown"`, "const acts = {", "};"))
	plan := names(`(?:"([^"]+)"|\b([A-Za-z0-9]+)): [a-zA-Z(]`, between(t, js(t, "planview.js"), "The workbench's keys for the plan", "const acts = {", "};"))
	if len(acts) < 30 || len(grid) < 15 || len(tab) < 6 || len(plan) < 8 {
		t.Fatalf("too little found to test: %d acts, grid %q, tabs %q, plan %q", len(acts), grid, tab, plan)
	}
	press := func(ch string) string { return strings.Replace(ch, "enter", "Enter", 1) }

	known := map[string]bool{}
	for _, c := range commands.Of(commands.Web) {
		known[c.ID] = true
		pane := map[commands.Where][]string{commands.Results: append(slices.Clone(grid), tab...), commands.Plan: plan}[c.In]
		if pane != nil {
			for _, ch := range c.Chords(commands.Web) {
				if !slices.Contains(pane, press(ch)) {
					t.Errorf("%s: no key %q in the %s", c.ID, ch, c.In)
				}
			}
		}
		if !slices.Contains(acts, c.ID) && (pane == nil || len(c.Chords(commands.Web)) == 0) {
			t.Errorf("%s: nothing in the page carries it out (commands.js acts)", c.ID)
		}
	}
	for _, id := range acts {
		if !known[id] {
			t.Errorf("commands.js carries out %q, which the table does not have for the page", id)
		}
	}

	// the other way: a key no command has would be in no list. F2 renames a
	// result tab: the editor's own F2 is another command, so it is a row of
	// the keys list alone; n and N repeat a find, and are in its row.
	moves := strings.Fields("ArrowUp ArrowDown ArrowLeft ArrowRight PageUp PageDown Home End g G Escape ContextMenu F2 n N")
	for pane, keys := range map[commands.Where][]string{commands.Results: append(grid, tab...), commands.Plan: plan} {
		for _, k := range keys {
			if !slices.Contains(moves, k) && commands.For(commands.Web, pane, strings.ToLower(k[:1])+k[1:]) == "" && commands.For(commands.Web, pane, k) == "" {
				t.Errorf("the %s answers %q, which is no command's key", pane, k)
			}
		}
	}
}

// Every menu row that takes its key from the table names a command that has
// one: another id would show no key, and nothing would say so.
func TestMenuKeysAreCommands(t *testing.T) {
	n := 0
	for _, f := range []string{"app.js", "grid.js", "jobs.js", "pipelines.js"} {
		for _, id := range names(`keyOf\("([^"]+)"\)`, js(t, f)) {
			n++
			if commands.Key(commands.Web, id) == "" {
				t.Errorf("%s: %q is no command with a key in the page", f, id)
			}
		}
	}
	if n < 40 {
		t.Errorf("only %d menu rows take their key from the table", n)
	}
}

// The page carries the table, whole and readable; and no title was left with
// an empty key.
func TestPageHasTheTable(t *testing.T) {
	html := pages.Workbench{}.Render()
	raw := between(t, html, `id="commands"`, ">", "</script>")
	var got commands.PageTable
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("the table does not parse: %v", err)
	}
	if len(got.Commands) != len(commands.Of(commands.Web)) || len(got.Keys) == 0 || got.Why[commands.NeedResult] == "" {
		t.Errorf("%d commands, %d sections, why %v", len(got.Commands), len(got.Keys), got.Why)
	}
	for _, c := range got.Commands {
		if c.ID == "run" && (c.Key != "Ctrl+Enter" || len(c.Chords) != 2) {
			t.Errorf("run: %+v", c)
		}
	}
	if strings.Contains(html, "()") || !strings.Contains(html, "Run the statement under the caret (Ctrl+Enter)") {
		t.Error("a button's title lost its key")
	}
}
