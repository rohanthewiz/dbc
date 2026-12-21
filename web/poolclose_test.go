package web

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/rohanthewiz/dbc/config"
)

// N-098: a configured connection's pool is closed once the last query tab
// leaves it — by a switch, a Disconnect or closing the tab — as a derived
// "<conn>/<database>" one always was (TestLiveDerivedPoolClosedWhenLeft).
// Then the connections the sidebar marks (the tab's own, and the in-use
// bars of the others) are all that holds a connection on a server.
//
// The connections are SQLite files: an in-memory database, like the test
// env's demo-sqlite, is kept open whatever the UI asks (its contents live
// in the pool), so it could not show a close.

// connectTo moves query tab id onto name and waits for the connect's own
// "conn", reading past an earlier connect's catalog still on the stream.
// The pools the tab left are closed after that event (hub.go deliver), and
// their log lines follow it.
func connectTo(t *testing.T, e *testEnv, id string, s *stream, name string) {
	t.Helper()
	e.api("POST", "/api/v1/ws/"+id+"/connect", fmt.Sprintf(`{"name":%q}`, name), 200)
	for {
		ev, _ := s.await(t, "conn")
		c := decodeData[connEvent](t, testEnvelope{Data: ev.Data})
		if c.Failed {
			t.Fatalf("connect %s = %+v", name, c)
		}
		if c.Active == name {
			return
		}
	}
}

// awaitPool waits for name's pool to be open (or closed): a Disconnect's
// close and a closed tab's run on a goroutine of their own, and say
// nothing on any stream.
func awaitPool(t *testing.T, e *testEnv, name string, open bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for e.srv.mgr.IsOpen(name) != open {
		if time.Now().After(deadline) {
			t.Fatalf("%s's pool open = %v, want %v", name, !open, open)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestPoolClosedWhenTheLastTabLeaves(t *testing.T) {
	dir := t.TempDir()
	e := newTestEnv(t, func(cfg *config.Config, _ *Options) {
		for _, n := range []string{"f1", "f2"} {
			cfg.Connections = append(cfg.Connections, config.Connection{
				Name: n, Driver: "sqlite", DSN: filepath.Join(dir, n+".db")})
		}
	})
	mgr := e.srv.mgr
	a, sa := e.open()
	b, sb := e.open() // another window: the count spans them

	connectTo(t, e, a, sa, "f1")
	connectTo(t, e, b, sb, "f1")
	if !mgr.IsOpen("f1") {
		t.Fatal("f1 not open with two tabs on it")
	}

	// a leaves while b is still on f1: kept. The close is the only thing
	// that logs "closed the connection", and only for a pool that was
	// open, so b's line below also proves a left it alone.
	connectTo(t, e, a, sa, "f2")
	connectTo(t, e, b, sb, "f2") // the last tab off f1: closed
	sb.awaitLog(t, "closed the connection to f1: no tab is on it")
	if mgr.IsOpen("f1") {
		t.Fatal("f1's pool still open after the last tab switched away")
	}

	// back on it is a fresh dial, and works
	connectTo(t, e, b, sb, "f1")
	if !mgr.IsOpen("f1") {
		t.Fatal("f1 not open again after switching back")
	}
	res := decodeData[runEvent](t, testEnvelope{Data: runAndAwait(t, e, b, sb, "SELECT 1")})
	if !res.OK {
		t.Fatalf("a run after the fresh dial: %+v", res)
	}

	// a Disconnect closes it, as it always did
	e.api("POST", "/api/v1/ws/"+b+"/disconnect", "", 200)
	awaitPool(t, e, "f1", false)

	// closing the last tab on a connection closes it too
	e.api("DELETE", "/api/v1/ws/"+a, "", 200)
	awaitPool(t, e, "f2", false)
}

// runAndAwait runs stmt in tab id and returns its "run" event's data.
func runAndAwait(t *testing.T, e *testEnv, id string, s *stream, stmt string) []byte {
	t.Helper()
	e.api("POST", "/api/v1/ws/"+id+"/run", runBody(stmt, 0, false), 200)
	ev, _ := s.await(t, "run")
	return ev.Data
}
