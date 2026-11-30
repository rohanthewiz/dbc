package web

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/rohanthewiz/rweb"
	"github.com/rohanthewiz/serr"

	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/learn"
)

// Learn SQL: the course (package learn) served to the page's ✎ Learn pane
// (static/js/learn.js).
//
//	GET  /api/v1/learn                 outline: chapters → lessons → exercises, with progress
//	GET  /api/v1/learn/lessons/:id     a lesson: its HTML, its exercises (prompt HTML, editor text, last attempt)
//	POST /api/v1/learn/start           make sure the learn-sql connection is there (and seeded)
//	POST /api/v1/learn/check           grade {exercise, sql}; the attempt is kept, a pass recorded
//	GET  /api/v1/learn/expected/:ex    the result an exercise wants
//	GET  /api/v1/learn/solution/:ex    an exercise's solution
//	PUT  /api/v1/learn/attempt/:ex     keep {sql} as the exercise's attempt (moving to another exercise)
//	POST /api/v1/learn/reset           put the shop back as the course found it
//	POST /api/v1/learn/forget          clear the progress
//
// WHERE THE LEARNER'S SQL RUNS. Two places, on purpose:
//
//	▶ Run / ▶ Try ──► the Learn SQL query tab's workspace ──► learn-sql (the live shop)
//	✓ Check ───────► learn.Check ──► two throwaway in-memory shops (never learn-sql)
//
// Running is dbc's ordinary run, in an ordinary query tab: the grid,
// result tabs, history, Explain and the assistant all work as on any
// connection. Checking never touches learn-sql, so what a learner did to it
// while experimenting (a table dropped three lessons ago) can't fail a
// right answer, and a check can't change what they are looking at.
//
// THE CONNECTION. learn-sql is a SQLite file in the OS cache directory
// (Options.LearnDB; learn.DBPath), registered in the config in memory only —
// never written to connections.toml, so it is not the user's to edit or
// remove, and the TUI does not list it. It is added the first time the
// pane opens (start), and at every later boot once its file exists, so a
// saved Learn SQL tab reconnects after a restart.

// learnSeq numbers the in-memory course databases of servers with no
// Options.LearnDB (tests): each server gets its own.
var learnSeq atomic.Int64

// learnConn is the course's connection as this server registers it.
func (s *Server) learnConn() config.Connection {
	dsn := s.learnDSN
	return config.Connection{Name: learn.ConnName, Driver: learn.Driver, DSN: dsn,
		// a scratch database of made-up rows: the assistant may see them,
		// which is what a learner asking "why is this wrong?" needs
		AIRows: true}
}

// initLearn settles the course database's DSN and, when its file is there
// from an earlier session, registers the connection (see above). A file
// that can't be stat'ed is left for start to report.
func (s *Server) initLearn() {
	if s.opt.LearnDB == "" {
		s.learnDSN = fmt.Sprintf("file:dbclearn%d?mode=memory&cache=shared", learnSeq.Add(1))
		return
	}
	s.learnDSN = learn.DSN(s.opt.LearnDB)
	if fi, err := os.Stat(s.opt.LearnDB); err == nil && fi.Size() > 0 {
		if _, taken := s.cfg.ConnByName(learn.ConnName); !taken {
			_ = s.cfg.AddConn(s.learnConn()) // only fails on a name clash, just ruled out
		}
	}
}

