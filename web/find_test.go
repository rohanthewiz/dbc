package web

import (
	"fmt"
	"strconv"
	"testing"
)

// The grid's find looks through every row in the order on screen, whole
// values and only the columns shown, from the cursor and round the end (N-362).
func TestGridFind(t *testing.T) {
	e := newTestEnv(t)
	id, s := e.connected()
	e.runAndWait(id, s, `WITH RECURSIVE n(v) AS (SELECT 1 UNION ALL SELECT v + 1 FROM n WHERE v < 900)
SELECT v, CASE WHEN v IN (5, 700) THEN 'Needle ' || v WHEN v = 600 THEN NULL ELSE 'hay' END AS t,
  CASE v WHEN 300 THEN replace(hex(zeroblob(2000)), '00', 'x') || 'tail' END AS doc FROM n`)
	seq := e.page(id, "n=1").Seq
	find := func(q, rest string) string {
		t.Helper()
		f := decodeData[foundCell](t, e.api("GET", fmt.Sprintf("/api/v1/ws/%s/find?seq=%d&q=%s&%s", id, seq, q, rest), "", 200))
		if !f.Found {
			return "none"
		}
		return fmt.Sprintf("%d,%d %v", f.Row, f.Col, f.Wrapped)
	}
	for _, c := range []struct{ what, q, rest, want string }{
		{"from the top, any case", "nEEdle", "cols=0,1,2&row=0&col=0&dir=1", "4,1 false"},
		{"the cursor's own cell", "needle", "cols=0,1,2&row=4&col=1&dir=1", "4,1 false"},
		{"past it, far below the page", "needle", "cols=0,1,2&row=4&col=1&dir=1&next=1", "699,1 false"},
		{"round the end", "needle", "cols=0,1,2&row=699&col=1&dir=1&next=1", "4,1 true"},
		{"back, round the start", "needle", "cols=0,1,2&row=4&col=1&dir=-1&next=1", "699,1 true"},
		{"sorted the other way", "needle", "cols=0,1,2&row=0&col=0&dir=1&sort=0&desc=1", "200,1 false"},
		{"the tail of a long value", "tail", "cols=0,1,2&row=0&col=0&dir=1", "299,2 false"},
		{"columns as shown", "needle", "cols=2,1&row=0&col=0&dir=1", "4,1 false"},
		{"a hidden column", "needle", "cols=0,2&row=0&col=0&dir=1", "none"},
		{"nothing", "", "cols=0,1,2&row=0&col=0&dir=1", "none"},
		{"no columns", "needle", "row=0&col=0&dir=1", "none"},
	} {
		if got := find(c.q, c.rest); got != c.want {
			t.Errorf("%s: %s, want %s", c.what, got, c.want)
		}
	}
	e.api("GET", "/api/v1/ws/"+id+"/find?q=x&cols=0&seq="+strconv.Itoa(seq+1), "", 409)
	e.api("GET", "/api/v1/ws/"+id+"/find?q=x&cols=9&seq="+strconv.Itoa(seq), "", 400)
}
