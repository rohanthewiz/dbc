package web

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/learn"
)

// The Learn SQL API, end to end over HTTP on a test server: its course
// database is in memory (Options.LearnDB ""), its progress in a memory store.

func TestLearnOutlineAndLesson(t *testing.T) {
	e := newTestEnv(t)
	out := decodeData[learnOutline](t, e.api("GET", "/api/v1/learn", "", 200))
	if out.Conn != learn.ConnName || out.Started || out.Total == 0 || out.Done != 0 || len(out.Chapters) == 0 {
		t.Fatalf("outline: %+v", out)
	}
	first := out.Chapters[0].Lessons[0]
	if first.ID != "welcome" || first.Number != "1.1" || len(first.Exercises) == 0 {
		t.Fatalf("first lesson: %+v", first)
	}
	l := decodeData[learnLessonView](t, e.api("GET", "/api/v1/learn/lessons/select", "", 200))
	if l.Number != "1.2" || l.Prev != "welcome" || l.Next != "expressions" || !strings.Contains(l.HTML, `<pre class="lcode" data-lang="sql">`) {
		t.Fatalf("lesson: %+v", l)
	}
	if len(l.Exercises) == 0 || !strings.HasPrefix(l.Exercises[0].Editor, "-- Exercise 1.2.1") || l.Exercises[0].HTML == "" {
		t.Fatalf("lesson exercises: %+v", l.Exercises)
	}
	e.api("GET", "/api/v1/learn/lessons/nope", "", 404)
}

func TestLearnStartRegistersConn(t *testing.T) {
	e := newTestEnv(t)
	r := decodeData[map[string]any](t, e.api("POST", "/api/v1/learn/start", "", 200))
	if r["conn"] != learn.ConnName || r["added"] != true {
		t.Fatalf("start: %v", r)
	}
	conns := decodeData[struct {
		Conns []connInfo `json:"conns"`
	}](t, e.api("GET", "/api/v1/conns", "", 200))
	if !slices.ContainsFunc(conns.Conns, func(c connInfo) bool { return c.Name == learn.ConnName && !c.Saved }) {
		t.Fatalf("learn-sql is not listed (or listed as the browser's own): %+v", conns.Conns)
	}
	// again: nothing new, and the shop is there, seeded once
	if r = decodeData[map[string]any](t, e.api("POST", "/api/v1/learn/start", "", 200)); r["added"] != false {
		t.Fatalf("a second start: %v", r)
	}
	if n := learnCount(t, e, "SELECT count(*) FROM products"); n != 20 {
		t.Fatalf("products after start: %d", n)
	}
	if out := decodeData[learnOutline](t, e.api("GET", "/api/v1/learn", "", 200)); !out.Started {
		t.Fatalf("outline after start: %+v", out)
	}
}

// A connection of the user's that is already called learn-sql is theirs:
// the course says so rather than take it over.
func TestLearnStartRefusesATakenName(t *testing.T) {
	e := newTestEnv(t, func(c *config.Config, _ *Options) {
		c.Connections = append(c.Connections, config.Connection{Name: learn.ConnName, Driver: "sqlite",
			DSN: "file:mine?mode=memory&cache=shared"})
	})
	env := e.api("POST", "/api/v1/learn/start", "", 409)
	if !strings.Contains(env.Error, "rename yours") {
		t.Fatalf("start over a taken name: %q", env.Error)
	}
}