// startLearn makes sure learn-sql is a connection, and that its database
// holds the shop: a new database (or one the learner emptied of tables) is
// seeded; one they have worked in keeps what they did. It reports whether
// the connection was added now, so the caller tells the pages.
func (s *Server) startLearn() (added bool, err error) {
	s.learnMu.Lock()
	defer s.learnMu.Unlock()
	want := s.learnConn()
	if have, ok := s.cfg.ConnByName(learn.ConnName); ok {
		if have.DSN != want.DSN || have.Driver != want.Driver {
			return false, conflict("a connection named %s is already configured, and the course needs that name for its own database — rename yours to use the course", learn.ConnName)
		}
	} else {
		if err = s.cfg.AddConn(want); err != nil {
			return false, serr.Wrap(err, "op", "add the course's connection")
		}
		added = true
	}
	dbh, err := s.mgr.DB(learn.ConnName)
	if err != nil {
		return added, serr.Wrap(err, "op", "open the course's database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var n int
	if err = dbh.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_schema WHERE type = 'table'`).Scan(&n); err != nil {
		return added, serr.Wrap(err, "op", "read the course's database")
	}
	if n == 0 {
		if err = learn.Seed(ctx, dbh); err != nil {
			return added, err
		}
	}
	return added, nil
}

// learnStarted is whether learn-sql is this server's course connection.
func (s *Server) learnStarted() bool {
	have, ok := s.cfg.ConnByName(learn.ConnName)
	return ok && have.DSN == s.learnDSN
}

// course is the embedded course; an error is a broken build (the learn
// package's tests load it).
func course() (*learn.Course, error) {
	c, err := learn.Load()
	if err != nil {
		return nil, serr.Wrap(err, "op", "load the course")
	}
	return c, nil
}

// The outline, as the pane draws its table of contents.
type learnOutline struct {
	Conn     string         `json:"conn"`
	Started  bool           `json:"started"` // learn-sql is registered
	Chapters []learnChapter `json:"chapters"`
	Done     int            `json:"done"`  // exercises passed
	Total    int            `json:"total"` // exercises in the course
}

type learnChapter struct {
	N       int              `json:"n"`
	Title   string           `json:"title"`
	Lessons []learnLessonRef `json:"lessons"`
}

type learnLessonRef struct {
	ID        string       `json:"id"`
	Number    string       `json:"number"`
	Title     string       `json:"title"`
	Summary   string       `json:"summary"`
	Exercises []learnExRef `json:"exercises"`
}

type learnExRef struct {
	ID     string `json:"id"`
	Passed bool   `json:"passed"`
	Tried  bool   `json:"tried"` // an attempt is kept
}

// handleLearn is GET /api/v1/learn.
func (s *Server) handleLearn(ctx rweb.Context) error {
	c, err := course()
	if err != nil {
		return fail(ctx, err)
	}
	prog, err := s.store.LearnProgress()
	if err != nil {
		return fail(ctx, err)
	}
	out := learnOutline{Conn: learn.ConnName, Started: s.learnStarted(), Chapters: []learnChapter{}}
	for _, ch := range c.Chapters {
		oc := learnChapter{N: ch.N, Title: ch.Title}
		for _, l := range ch.Lessons {
			ol := learnLessonRef{ID: l.ID, Number: l.Number(), Title: l.Title, Summary: l.Summary, Exercises: []learnExRef{}}
			for _, e := range l.Exercises {
				p := prog[e.ID]
				ol.Exercises = append(ol.Exercises, learnExRef{ID: e.ID, Passed: p.Passed, Tried: p.SQL != ""})
				out.Total++
				if p.Passed {
					out.Done++
				}
			}
			oc.Lessons = append(oc.Lessons, ol)
		}
		out.Chapters = append(out.Chapters, oc)
	}
	return ok(ctx, out)
}

// A lesson, as the pane shows it.
type learnLessonView struct {
	ID        string        `json:"id"`
	Number    string        `json:"number"`
	Title     string        `json:"title"`
	Chapter   string        `json:"chapter"`
	HTML      string        `json:"html"` // the body, rendered (learn.RenderMarkdown: escaped)
	Prev      string        `json:"prev"` // the lessons either side, "" at the ends
	Next      string        `json:"next"`
	Exercises []learnExView `json:"exercises"`
}

type learnExView struct {
	ID      string   `json:"id"`
	Number  string   `json:"number"`
	HTML    string   `json:"html"`    // the prompt, rendered
	Editor  string   `json:"editor"`  // what ✎ Open puts in the editor with no attempt kept
	Attempt string   `json:"attempt"` // the attempt kept, "" for none
	Passed  bool     `json:"passed"`
	Hints   []string `json:"hints"` // plain text; the pane reveals them one at a time
	Change  bool     `json:"change"`
	Ordered bool     `json:"ordered"`
	Names   bool     `json:"names"`
	Require []string `json:"require"`
	Forbid  []string `json:"forbid"`
}

// handleLearnLesson is GET /api/v1/learn/lessons/:id.
func (s *Server) handleLearnLesson(ctx rweb.Context) error {
	c, err := course()
	if err != nil {
		return fail(ctx, err)
	}
	id := ctx.Request().PathParam("id")
	l, found := c.Lesson(id)
	if !found {
		return fail(ctx, notFound("no lesson %q", id))
	}
	prog, err := s.store.LearnProgress()
	if err != nil {
		return fail(ctx, err)
	}
	v := learnLessonView{ID: l.ID, Number: l.Number(), Title: l.Title, Chapter: l.Chapter.Title,
		HTML: learn.RenderMarkdown(l.Body), Exercises: []learnExView{}}
	all := c.Lessons()
	for i, x := range all {
		if x != l {
			continue
		}
		if i > 0 {
			v.Prev = all[i-1].ID
		}
		if i+1 < len(all) {
			v.Next = all[i+1].ID
		}
	}
	for _, e := range l.Exercises {
		p := prog[e.ID]
		v.Exercises = append(v.Exercises, learnExView{ID: e.ID, Number: e.Number(),
			HTML: learn.RenderMarkdown(e.Prompt), Editor: e.EditorText(), Attempt: p.SQL, Passed: p.Passed,
			Hints: nonNil(e.Hints), Change: e.IsChange(), Ordered: e.Ordered, Names: e.Names,
			Require: nonNil(e.Require), Forbid: nonNil(e.Forbid)})
	}
	return ok(ctx, v)
}

// handleLearnStart is POST /api/v1/learn/start: the pane opening.
func (s *Server) handleLearnStart(ctx rweb.Context) error {
	added, err := s.startLearn()
	if err != nil {
		return fail(ctx, err)
	}
	if added {
		// every window's sidebar lists it now, as for a connection added
		// in the browser
		s.hub.broadcast("conns", s.connList())
	}
	return ok(ctx, map[string]any{"conn": learn.ConnName, "added": added})
}

// exercise is the :ex path parameter's exercise, or a 404.
func exerciseOf(id string) (*learn.Exercise, error) {
	c, err := course()
	if err != nil {
		return nil, err
	}
	e, found := c.Exercise(id)
	if !found {
		return nil, notFound("no exercise %q", id)
	}
	return e, nil
}

// learnCheckReq is a check: the exercise, and the editor's text.
type learnCheckReq struct {
	Exercise string `json:"exercise"`
	SQL      string `json:"sql"`
}

// learnCheckRes is the verdict, with the progress it left.
type learnCheckRes struct {
	learn.Verdict
	Passed bool `json:"passed"` // the exercise has been passed (now or before)
	Done   int  `json:"done"`
	Total  int  `json:"total"`
}

// handleLearnCheck is POST /api/v1/learn/check.
func (s *Server) handleLearnCheck(ctx rweb.Context) error {
	var req learnCheckReq
	if err := decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	e, err := exerciseOf(req.Exercise)
	if err != nil {
		return fail(ctx, err)
	}
	cctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	v, err := learn.Check(cctx, e, req.SQL)
	if err != nil {
		return fail(ctx, err)
	}
	row, err := s.store.SaveLearn(e.ID, req.SQL, v.Pass)
	if err != nil {
		return fail(ctx, err)
	}
	done, total, err := s.learnCounts()
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, learnCheckRes{Verdict: v, Passed: row.Passed, Done: done, Total: total})
}

// learnCounts is the exercises passed, and in the course.
func (s *Server) learnCounts() (done, total int, err error) {
	c, err := course()
	if err != nil {
		return 0, 0, err
	}
	prog, err := s.store.LearnProgress()
	if err != nil {
		return 0, 0, err
	}
	for _, e := range c.Exercises() {
		total++
		if prog[e.ID].Passed {
			done++
		}
	}
	return done, total, nil
}

// handleLearnExpected is GET /api/v1/learn/expected/:ex.
func (s *Server) handleLearnExpected(ctx rweb.Context) error {
	e, err := exerciseOf(ctx.Request().PathParam("ex"))
	if err != nil {
		return fail(ctx, err)
	}
	cctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	x, err := learn.ExpectedResult(cctx, e)
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, x)
}

// handleLearnSolution is GET /api/v1/learn/solution/:ex. The page asks
// before showing it; nothing here needs to, as the learner is the user.
func (s *Server) handleLearnSolution(ctx rweb.Context) error {
	e, err := exerciseOf(ctx.Request().PathParam("ex"))
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, map[string]string{"sql": e.Solution})
}

// handleLearnAttempt is PUT /api/v1/learn/attempt/:ex: the editor's text
// kept as the exercise's attempt, when the learner moves to another one,
// so coming back finds what they wrote. It records no pass.
func (s *Server) handleLearnAttempt(ctx rweb.Context) error {
	e, err := exerciseOf(ctx.Request().PathParam("ex"))
	if err != nil {
		return fail(ctx, err)
	}
	var req struct {
		SQL string `json:"sql"`
	}
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	row, err := s.store.SaveLearn(e.ID, req.SQL, false)
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, row)
}

// handleLearnReset is POST /api/v1/learn/reset: the shop as the course found
// it (learn.Reset — one transaction, so a refusal changes nothing).
//
// A query tab with a write transaction open on learn-sql holds SQLite's
// lock, and the reset can't have it. learn.Reset waits only briefly for
// it, and that refusal is answered as a 409 naming the cure. Asking the
// workspaces instead would not do: their "session state" badge is raised by
// any write and stays up, so it would refuse a reset after every INSERT
// lesson, transaction or not — which is why it is asked only of an
// in-memory shop, where waiting is not an option (below).
func (s *Server) handleLearnReset(ctx rweb.Context) error {
	if !s.learnStarted() {
		return fail(ctx, badRequest("the course has not started: open ✎ Learn first"))
	}
	// An in-memory shop (no Options.LearnDB) can't wait briefly: a held
	// lock there blocks learn.Reset until the transaction ends (see
	// there). So it is refused while any tab's session on it may hold one,
	// which, the badge being sticky, means until such a tab is switched
	// away or closed. Only the fallback with no cache directory, and
	// the tests, run on one.
	if s.opt.LearnDB == "" && s.hub.statefulOn(learn.ConnName) > 0 {
		return fail(ctx, conflict("a query tab's session on %s may hold a transaction — switch that tab to another connection (or close it), then reset", learn.ConnName))
	}
	dbh, err := s.mgr.DB(learn.ConnName)
	if err != nil {
		return fail(ctx, err)
	}
	cctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = learn.Reset(cctx, dbh); err != nil {
		if learn.IsLocked(err) {
			return fail(ctx, conflict("a query tab has a transaction open on %s — COMMIT or ROLLBACK it there, then reset", learn.ConnName))
		}
		return fail(ctx, err)
	}
	return ok(ctx, map[string]any{"conn": learn.ConnName})
}

// handleLearnForget is POST /api/v1/learn/forget.
func (s *Server) handleLearnForget(ctx rweb.Context) error {
	if err := s.store.ForgetLearn(); err != nil {
		return fail(ctx, err)
	}
	done, total, err := s.learnCounts()
	if err != nil {
		return fail(ctx, err)
	}
	return ok(ctx, map[string]int{"done": done, "total": total})
}

// statefulOn counts the query tabs, in any window, connected to name whose
// session may hold state (an open transaction, or any write before: the
// flag is sticky, db.Session.Stateful). Collected under hub.mu and asked of
// each workspace after, as tabsOn does, so hub.mu is never held while
// taking a workspace's lock.
func (h *hub) statefulOn(name string) int {
	h.mu.Lock()
	all := make([]*tab, 0, len(h.tabs))
	for _, t := range h.tabs {
		all = append(all, t)
	}
	h.mu.Unlock()
	n := 0
	for _, t := range all {
		// Session waits out a statement in flight, so it is asked only of
		// the tabs on name: a long query on another connection must not
		// hold up the reset's answer
		if !t.ws.Connected() || t.ws.Active() != name {
			continue
		}
		if conn, stateful := t.ws.Session(); stateful && conn == name {
			n++
		}
	}
	return n
}
