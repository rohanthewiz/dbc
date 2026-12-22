// Package learn is "Learn SQL": an interactive SQL course that dbc web
// shows in a pane beside the editor. It holds the course (lessons and
// exercises, embedded), renders a lesson's Markdown to HTML, seeds the shop
// database the lessons query, and grades an answer.
//
//	learn/
//	    learn.go       ◄─ Course / Chapter / Lesson / Exercise; Load
//	    markdown.go    ◄─ the Markdown subset lessons are written in → HTML
//	    check.go       ◄─ Check / Expected: sandboxes, running, comparing, verdicts
//	    seed.go        ◄─ the dataset: Seed, Reset, DBPath
//	    content/
//	        course.toml      chapters and their lessons, in order
//	        dataset.sql      the shop (Bean & Leaf)
//	        lessons/*.md     a lesson each: TOML front matter + Markdown body
//
// The package knows nothing of the web. dbc web (web/learn.go) serves the
// outline, a lesson's HTML and the checks, and keeps progress; a TUI pane
// could use the same calls (Next list N-340).
//
// A lesson file:
//
//	+++
//	title = "Filtering rows with WHERE"
//	summary = "Keep only the rows you want."
//
//	[[exercise]]
//	prompt = "List the products that cost more than 20."
//	solution = "SELECT name, price FROM products WHERE price > 20"
//	hints = ["Compare price with >"]
//	+++
//	The body, in Markdown. ```sql blocks get a ▶ Try button in the pane.
//
// Front matter rather than a body-then-exercises layout: TOML is already a
// dependency (config files), its ''' strings hold SQL as typed, and the
// decoder can refuse an unknown key — a misspelt `ordred = true` would
// otherwise silently grade a lesson the wrong way.
package learn

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/rohanthewiz/serr"
)

//go:embed content
var content embed.FS

// Course is the whole course, in order.
type Course struct {
	Chapters []*Chapter

	lessons   map[string]*Lesson   // by Lesson.ID
	exercises map[string]*Exercise // by Exercise.ID
	order     []*Exercise          // every exercise, in course order
}

// Chapter is a run of lessons on one theme ("Joins").
type Chapter struct {
	N       int // 1-based, in course order
	Title   string
	Lessons []*Lesson
}

// Lesson is one page of the course: prose, examples, exercises.
type Lesson struct {
	ID      string // the file's stem ("where"): stable, so progress keyed on it survives reordering
	Chapter *Chapter
	N       int    // 1-based within its chapter ("2.3" is chapter 2, lesson 3)
	Title   string // the page's heading
	Summary string // one line for the outline
	Body    string // Markdown (markdown.go)

	Exercises []*Exercise
}

// Number is the lesson's place in the course, "2.3".
func (l *Lesson) Number() string { return fmt.Sprintf("%d.%d", l.Chapter.N, l.N) }

// Exercise is one task: a prompt, and the solution an answer is graded
// against.
//
// Two kinds, told apart by Verify:
//
//   - a query exercise (Verify empty): the answer's result — the last
//     statement in it that returns rows — must match the solution's;
//   - a change exercise (Verify set): the answer and the solution each run
//     on a fresh copy of the shop, then every Verify query runs on both and
//     must give the same rows. What is graded is the effect, so an UPDATE
//     written another way still passes.
type Exercise struct {
	ID     string // "<lesson>.<n>", e.g. "where.2" — stable, as Lesson.ID is
	Lesson *Lesson
	N      int // 1-based within its lesson

	Prompt   string // Markdown: what to do
	Starter  string // SQL to start the editor from; "" for none
	Solution string

	// Ordered: the prompt asks for an order, so rows are compared in order.
	// Otherwise they are compared as a multiset, and any ORDER BY is fine.
	Ordered bool
	// Names: column names must match too (case-insensitive) — for the
	// lessons that teach AS. Otherwise only the values count, so an
	// unaliased count(*) is as good as one called n.
	Names bool
	// Verify is the queries that judge a change exercise (see above);
	// empty for a query exercise.
	Verify []string
	// Require and Forbid are keyword phrases the answer must (or must not)
	// use — "LEFT JOIN", "OVER" — for when the lesson is about a construct
	// and another one gives the same rows. Each word of a phrase must
	// appear as a keyword (sqlsplit.HasKeyword: not in strings or comments).
	Require []string
	Forbid  []string

	Hints []string // shown one at a time, in order
}

