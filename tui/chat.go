package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/rohanthewiz/dbc/ai"
	"github.com/rohanthewiz/dbc/codehl"
	"github.com/rohanthewiz/dbc/db"
	"github.com/rohanthewiz/dbc/pipeline"
	"github.com/rohanthewiz/dbc/sdb/sdbapi"
	"github.com/rohanthewiz/dbc/sqlsplit"
	"github.com/rohanthewiz/dbc/theme"
	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// The assistant pane: a conversation with an ACP agent (Copilot by default)
// about the query in the editor and the result in the grid.
//
//	┌ ✦ Copilot · Claude Sonnet 5 ▾ ────────── ⟲ new  ✕ ┐  ← header chips
//	│ ❯ why is this slow?                                │
//	│ The planner scans cats because …                   │  ← transcript
//	│ ┌ sql ──────────────────────── ⤓ insert  ⧉ copy ┐  │    (wheel scrolls)
//	│ │ CREATE INDEX ON cats (breed);                  │  │
//	│ ⧉ copy reply                                       │
//	│ [✓] with: query, 10 of 25 rows                     │  ← context chip
//	│ ask about the query or result…              ⏎ send │  ← composer
//	└────────────────────────────────────────────────────┘
//
// THE AGENT STARTS LAZILY, on first open: most sessions never use it, and
// spawning a Node process at every dbc launch would cost those users memory
// and a second of CPU for nothing.
//
// CONTEXT IS PER TURN and visible. The chip above the composer says what the
// next question will carry (schema, query, error, rows — per package ai's
// data rule) and clicking it turns context off; each sent question is
// followed in the transcript by the line saying what actually went.
//
// SCHEMA IS LOOKED UP AT SEND TIME. Which tables are involved is known as
// the user types — a word match of the query and the composer against the
// catalog the sidebar already holds, cheap enough to redo every frame — so
// the chip can say "schema of cats" before anything is sent. Their COLUMNS
// cost a database round trip, which a draw cannot make, so submitting runs
// one catalog query first and sends when it answers:
//
//	enter ─► chatSubmit ── tables? ──no──────────────────► finishSubmit ─► agent
//	                          │yes                              ▲
//	                          └─► schemaCmd (pool, ≤3s) ─► chatSchemaMsg
//
// The turn counts as in flight from the enter, so a second question cannot
// overtake the first while its lookup runs. The lookup is not cached:
// columns change under ALTER TABLE, and one catalog query per question is
// milliseconds against the seconds the model takes to answer.
//
// SQL IN ANSWERS IS ACTIONABLE. Every fenced code block gets ⤓ insert (drop
// it into the editor at the caret) and ⧉ copy. There is no "run" button on
// purpose: a statement the model wrote should pass through the editor, where
// the user reads it, before it goes anywhere near the database.
//
// CODE IS HIGHLIGHTED in the editor's syntax colors: SQL, Go, Python,
// JavaScript, JSON and shell blocks are lexed by codehl (SQL through the
// editor's own sqlsplit scanner), other languages are drawn plain.
//
// CONVERSATIONS ARE KEPT. Each is saved as it goes and the recent ones are
// offered back when the pane is empty — see chatarchive.go.

// chatState is where the agent connection is.
type chatState int

const (
	chatIdle     chatState = iota // not started
	chatStarting                  // process up, handshake in flight
	chatReady
	chatDead // failed or exited; ⟲ new retries
)

type chatRole int

const (
	roleUser chatRole = iota
	roleAgent
	roleTool
	roleNote
	roleInfo
	roleErr
)

type chatMsg struct {
	role chatRole
	text string
}

// chatPane is the assistant's state.
type chatPane struct {
	open    bool
	c       *ai.Chat
	gen     int // bumped per connection; events from an older one are dropped
	state   chatState
	agent   ai.Agent
	models  []ai.Model
	modelID string
	// effort is the agent's reasoning-effort setting for the model in force,
	// replaced whole by EventReady and EventEffort; zero when it has none
	effort ai.Effort

	msgs      []chatMsg
	streaming bool   // an answer is in flight
	first     bool   // the next turn is the conversation's first
	pending   string // a prompt written before the handshake finished
	attach    bool   // send context with the next question
	// apiSent: the sdb API summary has gone in this conversation (with
	// its first question about a script), so later script questions leave
	// it out — reset with first, for the same reason first is
	apiSent bool
	// script caches the source of the script last asked about — see
	// scriptSource
	script scriptFile

	// signing in to the agent — see chatsignin.go
	needAuth  bool        // the agent refused for lack of sign-in
	signState signInState // where a sign-in is
	signIn    *ai.SignIn  // the flow waiting on GitHub, while signInWaiting
	signSeq   int         // bumped per attempt and on its end; stale answers are dropped
	signCode  string      // the device code being waited on
	signURL   string      // where to enter it

	input *editor
	// dialect is the active connection's, as of the last draw: what an
	// answer's ```sql block is colored as (codeKinds)
	dialect sqlsplit.Dialect

	// the conversation archive — see chatarchive.go
	dir          string              // where conversations are saved; "" keeps them in memory only
	archiveID    string              // the live conversation's file; "" until its first save
	archiveStart time.Time           // when the live conversation was first saved
	recent       []userdata.ChatMeta // saved conversations, newest first, as last listed
	front        bool                // in a narrow window, before the work column rather than behind it (chatInFront)
	recentFolded bool                // the empty pane shows only the recent list's header
	saveErr      string              // the last save failure logged, so it is logged once

	// transcript scroll, in visual rows
	top    int
	follow bool
	total  int

	// laid is each message's rows as last laid out, by index into msgs,
	// and flat the whole transcript's rows as last drawn (its backing
	// array reused frame to frame). See layoutRows.
	laid []laidMsg
	flat []chatRow

	// geometry of the last draw, for hit-testing
	modelChip, newBtn, closeBtn, stopBtn, attachChip, sendBtn Rect
	transcript, inputR                                        Rect
	targets                                                   []chatTarget
	hover                                                     int // index into targets, or -1
}

// chatTarget is a clickable spot in the transcript.
type chatTarget struct {
	r    Rect
	kind targetKind
	text string
}

type targetKind int

const (
	targetInsert targetKind = iota
	targetCopyCode
	targetCopyReply
	targetOpenSaved  // a saved conversation offered in the empty pane; text is its id
	targetAllSaved   // "all recent…" under those rows
	targetFoldRecent // the "recent conversations" header: folds the rows under it away

	// the sign-in row's chips — see chatsignin.go
	targetSignIn
	targetCopySignInCode // text is the device code
	targetOpenURL        // text is the page to open
	targetSignInCancel
)

// chatEventMsg carries one ai.Event to Update, tagged with the connection
// generation it came from.
type chatEventMsg struct {
	gen int
	ev  ai.Event
}

