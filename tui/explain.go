package tui

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/errtext"
	"github.com/rohanthewiz/dbc/explain"
	"github.com/rohanthewiz/dbc/theme"
	"github.com/rohanthewiz/dbc/workspace"
)

// Explaining from the TUI. An explain is a RUN like any other: it takes the
// run slot (one at a time), shows its elapsed time, stops on Ctrl+K, and goes
// through the pinned session — the plan worth seeing is the one the next
// Ctrl+R would get, under the session's search_path, SETs and open
// transaction. What differs is where the outcome lands: the results pane's
// Plan tab, beside the Results tab rather than instead of it, so the rows
// from the last run stay one click away while the plan is studied.
//
//	Ctrl+X ─► explainQuery ─► ws.ExplainEditor ─► Job: Session.Explain ─► *workspace.ExplainDone
//	                                                                          │
//	            results pane: [ Results ] [ ◈ Plan ]  ◄── planv.set, resTab = tabPlan
//
// A plan also arrives the other way: a user who types EXPLAIN themselves and
// runs it gets a grid of plan text, which the workspace recognizes (with
// explain.Detect) and hands over as RunDone.Plan, so the same view opens on
// it (see runDone).

// resultsTab is which view the results pane shows.
type resultsTab int

const (
	tabResults resultsTab = iota
	tabPlan
)

// explainQuery is Ctrl+X (estimate) and Alt+X (analyze): explain the
// statement under the caret, or the selected one, for the values asked for if
// it has parameters.
func (m *Model) explainQuery(analyze bool) tea.Cmd {
	return m.explainWith(analyze, workspace.Answers{})
}

func (m *Model) explainWith(analyze bool, ans workspace.Answers) tea.Cmd {
	st, err := m.ws.ExplainEditor(m.editorState(), analyze, ans)
	var r *workspace.Refusal
	if errors.As(err, &r) && r.Params != nil {
		m.showWork()
		m.askValues(r.Params, func(m *Model, vals map[string]string) tea.Cmd {
			return m.explainWith(analyze, workspace.Answers{Values: vals})
		})
		return nil
	}
	return m.startRun(st, err)
}

// explainStmt explains one statement on the active connection. The
// workspace takes the run slot and warns before an analyze runs a write.
func (m *Model) explainStmt(stmt, where string, analyze bool) tea.Cmd {
	return m.startRun(m.ws.Explain(stmt, where, analyze))
}

// explainDone draws an explain, which the workspace has already landed —
// the last error cleared or set, the plan remembered for the assistant.
func (m *Model) explainDone(ev *workspace.ExplainDone) tea.Cmd {
	if ev.Stale {
		return nil
	}
	m.catsAfterTransition()
	// an explain that lands after the tab switched away writes to its own
	// connection's log, as a run does (landedHere)
	onScreen := m.landedHere(ev.Conn, ev.Tag, ev.Err, "plan")
	if ev.Err != nil {
		m.notesTo(ev.Conn, ev.Notes)
		if onScreen {
			m.setStatus(ev.Status)
		}
		return nil
	}
	m.logSettled(ev.Conn)
	v := m.showPlanOn(ev.Conn, ev.Plan)
	m.logPlan(ev.Conn, ev.Plan, v.prev, ev.Elapsed)
	m.notesTo(ev.Conn, ev.Notes)
	return nil
}

// showPlan installs a plan on the connection on screen and turns the
// results pane to it.
func (m *Model) showPlan(p *explain.Plan) { m.showPlanOn(m.ws.Active(), p) }

// showPlanOn installs a plan in conn's plan view (resulttabs.go) and, when
// conn is the connection on screen, turns the results pane to it. An
// explain that lands after the tab switched away goes to its own
// connection's view, turned to the plan for when the tab comes back: the
// plan of one connection never shows while on another. It returns the view
// the plan went to, whose prev is the "before" of a re-explain.
func (m *Model) showPlanOn(conn string, p *explain.Plan) *planView {
	m.syncResults() // planFor is the connection on screen before it is compared
	v := m.planViewFor(conn)
	v.set(p)
	if conn != m.planFor {
		m.showParkedPlan(conn)
		return v
	}
	m.resTab = tabPlan
	m.focus = focusGrid
	m.setStatus(planStatus(p))
	return v
}