// learnCount runs a count on the course's database.
func learnCount(t *testing.T, e *testEnv, q string) int {
	t.Helper()
	dbh, err := e.srv.mgr.DB(learn.ConnName)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err = dbh.QueryRowContext(context.Background(), q).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

func TestLearnCheckRecordsProgress(t *testing.T) {
	e := newTestEnv(t)
	check := func(sql string) learnCheckRes {
		b, _ := json.Marshal(learnCheckReq{Exercise: "select.1", SQL: sql})
		return decodeData[learnCheckRes](t, e.api("POST", "/api/v1/learn/check", string(b), 200))
	}
	v := check("SELECT name FROM products")
	if v.Pass || v.Passed || v.Done != 0 || !strings.Contains(v.Title, "column") || v.Want == nil {
		t.Fatalf("a wrong answer: %+v", v)
	}
	v = check("-- Exercise 1.2.1\nSELECT name, price FROM products;")
	if !v.Pass || !v.Passed || v.Done != 1 || v.Title != "Correct!" {
		t.Fatalf("a right answer: %+v", v)
	}
	// experimenting after a pass keeps the ✓, and the attempt follows
	v = check("SELECT 1")
	if v.Pass || !v.Passed || v.Done != 1 {
		t.Fatalf("a wrong answer after a pass: %+v", v)
	}
	l := decodeData[learnLessonView](t, e.api("GET", "/api/v1/learn/lessons/select", "", 200))
	if !l.Exercises[0].Passed || l.Exercises[0].Attempt != "SELECT 1" {
		t.Fatalf("the lesson after checks: %+v", l.Exercises[0])
	}
	out := decodeData[learnOutline](t, e.api("GET", "/api/v1/learn", "", 200))
	if out.Done != 1 {
		t.Fatalf("outline done = %d", out.Done)
	}
	// a SQL error is a verdict, not a failed request
	v = check("SELEC name")
	if v.Pass || v.Error == "" {
		t.Fatalf("a SQL error: %+v", v)
	}
	e.api("POST", "/api/v1/learn/check", `{"exercise":"nope.1","sql":"SELECT 1"}`, 404)

	// forget clears it all
	f := decodeData[map[string]int](t, e.api("POST", "/api/v1/learn/forget", "", 200))
	if f["done"] != 0 || f["total"] != out.Total {
		t.Fatalf("forget: %v", f)
	}
}

func TestLearnAttemptExpectedSolution(t *testing.T) {
	e := newTestEnv(t)
	e.api("PUT", "/api/v1/learn/attempt/select.2", `{"sql":"SELECT last_name"}`, 200)
	l := decodeData[learnLessonView](t, e.api("GET", "/api/v1/learn/lessons/select", "", 200))
	if l.Exercises[1].Attempt != "SELECT last_name" || l.Exercises[1].Passed {
		t.Fatalf("attempt kept: %+v", l.Exercises[1])
	}
	x := decodeData[learn.Expected](t, e.api("GET", "/api/v1/learn/expected/select.1", "", 200))
	if len(x.Results) != 1 || x.Results[0].Table.Total != 20 || !slices.Equal(x.Results[0].Table.Columns, []string{"name", "price"}) {
		t.Fatalf("expected: %+v", x)
	}
	sol := decodeData[map[string]string](t, e.api("GET", "/api/v1/learn/solution/select.1", "", 200))
	if sol["sql"] != "SELECT name, price FROM products" {
		t.Fatalf("solution: %v", sol)
	}
}

// On the file database dbc web uses, a reset waits briefly for a lock
// another session holds, then is refused with the cure.
func TestLearnReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "learn-sql.db")
	e := newTestEnv(t, func(_ *config.Config, o *Options) { o.LearnDB = path })
	e.api("POST", "/api/v1/learn/reset", "", 400) // not started
	e.api("POST", "/api/v1/learn/start", "", 200)
	dbh, err := e.srv.mgr.DB(learn.ConnName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = dbh.Exec("DROP TABLE reviews"); err != nil {
		t.Fatal(err)
	}
	// a tab with a write transaction open on learn-sql: the reset is
	// refused, naming the cure, and changes nothing
	id, s := e.open()
	e.api("POST", "/api/v1/ws/"+id+"/connect", `{"name":"`+learn.ConnName+`"}`, 200)
	s.awaitCatalog(t)
	e.api("POST", "/api/v1/ws/"+id+"/run", runBody("BEGIN; INSERT INTO categories (id, name) VALUES (9, 'Gifts')", 0, true), 200)
	s.await(t, "run")
	if env := e.api("POST", "/api/v1/learn/reset", "", 409); !strings.Contains(env.Error, "ROLLBACK") {
		t.Fatalf("reset under a transaction: %q", env.Error)
	}
	e.api("POST", "/api/v1/ws/"+id+"/run", runBody("ROLLBACK", 0, false), 200)
	s.await(t, "run")
	e.api("POST", "/api/v1/learn/reset", "", 200)
	if n := learnCount(t, e, "SELECT count(*) FROM reviews"); n != 22 {
		t.Fatalf("reviews after reset: %d", n)
	}
}