// chatSchemaMsg delivers the columns looked up for a question, to be sent
// with it. ctx is the context as it stood at the enter, so an editor change
// during the lookup does not change what the question was about.
type chatSchemaMsg struct {
	gen      int
	question string
	ctx      ai.Context
	cols     [][]db.Column // parallel to ctx.Tables; nil on error
	err      error
}

// How many tables' columns go with one question is capped by
// workspace.MaxSchemaTables, where the context is gathered; the lookup's
// timeout is workspace.SchemaLookupTimeout.

// chatModelSetMsg reports a model switch.
type chatModelSetMsg struct {
	gen int
	id  string
	err error
}

// chatEffortSetMsg reports an effort change. The new state itself arrives
// as EventEffort; this carries the outcome for the transcript.
type chatEffortSetMsg struct {
	gen   int
	value string
	err   error
}

func newChatPane() *chatPane {
	p := &chatPane{input: newEditor(false), follow: true, first: true, attach: true, hover: -1}
	p.input.placeholder = "ask about the query or result…"
	return p
}

func (p *chatPane) busy() bool { return p.streaming }

func (p *chatPane) close() {
	if p.c != nil {
		p.c.Close()
	}
	p.endSignIn()
}

// startChat is ai.Start, as a var so tests hand in a scripted agent instead
// of spawning the real one — which would need it installed and signed in,
// and would spend the developer's Copilot requests on every test run.
var startChat = ai.Start

// waitChat returns a command that delivers the chat's next event, or nothing
// once the chat is closed.
func waitChat(c *ai.Chat, gen int) tea.Cmd {
	return func() tea.Msg {
		select {
		case e := <-c.Events():
			return chatEventMsg{gen: gen, ev: e}
		case <-c.Done():
			return nil
		}
	}
}

// ---------------------------------------------------------------------------
// Opening, starting, closing
// ---------------------------------------------------------------------------

// toggleChat opens or closes the pane (the ✦ toolbar button). Closing only
// hides it: the conversation and the agent stay, so reopening continues.
func (m *Model) toggleChat() tea.Cmd {
	// open, but behind the work column of a narrow window: a click on ✦ asks
	// to see it
	if m.takeTurns() && !m.chatInFront() {
		return m.toggleChatFocus()
	}
	if m.chat.open {
		m.chat.open = false
		if m.focus == focusChat {
			m.focus = focusEditor
		}
		return nil
	}
	m.chat.open = true
	m.focus = focusChat
	m.chatOpened()
	return m.ensureChat()
}

// chatOpened refreshes the saved conversations an empty pane offers. The
// list is read when the pane opens rather than once at startup, so a
// conversation saved by another dbc since is offered too.
func (m *Model) chatOpened() {
	if len(m.chat.msgs) == 0 {
		m.chatLoadRecent()
	}
}

// toggleChatFocus is Ctrl+A: open the assistant and put the keyboard in it,
// or, from inside it, go back to the editor.
func (m *Model) toggleChatFocus() tea.Cmd {
	if m.chat.open && m.focus == focusChat {
		m.focus = focusEditor
		return nil
	}
	if !m.chat.open {
		m.chat.open = true
		m.chatOpened()
	}
	m.focus = focusChat
	return m.ensureChat()
}

