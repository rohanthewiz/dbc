package web

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/rohanthewiz/rweb"
	"github.com/rohanthewiz/serr"

	"github.com/rohanthewiz/dbc/export"
	"github.com/rohanthewiz/dbc/workspace"
)

// Files the browser downloads, however big, and the "Get more" of a cut result
// that makes one (N-363).
//
//	POST …/ws/:id/rest {act: "fetch-more" | "fetch-all"}
//	     ─► Workspace.FetchRest, landing as a rerun does
//	POST …/ws/:id/rest {act: "export-all", format, cols}
//	     ─► Workspace.ExportRest into a temp directory of the server: a run
//	        like any other, with its ticks, its Stop and its log lines
//	     ─► its "run" event carries download {token, name, size}
//	GET  /api/v1/download/:token ──► the file, once: then it is removed
//
// The file is made first and sent after, rather than sent as the rows are
// read, so that a statement that fails half way is an error in the log and not
// a short file in the browser's downloads that looks like a whole one.
//
// The files that wait for their page are kept with the dumps' (dumps.ready),
// with their time to live and their end at Shutdown.

// restReq is what of a cut result to get. ID is its result tab.
type restReq struct {
	ID     int    `json:"id"`
	Act    string `json:"act"`    // workspace.FetchMore, FetchAll or ExportAll
	Format string `json:"format"` // ExportAll's, one that streams (export.StreamsRows)
	Cols   []int  `json:"cols"`   // … and the grid's visible columns, in order
}

// handleRest is POST /api/v1/ws/:id/rest.
func (s *Server) handleRest(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req restReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	var st workspace.Start
	switch req.Act {
	case workspace.FetchMore, workspace.FetchAll:
		st, err = t.ws.FetchRest(req.ID, req.Act == workspace.FetchAll)
	case workspace.ExportAll:
		st, err = s.exportRest(t, req)
	default:
		return fail(ctx, badRequest("no such way to get more: %q", req.Act))
	}
	if err != nil {
		if r, isRefusal := asRefusal(err); isRefusal {
			t.notes([]workspace.Note{r.Note})
		}
		return fail(ctx, err)
	}
	s.launch(t, st)
	return ok(ctx, map[string]any{"tag": st.Tag})
}

// exportRest starts the export of every row of a cut result into a temp
// directory of its own, which is gone again unless the run leaves a file for
// deliver to offer (offerSaved).
func (s *Server) exportRest(t *tab, req restReq) (workspace.Start, error) {
	f, err := export.ParseFormat(req.Format)
	if err != nil {
		return workspace.Start{}, badRequest("%s", err.Error())
	}
	dir, err := os.MkdirTemp("", "dbc-export-")
	if err != nil {
		return workspace.Start{}, serr.Wrap(err)
	}
	name := exportName(t.ws.Active(), f)
	st, err := t.ws.ExportRest(req.ID, workspace.RestFile{Format: f, Path: filepath.Join(dir, name), Name: name, View: req.Cols})
	if err != nil {
		_ = os.RemoveAll(dir)
		return st, err
	}
	run := st.Job
	st.Job = func() workspace.Event {
		kept := false
		defer func() { // deferred, so that a job that panics leaves nothing either
			if !kept {
				_ = os.RemoveAll(dir)
			}
		}()
		ev := run()
		if d, isRun := ev.(*workspace.RunDone); isRun {
			kept = d.Saved != nil && !d.Stale
		}
		return ev
	}
	return st, nil
}

// exportName is the name an export of conn's result in f downloads under.
func exportName(conn string, f export.Format) string {
	return fmt.Sprintf("%s-%s.%s", fileSafe(conn), time.Now().Format("20060102-150405"), exportTypes[f][0])
}

// download is a file waiting for the page, as the page is told of it.
type download struct {
	Token string `json:"token"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
}

// offerSaved keeps the file an export run wrote for the page to fetch.
func (s *Server) offerSaved(f *workspace.Saved) *download {
	st, err := os.Stat(f.Path)
	if err != nil {
		return nil // the temp directory was cleared under it; there is nothing to offer
	}
	d := &download{Token: newDumpToken(), Name: f.Name, Size: st.Size()}
	s.keepDownload(d.Token, readyDump{path: f.Path, dir: filepath.Dir(f.Path), name: f.Name})
	return d
}

// keepDownload holds a file for its page to fetch under token, for as long as
// dumpFileTTL.
func (s *Server) keepDownload(token string, r readyDump) {
	s.dumps.mu.Lock()
	if s.dumps.ready == nil {
		s.dumps.ready = map[string]readyDump{}
	}
	s.dumps.ready[token] = r
	s.dumps.mu.Unlock()
	time.AfterFunc(dumpFileTTL, func() { s.dropDownload(token) })
}

// handleDownload is GET /api/v1/download/:token: a finished export's file, or a
// dump's (dump.go), as an attachment, once: it is removed when it has been sent.
func (s *Server) handleDownload(ctx rweb.Context) error {
	token := ctx.Request().PathParam("token")
	s.dumps.mu.Lock()
	r, found := s.dumps.ready[token]
	delete(s.dumps.ready, token)
	s.dumps.mu.Unlock()
	if !found {
		return fail(ctx, notFound("no file waiting under that name — it was fetched already, or waited too long"))
	}
	defer os.RemoveAll(r.dir)
	return sendFile(ctx, r.path, r.name)
}

// sendFile answers with the file at path as an attachment called name, copied
// from the disk to the connection without being held in memory.
//
// rweb has no such answer: a response is a []byte that it writes after the
// handler has returned (N-171). It does hand out the connection, so the whole
// response is written here, headers and all, with "Connection: close", and the
// goroutine is then ended in place of a return:
//
//	return      rweb writes its own, empty, response after ours, and reads
//	            the next request from a connection we said we would close
//	Goexit      this goroutine is the connection's own (rweb starts one for
//	            each), and its deferred calls run: ours remove the file, and
//	            rweb's give the context back and close the connection
//
// It must therefore be the last thing a handler does.
func sendFile(ctx rweb.Context, path, name string) error {
	f, err := os.Open(path)
	if err != nil {
		return fail(ctx, serr.Wrap(err))
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return fail(ctx, serr.Wrap(err))
	}
	conn := ctx.GetConn()
	if conn == nil {
		return fail(ctx, serr.New("no connection to send the file on")) // rweb's own synthetic requests
	}
	var h strings.Builder
	h.WriteString("HTTP/1.1 200 OK\r\n")
	for _, kv := range [][2]string{
		{"Content-Type", "application/octet-stream"},
		{"Content-Length", strconv.FormatInt(st.Size(), 10)},
		{"Content-Disposition", `attachment; filename="` + name + `"`},
		{"Cache-Control", "no-store"},
		{"X-Content-Type-Options", "nosniff"},
		{"Connection", "close"},
	} {
		h.WriteString(kv[0] + ": " + kv[1] + "\r\n")
	}
	h.WriteString("\r\n")
	// an error here is a browser that went away: there is nobody to tell, and
	// a body short of its Content-Length is a failed download to the rest
	if _, err = io.WriteString(conn, h.String()); err == nil {
		_, _ = io.Copy(conn, f) // sendfile(2) where there is one
	}
	runtime.Goexit()
	return nil
}
