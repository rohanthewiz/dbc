package workspace

import (
	"strings"
	"unicode/utf8"
)

// Finding text, as both UIs do: any case, anywhere in the text, on what is
// shown. The TUI searches its panes with these (tui/find.go), and dbc web's
// server a result for the page, which holds only the rows near the ones in
// view, and only the heads of long values (web/grid.go).

// FindCell looks for q (folded: FoldLower) in a grid of rows × cols, in
// reading order from the cell (row, col): dir 1 forward, -1 back. next false
// tests that cell first. value is a cell's display text. It reports the cell,
// whether there was one, and whether the search wrapped past the last cell
// (or, back, the first) to get there.
func FindCell(rows, cols, row, col, dir int, next bool, q string, value func(row, col int) string) (r, c int, found, wrapped bool) {
	total := rows * cols
	if total <= 0 || q == "" {
		return 0, 0, false, false
	}
	at := row*cols + col
	start := 0
	if next {
		start = 1
	}
	for k := start; k <= total; k++ {
		if k == total && !next {
			break // the starting cell, once, is enough
		}
		i := at + dir*k
		w := i < 0 || i >= total
		i = ((i % total) + total) % total
		if ContainsFold(value(i/cols, i%cols), q) {
			return i / cols, i % cols, true, w
		}
	}
	return 0, 0, false, false
}

// FoldLower is s lower-cased for matching: ASCII by a byte loop that does
// not allocate when s is already lower case, anything else by
// strings.ToLower.
func FoldLower(s string) string {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= utf8.RuneSelf {
			return strings.ToLower(s)
		}
		if 'A' <= c && c <= 'Z' {
			return strings.ToLower(s)
		}
	}
	return s
}

// ContainsFold reports whether s holds q, ignoring case; q is already
// folded (FoldLower). The common case — ASCII text, an ASCII query — is a
// scan with no allocation; a cell of a million-row result is tested per
// keystroke, so lower-casing every cell first would be a copy of the
// result each time.
func ContainsFold(s, q string) bool {
	return IndexFold(s, q, 0) >= 0
}

// IndexFold is the byte offset of the first q in s at or after from,
// ignoring case, or -1. q is folded. Text past ASCII is lowered and
// searched as strings; a rune whose lower case has another length in bytes
// (rare: a few Unicode letters) can then put the offset off by a byte or
// two, which only the TUI's editor reads, and it re-anchors on rune bounds.
func IndexFold(s, q string, from int) int {
	if from < 0 {
		from = 0
	}
	if q == "" || from > len(s) {
		return -1
	}
	if !IsASCII(q) || !IsASCII(s[from:]) {
		low := strings.ToLower(s[from:])
		i := strings.Index(low, q)
		if i < 0 {
			return -1
		}
		return from + i
	}
	n := len(q)
	first := q[0]
	for i := from; i+n <= len(s); i++ {
		if lowerASCII(s[i]) != first {
			continue
		}
		j := 1
		for j < n && lowerASCII(s[i+j]) == q[j] {
			j++
		}
		if j == n {
			return i
		}
	}
	return -1
}

// IsASCII reports whether s is ASCII alone, so that a byte is a character.
func IsASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func lowerASCII(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}
