package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/workspace"
)

// valuesModal is the form for a statement's parameters (workspace.ParamAsk),
// a field for each, with the values last given in this console:
//
//	╭ Values for the statement ───────────────────────────────── ✕ ╮
//	│ 5 is a number · NULL is null · anything else is text, and so… │
//	│ :id    [5                                                   ] │
//	│ :name  [▮                                                   ] │
//	│ :name needs a value: '' is empty text                         │
//	│  ✓ Run    Cancel                       Tab next · Enter · Esc │
//	╰───────────────────────────────────────────────────────────────╯
//
// Enter goes on from any field, so that running again with the same values is
// one key; with a field still blank it goes to that field instead. More fields
// than fit scroll, keeping the one with the caret in sight.
type valuesModal struct {
	modalBase
	ask    *workspace.ParamAsk
	fields []*editor
	at     int // the field with the caret
	top    int // the first one drawn
	blank  int // the field that a go was refused for, -1 for none
	accept func(m *Model, vals map[string]string) tea.Cmd

	rects        []Rect // of the fields drawn, from top on
	okBtn, noBtn Rect
	hoverBtn     int
}

// askValues puts the form; accept goes on with what was given.
func (m *Model) askValues(a *workspace.ParamAsk, accept func(m *Model, vals map[string]string) tea.Cmd) {
	v := &valuesModal{ask: a, accept: accept, blank: -1, hoverBtn: -1}
	for _, f := range a.Fields {
		ed := newEditor(true)
		ed.SetText(f.Value)
		v.fields = append(v.fields, ed)
	}
	v.focus(max(0, v.firstBlank()))
	m.openModal(v)
}

// firstBlank is the first field without a value, -1 when all have one.
func (v *valuesModal) firstBlank() int {
	return slices.IndexFunc(v.fields, func(e *editor) bool { return e.Text() == "" })
}

// focus moves the caret to field i, its value selected so that typing replaces
// it, as in the prompt.
func (v *valuesModal) focus(i int) {
	n := len(v.fields)
	v.at = (i + n) % n
	v.fields[v.at].SelectAll()
}

func (v *valuesModal) title() string { return v.ask.Title }

// size leaves a row for the hint, one for a refusal and one for the buttons.
func (v *valuesModal) size(w, h int) (int, int) {
	return max(50, min(76, width(v.ask.Hint)+6)), min(len(v.fields)+5, h-2)
}

func (v *valuesModal) draw(m *Model, s Surface) *caret {
	bg := m.st.panel
	muted := onBg(m.st.muted, bg)
	s.Put(1, 0, truncate(v.ask.Hint, s.W()-2), muted)

	label := 0
	for _, f := range v.ask.Fields {
		label = max(label, width(f.Label))
	}
	label = min(label, s.W()/3)
	rows := max(1, s.H()-3)
	v.top = max(min(v.top, v.at), v.at-rows+1, 0)
	v.rects = v.rects[:0]
	var at *caret
	for i := v.top; i < len(v.fields) && i < v.top+rows; i++ {
		y := 1 + i - v.top
		s.Put(1, y, truncate(v.ask.Fields[i].Label, label), onBg(m.st.base, bg))
		f := s.Sub(Rect{label + 3, y, s.W() - label - 4, 1})
		v.rects = append(v.rects, f.Rect())
		if cx, cy, ok := v.fields[i].Draw(f, m.st, m.st.raised, [2]int{}, i == v.at); ok && i == v.at {
			at = &caret{cx, cy}
		}
	}

	y := s.H() - 2
	switch below := len(v.fields) - v.top - rows; {
	case v.blank >= 0:
		s.Put(1, y, truncate(truncate(v.ask.Fields[v.blank].Label, 24)+" needs a value: '' is empty text", s.W()-2), onBg(m.st.err, bg))
	case below > 0:
		s.Put(1, y, "↓ "+plural(below, "more value"), muted)
	}
	y++
	v.okBtn = chip(s, 1, y, " ✓ "+v.ask.Yes+" ", pick(v.hoverBtn == 0, m.st.buttonHover, m.st.buttonHot))
	v.noBtn = chip(s, v.okBtn.X-s.Rect().X+v.okBtn.W+2, y, " Cancel ", pick(v.hoverBtn == 1, m.st.buttonHover, m.st.button))
	hint := "Enter · Esc"
	if len(v.fields) > 1 {
		hint = "Tab next · " + hint
	}
	if v.noBtn.X-s.Rect().X+v.noBtn.W+2+width(hint) < s.W() {
		s.PutRight(s.W()-1, y, hint, muted)
	}
	return at
}

func (v *valuesModal) key(m *Model, k tea.KeyPressMsg) (tea.Cmd, bool) {
	switch k.String() {
	case "esc":
		return v.dismiss(m)
	case "enter":
		return v.submit(m)
	case "tab", "down":
		v.focus(v.at + 1)
	case "shift+tab", "up":
		v.focus(v.at - 1)
	default:
		v.fields[v.at].HandleKey(k)
		v.blank = -1 // the refusal was about the values as they were
	}
	return nil, false
}

func (v *valuesModal) dismiss(m *Model) (tea.Cmd, bool) {
	m.setStatus("not run")
	return nil, true
}

func (v *valuesModal) submit(m *Model) (tea.Cmd, bool) {
	if i := v.firstBlank(); i >= 0 {
		v.focus(i)
		v.blank = i
		return nil, false
	}
	vals := map[string]string{}
	for i, f := range v.fields {
		vals[v.ask.Fields[i].Key] = f.Text()
	}
	// closed first: the run may have another question, which is a menu
	m.modal = nil
	return v.accept(m, vals), true
}

func (v *valuesModal) click(m *Model, x, y, clicks int, shift bool) (tea.Cmd, bool) {
	switch {
	case m.modalClose().Contains(x, y), v.noBtn.Contains(x, y):
		return v.dismiss(m)
	case v.okBtn.Contains(x, y):
		return v.submit(m)
	}
	for i, r := range v.rects {
		if r.Contains(x, y) {
			v.at = v.top + i
			v.fields[v.at].Click(x, y, clicks, shift)
		}
	}
	return nil, false
}

func (v *valuesModal) hover(m *Model, x, y int) {
	v.hoverBtn = -1
	if v.okBtn.Contains(x, y) {
		v.hoverBtn = 0
	} else if v.noBtn.Contains(x, y) {
		v.hoverBtn = 1
	}
}

func (v *valuesModal) wheel(m *Model, x, y, dy int) {
	v.focus(min(max(v.at+dy, 0), len(v.fields)-1))
}

func (v *valuesModal) paste(m *Model, s string) { v.fields[v.at].Insert(s); v.blank = -1 }