// Number is the exercise's place in the course, "2.3.1".
func (e *Exercise) Number() string { return fmt.Sprintf("%s.%d", e.Lesson.Number(), e.N) }

// IsChange is whether the exercise grades a change (DML or DDL) rather
// than a query's result.
func (e *Exercise) IsChange() bool { return len(e.Verify) > 0 }

// Lesson returns the lesson with id.
func (c *Course) Lesson(id string) (*Lesson, bool) {
	l, ok := c.lessons[id]
	return l, ok
}

// Exercise returns the exercise with id.
func (c *Course) Exercise(id string) (*Exercise, bool) {
	e, ok := c.exercises[id]
	return e, ok
}

// Exercises lists every exercise, in course order.
func (c *Course) Exercises() []*Exercise { return c.order }

// Lessons lists every lesson, in course order.
func (c *Course) Lessons() []*Lesson {
	var out []*Lesson
	for _, ch := range c.Chapters {
		out = append(out, ch.Lessons...)
	}
	return out
}

// Load returns the embedded course, parsed once. An error is a broken
// course file — the tests load it, so a shipped binary does not have one.
func Load() (*Course, error) {
	loadOnce.Do(func() { loaded, loadErr = parseCourse(content) })
	return loaded, loadErr
}

var (
	loadOnce sync.Once
	loaded   *Course
	loadErr  error
)

// courseFile is content/course.toml.
type courseFile struct {
	Chapter []struct {
		Title   string   `toml:"title"`
		Lessons []string `toml:"lessons"`
	} `toml:"chapter"`
}

// frontMatter is a lesson file's TOML.
type frontMatter struct {
	Title    string `toml:"title"`
	Summary  string `toml:"summary"`
	Exercise []struct {
		Prompt   string   `toml:"prompt"`
		Starter  string   `toml:"starter"`
		Solution string   `toml:"solution"`
		Ordered  bool     `toml:"ordered"`
		Names    bool     `toml:"names"`
		Verify   string   `toml:"verify"`
		Require  []string `toml:"require"`
		Forbid   []string `toml:"forbid"`
		Hints    []string `toml:"hints"`
	} `toml:"exercise"`
}

// parseCourse reads course.toml and every lesson it names from fsys (the
// embedded content; a test hands in a fstest.MapFS).
func parseCourse(fsys fs.FS) (*Course, error) {
	raw, err := fs.ReadFile(fsys, "content/course.toml")
	if err != nil {
		return nil, serr.Wrap(err, "op", "read course")
	}
	var cf courseFile
	md, err := toml.Decode(string(raw), &cf)
	if err != nil {
		return nil, serr.Wrap(err, "op", "parse course", "file", "course.toml")
	}
	if und := md.Undecoded(); len(und) > 0 {
		return nil, serr.New("unknown keys in course.toml", "keys", fmt.Sprint(und))
	}
	c := &Course{lessons: map[string]*Lesson{}, exercises: map[string]*Exercise{}}
	for i, chf := range cf.Chapter {
		ch := &Chapter{N: i + 1, Title: chf.Title}
		c.Chapters = append(c.Chapters, ch)
		for j, id := range chf.Lessons {
			if _, dup := c.lessons[id]; dup {
				return nil, serr.New("a lesson is listed twice in course.toml", "lesson", id)
			}
			l, err := parseLesson(fsys, id)
			if err != nil {
				return nil, err
			}
			l.Chapter, l.N = ch, j+1
			ch.Lessons = append(ch.Lessons, l)
			c.lessons[id] = l
			for _, e := range l.Exercises {
				c.exercises[e.ID] = e
				c.order = append(c.order, e)
			}
		}
	}
	return c, nil
}

// fence opens and closes a lesson's front matter, on lines of their own.
const fence = "+++"

