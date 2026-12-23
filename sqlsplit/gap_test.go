package sqlsplit

import (
	"encoding/json"
	"os"
	"testing"
)

// TestGap: the cases the browser is tested with too, and what they are for: a
// statement appended after the gap is one of its own.
func TestGap(t *testing.T) {
	var cases []struct{ SQL, Driver, Gap string }
	b, err := os.ReadFile("testdata/gap.json")
	if err == nil {
		err = json.Unmarshal(b, &cases)
	}
	if err != nil || len(cases) == 0 {
		t.Fatal(err, len(cases))
	}
	for _, c := range cases {
		d := DialectOf(c.Driver)
		got := d.Gap(c.SQL)
		if got != c.Gap {
			t.Errorf("%s: after %q the gap is %q, want %q", c.Driver, c.SQL, got, c.Gap)
		}
		all := d.Split(c.SQL + got + "SELECT 2")
		if want := len(d.Split(c.SQL)) + 1; len(all) != want || all[len(all)-1].Text[all[len(all)-1].CodeStart-all[len(all)-1].Start:] != "SELECT 2" {
			t.Errorf("%s: %q and a statement make %d, want %d: %+v", c.Driver, c.SQL, len(all), want, all)
		}
	}
}