// ensureChat starts the agent if it is not running.
func (m *Model) ensureChat() tea.Cmd {
	p := m.chat
	if p.c != nil && (p.state == chatStarting || p.state == chatReady) {
		return nil
	}
	if p.agent.ID == "" {
		p.agent = m.aiAgent
		if _, ok := ai.AgentByID(m.cfg.AIAgent); !ok && m.cfg.AIAgent != "" {
			p.add(roleInfo, fmt.Sprintf("unknown ai_agent %q — using %s", m.cfg.AIAgent, p.agent.Name))
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		dir = os.TempDir()
	}
	p.gen++
	p.state = chatStarting
	p.needAuth = false // a refusal of this connection sets it again
	p.c = startChat(p.agent, ai.Options{Dir: dir, Model: m.cfg.AIModel, Effort: m.cfg.AIEffort})
	return waitChat(p.c, p.gen)
}

// newChat ends the conversation and starts a fresh one — which also resets
// the agent's own memory of it, since that lives in the agent's session.
//
// The conversation being ended is saved first, so ⟲ new never loses one; it
// is then among the recent ones the empty pane offers.
func (m *Model) newChat() tea.Cmd {
	if m.chatSave() {
		m.log(logInfo, "saved the assistant conversation — reopen it from the empty pane or Recent conversations")
	}
	return m.resetChat()
}

// resetChat clears the pane and starts a fresh agent session, WITHOUT saving
// what was there. newChat saves first; chatDeleteLive deliberately does not.
// Forgetting the archive id is what keeps a later save from writing the old
// conversation's file again.
func (m *Model) resetChat() tea.Cmd {
	p := m.chat
	p.close()
	p.c, p.state, p.streaming, p.pending = nil, chatIdle, false, ""
	p.msgs, p.first, p.apiSent, p.top, p.follow = nil, true, false, 0, true
	p.archiveID, p.archiveStart = "", time.Time{}
	m.chatLoadRecent()
	return m.ensureChat()
}

// switchAgent starts a new conversation with a different backend.
func (m *Model) switchAgent(a ai.Agent) tea.Cmd {
	if a.ID != m.chat.agent.ID {
		m.chat.endSignIn() // a sign-in belongs to the agent being left
	}
	m.chat.agent = a
	return m.newChat()
}

// chatStop asks the agent to stop the answer in flight.
func (m *Model) chatStop() {
	if m.chat.c != nil && m.chat.c.Cancel() {
		m.chat.add(roleInfo, "— stopping…")
	}
}

// ---------------------------------------------------------------------------
// Events
// ---------------------------------------------------------------------------

// chatEvent lands one event from the agent and re-arms the wait.
func (m *Model) chatEvent(msg chatEventMsg) tea.Cmd {
	p := m.chat
	if msg.gen != p.gen || p.c == nil {
		return nil
	}
	e := msg.ev
	switch e.Kind {
	case ai.EventReady:
		p.state, p.models, p.modelID, p.effort = chatReady, e.Models, e.ModelID, e.Effort
		p.needAuth = false
		if p.pending != "" {
			prompt := p.pending
			p.pending = ""
			m.chatSend(prompt)
		}
	case ai.EventEffort:
		// Silent in the transcript: a change the user made is noted by
		// chatEffortSet, and one a model switch made shows in the header —
		// a line for each would say the same thing twice.
		p.effort = e.Effort
	case ai.EventText:
		p.appendAgent(e.Text)
	case ai.EventTool:
		p.add(roleTool, "⚙ "+e.Text)
	case ai.EventNote:
		p.add(roleNote, e.Text)
	case ai.EventTurnDone:
		// streaming=false is also what makes the next chunk start a new
		// message rather than extend this answer
		p.streaming = false
		switch {
		case e.Err != nil:
			p.add(roleErr, e.Err.Error())
			// a credential revoked mid-conversation refuses the turn, not
			// the handshake; the ⎆ chip is offered the same way
			p.needAuth = isAuthRefusal(e.Err)
		case e.StopReason == "cancelled":
			p.add(roleInfo, "— stopped")
		}
		m.chatSave()
		m.catsAfterTransition()
	case ai.EventExit:
		p.streaming = false
		p.state = chatDead
		if e.Err != nil {
			p.add(roleErr, e.Err.Error())
			p.needAuth = isAuthRefusal(e.Err)
			// When dbc can sign in, the ⎆ chip under this is the next step
			// and a question already asked waits for it; ⟲ new would only
			// be refused again.
			switch {
			case !p.offerSignIn():
				p.add(roleInfo, "click ⟲ new to try again")
			case p.pending != "":
				p.add(roleInfo, "your question goes out once you are signed in")
			}
		}
		m.chatSave() // an answer cut off by the exit is still worth keeping
		m.catsAfterTransition()
		return nil // nothing more will come from this connection
	}
	return waitChat(p.c, p.gen)
}

func (m *Model) chatModelSet(msg chatModelSetMsg) tea.Cmd {
	p := m.chat
	if msg.gen != p.gen {
		return nil
	}
	if msg.err != nil {
		p.add(roleErr, "could not switch model: "+msg.err.Error())
		return nil
	}
	p.modelID = msg.id
	p.add(roleInfo, "model: "+p.modelName())
	return nil
}

func (m *Model) chatEffortSet(msg chatEffortSetMsg) tea.Cmd {
	p := m.chat
	if msg.gen != p.gen {
		return nil
	}
	if msg.err != nil {
		p.add(roleErr, "could not set effort: "+msg.err.Error())
		return nil
	}
	// EventEffort carries the same state and may land after this; setting
	// it here keeps the header and this line in agreement meanwhile.
	p.effort.Current = msg.value
	p.add(roleInfo, "effort: "+p.effort.Name())
	return nil
}

func (p *chatPane) add(role chatRole, text string) {
	p.msgs = append(p.msgs, chatMsg{role: role, text: text})
}

// appendAgent adds a streamed chunk to the answer being written, starting
// one if the last message is not an open answer.
func (p *chatPane) appendAgent(text string) {
	if n := len(p.msgs); n > 0 && p.msgs[n-1].role == roleAgent && p.streaming {
		p.msgs[n-1].text += text
		return
	}
	p.add(roleAgent, text)
}

func (p *chatPane) modelName() string {
	for _, md := range p.models {
		if md.ID == p.modelID {
			return md.Name
		}
	}
	return p.modelID
}

// effortLabel is the level in force, by name, or "" when the model offers
// no effort setting.
func (p *chatPane) effortLabel() string {
	if !p.effort.Offered() || p.effort.Current == "" {
		return ""
	}
	return p.effort.Name()
}

// chatTitle is the pane's title chip, fitted to w cells.
//
// The pane is narrow by default (a side pane next to the editor) and model
// names are long ("Claude Sonnet 5.5"), so the full title rarely fits, and
// plain truncation would cut its end — the effort, the part that changes
// how each answer is made and billed. So with an effort it sheds words in
// order of how little they say, and then shortens the model, not the level:
//
//	✦ Copilot · Claude Sonnet 5.5 · high effort ▾   everything
//	✦ Copilot · Claude Sonnet 5.5 · high ▾          "effort" — the menu says it
//	✦ Claude Sonnet 5.5 · high ▾                    the agent — rarely changed
//	✦ Claude Son… · high ▾                          the model, shortened
//
// Without an effort the title is what it always was, agent and model,
// truncated when it must be — keeping the ▾ that says it opens a menu.
func chatTitle(agent, model, effort string, w int) string {
	title := func(parts ...string) string {
		var keep []string
		for _, s := range parts {
			if s != "" {
				keep = append(keep, s)
			}
		}
		return "✦ " + strings.Join(keep, " · ") + " ▾"
	}
	if effort == "" {
		t := title(agent, model)
		if width(t) <= w {
			return t
		}
		return truncate(strings.TrimSuffix(t, " ▾"), w-2) + " ▾"
	}
	for _, t := range []string{title(agent, model, effort+" effort"), title(agent, model, effort), title(model, effort)} {
		if width(t) <= w {
			return t
		}
	}
	// What is left for the model once the rest is drawn; under a few cells
	// a shortened name says nothing, and the whole title is cut instead.
	if room := w - width(title("", effort)) - width(" · "); model != "" && room >= 4 {
		return title(truncate(model, room), effort)
	}
	return truncate(strings.TrimSuffix(title(model, effort), " ▾"), w-2) + " ▾"
}

// ---------------------------------------------------------------------------
// Asking
// ---------------------------------------------------------------------------

// chatContext gathers what the next question may carry — the rules (which
// statement is "this query", when its result or error comes along, which
// tables' schema goes) are workspace.ChatContext's, shared with the browser
// UI so the two cannot send the assistant different things. What the TUI
// adds is its grid's view of the result: hidden columns stay out, and a
// header sort's order goes along.
//
// A result tab shared with the assistant (resulttabs.go) goes with every
// question on its connection, whether or not it is the tab on screen — so
// its view goes too: the grid on screen's, and, when the shared tab is
// another, that tab's parked grid's. The workspace matches each view to a
// result by GridView.Result; without the parked one, columns the user hid
// in the shared tab would reach the model.
//
// AFTER A SCRIPT RUN the question is about the script. dbc web asks about
// a script from its script tab, whose editor holds the source; the TUI's
// scripts go to $EDITOR, so its editor holds SQL that has nothing to do
// with the script. Instead, while the last run on the connection was a
// script (workspace.LastScript) the question goes as dbc web's script tab
// sends it — workspace.ScriptChatContext with the file's source: the
// script as Go, the configured connections, the tables its SQL names, its
// error or shown result, and once per conversation the sdb API.
//
// It lasts until the user is back in the editor: an edit there or a caret
// move since the script started (editor.Touched) makes the statement
// under the caret "this query" again, as does running one (the workspace
// then forgets the script). Without that yield, a user who ran a script
// and then typed a query to ask about would have the script answered
// instead — the chip shows which one goes.
//
//	last run on conn ── a statement / none ─────────────► ChatContext(editor)
//	                 └─ a script ─┬─ editor touched since ─► ChatContext(editor)
//	                              └─ not touched ─────────► ScriptChatContext(file)
func (m *Model) chatContext(question string) (ctx ai.Context, refs []db.TableRef) {
	views := []workspace.GridView{gridView(m.grid)}
	if g := m.sharedParkedGrid(); g != nil {
		views = append(views, gridView(g))
	}
	if path := m.ws.LastScript(); path != "" && !m.editor.Touched() {
		ctx, refs = m.ws.ScriptChatContext(question, filepath.Base(path), m.chat.scriptSource(path), views...)
		return m.chat.withAPI(ctx), refs
	}
	return m.ws.ChatContext(question, m.editorState(), views...)
}

// withAPI adds the sdb API summary to a script question's context when
// this conversation has not been sent it yet (ai.Context.ScriptAPI). The
// send (finishSubmit marks it sent) and the chip's forecast both get their
// context from chatContext, so the chip says "sdb API" exactly when the
// question would carry it — dbc web's rule (web assistant.withAPILocked).
func (p *chatPane) withAPI(ctx ai.Context) ai.Context {
	if ctx.Script != "" && !p.apiSent {
		// the pipeline plugins ride along: a script builds pipelines from
		// them, and a plugin file (a script tab too) is written against
		// their shape — the user's own plugins included
		ctx.ScriptAPI = sdbapi.Summary() + "\n" + pipeline.Summary()
	}
	return ctx
}

// scriptFile is a script's source as last read, with the file's size and
// modification time then.
type scriptFile struct {
	path string
	size int64
	mod  time.Time
	text string
}

// scriptSource is the source of the script at path, for a question about
// it. The chip builds a context every frame, so the file is read again
// only when its size or modification time has changed — a stat per frame
// rather than a read — which still picks up an edit made outside dbc (a
// second pane's editor) before the next question. A file that cannot be
// read (trashed since it ran) gives "": the question still carries the
// run's error or result, under the script's name.
func (p *chatPane) scriptSource(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		p.script = scriptFile{}
		return ""
	}
	c := &p.script
	if c.path == path && c.size == fi.Size() && c.mod.Equal(fi.ModTime()) {
		return c.text
	}
	b, err := os.ReadFile(path)
	if err != nil {
		p.script = scriptFile{}
		return ""
	}
	*c = scriptFile{path: path, size: fi.Size(), mod: fi.ModTime(), text: string(b)}
	return c.text
}

