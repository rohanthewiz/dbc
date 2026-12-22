package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/cats"
	"github.com/rohanthewiz/dbc/clip"
	"github.com/rohanthewiz/dbc/config"
	"github.com/rohanthewiz/dbc/db"
)

// The test harness drives the Model the way Bubble Tea would, but
// synchronously: a message goes to Update, the command that comes back is
// run, and whatever message it produces goes back to Update, until nothing
// is left. Tests therefore read like a user session — press, click, drag —
// and then assert on the model or on the rendered frame.

var dbSeq atomic.Int64

// sent queues what m.send delivered during a command.
var sent []tea.Msg

// clipLog records what reached the (stubbed) clipboard in the current test.
var clipLog []clip.Content

// openLog records the pages the (stubbed) browser was asked to open.
var openLog []string

// lastClip returns the most recent clipboard write.
func lastClip(t *testing.T) clip.Content {
	t.Helper()
	if len(clipLog) == 0 {
		t.Fatal("nothing was copied")
	}
	return clipLog[len(clipLog)-1]
}

// logText is the log pane as plain text.
func logText(m *Model) string { return m.logp.Text() }

// newTestModel builds a model over a fresh, seeded in-memory SQLite demo
// database, sized 120×40, with persistence off and the clipboard stubbed.
func init() {
	// drive runs commands as they come, a timer's sleep included: with
	// consoles on (consoleModel), the autosave's 2s pause would be slept
	// through after every edit. A millisecond still arms, fires and saves.
	autosaveIdle = time.Millisecond
	// and a run's elapsed-time tick, slept through once per run
	tickEvery = time.Millisecond
}

func newTestModel(t testing.TB) *Model {
	t.Helper()
	return newTestModelCfg(t, nil)
}

// newTestModelCfg is newTestModel with a say in the config before the
// model is built (tweak may be nil): the jobs tests point the pipelines,
// jobs and runs directories at temp dirs, which the engine reads when it
// is made.
func newTestModelCfg(t testing.TB, tweak func(*config.Config)) *Model {
	t.Helper()
	clearCatsEnv(t)
	return buildTestModel(t, tweak)
}

// newTestModelInHost builds the model without clearing the cats
// environment, for tests that point it at a fake host first.
func newTestModelInHost(t testing.TB) *Model {
	t.Helper()
	return buildTestModel(t, nil)
}

// clearCatsEnv takes the test out of any cats pane it is running in (the
// developer's terminal often is one). Every builder but newTestModelInHost
// calls it. Left set, the variables make catsInit probe the live host,
// report "dbc" states to that pane, and, once the probe answers Tier 1,
// subscribe to its event stream. The stream's callbacks call m.send from
// the stream's goroutine, which the harness's unlocked sent queue cannot
// take (go test -race fails in drive). CI has no cats variables, so only a
// local run ever saw this.
func clearCatsEnv(t testing.TB) {
	t.Helper()
	for _, k := range []string{cats.EnvMarker, cats.EnvPaneID, cats.EnvControlSocket, cats.EnvHookSocket} {
		t.Setenv(k, "")
	}
}

