package export

import (
	"encoding/csv"
	"errors"
	"io"
)

// Writing a result a row at a time.
//
// Render and WriteWith take a whole model.Result, which holds every row. A
// RowStream takes the rows as a statement's driver reads them and holds one,
// so a table of any size is exported in the memory of one row:
//
//	db.StreamRows ──► Set(columns) ──► Row, Row, Row … ──► End
//	                  (again for each further result set)
//
// It is a db.RowSink by shape; this package does not import db. The shell's
// `dbc -t csv` writes through it (N-282), and so does "export all rows" of a
// cut result in both UIs (N-363).

// StreamsRows reports whether a result in f can be written a row at a time.
// CSV and TSV rows are lines, and a JSON result is an array written an element
// at a time. Markdown and text need every row first, for a column's width or a
// banner's count, and HTML is one page with that count in its head.
//
// It is about ONE statement's rows. Streamable is the other question, whether
// a document of several results can be written a result at a time.
func StreamsRows(f Format) bool {
	switch f {
	case CSV, TSV, JSON:
		return true
	}
	return false
}

// RowStream writes a statement's rows to w in a format StreamsRows accepts.
// What it writes is what WriteWith writes of the same result held whole.
type RowStream struct {
	w     io.Writer
	o     CSVOptions
	cw    *csv.Writer // CSV/TSV; nil for JSON
	json  bool
	jrows *JSONRows // JSON: the one set's array, once it starts
	rec   []string  // the record a row is written from, reused (NULLs empty)
	// Counts is the rows written of each result set, for the caller's
	// messages: a streamed Result comes back holding none.
	Counts []int
	err    error
}

// NewRowStream starts a stream in f on w, with o's CSV options: the byte order
// mark, when o asks for one, is written now, ahead of anything else.
//
// csv.NewWriter uses w as its buffer when w is a bufio.Writer of at least the
// default size, so a caller that buffers has one buffer, not two.
func NewRowStream(w io.Writer, f Format, o CSVOptions) *RowStream {
	s := &RowStream{w: w, o: o, json: f == JSON}
	if s.json {
		return s
	}
	s.err = WriteBOM(w, f, o)
	s.cw = csv.NewWriter(w)
	if f == TSV {
		s.cw.Comma = '\t'
	}
	return s
}

// Err is the first write that failed, which is why the statement stopped when
// it is set: the statement's own error is then only the echo of this one.
func (s *RowStream) Err() error { return s.err }

// Set starts a result set: a BlockSep after the one before, and its header.
// For JSON it starts the one set's array. A second set is an error there: it
// would make the document an array of results, too late to begin.
func (s *RowStream) Set(cols []string) error {
	if s.json {
		if s.jrows != nil {
			return s.fail(errors.New("a second result set from a statement streamed as one JSON array"))
		}
		s.jrows = NewJSONRows(s.w, cols)
		s.Counts = append(s.Counts, 0)
		return nil
	}
	if len(s.Counts) > 0 {
		s.cw.Flush() // the record before goes first
		if _, err := io.WriteString(s.w, BlockSep); err != nil {
			return s.fail(err)
		}
	}
	s.Counts = append(s.Counts, 0)
	return s.write(cols)
}

// Row writes one row: as raw values for JSON, else as its display text with a
// NULL as an empty field (DelimitedRecord), a formula-like text cell quoted
// when the options say so (GuardRecord). The slices are the caller's again
// when it returns.
func (s *RowStream) Row(disp []string, raw []any) error {
	s.Counts[len(s.Counts)-1]++
	if s.json {
		if err := s.jrows.Row(raw); err != nil {
			return s.fail(err)
		}
		return nil
	}
	s.rec = DelimitedRecord(s.rec, disp, raw)
	if s.o.FormulaGuard {
		GuardRecord(s.rec, raw)
	}
	return s.write(s.rec)
}

// End finishes the document once the statement has returned: the JSON array
// closed, or what the CSV writer still holds written to w. It returns the
// stream's first error, one from before End included.
func (s *RowStream) End() error {
	if s.json {
		if s.jrows != nil && s.err == nil {
			s.err = s.jrows.End()
		}
		return s.err
	}
	s.cw.Flush()
	if err := s.cw.Error(); err != nil && s.err == nil {
		s.err = err
	}
	return s.err
}

func (s *RowStream) write(rec []string) error {
	if err := s.cw.Write(rec); err != nil {
		return s.fail(err)
	}
	return nil
}

func (s *RowStream) fail(err error) error {
	s.err = err
	return err
}