// planStatus is the status-bar summary of a plan — workspace.PlanStatus,
// the words dbc web uses too.
func planStatus(p *explain.Plan) string { return workspace.PlanStatus(p) }

// countSev counts the plan's findings worth acting on.
func countSev(p *explain.Plan) (crit, warn int) { return p.Findings() }

// logPlan writes the plan's gist to the log: its size and cost, the
// comparison with the last plan of the statement, and the findings — so the
// log alone tells the story of a tuning session. The words are
// workspace.PlanNotes, shared with dbc web. prev is the plan p replaced in
// its view, when it explains the same statement. conn is the connection the
// plan is of: its log gets them, on screen or not (notesTo).
func (m *Model) logPlan(conn string, p, prev *explain.Plan, elapsed time.Duration) {
	m.notesTo(conn, workspace.PlanNotes(p, prev, elapsed))
}

// ---------------------------------------------------------------------------
// Keys
// ---------------------------------------------------------------------------

// planKey handles keys while the results pane shows the plan: the ones that
// start work here, the view's own in planView.key.
func (m *Model) planKey(k tea.KeyPressMsg) tea.Cmd {
	v := m.planv
	switch k.String() {
	case "p":
		m.resTab = tabResults
		return nil
	case "a":
		return m.reexplain(true)
	case "e":
		return m.reexplain(false)
	case "b":
		return m.planInBrowser()
	case "y":
		return m.copyPlanText()
	case "Y":
		return m.copyPlanRaw()
	case "c", "menu":
		m.openPlanMenu(v.area.X+2, v.area.Y+3)
		return nil
	case "A":
		return m.sendPlanToChat(askPlanQuestion)
	}
	// { } P r x: the connection's result tabs, as from the grid
	if cmd, used := m.resultTabKey(k); used {
		return cmd
	}
	v.key(k)
	return nil
}

// reexplain explains the plan's statement again — after adding an index, say,
// which is the moment the before/after comparison exists for.
func (m *Model) reexplain(analyze bool) tea.Cmd {
	p := m.planv.plan
	if p == nil || p.Statement == "" {
		return m.explainQuery(analyze)
	}
	if active := m.ws.Active(); p.Conn != "" && p.Conn != active {
		m.logf(logWarn, "this plan is from %s and %s is active — explaining on %s", p.Conn, active, active)
	}
	return m.explainStmt(p.Statement, "", analyze)
}

// ---------------------------------------------------------------------------
// Mouse
// ---------------------------------------------------------------------------

// planClick handles a left press in the plan view.
func (m *Model) planClick(x, y, n int) tea.Cmd {
	switch m.planv.click(x, y, n) {
	case chipAnalyze:
		return m.reexplain(true)
	case chipBrowser:
		return m.planInBrowser()
	case chipCopy:
		return m.copyPlanText()
	case chipResults:
		m.resTab = tabResults
	case chipChat:
		return m.sendPlanToChat(askPlanQuestion)
	case chipCopySQL:
		return m.insightSQL(false)
	case chipInsertSQL:
		return m.insightSQL(true)
	}
	return nil
}

// resultsTabAt reports which tab of the results pane's title is at (x, y).
func (m *Model) resultsTabAt(x, y int) (resultsTab, bool) {
	switch {
	case m.lay.tabResults.Contains(x, y):
		return tabResults, true
	case m.lay.tabPlan.Contains(x, y):
		return tabPlan, true
	}
	return 0, false
}