// gridView is a grid's view of its result as the assistant's data rule
// needs it; a grid with no result has none (SortCol -1).
func gridView(g *grid) workspace.GridView {
	if g.res == nil {
		return workspace.GridView{SortCol: -1}
	}
	return workspace.GridView{
		Result: g.res, Hidden: g.HiddenCols(),
		SortCol: g.sortCol, SortDesc: g.sortDesc, Order: g.order, Filter: g.applied,
	}
}

// askAbout opens the assistant with a question drafted in the composer —
// not sent, so the user can add to it first.
func (m *Model) askAbout(question string) tea.Cmd {
	cmd := m.toggleChatFocus()
	if m.focus != focusChat { // it was already focused and toggled away
		m.focus = focusChat
	}
	m.chat.input.SetText(question)
	m.chat.input.move(pos{0, len([]rune(question))}, false)
	return cmd
}

// chatSubmit sends what is in the composer.
func (m *Model) chatSubmit() tea.Cmd {
	p := m.chat
	q := strings.TrimSpace(p.input.Text())
	if q == "" {
		return nil
	}
	if p.streaming {
		m.log(logWarn, "the assistant is still answering — Ctrl+K stops it")
		return nil
	}
	p.input.SetText("")
	p.add(roleUser, q)
	p.follow = true
	var ctx ai.Context
	var refs []db.TableRef
	if p.attach {
		ctx, refs = m.chatContext(q)
	}

	// ensureChat may start the agent, which bumps the generation; the
	// lookup is tagged with the generation it will be sent on
	cmd := m.ensureChat()
	if len(refs) == 0 {
		m.finishSubmit(q, ctx)
		return cmd
	}
	// in flight from here, lookup included — see the diagram at the top
	p.streaming = true
	return tea.Batch(cmd, m.schemaCmd(p.gen, q, ctx, refs))
}

// schemaCmd looks up the columns of the tables a question involves —
// workspace.LookupColumns, the lookup the browser UI makes too.
func (m *Model) schemaCmd(gen int, question string, ctx ai.Context, refs []db.TableRef) tea.Cmd {
	ws := m.ws
	return func() tea.Msg {
		cols, err := ws.LookupColumns(refs)
		return chatSchemaMsg{gen: gen, question: question, ctx: ctx, cols: cols, err: err}
	}
}

// chatSchema lands a lookup and sends the question it was for.
func (m *Model) chatSchema(msg chatSchemaMsg) tea.Cmd {
	p := m.chat
	if msg.gen != p.gen {
		return nil // ⟲ new or an agent switch since: that conversation is gone
	}
	// The question still goes when the lookup failed, without schema, and
	// the transcript says why rather than letting the model's guessed
	// columns look like dbc's facts. The rule is workspace.AttachColumns',
	// shared with the browser UI.
	ctx, failed := workspace.AttachColumns(msg.ctx, msg.cols, msg.err)
	if failed != "" {
		p.add(roleInfo, failed)
	}
	if p.state == chatDead {
		// the agent exited while the lookup ran; its exit is already in the
		// transcript, and ⟲ new starts over
		p.streaming = false
		if p.offerSignIn() {
			// ...unless it was refused for lack of sign-in: then the
			// question waits for the sign-in, as one queued before the
			// refusal does (finishSubmit queues it, since not ready)
			m.finishSubmit(msg.question, ctx)
			p.streaming = false
			p.add(roleInfo, "your question goes out once you are signed in")
		}
		return nil
	}
	m.finishSubmit(msg.question, ctx)
	return nil
}

// finishSubmit builds the prompt and hands it to the agent, or queues it
// until the handshake completes.
func (m *Model) finishSubmit(question string, ctx ai.Context) {
	p := m.chat
	if ctx.ScriptAPI != "" {
		p.apiSent = true
	}
	prompt := ai.Build(question, ctx, p.first)
	p.first = false
	p.add(roleNote, "▤ "+prompt.Note)
	p.follow = true
	if p.state != chatReady {
		p.pending = prompt.Text
		p.streaming = true
		return
	}
	m.chatSend(prompt.Text)
}

// chatSend hands a prompt to the agent.
func (m *Model) chatSend(text string) {
	p := m.chat
	if err := p.c.Send(text); err != nil {
		p.streaming = false
		if errors.Is(err, ai.ErrBusy) {
			p.add(roleInfo, "still answering the last question")
			return
		}
		p.add(roleErr, err.Error())
		return
	}
	p.streaming = true
	m.catsAfterTransition()
}

// ---------------------------------------------------------------------------
// Keys and mouse
// ---------------------------------------------------------------------------

