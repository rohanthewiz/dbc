package config

import (
	"path/filepath"
	"strings"
	"testing"
)

// A label and a color are read, normalized, and shared by the server's
// other databases; what cannot stand is said and falls back, and the
// connection still loads.
func TestCare(t *testing.T) {
	cfg, err := Load(writeConfig(t, `
[[connection]]
name = "ProdDr"
driver = "postgres"
dsn = "postgres://localhost/app"
label = " prod   EU "
color = "Red"

[[connection]]
name = "scratch"
driver = "sqlite"
dsn = "file:scratch.db"

[[connection]]
name = "odd"
driver = "sqlite"
dsn = "file:odd.db"
label = "production-europe-west"
color = "#ff0000"
confirm_writes = "sometimes"

[[connection]]
name = "asks"
driver = "sqlite"
dsn = "file:asks.db"
read_only = true
confirm_writes = "ALL"

[[connection]]
name = "default"
driver = "sqlite"
dsn = "file:default.db"
confirm_writes = "risky"
`))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]Care{
		"ProdDr":           {Label: "prod EU", Color: "red"},
		"ProdDr/analytics": {Label: "prod EU", Color: "red"},
		"scratch":          {},
		"odd":              {Label: "production-europ"},
		"asks":             {ReadOnly: true, ConfirmWrites: ConfirmAll},
		"default":          {},
		"nobody":           {},
	} {
		if got := cfg.CareFor(name); got != want {
			t.Errorf("CareFor(%q) = %+v, want %+v", name, got, want)
		}
	}
	warned := strings.Join(cfg.Warnings, "\n")
	for _, want := range []string{
		`connection "odd": label is a word or two, at most 16 characters; using "production-europ"`,
		`connection "odd": color = "#ff0000" is not one dbc has (use red, yellow, green, teal, blue or purple); using none`,
		`connection "odd": confirm_writes = "sometimes" is no level (use risky, all or off); using "risky"`,
	} {
		if !strings.Contains(warned, want) {
			t.Errorf("warnings lack %q:\n%s", want, warned)
		}
	}
	if len(cfg.Warnings) != 3 {
		t.Errorf("%d warnings, want 3:\n%s", len(cfg.Warnings), warned)
	}
	var none *Config
	if none.CareFor("x") != (Care{}) {
		t.Error("a nil Config marks a connection")
	}
}

// The saved-connections file keeps both keys, and leaves them out of an
// entry that has none.
func TestCareSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "connections.toml")
	st := OpenSaved(path)
	for _, sc := range []SavedConn{
		{Name: "p", Driver: "sqlite", DSN: "p.db", Care: Care{Label: "prod", Color: "red"}},
		{Name: "s", Driver: "sqlite", DSN: "s.db"},
	} {
		if err := st.Add(sc); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := ReadSaved(path)
	if err != nil || len(saved) != 2 || saved[0].Care != (Care{Label: "prod", Color: "red"}) || saved[1].Care != (Care{}) {
		t.Fatalf("read back %+v (%v)", saved, err)
	}
	var cfg Config
	if warns := cfg.MergeSaved(saved, nil); len(warns) != 0 || cfg.CareFor("p").Label != "prod" {
		t.Errorf("merged %+v, warnings %q", cfg.CareFor("p"), warns)
	}
}

func TestParseLabel(t *testing.T) {
	for in, want := range map[string]struct {
		label string
		ok    bool
	}{
		"":                  {"", true},
		"  prod ":           {"prod", true},
		"prod\n\tEU":        {"prod EU", true}, // white space, so one space
		"pr\x1b[31mod":      {"pr[31mod", false},
		"étage de recettes": {"étage de recette", false}, // 17 letters: counted, and cut, by letter, not byte
	} {
		if got, ok := ParseLabel(in); got != want.label || ok != want.ok {
			t.Errorf("ParseLabel(%q) = %q, %v; want %q, %v", in, got, ok, want.label, want.ok)
		}
	}
}