// openPlanMenu is the plan view's context menu.
func (m *Model) openPlanMenu(x, y int) {
	v := m.planv
	p := v.plan
	if p == nil {
		return
	}
	n := v.node()
	analyzeWhy := ""
	if p.Statement == "" {
		analyzeWhy = "this plan came from a result — explain the statement itself with ^X"
	}
	items := []menuItem{
		{label: "◈ Explain again", key: menuKeyOf("plan-again"), why: analyzeWhy, act: func(m *Model) tea.Cmd { return m.reexplain(false) }},
		{label: "▶ Explain analyze (runs it)", key: menuKeyOf("plan-analyze"), why: analyzeWhy, act: func(m *Model) tea.Cmd { return m.reexplain(true) }},
		heading("view"),
		{label: "Tree", key: menuKeyOf("plan-tree"), act: func(m *Model) tea.Cmd { m.planv.mode = planTree; return nil }},
		{label: "Flame graph", key: menuKeyOf("plan-flame"), act: func(m *Model) tea.Cmd { m.planv.mode = planFlame; return nil }},
		{label: "Insights", key: menuKeyOf("plan-insights"), act: func(m *Model) tea.Cmd { m.planv.mode = planInsights; return nil }},
	}
	for _, mt := range p.Metrics() {
		label := "  size by " + mt.Label()
		if mt == v.metric {
			label = "● size by " + mt.Label()
		}
		items = append(items, menuItem{label: label, key: menuKeyOf("plan-metric"), act: func(m *Model) tea.Cmd { m.planv.metric = mt; return nil }})
	}
	items = append(items, heading("this step"),
		menuItem{label: "Copy step details", act: func(m *Model) tea.Cmd {
			return m.copyString(stepText(p, n), "the step's details")
		}},
		menuItem{label: "Zoom the flame graph here", act: func(m *Model) tea.Cmd {
			m.planv.flameRoot, m.planv.mode = n.ID, planFlame
			return nil
		}},
		menuItem{label: "✦ Ask the assistant about this step", key: menuKeyOf("chat"), act: func(m *Model) tea.Cmd {
			return m.sendPlanToChat(fmt.Sprintf("In this plan, what is the %q step doing, and is it a problem?", n.Title()))
		}},
		heading("plan"),
		menuItem{label: "Copy plan as text", key: menuKeyOf("plan-copy"), act: func(m *Model) tea.Cmd { return m.copyPlanText() }},
		menuItem{label: "Copy the engine's own output", key: menuKeyOf("plan-raw"), act: func(m *Model) tea.Cmd { return m.copyPlanRaw() }},
		menuItem{label: "↗ Open in browser (interactive)", key: menuKeyOf("plan-browser"), act: func(m *Model) tea.Cmd { return m.planInBrowser() }},
		menuItem{label: "⤓ Save as PDF", act: func(m *Model) tea.Cmd { return m.planFile("pdf") }},
		menuItem{label: "⤓ Save as JPEG", act: func(m *Model) tea.Cmd { return m.planFile("jpg") }},
		menuItem{label: "⤓ Save as PNG — lossless", act: func(m *Model) tea.Cmd { return m.planFile("png") }},
		menuItem{label: "⤓ Save as Mermaid chart (.mmd)", act: func(m *Model) tea.Cmd { return m.planFile("mmd") }},
		menuItem{label: "Copy as Mermaid chart", act: func(m *Model) tea.Cmd {
			return m.copyString(p.Mermaid(), "the plan as a Mermaid chart")
		}},
		menuItem{label: "✦ Send to the chat — ask about this plan", key: menuKeyOf("plan-ask"), act: func(m *Model) tea.Cmd {
			return m.sendPlanToChat(askPlanQuestion)
		}},
	)
	if m.ws.PlanShared() {
		items = append(items, menuItem{label: "✦ Stop sending the plan with questions", act: func(m *Model) tea.Cmd {
			return m.unsharePlan()
		}})
	}
	items = append(items,
		heading(""),
		menuItem{label: "▦ Back to the results", key: menuKeyOf("plan-back"), act: func(m *Model) tea.Cmd { m.resTab = tabResults; return nil }},
	)
	m.openMenu(x, y, items)
}

