package web

import (
	"github.com/rohanthewiz/rweb"

	"github.com/rohanthewiz/dbc/workspace"
)

// The sidebar's open tables (N-369, workspace/tablecols.go). Which are open is
// the tab's workspace's, so a reload and a tab switch bring them back with the
// rest of the sidebar. The columns may still be on their way, and then the page
// asks for them, so that a slow catalog holds up neither a connect nor a click:
//
//	POST …/opencols {name, open} ─► waits completeWait for the schema
//	                                ◄── {open: {"orders": {cols}}, later}
//	later, or a "conn" event with openLater ─► GET …/opencols, the same answer

// openColsReq opens or folds the table that the sidebar lists as Name.
type openColsReq struct {
	Name string `json:"name"`
	Open bool   `json:"open"`
}

// openColsOut is the open tables' columns, by the names the sidebar lists them
// under. Later: some are still to be read, so ask again.
type openColsOut struct {
	Open  map[string]workspace.TableCols `json:"open"`
	Later bool                           `json:"later"`
}

// handleOpenCols is GET and POST /api/v1/ws/:id/opencols.
func (s *Server) handleOpenCols(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	if ctx.Request().Method() == "POST" {
		var req openColsReq
		if err = decode(ctx, &req); err != nil {
			return fail(ctx, err)
		}
		t.ws.OpenTable(req.Name, req.Open)
	}
	open, ready := t.ws.OpenTables()
	if !ready {
		// a failed read is told in the tables' notes
		if landed, _ := awaitLoad(t, func() error { return loadCompletions(t.ws) }); landed {
			open, ready = t.ws.OpenTables()
		}
	}
	return ok(ctx, openColsOut{Open: open, Later: !ready})
}