func (m *Model) chatKey(k tea.KeyPressMsg) tea.Cmd {
	p := m.chat
	switch k.String() {
	case "enter":
		return m.chatSubmit()
	case "esc":
		m.focus = focusEditor
		return nil
	case "pgup":
		p.scroll(-max(p.transcript.H-1, 1))
		return nil
	case "pgdown":
		p.scroll(max(p.transcript.H-1, 1))
		return nil
	}
	p.input.HandleKey(k)
	return nil
}

func (p *chatPane) scroll(n int) {
	maxTop := max(p.total-p.transcript.H, 0)
	if p.follow {
		p.top = maxTop
	}
	p.top = max(0, min(p.top+n, maxTop))
	p.follow = p.top >= maxTop
}

func (m *Model) chatClick(x, y, n int, shift bool) tea.Cmd {
	p := m.chat
	switch {
	case p.closeBtn.Contains(x, y):
		return m.toggleChat()
	case p.newBtn.Contains(x, y):
		return m.newChat()
	case p.stopBtn.Contains(x, y):
		m.chatStop()
		return nil
	case p.modelChip.Contains(x, y):
		m.openModelMenu(p.modelChip.X, p.modelChip.Y+1)
		return nil
	case p.attachChip.Contains(x, y):
		p.attach = !p.attach
		return nil
	case p.sendBtn.Contains(x, y):
		return m.chatSubmit()
	case p.inputR.Contains(x, y):
		p.input.Click(x, y, n, shift)
		m.drag.kind = dragChatInput
		return nil
	}
	for _, t := range p.targets {
		if t.r.Contains(x, y) {
			return m.chatTargetPress(t)
		}
	}
	return nil
}

func (m *Model) chatTargetPress(t chatTarget) tea.Cmd {
	switch t.kind {
	case targetInsert:
		code := strings.TrimRight(t.text, "\n")
		m.editor.Insert(code)
		m.focus = focusEditor
		m.drag.follow = true
		m.logf(logOk, "inserted the assistant's SQL at the caret — %s", preview(code))
		return nil
	case targetCopyCode:
		return m.copyString(t.text, "the code block")
	case targetCopyReply:
		return m.copyString(t.text, "the reply")
	case targetOpenSaved:
		return m.chatOpenSaved(t.text)
	case targetAllSaved:
		m.openRecentChats()
		return nil
	case targetFoldRecent:
		// the next frame draws the pane folded (or not); a target's press
		// needs no other redraw
		m.chat.recentFolded = !m.chat.recentFolded
		return nil
	case targetSignIn:
		return m.chatSignIn()
	case targetCopySignInCode:
		return m.copyString(t.text, "the sign-in code")
	case targetOpenURL:
		openURL(t.text)
		return nil
	case targetSignInCancel:
		m.chatSignInCancel()
		return nil
	}
	return nil
}

func (m *Model) chatHover(x, y int) {
	p := m.chat
	p.hover = -1
	for i, t := range p.targets {
		if t.r.Contains(x, y) {
			p.hover = i
		}
	}
}

// openModelMenu lists the agent's models, the model's effort levels, and
// the other installed agents.
func (m *Model) openModelMenu(x, y int) {
	p := m.chat
	var items []menuItem
	if len(p.models) > 0 {
		items = append(items, heading("model"))
		for _, md := range p.models {
			id := md.ID
			label := "  " + md.Name
			if id == p.modelID {
				label = "● " + md.Name
			}
			items = append(items, menuItem{label: label, key: md.Usage, act: func(m *Model) tea.Cmd {
				c, gen := m.chat.c, m.chat.gen
				return func() tea.Msg { return chatModelSetMsg{gen: gen, id: id, err: c.SetModel(id)} }
			}})
		}
	}
	// Only the model in force's levels: they differ by model, and a model
	// without the setting gets no section rather than an empty one.
	if p.effort.Offered() {
		items = append(items, heading("effort"))
		for _, l := range p.effort.Levels {
			v, name := l.Value, l.Name
			if name == "" {
				name = v
			}
			label := "  " + name
			if v == p.effort.Current {
				label = "● " + name
			}
			items = append(items, menuItem{label: label, act: func(m *Model) tea.Cmd {
				c, gen := m.chat.c, m.chat.gen
				return func() tea.Msg { return chatEffortSetMsg{gen: gen, value: v, err: c.SetEffort(v)} }
			}})
		}
	}
	items = append(items, heading("assistant"))
	for _, a := range ai.Agents() {
		a := a
		label := "  " + a.Name
		if a.ID == p.agent.ID {
			label = "● " + a.Name
		}
		why := ""
		if !a.Installed() {
			why = a.Name + " is not installed — " + a.Install
		}
		items = append(items, menuItem{label: label, why: why, key: a.Binary,
			act: func(m *Model) tea.Cmd { return m.switchAgent(a) }})
	}
	m.openMenu(x, y, items)
}

// openChatMenu is the transcript's context menu.
func (m *Model) openChatMenu(x, y int) {
	p := m.chat
	last := ""
	for i := len(p.msgs) - 1; i >= 0; i-- {
		if p.msgs[i].role == roleAgent {
			last = p.msgs[i].text
			break
		}
	}
	noReply := ""
	if last == "" {
		noReply = "no reply to copy yet"
	}
	noConversation := ""
	if len(p.msgs) == 0 && p.archiveID == "" {
		noConversation = "no conversation to delete"
	}
	agent := p.agent
	if agent.ID == "" {
		agent = m.aiAgent
	}
	noSignIn := ""
	if !agent.CanSignIn() {
		noSignIn = "dbc cannot sign in to " + agent.Name + " — " + agent.Auth
	}
	m.openMenu(x, y, []menuItem{
		{label: "Copy last reply", why: noReply, act: func(m *Model) tea.Cmd { return m.copyString(last, "the reply") }},
		{label: "Copy conversation", act: func(m *Model) tea.Cmd { return m.copyString(p.transcriptText(), "the conversation") }},
		heading(""),
		{label: "⟲ New conversation", act: func(m *Model) tea.Cmd { return m.newChat() }},
		{label: "Recent conversations…", act: func(m *Model) tea.Cmd { m.openRecentChats(); return nil }},
		{label: "Delete this conversation", why: noConversation,
			act: func(m *Model) tea.Cmd { return m.chatDeleteLive() }},
		{label: "Model, effort and assistant…", act: func(m *Model) tea.Cmd { m.openModelMenu(x, y); return nil }},
		// Always offered for an agent dbc can sign in to, not only after a
		// refusal: it is also how to check which account is signed in, and
		// a signed-in account just gets "already signed in as …".
		{label: signInMenuLabel(agent), why: noSignIn, act: func(m *Model) tea.Cmd { return m.chatSignIn() }},
	})
}

