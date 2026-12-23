package web

import (
	"github.com/rohanthewiz/rweb"

	"github.com/rohanthewiz/dbc/workspace"
)

// What the grid's columns are, and the way from a foreign key to its row
// (N-367). A result's first page has the types, which come with the rows, and
// the keys too when the schema has been read. When it has not, the page asks
// here, and the rows are not held up by a slow catalog:
//
//	GET …/result?from=0 ──► rows, info: types, infoLater: true
//	GET …/describe?seq= ──► starts the read, waits completeWait for it
//	                        ◄── {info, later}; later: ask again in a while

// handleDescribe is GET /api/v1/ws/:id/describe?seq=.
func (s *Server) handleDescribe(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	r, seq, _ := t.ws.LastResultRerun()
	if r == nil || seq != intParam(ctx.Request().QueryParam("seq"), 0) {
		return ok(ctx, map[string]any{}) // another result is on its way, which asks for itself
	}
	info, all := t.ws.Describe(r)
	if !all {
		if landed, _ := awaitLoad(t, func() error { return loadCompletions(t.ws) }); landed {
			info, all = t.ws.Describe(r)
		}
	}
	return ok(ctx, map[string]any{"info": info, "later": !all})
}

// followReq names a cell of the grid by its place in a view.
type followReq struct {
	Seq    int              `json:"seq"`
	Sort   int              `json:"sort"`
	Desc   bool             `json:"desc"`
	Filter workspace.Filter `json:"filter"`
	Row    int              `json:"row"` // a display row
	Col    int              `json:"col"` // a result column
}

// handleFollow is POST /api/v1/ws/:id/follow: the row that a foreign key's
// value points to, in a result tab of its own (workspace.Follow).
func (s *Server) handleFollow(ctx rweb.Context) error {
	t, err := s.hub.get(ctx.Request().PathParam("id"))
	if err != nil {
		return fail(ctx, err)
	}
	var req followReq
	if err = decode(ctx, &req); err != nil {
		return fail(ctx, err)
	}
	v := t.view(req.Sort, req.Desc, req.Filter)
	if v == nil || v.seq != req.Seq || req.Row < 0 || req.Row >= len(v.order) {
		return fail(ctx, conflict("the result changed since this view was drawn — try again"))
	}
	st, err := t.ws.Follow(v.res, v.order[req.Row], req.Col)
	if err != nil {
		if r, isRefusal := asRefusal(err); isRefusal {
			t.notes([]workspace.Note{r.Note})
		}
		return fail(ctx, err)
	}
	s.launch(t, st)
	return ok(ctx, map[string]any{"tag": st.Tag})
}
