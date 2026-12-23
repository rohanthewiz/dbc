package web

import (
	"testing"

	"github.com/rohanthewiz/dbc/workspace"
)

// A table opened in the sidebar has its columns in the answer, and in the tab's
// state from then on, which is what a reload draws.
func TestOpenCols(t *testing.T) {
	e := newTestEnv(t)
	id, _ := e.connected()
	path := "/api/v1/ws/" + id + "/opencols"
	ask := func(method, body string) map[string]workspace.TableCols {
		t.Helper()
		for { // a slow read is asked for again, as the page does
			out := decodeData[openColsOut](t, e.api(method, path, body, 200))
			if !out.Later {
				return out.Open
			}
			method, body = "GET", ""
		}
	}
	cats := ask("POST", `{"name":"cats","open":true}`)["cats"]
	if len(cats.Cols) < 3 || cats.Cols[0].Name != "id" || cats.Cols[0].Beside != "PK integer" || cats.Cols[0].Insert != "id" {
		t.Fatalf("cats: %+v", cats)
	}
	st := decodeData[wsState](t, e.api("GET", "/api/v1/ws/"+id, "", 200))
	if len(st.Open["cats"].Cols) != len(cats.Cols) || st.OpenLater {
		t.Errorf("the state: %+v, later %v", st.Open, st.OpenLater)
	}
	ask("POST", `{"name":"nothing","open":true}`)
	if open := ask("GET", ""); len(open) != 1 {
		t.Errorf("a table not listed: %+v", open)
	}
	if open := ask("POST", `{"name":"cats","open":false}`); len(open) != 0 {
		t.Errorf("folded: %+v", open)
	}
}