// transcriptText is the conversation as plain text.
func (p *chatPane) transcriptText() string {
	var b strings.Builder
	for _, msg := range p.msgs {
		switch msg.role {
		case roleUser:
			b.WriteString("> " + msg.text + "\n\n")
		case roleAgent:
			b.WriteString(msg.text + "\n\n")
		default:
			b.WriteString("  " + msg.text + "\n")
		}
	}
	return b.String()
}

// ---------------------------------------------------------------------------
// Drawing
// ---------------------------------------------------------------------------

// chatRow is one visual row of the transcript.
type chatRow struct {
	segs []seg
	fill Style // background across the row (code blocks)
	hasF bool
	tgts []rowTarget
}

type seg struct {
	text string
	st   Style
}

// rowTarget is a clickable span within a row, in columns.
type rowTarget struct {
	x0, x1 int
	kind   targetKind
	text   string
}

// drawChat draws the pane and returns the composer's caret when visible.
func (m *Model) drawChat(c *Canvas, r Rect) *caret {
	p := m.chat
	st := m.st
	focused := m.focus == focusChat
	s := c.Sub(r)
	s.Fill(st.base)
	border, ts := st.border, st.title
	if focused {
		border, ts = st.borderFocus, st.titleFocus
	}
	s.Box(border, "", ts)
	in := c.Sub(r.Inset(1))
	W := in.W()

	// header: agent · model · effort ▾ …… ⟲ new ✕
	name := p.agent.Name
	if name == "" {
		name = m.aiAgent.Name
	}
	title := chatTitle(name, p.modelName(), p.effortLabel(), W-14)
	p.modelChip = chip(s, 2, 0, " "+title+" ", onBg(ts, st.base))
	p.closeBtn = chip(s, r.W-5, 0, " ✕ ", st.err.Bold())
	p.newBtn = chip(s, r.W-12, 0, " ⟲ new ", st.muted)

	// status line
	status, sst := "", st.muted
	p.stopBtn = Rect{}
	switch {
	case p.signState == signInStarting:
		status, sst = "starting GitHub sign-in…", st.warn
	case p.signState == signInWaiting:
		status, sst = "waiting on GitHub — code "+p.signCode, st.warn
	case p.state == chatStarting:
		status = "connecting to " + name + "…"
	case p.streaming:
		status, sst = "thinking…", st.warn
	case p.state == chatDead:
		status, sst = "not connected", st.err
	case p.state == chatIdle:
		status = "starts on your first question"
	}
	if status != "" {
		in.Put(0, 0, status, sst.Italic())
		if p.streaming {
			p.stopBtn = chip(in, W-9, 0, " ■ stop ", st.buttonStop)
		}
	}

	// composer, sized to its content (1–6 rows)
	inH := max(1, min(len(p.input.lines), 6))
	composerY := in.H() - inH

	// context chip. It wraps onto a second row rather than truncating: the
	// end of the note is where "(1 column hidden)" and the ai_rows hint
	// sit, and a chip that cuts off what is left out of the context would
	// defeat the chip. Two rows at most, the second truncated, so a long
	// schema list cannot eat the transcript; the continuation is indented
	// under the note, clear of the checkbox.
	note := "context off — question only"
	if p.attach {
		ctx, _ := m.chatContext(p.input.Text())
		note = strings.TrimPrefix(ai.Build("", ctx, false).Note, "sent: ")
		note = "with: " + note
	}
	box := "[✓] "
	if !p.attach {
		box = "[ ] "
	}
	chipLines := wrap(note, W-width(box))
	if len(chipLines) > 2 {
		chipLines = []string{chipLines[0], strings.Join(chipLines[1:], "")}
	}
	chipY := composerY - len(chipLines)
	p.transcript = Rect{in.Rect().X, in.Rect().Y + 1, W, max(chipY-1, 0)}
	p.attachChip = Rect{}
	for i, line := range chipLines {
		lead := box
		if i > 0 {
			lead = strings.Repeat(" ", width(box))
		}
		r := chip(in, 0, chipY+i, truncate(lead+strings.TrimRight(line, " "), W), st.muted)
		if i == 0 {
			p.attachChip = r
		} else { // the click target covers every row the chip spans
			p.attachChip.W = max(p.attachChip.W, r.W)
			p.attachChip.H++
		}
	}

	inputS := in.Sub(Rect{0, composerY, W - 8, inH})
	p.inputR = inputS.Rect()
	cx, cy, ok := p.input.Draw(inputS, st, st.raised, [2]int{}, true)
	p.sendBtn = chip(in, W-7, composerY+inH-1, " ⏎ send", pick(p.input.Empty(), st.button.Dim(), st.buttonHot))

	// transcript, its SQL colored as the active connection reads strings
	p.dialect = m.ws.Dialect()
	rows := p.layoutRows(st, W-1)
	p.total = len(rows)
	th := p.transcript.H
	maxTop := max(len(rows)-th, 0)
	if p.follow {
		p.top = maxTop
	}
	p.top = min(p.top, maxTop)
	p.targets = p.targets[:0]
	ts2 := c.Sub(p.transcript)
	if len(p.msgs) == 0 {
		hint := []string{
			"Ask about the query in the editor or the result in the grid.",
			"",
			"The query, any error, and the columns of the tables it or your question " +
				"names go with each question. Result rows go only " +
				"on connections with ai_rows = true (up to ai_context_rows of them), " +
				"in the grid's sort order and without its hidden columns.",
			"",
			"After a script run (^O) questions are about the script — its source, " +
				"its error or shown result — until you are back in the editor.",
			"",
			"SQL in answers gets ⤓ insert, which puts it in the editor.",
			"",
			"Enter sends · Alt+Enter adds a line · Ctrl+K stops an answer · " +
				"Esc returns to the editor",
		}
		y := 1
		// Saved conversations come first when there are any: a returning
		// user reaches for them, and the hint below is for someone new.
		y = p.drawRecent(m, ts2, y, W-1)
		for _, h := range hint {
			for _, line := range wrap(h, W-3) {
				ts2.Put(1, y, line, st.muted)
				y++
			}
		}
	}
	for y := 0; y < th && p.top+y < len(rows); y++ {
		row := rows[p.top+y]
		if row.hasF {
			ts2.Sub(Rect{0, y, W - 1, 1}).Fill(row.fill)
		}
		x := 0
		for _, sg := range row.segs {
			x = ts2.Put(x, y, sg.text, sg.st)
		}
		for _, t := range row.tgts {
			abs := Rect{p.transcript.X + t.x0, p.transcript.Y + y, t.x1 - t.x0, 1}
			idx := len(p.targets)
			p.targets = append(p.targets, chatTarget{r: abs, kind: t.kind, text: t.text})
			if idx == p.hover {
				c.Sub(abs).Restyle(func(s Style) Style { return st.buttonHover })
			}
		}
	}
	if len(rows) > th {
		drawVBar(c.Sub(Rect{p.transcript.X + W - 1, p.transcript.Y, 1, th}), st, p.top, th, len(rows))
	}

	if ok {
		return &caret{cx, cy}
	}
	return nil
}