// ---------------------------------------------------------------------------
// Actions
// ---------------------------------------------------------------------------

// askPlanQuestion is the question "✦ Send to chat" drafts about the whole
// plan — dbc web's too.
const askPlanQuestion = "Explain this query plan: where does the time go, and what would you change?"

// sendPlanToChat is "✦ Send to chat" (A, the ✦ Chat chip, the menu's ask
// rows): share the plan with the assistant (workspace.SharePlan) and draft
// question in the composer — drafted, not sent, so the user can add to it,
// as every ✦ ask row does.
//
// Sharing is what makes it a send rather than a hope: without it the plan
// goes only while the caret is on the statement it explains, so a plan
// detected in a typed EXPLAIN's result, or one whose statement the user
// has since moved off to write the fix, would reach the model as nothing.
// It stays shared — follow-up questions, and the plan of the next explain
// of it, go too — until stopped from the plan menu.
func (m *Model) sendPlanToChat(question string) tea.Cmd {
	was := m.ws.PlanShared()
	if err := m.ws.SharePlan(true); err != nil {
		m.refused(err)
		return nil
	}
	if !was {
		m.logf(logInfo, "sent the plan to the assistant — it goes with every question on %s until you stop (the plan menu)",
			m.ws.Active())
	}
	return m.askAbout(question)
}

// unsharePlan stops sending the plan with every question. It still goes
// with a question about the statement it explains, as any plan does.
func (m *Model) unsharePlan() tea.Cmd {
	if err := m.ws.SharePlan(false); err != nil {
		m.refused(err)
		return nil
	}
	m.log(logInfo, "stopped sending the plan to the assistant — it goes only with questions about its own statement")
	return nil
}

// copyPlanText copies the plan as the text tree, findings included — the
// form that pastes readably into a ticket or a chat.
func (m *Model) copyPlanText() tea.Cmd {
	p := m.planv.plan
	if p == nil {
		return nil
	}
	text := p.Text(explain.TextOptions{Width: 120, Metric: m.planv.metric, Insights: true})
	if p.Statement != "" {
		text = p.Statement + "\n\n" + text
	}
	return m.copyString(text, "the plan")
}

// copyPlanRaw copies what the engine itself printed — what a DBA, a forum or
// explain.depesz.com expects.
func (m *Model) copyPlanRaw() tea.Cmd {
	if p := m.planv.plan; p != nil {
		return m.copyString(p.Raw, "the engine's plan output")
	}
	return nil
}

// insightSQL copies the selected finding's suggested statement, or puts it
// in the editor. Never runs it: a CREATE INDEX on a production table is a
// decision, and the editor is where it gets read first.
func (m *Model) insightSQL(insert bool) tea.Cmd {
	v := m.planv
	if v.plan == nil || v.insCur < 0 || v.insCur >= len(v.plan.Insights) {
		return nil
	}
	sql := v.plan.Insights[v.insCur].SQL
	if sql == "" {
		m.log(logWarn, "this finding has no statement to offer")
		return nil
	}
	if !insert {
		return m.copyString(sql, "the suggested statement")
	}
	m.appendSQL(sql)
	m.log(logOk, "inserted at the end of the editor — review it, then Ctrl+R runs it; ^X re-explains the query to compare")
	return nil
}

// appendSQL puts sql at the end of the editor, with the caret after it.
func (m *Model) appendSQL(sql string) {
	text := m.editor.Text()
	if strings.TrimSpace(text) != "" {
		// on a line of its own after the buffer, so it neither lands
		// inside the statement being tuned nor runs with it by accident
		m.editor.move(m.editor.posAt(len(text)), false)
		sep := "\n\n"
		if strings.HasSuffix(text, "\n") {
			sep = "\n"
		}
		if !strings.HasSuffix(strings.TrimSpace(text), ";") {
			sep = ";" + sep
		}
		m.editor.Insert(sep)
	}
	m.editor.Insert(sql)
	m.focus = focusEditor
	m.drag.follow = true
}

