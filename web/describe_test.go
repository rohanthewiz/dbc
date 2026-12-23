package web

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/workspace"
)

// The first page of a result has the types, describe the keys, and follow
// opens the row a foreign key points to, by the row's place in the view.
func TestDescribeAndFollow(t *testing.T) {
	e := newTestEnv(t)
	id, s := e.connected()
	e.runAndWait(id, s, "CREATE TABLE owners (id INTEGER PRIMARY KEY, nick TEXT)")
	e.runAndWait(id, s, "CREATE TABLE pets (id INTEGER PRIMARY KEY, owner_id INTEGER REFERENCES owners (id))")
	e.runAndWait(id, s, "INSERT INTO owners VALUES (7, 'O''Hara'), (8, 'Bo')")
	e.runAndWait(id, s, "INSERT INTO pets VALUES (1, 7), (2, 8), (3, NULL)")
	e.runAndWait(id, s, "SELECT * FROM pets")

	pg := e.page(id, "n=2")
	if len(pg.Info) != 2 || pg.Info[1].Type != "integer" || !pg.InfoLater {
		t.Errorf("before the schema is read: %+v, later %v", pg.Info, pg.InfoLater)
	}
	if pg = e.page(id, "from=1&n=2"); pg.Info != nil {
		t.Errorf("a later page has it too: %+v", pg.Info)
	}
	type answer struct {
		Info  []workspace.ColInfo
		Later bool
	}
	describe := func(seq int) answer {
		t.Helper()
		return decodeData[answer](t, e.api("GET", "/api/v1/ws/"+id+"/describe?seq="+itoa(seq), "", 200))
	}
	if d := describe(pg.Seq); d.Later || len(d.Info) != 2 || !d.Info[0].Key || d.Info[1].To != "owners" || d.Info[1].Ref != "owners.id" {
		t.Errorf("described: %+v", d)
	}
	if d := describe(pg.Seq + 1); d.Info != nil {
		t.Errorf("a result that is not on screen: %+v", d)
	}
	if pg = e.page(id, "n=2"); pg.InfoLater || !pg.Info[0].Key {
		t.Errorf("after it: %+v, later %v", pg.Info, pg.InfoLater)
	}

	follow := func(seq int, view string, row, status int) string {
		t.Helper()
		env := e.api("POST", "/api/v1/ws/"+id+"/follow", fmt.Sprintf(`{"seq":%d,%s,"row":%d,"col":1}`, seq, view, row), status)
		return env.Error
	}
	seq := pg.Seq
	if msg := follow(seq, `"sort":0,"desc":true`, 0, 400); !strings.Contains(msg, "owner_id is NULL here") {
		t.Errorf("of a NULL: %s", msg)
	}
	follow(seq, `"sort":-1`, 3, 409)
	follow(seq+1, `"sort":-1`, 0, 409)
	follow(seq, `"sort":0,"desc":true`, 1, 200) // pets 2, sorted
	s.await(t, "run")
	if pg = e.page(id, "n=2"); pg.Total != 1 || *pg.Cells[0][1] != "Bo" {
		t.Errorf("followed to %+v", pg)
	}
}
