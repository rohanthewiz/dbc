package db

import "testing"

// A result's types read as SQL spells them, whichever driver named them; a type
// a driver knows only by number has none.
func TestTypeName(t *testing.T) {
	for in, want := range map[string]string{
		"INT4": "int4", "_TEXT": "text[]", "BPCHAR": "char", "_BPCHAR": "char[]", "790": "money", "16403": "", "_16403": "",
		"UNSIGNED BIGINT": "bigint unsigned", "VARCHAR(20)": "varchar(20)", "double precision": "double precision", "": "",
	} {
		if got := typeName(in); got != want {
			t.Errorf("typeName(%q) = %q, want %q", in, got, want)
		}
	}
}
