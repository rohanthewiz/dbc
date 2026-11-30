package web

import (
	"maps"
	"time"

	"github.com/rohanthewiz/serr"
)

// LearnRow is the Learn SQL course's progress on one exercise: the
// learner's last attempt (the editor's text when they last checked it or
// moved on), and whether it was ever passed.
//
// Passed is sticky: a later wrong attempt (experimenting after solving it)
// doesn't take the ✓ away. Kept in web.bytdb beside the tabs, since the
// course is dbc web's alone (a TUI version, N-340, would want it moved to
// userdata, as history was).
type LearnRow struct {
	Exercise string    `json:"exercise"`
	SQL      string    `json:"sql"`
	Passed   bool      `json:"passed"`
	Updated  time.Time `json:"updated"`
}

// LearnProgress returns every exercise's row, by exercise id.
func (s *Store) LearnProgress() (map[string]LearnRow, error) {
	out := map[string]LearnRow{}
	if s.db == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		maps.Copy(out, s.learn)
		return out, nil
	}
	ctx, cancel := opCtx()
	defer cancel()
	rows, err := s.db.QueryContext(ctx, `SELECT exercise, sql, passed, updated FROM learn`)
	if err != nil {
		return nil, serr.Wrap(err, "op", "read learn progress")
	}
	defer rows.Close()
	for rows.Next() {
		var r LearnRow
		if err = rows.Scan(&r.Exercise, &r.SQL, &r.Passed, &r.Updated); err != nil {
			return nil, serr.Wrap(err, "op", "scan learn progress")
		}
		out[r.Exercise] = r
	}
	return out, wrap(rows.Err(), "op", "read learn progress")
}

// SaveLearn records an attempt at exercise: its SQL, and passed when this
// attempt passed. A pass already recorded stays (see LearnRow): the memory
// store ORs it in under its mutex, the file store in the upsert itself. It
// returns the row as now stored.
func (s *Store) SaveLearn(exercise, sqlText string, passed bool) (LearnRow, error) {
	now := time.Now().UTC()
	if s.db == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		r := s.learn[exercise]
		r = LearnRow{Exercise: exercise, SQL: sqlText, Passed: r.Passed || passed, Updated: now}
		s.learn[exercise] = r
		return r, nil
	}
	ctx, cancel := opCtx()
	defer cancel()
	// the sticky pass is folded into the upsert, so no read is needed
	// first: OR keeps a stored true. The read after returns the row as
	// stored; the store's one connection (OpenStore) keeps the two in order.
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO learn (exercise, sql, passed, updated) VALUES ($1, $2, $3, $4)
		ON CONFLICT (exercise) DO UPDATE SET
			sql = EXCLUDED.sql, passed = learn.passed OR EXCLUDED.passed, updated = EXCLUDED.updated`,
		exercise, sqlText, passed, now)
	if err != nil {
		return LearnRow{}, serr.Wrap(err, "op", "save learn progress", "exercise", exercise)
	}
	var r LearnRow
	err = s.db.QueryRowContext(ctx, `SELECT exercise, sql, passed, updated FROM learn WHERE exercise = $1`, exercise).
		Scan(&r.Exercise, &r.SQL, &r.Passed, &r.Updated)
	return r, wrap(err, "op", "read learn progress", "exercise", exercise)
}

// ForgetLearn clears all progress: the course starts over.
func (s *Store) ForgetLearn() error {
	if s.db == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.learn = map[string]LearnRow{}
		return nil
	}
	ctx, cancel := opCtx()
	defer cancel()
	_, err := s.db.ExecContext(ctx, `DELETE FROM learn`)
	return wrap(err, "op", "forget learn progress")
}
