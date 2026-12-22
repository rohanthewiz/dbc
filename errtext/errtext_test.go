package errtext

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/rohanthewiz/serr"
)

// Line's words are tested through errLine (errline_test.go in main), which
// adds only the "dbc: ".

// A failed Postgres connect is one line, each address once, with the reason;
// the texts are pgx's own.
func TestCause(t *testing.T) {
	const head = "failed to connect to `user=u database=x`:"
	twice := head + `
	[::1]:1 (localhost): dial error: dial tcp [::1]:1: connect: connection refused
	127.0.0.1:1 (localhost): dial error: dial tcp 127.0.0.1:1: connect: connection refused
	[::1]:1 (localhost): dial error: dial tcp [::1]:1: connect: connection refused
	127.0.0.1:1 (localhost): dial error: dial tcp 127.0.0.1:1: connect: connection refused`
	once := head + " [::1]:1 (localhost): connect: connection refused; 127.0.0.1:1 (localhost): connect: connection refused"
	for _, c := range []struct{ name, in, want string }{
		{"both addresses, twice each", twice, once},
		{"already short", once, once},
		{"one address", head + " 127.0.0.1:1 (127.0.0.1): dial error: dial tcp 127.0.0.1:1: connect: connection refused",
			head + " 127.0.0.1:1 (127.0.0.1): connect: connection refused"},
		{"no such host, the second try without its opening", head + `
	hostname resolving error: lookup nohost.invalid: no such host
	lookup nohost.invalid: no such host`, head + " hostname resolving error: lookup nohost.invalid: no such host"},
		{"tries that failed differently are both kept", head + `
	10.0.0.1:5432 (db): server refused TLS connection
	10.0.0.1:5432 (db): failed SASL auth: FATAL: password authentication failed for user "u" (SQLSTATE 28P01)`,
			head + ` 10.0.0.1:5432 (db): server refused TLS connection; 10.0.0.1:5432 (db): failed SASL auth: FATAL: password authentication failed for user "u" (SQLSTATE 28P01)`},
		{"another error's lines are its own", "ERROR: duplicate key\nDETAIL: Key (id)=(1)\nDETAIL: Key (id)=(1)", "ERROR: duplicate key\nDETAIL: Key (id)=(1)\nDETAIL: Key (id)=(1)"},
		{"the opening alone", "failed to connect to `user", "failed to connect to `user"},
	} {
		if got := Cause(errors.New(c.in)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
	// wrapped either way, the text is found
	err := serr.Wrap(fmt.Errorf("opening shop: %w", errors.New(twice)), "conn", "shop")
	if got, want := Line(err, "connect failed"), "connect failed: opening shop: "+once+" [conn=shop]"; got != want {
		t.Errorf("Line:\n got %s\nwant %s", got, want)
	}
}

func TestForLog(t *testing.T) {
	err := serr.Wrap(errors.New("no such table: cat"), "conn", "lite")
	t.Setenv(LogErrorsEnv, "")
	if got := ForLog(err); got != "no such table: cat [conn=lite]" {
		t.Errorf("plain = %q", got)
	}
	if got := ForLog(nil); got != "" {
		t.Errorf("nil = %q", got)
	}
	t.Setenv(LogErrorsEnv, "1")
	if got := ForLog(err); !strings.Contains(got, "location[") || !strings.Contains(got, "conn[lite]") {
		t.Errorf("with %s=1 = %q, want the call locations", LogErrorsEnv, got)
	}
}

func TestStructured(t *testing.T) {
	for v, want := range map[string]bool{"": false, "0": false, "false": false, "off": false,
		"1": true, "true": true, "yes": true} {
		t.Setenv(LogErrorsEnv, v)
		if got := Structured(); got != want {
			t.Errorf("%s=%q: structured %v, want %v", LogErrorsEnv, v, got, want)
		}
	}
}
