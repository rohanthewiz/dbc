package config

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Care is what a connection says about how careful to be with it: the keys
// that tell a production database from a scratch one.
//
//	[[connection]]
//	name  = "ProdDr"
//	label = "prod"     # a word written beside the name wherever it shows
//	color = "red"      # what marks its row, its tabs and a line over the editor
//	read_only = true   # nothing is written through it (db/readonly.go)
//	confirm_writes = "all"  # which statements ask before they run (db/risk.go)
//
// It is one struct, embedded untagged as TLSOpts is, because the same keys
// travel through five types — the config file's Connection, the saved
// file's SavedConn, the form (connedit.Form), and dbc web's request and
// response — and a key left out of one of them would be lost on an edit.
// Embedded, a new key reaches them all.
//
// THE LABEL CARRIES THE MEANING, the colour only draws the eye: a terminal
// with NO_COLOR, a colour-blind reader and a screen reader get the label.
// So both UIs write the label out where they show the colour, and neither
// key implies the other: a label with no colour is written plain, and a
// colour with no label tints a name that is itself written there.
type Care struct {
	Label string `toml:"label,omitempty" json:"label,omitempty"`
	Color string `toml:"color,omitempty" json:"color,omitempty"`
	// ReadOnly opens every session of the connection read-only, where the
	// engine can, and has dbc refuse writes on it (db/readonly.go). Unlike
	// the two above it is part of how the pool connects: a change to it
	// reconnects.
	ReadOnly bool `toml:"read_only,omitempty" json:"read_only,omitempty"`
	// ConfirmWrites is which statements a UI asks about before running
	// them: ConfirmRisky, ConfirmAll or ConfirmOff. "" is ConfirmRisky,
	// and ParseConfirm makes the one of the other, so the default is
	// written one way and an entry that never chose stays without the key.
	ConfirmWrites string `toml:"confirm_writes,omitempty" json:"confirm_writes,omitempty"`
}

// The levels of confirm_writes.
const (
	ConfirmRisky = "risky" // an UPDATE or DELETE with no WHERE, DROP, TRUNCATE
	ConfirmAll   = "all"   // anything that may write
	ConfirmOff   = "off"   // nothing
)

// ConfirmLevels are the levels in the order the forms offer them.
var ConfirmLevels = []string{ConfirmRisky, ConfirmAll, ConfirmOff}

// ParseConfirm normalizes a confirm_writes as written: trimmed, any case,
// with "risky" as "", the default. ok is false for what is no level.
func ParseConfirm(s string) (level string, ok bool) {
	v := strings.ToLower(strings.TrimSpace(s))
	if v == ConfirmRisky {
		v = ""
	}
	if v == "" || slices.Contains(ConfirmLevels, v) {
		return v, true
	}
	return strings.TrimSpace(s), false
}

// ConnColors are the colours a connection can take, in the order the forms
// offer them. They are the six hues tab groups already use (dbc web's --g0
// … --g5, the TUI's groupHues), which are picked per theme to read on its
// background: a free "#ff0000" would be right on one theme and unreadable
// on the other. Red is first, as the one a production database wants.
var ConnColors = []string{"red", "yellow", "green", "teal", "blue", "purple"}

// MaxLabel bounds a label: it is drawn in a 26-column sidebar and on tabs,
// so it is a word, not a description.
const MaxLabel = 16

// ParseColor normalizes a color as written: trimmed, any case. "" is valid:
// no colour. ok is false for anything ConnColors does not have, and the
// value then comes back as typed (trimmed), for the caller's message.
func ParseColor(s string) (color string, ok bool) {
	v := strings.ToLower(strings.TrimSpace(s))
	if v == "" || slices.Contains(ConnColors, v) {
		return v, true
	}
	return strings.TrimSpace(s), false
}

// ParseLabel normalizes a label: trimmed, with its inner white space
// (a tab or newline would break the row it is drawn in) made single spaces.
// ok is false for one longer than MaxLabel or with control characters; it
// then comes back cut and cleaned, for a caller that would rather show
// most of it than none.
func ParseLabel(s string) (label string, ok bool) {
	v := strings.Join(strings.Fields(s), " ")
	ok = true
	if strings.ContainsFunc(v, unicode.IsControl) {
		ok = false
		v = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, v)
	}
	if utf8.RuneCountInString(v) > MaxLabel {
		ok = false
		v = strings.TrimSpace(string([]rune(v)[:MaxLabel]))
	}
	return v, ok
}

// Check normalizes the keys and returns the first that cannot stand as
// typed, in words for a form's message line. A form can say so on the
// spot, so it refuses; the files, read with nobody at a form, use settle.
func (c *Care) Check() error {
	label, ok := ParseLabel(c.Label)
	if !ok {
		return fmt.Errorf("a label is a word or two, at most %d characters", MaxLabel)
	}
	color, ok := ParseColor(c.Color)
	if !ok {
		return fmt.Errorf("color is %s, or empty for none — not %q", listed(ConnColors), color)
	}
	confirm, ok := ParseConfirm(c.ConfirmWrites)
	if !ok {
		return fmt.Errorf("confirm_writes is %s — not %q", listed(ConfirmLevels), confirm)
	}
	c.Label, c.Color, c.ConfirmWrites = label, color, confirm
	return nil
}

// settle normalizes the keys as a file has them: what cannot stand falls
// back, with a warning naming the connection, rather than failing the load,
// since none of them decides what is connected to or how.
// A long label is cut, not dropped: "production-eu-west" still says it.
func (c *Care) settle(conn string) (warns []string) {
	label, ok := ParseLabel(c.Label)
	if !ok {
		warns = append(warns, fmt.Sprintf("connection %q: label is a word or two, at most %d characters; using %q",
			conn, MaxLabel, label))
	}
	color, ok := ParseColor(c.Color)
	if !ok {
		warns = append(warns, fmt.Sprintf("connection %q: color = %q is not one dbc has (use %s); using none",
			conn, color, listed(ConnColors)))
		color = ""
	}
	confirm, ok := ParseConfirm(c.ConfirmWrites)
	if !ok {
		warns = append(warns, fmt.Sprintf("connection %q: confirm_writes = %q is no level (use %s); using %q",
			conn, confirm, listed(ConfirmLevels), ConfirmRisky))
		confirm = ""
	}
	c.Label, c.Color, c.ConfirmWrites = label, color, confirm
	return warns
}

// checkCare settles every connection's Care keys. Like checkIntrospect it
// covers the config file's; MergeSaved settles the saved ones.
func (c *Config) checkCare() {
	for i := range c.Connections {
		cn := &c.Connections[i]
		c.Warnings = append(c.Warnings, cn.Care.settle(cn.Name)...)
	}
}

// CareFor is the connection's Care keys. A connection derived onto another
// of its server's databases ("<conn>/<database>") has its base's: it is the
// same server. The zero Care for a name that is no connection.
func (c *Config) CareFor(name string) Care {
	if c == nil {
		return Care{}
	}
	cn, _ := c.ConnByName(name)
	return cn.Care
}

// listed is a list of values as a message writes it: red, yellow or green.
func listed(vals []string) string {
	if len(vals) < 2 {
		return strings.Join(vals, "")
	}
	return strings.Join(vals[:len(vals)-1], ", ") + " or " + vals[len(vals)-1]
}
