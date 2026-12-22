package export

import (
	"testing"

	"github.com/rohanthewiz/dbc/model"
)

// The words for a cut result (N-346), which both UIs and s.Export share.
func TestCutWords(t *testing.T) {
	for _, c := range []struct {
		n    int
		want string
	}{
		{1, "incomplete: the first row"},
		{50, "incomplete: the first 50 rows"},
		{1000, "incomplete: the first 1,000 rows"},
		{1234567, "incomplete: the first 1,234,567 rows"},
	} {
		if got := CutNote(c.n); got != c.want {
			t.Errorf("CutNote(%d) = %q, want %q", c.n, got, c.want)
		}
	}
	// a pipeline preview's rows need not come from a server
	if got := CutRest(&model.Result{Query: "SELECT * FROM events"}); got != "more on the server" {
		t.Errorf("a query's rest: %q", got)
	}
	if got := CutRest(&model.Result{Query: "preview load/read"}); got != "more in the source" {
		t.Errorf("a preview's rest: %q", got)
	}
}