// planDir is where plans opened in the browser are written. A var so tests
// write into their own temp dir.
var planDir = explain.PlanDir

// planInBrowser writes the plan as an interactive page and opens it. The
// file stays, and its path is logged, so it can be sent to someone.
func (m *Model) planInBrowser() tea.Cmd {
	p := m.planv.plan
	if p == nil {
		return nil
	}
	path, err := p.WriteHTML(planDir())
	if err != nil {
		m.tell(logErr, "", "could not save the plan: "+errtext.ForLog(err))
		return nil
	}
	openURL("file://" + path)
	m.tell(logOk, "opened the plan in your browser", "opened the plan in your browser — saved as "+path)
	return nil
}

// planFile saves the plan as a PDF, a JPEG, a PNG or a Mermaid chart — the graph and its findings,
// for a chat, a ticket or an email — beside the pages `b` writes, and opens
// it in the system's viewer, which is where it gets shared from. It is
// sized by the metric the plan view is showing, in the config's plan_theme:
// dbc's dark palette by default, as the page's is, or light for a PDF that
// will be printed. Not the terminal's own colors — the file is for people
// who are not looking at this terminal.
func (m *Model) planFile(ext string) tea.Cmd {
	p := m.planv.plan
	if p == nil {
		return nil
	}
	// config.Load has already normalized plan_theme, so ByName cannot fail
	// here; a Config built without Load ("") is dark.
	pal, _ := theme.ByName(m.cfg.PlanTheme)
	opt := explain.PictureOptions{Metric: m.planv.metric, Palette: pal}
	var data []byte
	var err error
	// the same four files dbc web's ⤓ Save menu offers; the Mermaid chart
	// is text, so it needs neither the metric nor the palette
	switch ext {
	case "pdf":
		data, err = p.PDF(opt)
	case "png":
		data, err = p.PNG(opt)
	case "mmd":
		data = []byte(p.Mermaid())
	default:
		data, err = p.JPEG(opt)
	}
	if err == nil {
		var path string
		if path, err = p.WriteFile(planDir(), ext, data); err == nil {
			if ext == "mmd" {
				// no system viewer is likely to know .mmd; the path is
				// what gets pasted into a Mermaid editor or a README
				m.tell(logOk, "saved "+filepath.Base(path), "saved the plan as a Mermaid chart: "+path)
				return nil
			}
			openURL("file://" + path)
			m.tell(logOk, "saved "+filepath.Base(path), "saved the plan as "+path+" — opened it")
			return nil
		}
	}
	m.tell(logErr, "", "could not save the plan: "+errtext.ForLog(err))
	return nil
}

// OpenURL opens a page in the user's browser, best effort — the headless
// `dbc explain --open` shares the TUI's opener.
func OpenURL(u string) { openURL(u) }

// stepText is one step's details as plain text, for "copy step details".
func stepText(p *explain.Plan, n *explain.Node) string {
	var b strings.Builder
	b.WriteString(n.Title() + "\n")
	rows, factor := explain.RowsCell(n, p.Analyzed)
	if rows != "" {
		b.WriteString("rows: " + strings.TrimSpace(rows+" "+factor) + "\n")
	}
	if n.HasActual {
		fmt.Fprintf(&b, "time: %s total, %s self\n", explain.FmtMs(n.TotalMs), explain.FmtMs(n.SelfMs))
	}
	if n.HasCost {
		fmt.Fprintf(&b, "cost: %s..%s\n", explain.FmtCost(n.StartupCost), explain.FmtCost(n.TotalCost))
	}
	for _, pr := range n.Props {
		b.WriteString(pr.Key + ": " + pr.Value + "\n")
	}
	return b.String()
}