// drawRecent offers the most recent saved conversations in the empty pane,
// as clickable rows starting at row y, and returns the row after them.
//
//	▾ recent conversations                  ▸ recent conversations · 12
//	◷ why is this slow?     15:04 · 4 msgs
//	◷ count adoptions…     Sep 21 · 6 msgs   Ask about the query in the …
//	  all 12 recent…
//
// The header is itself a target that folds the rows away (recentFolded),
// as dbc web's header does: someone who never reopens old conversations
// gets the hints back at the top. Folded, the header keeps the count, so
// the list is out of the way but not forgotten. The fold is saved with the
// TUI's layout (userdata.Layout.ChatRecentFolded) for the next run.
//
// Rows below the pane's bottom are neither drawn nor made clickable, so a
// short pane cannot leave a target where nothing is visible.
func (p *chatPane) drawRecent(m *Model, s Surface, y, w int) int {
	chats := p.otherRecent()
	if len(chats) == 0 {
		return y
	}
	st := m.st
	h := s.H()
	put := func(x int, text string, style Style) {
		if y < h {
			s.Put(x, y, text, style)
		}
	}
	// target registers a clickable span on row y. The hover fill is laid
	// down before the row's text, which then draws over it — so the whole
	// span lights up, as a transcript chip does.
	target := func(x0, x1 int, kind targetKind, text string) {
		if y >= h || x1 <= x0 {
			return
		}
		if len(p.targets) == p.hover {
			s.Sub(Rect{x0, y, x1 - x0, 1}).Fill(st.buttonHover)
		}
		abs := Rect{s.Rect().X + x0, s.Rect().Y + y, x1 - x0, 1}
		p.targets = append(p.targets, chatTarget{r: abs, kind: kind, text: text})
	}
	head := "▾ recent conversations"
	if p.recentFolded {
		head = fmt.Sprintf("▸ recent conversations · %d", len(chats))
	}
	target(1, 1+width(head), targetFoldRecent, "")
	put(1, head, st.accent.Bold())
	y++
	if p.recentFolded {
		return y + 1
	}
	for _, c := range chats[:min(len(chats), recentInPane)] {
		// The title gets what the detail leaves, less "◷ " before it and a
		// gap after. The detail sheds parts until the title keeps at least
		// minTitle columns — see chatRowDetails for the order.
		const minTitle = 12
		var detail string
		room := w - 3
		for _, parts := range m.chatRowDetails(c) {
			detail = strings.Join(parts, " · ")
			room = w - 3
			if detail != "" {
				room -= width(detail) + 1
			}
			if room >= minTitle {
				break
			}
		}
		title := truncate(chatRowTitle(c), room)
		target(1, w, targetOpenSaved, c.ID)
		put(1, "◷ "+title, st.chatUser)
		if detail != "" {
			put(w-width(detail), detail, st.muted)
		}
		y++
	}
	if len(chats) > recentInPane {
		label := fmt.Sprintf("  all %d recent…", len(chats))
		target(1, 1+width(label), targetAllSaved, "")
		put(1, label, st.muted)
		y++
	}
	return y + 1
}

// laidMsg is one message's rows, with everything they were laid out from:
// they are reused while all of it still holds.
type laidMsg struct {
	role    chatRole
	text    string
	w       int
	pal     theme.Palette
	dialect sqlsplit.Dialect
	lead    bool // a blank row before it: a question after the first message
	chip    bool // the reply's ⧉ copy row after it: an answer not still streaming
	rows    []chatRow
}

// layoutRows turns the transcript into visual rows for a width.
//
// It runs on every frame the assistant is open — each pointer motion, and
// each streamed chunk of an answer — and laying the whole transcript out
// again each time (every message wrapped, every code block lexed) cost
// ~8 ms a frame on a 60-answer conversation (N-278). So each message's
// rows are kept (laid) and laid out again only when what they depend on
// changed: its text (a streamed chunk makes the answer's a new string),
// the width, the palette, the dialect its SQL is colored as, or where it
// sits. While an answer streams, only that answer is laid out again.
//
// A kept text is compared with ==, which for the same string — the usual
// case, an unchanged message — is a pointer check, not a byte walk.
func (p *chatPane) layoutRows(st styles, w int) []chatRow {
	if len(p.laid) > len(p.msgs) {
		p.laid = p.laid[:len(p.msgs)] // a new conversation: msgs started over
	}
	rows := p.flat[:0]
	for i, msg := range p.msgs {
		want := laidMsg{
			role: msg.role, text: msg.text, w: w, pal: st.pal, dialect: p.dialect,
			lead: msg.role == roleUser && i > 0,
			chip: msg.role == roleAgent && !(i == len(p.msgs)-1 && p.streaming),
		}
		if i == len(p.laid) {
			p.laid = append(p.laid, laidMsg{})
		}
		if lm := &p.laid[i]; !lm.same(want) {
			want.rows = p.msgRows(st, msg, want, w)
			*lm = want
		}
		rows = append(rows, p.laid[i].rows...)
	}
	rows = append(rows, p.signInRows(st)...)
	p.flat = rows
	return rows
}

// same reports whether l was laid out from what want describes.
func (l *laidMsg) same(want laidMsg) bool {
	return l.role == want.role && l.text == want.text && l.w == want.w &&
		l.pal == want.pal && l.dialect == want.dialect &&
		l.lead == want.lead && l.chip == want.chip
}

// msgRows lays out one message: its rows as layoutRows used to make them
// in its loop, now made only when the message's laidMsg changed.
func (p *chatPane) msgRows(st styles, msg chatMsg, at laidMsg, w int) []chatRow {
	var rows []chatRow
	switch msg.role {
	case roleUser:
		if at.lead {
			rows = append(rows, chatRow{})
		}
		for j, line := range wrap(msg.text, w-2) {
			pre := "  "
			if j == 0 {
				pre = "❯ "
			}
			rows = append(rows, chatRow{segs: []seg{{pre, st.chatUser}, {line, st.chatUser}}})
		}
	case roleAgent:
		rows = append(rows, p.agentRows(st, msg.text, w)...)
		if at.chip {
			rows = append(rows, chatRow{
				segs: []seg{{"⧉ copy reply", st.muted}},
				tgts: []rowTarget{{0, 12, targetCopyReply, msg.text}},
			})
		}
	case roleTool, roleNote:
		for _, line := range wrap(msg.text, w) {
			rows = append(rows, chatRow{segs: []seg{{line, st.chatTool}}})
		}
	case roleInfo:
		for _, line := range wrap(msg.text, w) {
			rows = append(rows, chatRow{segs: []seg{{line, st.muted.Italic()}}})
		}
	case roleErr:
		for _, line := range wrap(msg.text, w) {
			rows = append(rows, chatRow{segs: []seg{{line, st.err}}})
		}
	}
	return rows
}

