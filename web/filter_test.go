package web

import (
	"encoding/json"
	"io"
	"net/url"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/workspace"
)

// asParam is a filter as the page puts it in a query.
func asParam(t *testing.T, name string, f workspace.Filter) string {
	t.Helper()
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	return "&" + name + "=" + url.QueryEscape(string(b))
}

// A filter shortens the view that every request about the grid names rows in:
// pages, a cell, a find, a copy, an export.
func TestFilteredGrid(t *testing.T) {
	e := newTestEnv(t, func(c *config.Config, _ *Options) { c.MaxRows, c.MaxDisplayRows = 1000, 40 })
	id, s := e.connected()
	e.runAndWait(id, s, "WITH RECURSIVE n(v) AS (SELECT 1 UNION ALL SELECT v + 1 FROM n WHERE v < 5000) "+
		"SELECT v, CASE v % 10 WHEN 0 THEN NULL WHEN 1 THEN 'NULL' ELSE 'Größe ' || (v % 10) END AS word FROM n")
	seq := e.page(id, "n=1").Seq
	at := func(q string) string { return "/api/v1/ws/" + id + q + "&seq=" + itoa(seq) }

	// typed, in any case, sorted descending: 7 of the last digit are 100 rows
	f := workspace.Filter{Text: "GRÖßE 7"}
	view := "sort=0&desc=1" + asParam(t, "filter", f)
	pg := e.page(id, "from=0&n=100&"+view)
	if pg.Total != 40 || pg.Rows != 1000 || pg.Kept != "100 of the first 1,000 rows, 40 shown" || pg.Tests != "" || *pg.Cells[0][0] != "997" || *pg.Cells[1][0] != "987" {
		t.Fatalf("total %d of %d, kept %q, first %v", pg.Total, pg.Rows, pg.Kept, *pg.Cells[0][0])
	}
	if whole := e.page(id, "n=1"); pg.Status != whole.Status {
		t.Errorf("the status is the result's, whatever the filter: %q, and %q without", pg.Status, whole.Status)
	}
	if c := decodeData[cellValue](t, e.api("GET", at("/cell?"+view+"&row=2&col=0"), "", 200)); *c.Value != "977" {
		t.Errorf("cell: %q", *c.Value)
	}
	e.api("GET", at("/cell?"+view+"&row=40&col=0"), "", 400)
	if c := decodeData[foundCell](t, e.api("GET", at("/find?"+view+"&cols=0,1&q=967&row=0&col=0&dir=1"), "", 200)); !c.Found || c.Row != 3 {
		t.Errorf("find: %+v", c)
	}

	// a NULL, and a string that says it
	tests := workspace.Filter{Tests: []workspace.CellTest{{Col: 1, Null: true}}}
	if pg = e.page(id, "n=2&sort=-1"+asParam(t, "filter", tests)); pg.Tests != "word is NULL" || pg.Cells[0][1] != nil || *pg.Cells[1][0] != "20" {
		t.Errorf("only NULL: %q, %v", pg.Tests, pg.Cells)
	}

	// clearing it: where row 1 of the NULLs, v = 20, is now
	if pg = e.page(id, "n=1&sort=-1&at=1"+asParam(t, "was", tests)); pg.At != 19 || pg.Kept != "" || pg.Total != 40 {
		t.Errorf("cleared: at %d, kept %q, total %d", pg.At, pg.Kept, pg.Total)
	}
	// and a row the new one leaves out
	if pg = e.page(id, "n=1&sort=-1&at=3"+asParam(t, "filter", tests)); pg.At != 0 {
		t.Errorf("a row left out: at %d", pg.At)
	}

	body := func(more map[string]any) string {
		m := map[string]any{"seq": seq, "sort": -1, "cols": []int{0}, "format": "csv", "filter": tests}
		for k, v := range more {
			m[k] = v
		}
		b, _ := json.Marshal(m)
		return string(b)
	}
	type copied struct{ Text, What string }
	c := decodeData[copied](t, e.api("POST", "/api/v1/ws/"+id+"/copy", body(nil), 200))
	if !strings.HasPrefix(c.Text, "v\n10\n20\n") || !strings.Contains(c.What, "the result (incomplete: 100 of the first 1,000 rows, filtered)") {
		t.Errorf("copy: %q, %.20q", c.What, c.Text)
	}
	c = decodeData[copied](t, e.api("POST", "/api/v1/ws/"+id+"/copy", body(map[string]any{"rows": []int{1, 1}, "row": true}), 200))
	if !strings.Contains(c.Text, "20") || !strings.HasPrefix(c.What, "row 2") {
		t.Errorf("copy of a row: %+v", c)
	}
	res := e.req("GET", at("/export?format=csv&sort=-1&cols=0"+asParam(t, "filter", tests)), "", nil)
	b, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if n := strings.Count(strings.TrimSpace(string(b)), "\n"); err != nil || n != 100 {
		t.Errorf("export: %d rows, want 100", n)
	}

	// what the address can carry: a long value in a script that takes three
	// bytes a character, as the page sends one
	long := workspace.Filter{Tests: []workspace.CellTest{{Col: 1, Value: strings.Repeat("値", cellClip)}}}
	if pg = e.page(id, "n=1&sort=-1"+asParam(t, "filter", long)); pg.Total != 0 || pg.Kept != "0 of the first 1,000 rows" {
		t.Errorf("a long value: total %d, kept %q", pg.Total, pg.Kept)
	}
	// made by hand
	e.page(id, "n=1&filter="+url.QueryEscape(`{"tests":[{"col":-1,"value":"x"},{"col":99,"value":"x"}],"q":"a","hidden":[-1,99]}`))
	e.api("GET", at("/result?filter=%7Bnope"), "", 400)
}

// A range's totals are of the rows and columns as the grid has them.
func TestRangeTotals(t *testing.T) {
	e := newTestEnv(t)
	id, s := e.connected()
	e.runAndWait(id, s, "WITH RECURSIVE n(v) AS (SELECT 1 UNION ALL SELECT v + 1 FROM n WHERE v < 20) SELECT v, 'cat ' || v AS name, v * 1.5 AS price FROM n")
	seq := e.page(id, "n=1").Seq
	get := func(q string, status int) string {
		t.Helper()
		env := e.api("GET", "/api/v1/ws/"+id+"/totals?seq="+itoa(seq)+q, "", status)
		if status != 200 {
			return ""
		}
		return strings.Join(decodeData[struct{ Parts []string }](t, env).Parts, " · ")
	}
	if got := get("&sort=0&desc=1&rows=0,2&cols=0,1,2", 200); got != "9 cells · 6 numbers · sum 142.5 · avg 23.75 · min 18 · max 30" {
		t.Errorf("the last three: %s", got) // 20+19+18, and half as much again
	}
	f := asParam(t, "filter", workspace.Filter{Text: "cat 1"}) // 1, 10…19
	if got := get("&sort=-1&rows=0,10&cols=0"+f, 200); got != "11 cells · sum 146 · avg 13.27 · min 1 · max 19" {
		t.Errorf("filtered: %s", got)
	}
	if got := get("&sort=-1&rows=0,3&cols=1", 200); got != "" {
		t.Errorf("of names: %s", got)
	}
	get("&sort=-1&rows=0,11&cols=0"+f, 400)
	get("&sort=-1&rows=2,1&cols=0", 400)
	get("&sort=-1&cols=0", 400)
	seq++
	get("&sort=-1&rows=0,1&cols=0", 409)
}
