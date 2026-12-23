package web

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/rohanthewiz/dbc/userdata"
)

// The listing says how each ended, and a star and a run again name their
// entry by its time and connection (N-372).
func TestHistoryStarAndAgain(t *testing.T) {
	e := newTestEnv(t)
	id, s := e.connected()
	e.runAndWait(id, s, "SELECT name FROM cats WHERE id < 3")
	get := func(q string) tabHistory {
		t.Helper()
		return decodeData[tabHistory](t, e.api("GET", "/api/v1/ws/"+id+"/history?scope=db"+q, "", 200))
	}
	h := get("")
	if len(h.Entries) != 1 || h.Total != 1 || !strings.HasPrefix(h.Entries[0].Ended, "✓ 2 rows in ") || h.Entries[0].Level != "ok" {
		t.Fatalf("the listing: %+v", h)
	}
	body := func(id userdata.EntryID, more string) string {
		b, _ := json.Marshal(id)
		return strings.TrimSuffix(string(b), "}") + more + "}"
	}
	it := h.Entries[0].ID()
	e.api("POST", "/api/v1/history/star", body(it, `,"on":true`), 200)
	if h = get("&starred=1"); len(h.Entries) != 1 || !h.Entries[0].Star {
		t.Errorf("starred: %+v", h)
	}
	e.api("POST", "/api/v1/history/star", body(it, `,"on":false`), 200)
	if h = get("&starred=1"); len(h.Entries) != 0 {
		t.Errorf("unstarred: %+v", h)
	}
	e.api("POST", "/api/v1/history/star", body(userdata.EntryID{Conn: "x"}, `,"on":true`), 404)

	path := "/api/v1/ws/" + id
	e.api("POST", path+"/again", body(it, ""), 200)
	s.await(t, "run")
	if st := decodeData[wsState](t, e.api("GET", path, "", 200)); len(st.ResultTabs) != 2 {
		t.Errorf("%d result tabs", len(st.ResultTabs))
	}
	// what it asks, and what it refuses
	del, err := e.srv.opt.History.Record(userdata.Entry{At: time.Now(), Conn: it.Conn, DB: get("").Entries[0].DB, SQL: "DELETE FROM cats"})
	if err != nil {
		t.Fatal(err)
	}
	if env := e.api("POST", path+"/again", body(del, ""), 409); env.Ask == nil {
		t.Errorf("a delete of every row: %+v", env)
	}
	other, _ := e.srv.opt.History.Record(userdata.Entry{At: time.Now(), Conn: "prod", DB: "h_1/prod", SQL: "SELECT 1"})
	if env := e.api("POST", path+"/again", body(other, ""), 400); !strings.Contains(env.Error, "it ran on prod") {
		t.Errorf("another database's: %+v", env)
	}
}

// The page gets the newest, and is told how many there are.
func TestHistoryTotal(t *testing.T) {
	e := newTestEnv(t)
	id, _ := e.connected()
	at := time.Now()
	for i := range historyMax + 7 {
		if _, err := e.srv.opt.History.Record(userdata.Entry{At: at.Add(time.Duration(i) * time.Second), Conn: "x", SQL: "SELECT " + itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}
	h := decodeData[tabHistory](t, e.api("GET", "/api/v1/ws/"+id+"/history?scope=all", "", 200))
	if len(h.Entries) != historyMax || h.Total != historyMax+7 {
		t.Errorf("%d of %d", len(h.Entries), h.Total)
	}
}
