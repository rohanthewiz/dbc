package web

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rohanthewiz/dbc/config"
)

const manyRows = "WITH RECURSIVE n(v) AS (SELECT 1 UNION ALL SELECT v + 1 FROM n WHERE v < 60000) SELECT v, 'row ' || v AS word, v * 2 AS twice FROM n"

// The rest of a cut result: what the page is offered, a fetch into the same
// tab with every row of it shown, and an export of every row, downloaded once.
func TestRestOfACutResult(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp) // so that what the export leaves can be seen
	e := newTestEnv(t, func(c *config.Config, _ *Options) { c.MaxRows, c.MaxDisplayRows = 100, 50 })
	id, s := e.connected()
	e.runAndWait(id, s, manyRows)
	pg := e.page(id, "n=1")
	if !pg.Truncated || pg.Total != 50 || len(pg.Rest) != 3 || pg.Rest[0].Label != "Fetch 10,000 rows" || pg.Rest[2].Why != "" {
		t.Fatalf("the cut result: total %d, rest %+v", pg.Total, pg.Rest)
	}
	tabID := func() int {
		return decodeData[resultTabsState](t, e.api("GET", "/api/v1/ws/"+id, "", 200)).ResultTab
	}
	rt := tabID()
	post := func(body map[string]any, status int) testEnvelope {
		t.Helper()
		body["id"] = rt
		b, _ := json.Marshal(body)
		return e.api("POST", "/api/v1/ws/"+id+"/rest", string(b), status)
	}
	ended := func() runEvent {
		t.Helper()
		ev, _ := s.await(t, "run")
		return decodeData[runEvent](t, testEnvelope{Data: ev.Data})
	}

	post(map[string]any{"act": "fetch-more"}, 200)
	ended()
	if pg = e.page(id, "from=9999&n=5"); pg.Rows != 10_000 || pg.Total != 10_000 || len(pg.Cells) != 1 || pg.RerunOf == 0 || tabID() != rt {
		t.Fatalf("after fetching more: rows %d, shown %d, %d past 9,999, rerun of %d", pg.Rows, pg.Total, len(pg.Cells), pg.RerunOf)
	}
	if pg.Rest[0].Label != "Fetch 100,000 rows" {
		t.Errorf("the next step is %q", pg.Rest[0].Label)
	}

	// every row, without the middle column
	post(map[string]any{"act": "export-all", "format": "csv", "cols": []int{0, 2}}, 200)
	ev := ended()
	d := ev.Download
	if !ev.OK || ev.HasResult || d == nil || !strings.HasPrefix(d.Name, "demo-sqlite-") || !strings.HasSuffix(d.Name, ".csv") ||
		!strings.HasPrefix(ev.Status, "exported 60000 rows as csv to "+d.Name) {
		t.Fatalf("the export's end: %+v, download %+v", ev, d)
	}
	if strings.Contains(ev.Status, tmp) {
		t.Errorf("the page is told of the server's temp directory: %q", ev.Status)
	}
	res := e.req("GET", "/api/v1/download/"+d.Token, "", nil)
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	lines := strings.Split(string(body), "\n")
	if err != nil || res.StatusCode != 200 || int64(len(body)) != d.Size || len(lines) != 60_002 ||
		lines[0] != "v,twice" || lines[60_000] != "60000,120000" {
		t.Fatalf("download: %d, %d of %d bytes, %d lines, %v", res.StatusCode, len(body), d.Size, len(lines), err)
	}
	if got := res.Header.Get("Content-Disposition"); got != `attachment; filename="`+d.Name+`"` {
		t.Errorf("Content-Disposition %q", got)
	}
	e.api("GET", "/api/v1/download/"+d.Token, "", 404) // once
	left := func(when string) { t.Helper(); waitGone(t, when, filepath.Join(tmp, "dbc-export-*")) }
	left("after the download")

	// what is refused leaves nothing, and the tab as it was
	post(map[string]any{"act": "export-all", "format": "html"}, 400)
	post(map[string]any{"act": "export-all", "format": "nope"}, 400)
	post(map[string]any{"act": "everything"}, 400)
	left("after the refusals")

	post(map[string]any{"act": "fetch-all"}, 200)
	ended()
	if pg = e.page(id, "n=1"); pg.Truncated || pg.Total != 60_000 || len(pg.Rest) != 0 {
		t.Errorf("after fetching all: truncated %v, %d shown, rest %+v", pg.Truncated, pg.Total, pg.Rest)
	}
	post(map[string]any{"act": "fetch-all"}, 400)
}

// waitGone fails the test when a file matching pattern is still there after a
// few seconds. It waits, since the server removes a download only after its last
// byte has gone out, by when the client has all of it and may be looking.
func waitGone(t *testing.T, when, pattern string) {
	t.Helper()
	var left []string
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if left, _ = filepath.Glob(pattern); len(left) == 0 {
			return
		}
	}
	t.Errorf("%s: left behind %v", when, left)
}

// An export that is stopped, or never fetched, leaves no file on the server.
func TestExportRestLeavesNothing(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	e := newTestEnv(t, func(c *config.Config, _ *Options) { c.MaxRows = 10 })
	id, s := e.connected()
	rt := func() int {
		return decodeData[resultTabsState](t, e.api("GET", "/api/v1/ws/"+id, "", 200)).ResultTab
	}
	start := func() {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"id": rt(), "act": "export-all", "format": "json"})
		e.api("POST", "/api/v1/ws/"+id+"/rest", string(b), 200)
	}
	dirs := func() int {
		d, _ := os.ReadDir(tmp)
		n := 0
		for _, f := range d {
			if strings.HasPrefix(f.Name(), "dbc-export-") {
				n++
			}
		}
		return n
	}

	e.runAndWait(id, s, strings.Replace(manyRows, "60000", "2000000000", 1))
	start()
	e.api("POST", "/api/v1/ws/"+id+"/cancel", "", 200)
	ev, _ := s.await(t, "run")
	if r := decodeData[runEvent](t, testEnvelope{Data: ev.Data}); !r.Stopped || r.Download != nil {
		t.Fatalf("a stopped export: %+v", r)
	}
	if n := dirs(); n != 0 {
		t.Errorf("a stopped export left %d directories", n)
	}

	e.runAndWait(id, s, manyRows)
	start()
	s.await(t, "run")
	if n := dirs(); n != 1 {
		t.Fatalf("%d files wait for the page", n)
	}
	e.srv.Shutdown()
	if n := dirs(); n != 0 {
		t.Errorf("after Shutdown %d are left", n)
	}
}
