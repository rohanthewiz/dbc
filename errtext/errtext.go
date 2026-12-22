// Package errtext is how dbc says an error to a person: one plain line,
//
//	query failed: SQL logic error: near "selec": syntax error (1) [conn=lite]
//	└────┬─────┘  └──────────────────┬──────────────────────────┘ └───┬────┘
//	  msg: what failed   the error (wrap messages, outer first, then  the error's
//	  (may be empty)     the root error's text)                       own fields
//
// The same words go to a headless run's stderr (errline.go in main) and to
// the logs of both UIs (N-348). The UIs used to print serr's own string,
// which ends in the call locations it adds on each wrap —
// "location[db/manager.go:1078], function[dbc/db.wrapRunErr]" — and in a
// small terminal those were the only lines of an error left in view.
//
// The fields come from serr's UserFields — what the code that failed chose to
// say (the connection, the statement's position, a path) — never the
// location/function frames. They go last, in square brackets: an error's own
// text often ends in a parenthesis ("(1)", "(SQLSTATE 23505)"), so a bracket
// is the one ending a reader (or tutorial.lastLine) can cut off without
// guessing.
//
// DBC_LOG_ERRORS=1 brings the frames back, everywhere, for a bug report.
package errtext

import (
	"errors"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/rohanthewiz/serr"
)

// LogErrorsEnv names the environment variable that asks for errors with
// their call locations.
const LogErrorsEnv = "DBC_LOG_ERRORS"

// Structured reports whether DBC_LOG_ERRORS asks for the call locations.
// "", "0" and "false" leave it off, so `DBC_LOG_ERRORS=0` in a script reads
// as meant. It is read on each call: errors are rare, and a test can set it.
func Structured() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(LogErrorsEnv))) {
	case "", "0", "false", "no", "off":
		return false
	}
	return true
}

// ForLog is err as a UI's log shows it: the plain line, or serr's whole
// string under DBC_LOG_ERRORS. "" for a nil error.
func ForLog(err error) string {
	switch {
	case err == nil:
		return ""
	case Structured():
		return serr.StringFromErr(err)
	}
	return Line(err, "")
}

// Line is the plain report of err: "msg: wraps: error [k=v …]". msg is the
// caller's account of what failed ("query failed"); it may be empty. See the
// diagram at the top of this file.
func Line(err error, msg string) string {
	var b strings.Builder
	if msg != "" {
		b.WriteString(msg)
		b.WriteString(": ")
	}
	if err == nil {
		// nobody hands over a nil error on purpose; say something rather
		// than print "msg: <nil>"
		b.WriteString("unknown error")
		return b.String()
	}
	var se *serr.SErr
	if !errors.As(err, &se) {
		b.WriteString(Cause(err))
		return b.String()
	}
	// Wrap messages (serr.Wrap(err, "reading x")) are stored under "msg",
	// innermost first, since each wrap appends its fields after the ones it
	// was handed. Printed outermost first they read as Go's own
	// "outer: inner: cause" chain does. One equal to msg (or to the error's
	// text) is said once.
	text := err.Error()
	fields := se.Fields()
	var wraps []string
	for i := 0; i+1 < len(fields); i += 2 {
		if fields[i] == serr.MsgKey {
			wraps = append(wraps, fields[i+1])
		}
	}
	slices.Reverse(wraps)
	for _, w := range wraps {
		if w == "" || w == msg || w == text {
			continue
		}
		b.WriteString(w)
		b.WriteString(": ")
	}
	b.WriteString(Cause(err))

	// The user's fields, each pair once: a value wrapped twice with the same
	// key (the connection, by two layers that both know it) is noise.
	user := se.UserFields()
	seen := map[string]bool{}
	var pairs []string
	for i := 0; i+1 < len(user); i += 2 {
		kv := user[i] + "=" + fieldValue(user[i+1])
		if seen[kv] {
			continue
		}
		seen[kv] = true
		pairs = append(pairs, kv)
	}
	if len(pairs) > 0 {
		b.WriteString(" [")
		b.WriteString(strings.Join(pairs, " "))
		b.WriteString("]")
	}
	return b.String()
}

// fieldValue is a field's value as Line writes it: bare when it is one
// plain token, quoted (Go syntax) when a space, quote, bracket or control
// character would make the pair ambiguous to read or to split.
func fieldValue(v string) string {
	if v == "" {
		return `""`
	}
	if strings.ContainsFunc(v, func(r rune) bool {
		return r <= ' ' || r == '"' || r == '[' || r == ']' || r == '=' || r == 0x7f
	}) {
		return strconv.Quote(v)
	}
	return v
}

const (
	pgConnectHead = "failed to connect to `" // pgconn.ConnectError's opening
	pgConnectEnd  = "`:"                     // … of `user=u database=d`:
)

// dialAgain is the part of an attempt that says its address a second time:
// "[::1]:5432 (localhost): dial error: dial tcp [::1]:5432: connect: …".
var dialAgain = regexp.MustCompile(`dial error: dial tcp \S+: `)

// Cause is the error's own text, without wraps or fields, and with a failed
// Postgres connect said once, on one line.
//
// pgx tries every address of the host, and under sslmode=prefer (the
// default) each one twice, with TLS and without. It reports every try on a
// line of its own, so a server that is simply down reads
//
//	failed to connect to `user=u database=shop`:
//		[::1]:5432 (localhost): dial error: dial tcp [::1]:5432: connect: connection refused
//		127.0.0.1:5432 (localhost): dial error: dial tcp 127.0.0.1:5432: connect: connection refused
//		… the same two again
//
// and a status bar, which has room for a first line, showed no reason at
// all. Here it is
//
//	failed to connect to `user=u database=shop`: [::1]:5432 (localhost):
//	connect: connection refused; 127.0.0.1:5432 (localhost): connect: …
//
// Tries that failed differently are all kept: with TLS refused and the
// password wrong, both are news. It goes by the text rather than by
// *pgconn.ConnectError so that this package, which everything that prints an
// error uses, does not pull in a driver; text that does not have the shape
// is returned as it is.
func Cause(err error) string {
	if err == nil {
		return ""
	}
	text := strings.TrimSpace(err.Error())
	at := strings.Index(text, pgConnectHead)
	if at < 0 {
		return text
	}
	end := strings.Index(text[at:], pgConnectEnd)
	if end < 0 {
		return text
	}
	end += at + len(pgConnectEnd)

	var tries []string
	for ln := range strings.SplitSeq(text[end:], "\n") {
		ln = dialAgain.ReplaceAllString(strings.TrimSpace(ln), "")
		// A repeat may lack its opening: "hostname resolving error: lookup
		// x: no such host" is followed by the bare "lookup x: no such host".
		if ln == "" || slices.ContainsFunc(tries, func(t string) bool { return strings.HasSuffix(t, ln) }) {
			continue
		}
		tries = append(tries, ln)
	}
	return strings.TrimSpace(text[:end] + " " + strings.Join(tries, "; "))
}