// parseLesson reads content/lessons/<id>.md.
func parseLesson(fsys fs.FS, id string) (*Lesson, error) {
	file := path.Join("content/lessons", id+".md")
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, serr.Wrap(err, "op", "read lesson", "lesson", id)
	}
	// Front matter is the text between a first line "+++" and the next line
	// that is exactly "+++"; the body is everything after it. Splitting on
	// the line, not the bare token, so a "+++" inside a TOML string (or the
	// body) cannot end it early.
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !strings.HasPrefix(text, fence+"\n") {
		return nil, serr.New("a lesson must start with +++ front matter", "lesson", id)
	}
	rest := text[len(fence)+1:]
	end := strings.Index(rest, "\n"+fence+"\n")
	if end < 0 {
		return nil, serr.New("a lesson's front matter has no closing +++", "lesson", id)
	}
	var fm frontMatter
	md, err := toml.Decode(rest[:end], &fm)
	if err != nil {
		return nil, serr.Wrap(err, "op", "parse lesson", "lesson", id)
	}
	if und := md.Undecoded(); len(und) > 0 {
		return nil, serr.New("unknown keys in a lesson", "lesson", id, "keys", fmt.Sprint(und))
	}
	if fm.Title == "" {
		return nil, serr.New("a lesson needs a title", "lesson", id)
	}
	l := &Lesson{ID: id, Title: fm.Title, Summary: fm.Summary,
		Body: strings.TrimSpace(rest[end+len(fence)+2:])}
	for i, x := range fm.Exercise {
		if strings.TrimSpace(x.Prompt) == "" || strings.TrimSpace(x.Solution) == "" {
			return nil, serr.New("an exercise needs a prompt and a solution", "lesson", id, "exercise", fmt.Sprint(i+1))
		}
		e := &Exercise{
			ID: fmt.Sprintf("%s.%d", id, i+1), Lesson: l, N: i + 1,
			Prompt: strings.TrimSpace(x.Prompt), Starter: strings.TrimSpace(x.Starter),
			Solution: strings.TrimSpace(x.Solution), Ordered: x.Ordered, Names: x.Names,
			Require: x.Require, Forbid: x.Forbid, Hints: x.Hints,
		}
		for _, s := range splitSQL(x.Verify) {
			e.Verify = append(e.Verify, s)
		}
		l.Exercises = append(l.Exercises, e)
	}
	return l, nil
}

// EditorText is what the editor starts from for e: the prompt as a comment
// (so the task stays in view while typing), then the starter SQL. The
// prompt's Markdown is flattened — backticks and emphasis dropped — and
// wrapped at 76 columns, each line its own "--" comment.
func (e *Exercise) EditorText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "-- Exercise %s\n", e.Number())
	for _, line := range wrap(plain(e.Prompt), 76) {
		b.WriteString("-- " + line + "\n")
	}
	b.WriteString("\n")
	if e.Starter != "" {
		b.WriteString(e.Starter + "\n")
	}
	return b.String()
}

// plain flattens inline Markdown to text: `code`, **bold** and *em* lose
// their marks, a [link](url) keeps its text.
//
// It reads the marks as inline (markdown.go) does, so what the pane shows as
// code comes out as typed (`quantity * unit_price`, `SELECT *`), and a mark
// with no close is text.
func plain(md string) string {
	var b strings.Builder
	var walk func(s string)
	walk = func(s string) {
		for i := 0; i < len(s); {
			switch {
			case s[i] == '`':
				if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
					b.WriteString(s[i+1 : i+1+j])
					i += j + 2
					continue
				}
			case strings.HasPrefix(s[i:], "**"):
				if j := strings.Index(s[i+2:], "**"); j > 0 {
					walk(s[i+2 : i+2+j])
					i += j + 4
					continue
				}
			case s[i] == '*' && i+1 < len(s) && s[i+1] != ' ':
				if j := strings.IndexByte(s[i+1:], '*'); j > 0 && s[i+j] != ' ' {
					walk(s[i+1 : i+1+j])
					i += j + 2
					continue
				}
			case s[i] == '[':
				if label, _, n, ok := link(s[i:]); ok {
					walk(label)
					i += n
					continue
				}
			}
			b.WriteByte(s[i])
			i++
		}
	}
	walk(md)
	return strings.Join(strings.Fields(b.String()), " ")
}

// wrap breaks text into lines of at most width bytes at spaces; a word
// longer than width gets a line of its own.
func wrap(text string, width int) []string {
	var lines []string
	line := ""
	for _, w := range strings.Fields(text) {
		switch {
		case line == "":
			line = w
		case len(line)+1+len(w) > width:
			lines = append(lines, line)
			line = w
		default:
			line += " " + w
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