// agentRows renders an answer: paragraphs wrapped, `inline code` and
// **bold** styled, headings in the accent, and fenced code blocks on their
// own surface with ⤓ insert and ⧉ copy chips in their header row.
func (p *chatPane) agentRows(st styles, text string, w int) []chatRow {
	var rows []chatRow
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if fence, ok := strings.CutPrefix(strings.TrimSpace(line), "```"); ok {
			lang := strings.TrimSpace(fence)
			var code []string
			j := i + 1
			for ; j < len(lines); j++ {
				if strings.HasPrefix(strings.TrimSpace(lines[j]), "```") {
					break
				}
				code = append(code, lines[j])
			}
			i = j
			body := strings.Join(code, "\n")
			rows = append(rows, codeHeader(st, lang, body, w))
			// The block is lexed whole, not line by line: a Go raw string,
			// a Python docstring or a /* comment */ spans lines. Each
			// wrapped part then picks its colors by its byte offset into
			// body, which works because wrap only splits — its parts
			// concatenate back to the line exactly.
			kinds := codeKinds(lang, body, p.dialect)
			off := 0
			for _, cl := range code {
				at := off
				for _, part := range wrap(cl, w-2) {
					segs := append([]seg{{" ", st.chatCode}}, codeSegs(st, part, kinds, at)...)
					rows = append(rows, chatRow{segs: segs, fill: st.chatCode, hasF: true})
					at += len(part)
				}
				off += len(cl) + 1 // the newline Join put back
			}
			continue
		}
		style := st.chatAgent
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			line = strings.TrimLeft(trimmed, "# ")
			style = st.accent.Bold()
		}
		if trimmed == "" {
			rows = append(rows, chatRow{})
			continue
		}
		inCode, inBold := false, false
		for _, part := range wrap(line, w) {
			var segs []seg
			segs, inCode, inBold = inline(part, style, st, inCode, inBold)
			rows = append(rows, chatRow{segs: segs})
		}
	}
	return rows
}

// codeHeader is a code block's title row: the language, then the chips.
func codeHeader(st styles, lang, body string, w int) chatRow {
	label := lang
	if label == "" {
		label = "code"
	}
	head := chatRow{fill: st.chatCode.WithFg(st.muted.Fg), hasF: true}
	head.segs = append(head.segs, seg{" " + label + " ", st.chatCode.WithFg(st.accent.Fg).Bold()})
	copyX := w - 8
	insX := copyX - 11
	if isSQLLang(lang) && insX > width(label)+3 {
		head.segs = append(head.segs, seg{strings.Repeat(" ", insX-width(label)-2), st.chatCode})
		head.segs = append(head.segs, seg{" ⤓ insert ", st.button})
		head.segs = append(head.segs, seg{" ", st.chatCode})
		head.tgts = append(head.tgts, rowTarget{insX, insX + 10, targetInsert, body})
	} else {
		head.segs = append(head.segs, seg{strings.Repeat(" ", max(copyX-width(label)-2, 1)), st.chatCode})
	}
	head.segs = append(head.segs, seg{" ⧉ copy ", st.button})
	head.tgts = append(head.tgts, rowTarget{copyX, copyX + 8, targetCopyCode, body})
	return head
}

// codeKinds classifies every byte of a code block, or returns nil for a
// language codehl does not highlight. A flat per-byte table (rather than
// walking the span list alongside the wrapped parts) keeps codeSegs a plain
// lookup; code blocks are small, so the table is too.
//
// d is the active connection's dialect, for a SQL block whose tag names no
// engine (codehl.LexDialect).
func codeKinds(lang, body string, d sqlsplit.Dialect) []codehl.Kind {
	spans := codehl.LexDialect(lang, body, d)
	if spans == nil {
		return nil
	}
	kinds := make([]codehl.Kind, len(body))
	for _, s := range spans {
		for i := s.Start; i < s.End; i++ {
			kinds[i] = s.Kind
		}
	}
	return kinds
}

// codeSegs splits part, which starts at byte at of the block, into runs of
// one kind each. Runs break only where a span does, and spans sit on rune
// boundaries, so no rune is ever cut.
func codeSegs(st styles, part string, kinds []codehl.Kind, at int) []seg {
	if kinds == nil || part == "" {
		return []seg{{part, st.chatCode}}
	}
	kindAt := func(i int) codehl.Kind {
		if at+i < len(kinds) {
			return kinds[at+i]
		}
		return codehl.Text
	}
	var segs []seg
	start := 0
	for i := 1; i <= len(part); i++ {
		if i == len(part) || kindAt(i) != kindAt(start) {
			segs = append(segs, seg{part[start:i], codeStyle(st, kindAt(start))})
			start = i
		}
	}
	return segs
}

// codeStyle is the editor's syntax color for a kind, laid on the code
// block's background — so SQL in an answer looks as it will once inserted.
func codeStyle(st styles, k codehl.Kind) Style {
	var s Style
	switch k {
	case codehl.Keyword:
		s = st.synKeyword
	case codehl.String:
		s = st.synString
	case codehl.Number:
		s = st.synNumber
	case codehl.Comment:
		s = st.synComment
	case codehl.Ident:
		s = st.synIdent
	case codehl.Param:
		s = st.synParam
	case codehl.Var:
		s = st.synVar
	default:
		return st.chatCode
	}
	return s.WithBg(st.chatCode.Bg)
}

// isSQLLang reports whether a fence's language tag means SQL. Untagged
// blocks count: models often omit the tag, and in a SQL assistant an
// untagged block is overwhelmingly SQL.
func isSQLLang(lang string) bool {
	switch strings.ToLower(lang) {
	case "", "sql", "postgres", "postgresql", "psql", "mysql", "sqlite", "pgsql", "plpgsql":
		return true
	}
	return false
}

// inline splits one wrapped line into styled segments for `code` and
// **bold**, carrying open spans across wrapped lines of the same paragraph.
func inline(line string, base Style, st styles, inCode, inBold bool) ([]seg, bool, bool) {
	var segs []seg
	var cur strings.Builder
	style := func() Style {
		s := base
		if inCode {
			s = st.chatCode.WithFg(st.warn.Fg)
		}
		if inBold {
			s = s.Bold()
		}
		return s
	}
	flush := func() {
		if cur.Len() > 0 {
			segs = append(segs, seg{cur.String(), style()})
			cur.Reset()
		}
	}
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '`':
			flush()
			inCode = !inCode
		case !inCode && strings.HasPrefix(line[i:], "**"):
			flush()
			inBold = !inBold
			i++
		default:
			cur.WriteByte(line[i])
		}
	}
	flush()
	return segs, inCode, inBold
}