// buildTestModel is the build itself, shared by the builders above; it
// leaves the cats environment as it finds it.
func buildTestModel(t testing.TB, tweak func(*config.Config)) *Model {
	t.Helper()
	// the SQLite demo's name, since TestScriptRunsFromThePicker runs a shipped
	// script that queries that connection by name
	name := config.DemoSQLite
	dsn := fmt.Sprintf("file:tuitest%d?mode=memory&cache=shared", dbSeq.Add(1))
	cfg := &config.Config{
		ScriptsDir: "testdata", MaxRows: 1000, MaxDisplayRows: 2000,
		AIContextRows:     config.DefaultAIContextRows,
		DefaultConnection: name,
		Connections:       []config.Connection{{Name: name, Driver: "sqlite", DSN: dsn}},
	}
	if tweak != nil {
		tweak(cfg)
	}
	mgr := db.NewManager(cfg)
	t.Cleanup(mgr.Close)
	if err := db.SeedDemo(mgr, name); err != nil {
		t.Fatalf("seed: %v", err)
	}
	clipLog = nil
	prev := clipWrite
	clipWrite = func(c clip.Content) (bool, error) { clipLog = append(clipLog, c); return c.HTML != "", nil }
	t.Cleanup(func() { clipWrite = prev })
	// nor read it: a Paste test sets its own reader
	prevRead := clipReader
	clipReader = func() (string, error) { return "", errors.New("no clipboard in tests") }
	t.Cleanup(func() { clipReader = prevRead })
	// nor ever open a browser
	openLog = nil
	prevOpen := openURL
	openURL = func(u string) { openLog = append(openLog, u) }
	t.Cleanup(func() { openURL = prevOpen })

	m := New(cfg, mgr, Options{NoPersist: true})
	t.Cleanup(m.shutdown)
	// m.send is how a running script reaches the model mid-run; queue what
	// it sends so drive can deliver it, as Program.Send would.
	m.send = func(msg tea.Msg) { sent = append(sent, msg) }
	// and post too: posted from a goroutine (sendLater), a message would
	// race drive's reading of sent, or miss it
	m.post = m.send
	m.editor.SetText("SELECT id, name, breed, age, adopted FROM cats ORDER BY age")
	drive(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	drive(t, m, nil, m.Init())
	return m
}

// drive feeds msg to Update and runs every command that results, feeding
// their messages back in, until the queue is empty. Tick messages are
// dropped rather than re-armed, so a run's elapsed-time ticker cannot keep
// the loop alive.
func drive(t testing.TB, m *Model, msg tea.Msg, cmds ...tea.Cmd) {
	t.Helper()
	// Bubble Tea calls View after every Update, and the frame it draws is
	// what the next mouse event is hit-tested against; render the same way,
	// or a click would be resolved against a layout from several steps ago.
	update := func(msg tea.Msg) tea.Cmd {
		_, c := m.Update(msg)
		m.render()
		return c
	}
	if _, isChat := msg.(chatEventMsg); isChat {
		// the pump's re-arm would block until the agent speaks again, which
		// it may never do; pumpChat re-arms on its own terms
		update(msg)
		return
	}
	if msg != nil {
		cmds = append(cmds, update(msg))
	}
	for guard := 0; len(cmds) > 0; guard++ {
		if guard > 500 {
			t.Fatal("drive: command loop did not settle")
		}
		c := cmds[0]
		cmds = cmds[1:]
		if c == nil {
			continue
		}
		out := c()
		for len(sent) > 0 { // what the command sent while it ran
			next := sent[0]
			sent = sent[1:]
			cmds = append(cmds, update(next))
		}
		switch out := out.(type) {
		case nil:
		case tea.BatchMsg:
			cmds = append(cmds, out...)
		case tickMsg:
		case jobTickMsg:
			// the jobs' 1s refresh re-arms itself while a run or a view of
			// runs is up; tests drive time by hand (jobs_test.go)
		case chatEventMsg:
			// the assistant's event pump re-arms itself forever; tests that
			// use it drive it explicitly
			update(out)
		default:
			cmds = append(cmds, update(out))
		}
	}
}

// frame renders the current view as plain text.
func frame(m *Model) *Canvas {
	c, _ := m.render()
	return c
}

// key presses a key given as Bubble Tea names it ("ctrl+r", "enter", "a").
func key(t *testing.T, m *Model, name string) {
	t.Helper()
	drive(t, m, keyMsg(name))
}

func keyMsg(name string) tea.KeyPressMsg {
	k := tea.KeyPressMsg{}
	parts := strings.Split(name, "+")
	last := parts[len(parts)-1]
	for _, p := range parts[:len(parts)-1] {
		switch p {
		case "ctrl":
			k.Mod |= tea.ModCtrl
		case "alt":
			k.Mod |= tea.ModAlt
		case "shift":
			k.Mod |= tea.ModShift
		case "super":
			k.Mod |= tea.ModSuper
		}
	}
	switch last {
	case "enter":
		k.Code = tea.KeyEnter
	case "esc":
		k.Code = tea.KeyEscape
	case "tab":
		k.Code = tea.KeyTab
	case "up":
		k.Code = tea.KeyUp
	case "down":
		k.Code = tea.KeyDown
	case "left":
		k.Code = tea.KeyLeft
	case "right":
		k.Code = tea.KeyRight
	case "home":
		k.Code = tea.KeyHome
	case "end":
		k.Code = tea.KeyEnd
	case "backspace":
		k.Code = tea.KeyBackspace
	case "delete":
		k.Code = tea.KeyDelete
	case "pgup":
		k.Code = tea.KeyPgUp
	case "pgdown":
		k.Code = tea.KeyPgDown
	case "space":
		k.Code, k.Text = tea.KeySpace, " "
	default:
		r := []rune(last)[0]
		k.Code = r
		if k.Mod&(tea.ModCtrl|tea.ModAlt|tea.ModSuper) == 0 {
			k.Text = last
			if k.Mod&tea.ModShift != 0 {
				k.Text = strings.ToUpper(last)
			}
		}
	}
	return k
}

// typeText types a string one key at a time.
func typeText(t *testing.T, m *Model, s string) {
	t.Helper()
	for _, r := range s {
		drive(t, m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

// click presses and releases the left button at (x, y).
func click(t *testing.T, m *Model, x, y int) {
	t.Helper()
	drive(t, m, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	drive(t, m, tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
}

// rightClick presses the right button at (x, y).
func rightClick(t *testing.T, m *Model, x, y int) {
	t.Helper()
	drive(t, m, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseRight})
}

// findText returns the position of the first occurrence of s in the frame.
func findText(t *testing.T, c *Canvas, s string) (int, int) {
	t.Helper()
	for y := 0; y < c.H; y++ {
		line := []rune(c.Line(y))
		if i := strings.Index(string(line), s); i >= 0 {
			// convert the byte index to a cell column
			return width(string(line)[:i]), y
		}
	}
	t.Fatalf("%q not on screen:\n%s", s, c.Text())
	return 0, 0
}

// TestDumpFrame prints a rendered frame when DBC_TUI_DUMP is set, for
// eyeballing the layout during development.
func TestDumpFrame(t *testing.T) {
	if os.Getenv("DBC_TUI_DUMP") == "" {
		t.Skip("set DBC_TUI_DUMP=1 to print a frame")
	}
	m := newTestModel(t)
	key(t, m, "ctrl+r")
	fmt.Println(frame(m).Text())
}
