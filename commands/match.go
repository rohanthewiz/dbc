package commands

import "strings"

// Score says how well q finds something called name, and by also, other
// words for it: 0 is not at all. Every word of q must be there. What a name
// starts with counts for most, then a word in it, then any part of it, and
// also's words least; so "trans" puts Transpose the result ahead of Roll
// back the transaction, and both ahead of a table called old_transfers.
//
// The page scores the same way (web/static/js/palette.js score), so that the
// same letters give the same first row in both.
func Score(name, also, q string) int {
	name, also = strings.ToLower(name), strings.ToLower(also)
	total := 0
	for i, w := range strings.Fields(strings.ToLower(q)) {
		s := 0
		switch {
		case i == 0 && strings.HasPrefix(name, w):
			s = 8
			if name == strings.ToLower(strings.TrimSpace(q)) {
				s = 16
			}
		case startsWord(name, w):
			s = 5
		case strings.Contains(name, w):
			s = 2
		case startsWord(also, w):
			s = 1
		default:
			return 0
		}
		total += s
	}
	return total
}

// startsWord reports whether a word of s starts with w. The parts of a name
// count as words: "log" starts one in audit_log.
func startsWord(s, w string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], w)
		if j < 0 {
			return false
		}
		if i += j; i == 0 || strings.ContainsRune(" _.-/(:", rune(s[i-1])) {
			return true
		}
		i++
	}
}
