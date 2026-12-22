package e2e

import (
	"fmt"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

// TestNarrow is the layout in the windows people split their terminals
// into: 100×30 and 80×24, where TestTUI's 140×45 has room to spare. A
// session of its own per size, side by side.
func TestNarrow(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			t.Parallel()
			narrow(t, size[0], size[1])
		})
	}
}

func narrow(t *testing.T, cols, rows int) {
	e := setup(t)
	u := e.startAt(t, cols, rows)
	// the sidebar starts folded under 100 columns only (N-374)
	if cols >= 100 {
		u.waitFor("Run", "● lite", "Results", " cats ")
	} else {
		u.waitFor("Run", "● lite", "Results", "› ")
		step(t, "Ctrl+B brings the folded sidebar back, and folds it", func() {
			u.waitUntil("no sidebar", func(s string) bool { return !strings.Contains(s, "Connections") })
			u.ctrl('b')
			u.waitFor("Connections", " cats ")
			u.ctrl('b')
			u.waitUntil("no sidebar", func(s string) bool { return !strings.Contains(s, "Connections") })
		})
	}

	step(t, "a query runs, and one that fails says so over its rows", func() {
		u.typeText("SELECT name, breed FROM cats ORDER BY name;")
		u.ctrl('r')
		u.waitFor("Leo", "Mia", "Tom")
		u.click("ORDER BY name;", len("ORDER BY name;")) // back to the editor, after what is there
		u.typeText(" SELECT nope FROM cats;")
		u.ctrl('r')
		u.waitFor("✖ statement 2/2 failed after", "Leo")
		_, note := u.find("✖ statement 2/2 failed")
		if _, row := u.find("Leo"); row <= note {
			t.Errorf("the previous rows (line %d) are not under the note (line %d)", row, note)
		}
	})

	// nine tabs: every one has a label of its own on the strip, the one on
	// screen included (N-350)
	step(t, "nine tabs, each with its number", func() {
		for n := 2; n <= 9; n++ {
			u.key('t', uv.ModAlt)
			u.waitUntil(fmt.Sprintf("tab %d on the strip", n), func(string) bool { return strings.Contains(u.strip(), fmt.Sprint(n)) })
		}
		u.waitUntil("nine different labels", func(string) bool {
			line := u.strip()
			for n := 1; n <= 9; n++ {
				if !strings.Contains(line, fmt.Sprintf("%d ", n)) {
					return false
				}
			}
			return !strings.Contains(line, "Que… ")
		})
		u.key('1', uv.ModAlt)
		u.waitFor("SELECT nope")
	})
	u.quit()
}

// strip is the line the query tabs are drawn on: the editor's top border,
// the first under the menu row to hold a corner.
func (u *term) strip() string {
	for i, line := range u.screen() {
		if i > 0 && strings.Contains(line, "╭") {
			return line
		}
	}
	return ""
}