// A course database left by an earlier session is registered at boot, so a
// saved Learn SQL tab reconnects; a missing one is not, and the list is as
// the user's config has it.
func TestLearnConnAtBoot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "learn-sql.db")
	e := newTestEnv(t, func(_ *config.Config, o *Options) { o.LearnDB = path })
	if _, ok := e.srv.cfg.ConnByName(learn.ConnName); ok {
		t.Fatal("learn-sql registered with no database file")
	}
	e.api("POST", "/api/v1/learn/start", "", 200) // makes and seeds the file
	e2 := newTestEnv(t, func(_ *config.Config, o *Options) { o.LearnDB = path })
	c, ok := e2.srv.cfg.ConnByName(learn.ConnName)
	if !ok || c.DSN != learn.DSN(path) {
		t.Fatalf("learn-sql at the next boot: %+v %v", c, ok)
	}
	if out := decodeData[learnOutline](t, e2.api("GET", "/api/v1/learn", "", 200)); !out.Started {
		t.Fatal("the outline says not started")
	}
}

// The file store keeps the sticky pass the memory store does.
func TestLearnStore(t *testing.T) {
	file, err := OpenStore(filepath.Join(t.TempDir(), "web.bytdb"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	mem, _ := OpenStore("")
	for name, st := range map[string]*Store{"file": file, "memory": mem} {
		if r, err := st.SaveLearn("a.1", "x", false); err != nil || r.Passed {
			t.Fatalf("%s: %+v %v", name, r, err)
		}
		if r, err := st.SaveLearn("a.1", "y", true); err != nil || !r.Passed || r.SQL != "y" {
			t.Fatalf("%s: %+v %v", name, r, err)
		}
		if r, err := st.SaveLearn("a.1", "z", false); err != nil || !r.Passed || r.SQL != "z" {
			t.Fatalf("%s: the pass did not stick: %+v %v", name, r, err)
		}
		p, err := st.LearnProgress()
		if err != nil || len(p) != 1 || !p["a.1"].Passed {
			t.Fatalf("%s: progress %+v %v", name, p, err)
		}
		if err = st.ForgetLearn(); err != nil {
			t.Fatal(err)
		}
		if p, _ = st.LearnProgress(); len(p) != 0 {
			t.Fatalf("%s: after forget %+v", name, p)
		}
	}
}

// An in-memory shop refuses a reset while a tab's session on it may hold a
// transaction, rather than block on the lock (learn.Reset).
func TestLearnResetInMemory(t *testing.T) {
	e := newTestEnv(t)
	e.api("POST", "/api/v1/learn/start", "", 200)
	e.api("POST", "/api/v1/learn/reset", "", 200) // nothing holds it
	id, s := e.open()
	e.api("POST", "/api/v1/ws/"+id+"/connect", `{"name":"`+learn.ConnName+`"}`, 200)
	s.awaitCatalog(t)
	e.api("POST", "/api/v1/ws/"+id+"/run", runBody("BEGIN", 0, false), 200)
	s.await(t, "run")
	if env := e.api("POST", "/api/v1/learn/reset", "", 409); !strings.Contains(env.Error, "commit it or roll it back") {
		t.Fatalf("reset under a transaction: %q", env.Error)
	}
}
