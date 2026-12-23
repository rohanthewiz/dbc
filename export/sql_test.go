package export

import (
	"math"
	"testing"

	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

func TestSQLLiteral(t *testing.T) {
	const pg, my, lite = sqlsplit.Postgres, sqlsplit.MySQL, sqlsplit.SQLite
	for _, c := range []struct {
		text string
		raw  any // nil is NULL, "" the text itself
		typ  string
		d    sqlsplit.Dialect
		want string
	}{
		{"NULL", nil, "text", pg, "NULL"},
		{"NULL", "", "text", pg, "'NULL'"},
		{"42", int64(42), "int4", pg, "42"},
		{"1.5", 1.5, "float8", pg, "1.5"},
		{"true", true, "bool", pg, "TRUE"},
		{"NaN", math.NaN(), "float8", pg, "'NaN'"},
		{"-Infinity", math.Inf(-1), "float8", pg, "'-Infinity'"},
		{"-Infinity", math.Inf(-1), "real", lite, "-9e999"},
		{"Infinity", math.Inf(1), "", lite, "9e999"},

		// numbers that come as text
		{"12.50", "", "numeric", pg, "12.50"},
		{"NaN", "", "numeric", pg, "'NaN'"},
		{"-7", "", "bigint unsigned", my, "-7"},
		{"1e+21", "", "double", my, "1e+21"},
		{"12.50", "", "varchar", my, "'12.50'"},
		{"12.50", "", "", my, "'12.50'"},
		{"12.50", "", "decimal(10,2)", lite, "12.50"},
		{"1 OR 1=1", "", "int", my, "'1 OR 1=1'"},
		{"--1", "", "int", my, "'--1'"},
		{"0x1F", "", "int", my, "'0x1F'"},
		{"{1,2}", "", "int4[]", pg, "'{1,2}'"},

		// quotes and backslashes
		{"O'Hara", "", "text", pg, "'O''Hara'"},
		{`a\' OR 1=1 --`, "", "text", pg, `E'a\\'' OR 1=1 --'`},
		{`a\' OR 1=1 --`, "", "text", my, `'a\\'' OR 1=1 --'`},
		{`a\' OR 1=1 --`, "", "text", lite, `'a\'' OR 1=1 --'`},
		{"a\x00b", "", "text", my, `'a\0b'`},
		{"a\x00b", "", "text", lite, "CAST(X'610062' AS TEXT)"},
		{"two\nlines", "", "text", pg, "'two\nlines'"},

		// bytes
		{`\xff00`, "", "bytea", pg, `E'\\xff00'`},
		{"abc", "", "bytea", pg, `E'\\x616263'`},
		{`\xff00`, "", "blob", my, "X'ff00'"},
		{"\x05", "", "bit", my, "X'05'"},
		{"101", "", "bit", pg, "'101'"},
		{`\xff00`, "", "", lite, "X'ff00'"},
		{`\x41`, "", "", lite, `'\x41'`}, // bytes that are UTF-8 are not shown as hex: this is a text
		{`\xff00`, "", "text", lite, `'\xff00'`},

		// times
		{"2026-01-02T03:04:05.5Z", "", "timestamptz", pg, "'2026-01-02T03:04:05.5Z'"},
		{"2026-01-02T03:04:05.5Z", "", "datetime", my, "'2026-01-02 03:04:05.5'"},
		{"2026-01-02 03:04:05", "", "timestamp", my, "'2026-01-02 03:04:05'"},
		{"2026-01-02T03:04:05Z", "", "datetime", lite, "'2026-01-02 03:04:05'"},
		{"2026-01-02", "", "date", lite, "'2026-01-02'"},
		{"2026-01-02", "", "date", sqlsplit.Bytdb, "'2026-01-02'::date"},
	} {
		raw := c.raw
		if raw == "" {
			raw = c.text
		}
		r := &model.Result{Columns: []string{"c"}, Types: []string{c.typ}, Rows: [][]string{{c.text}}, Raw: [][]any{{raw}}}
		if got := SQLLiteral(r, 0, 0, c.d); got != c.want {
			t.Errorf("%q (%s, %s) = %s, want %s", c.text, c.typ, c.d, got, c.want)
		}
	}
}
