package export

import (
	"encoding/hex"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rohanthewiz/dbc/model"
	"github.com/rohanthewiz/dbc/sqlsplit"
)

// A result's values as SQL, for a statement that is run or pasted: the row a
// foreign key points to (workspace.Link), an IN list, INSERTs.
//
// The literal is told by the value and its column's type (model.Result.Types),
// not by the value alone, for a driver says little by itself. Postgres hands
// NUMERIC over as text and MySQL everything, bytes that are no UTF-8 are shown
// as hex, and a time is shown as RFC 3339:
//
//	value         type        Postgres        MySQL                  SQLite
//	12.50         numeric     12.50           12.50                  12.5
//	12.50         varchar     '12.50'         '12.50'                '12.50'
//	O'Hara \ x    text        E'O''Hara \\ x' 'O''Hara \\ x'         'O''Hara \ x'
//	\xff00        bytea/blob  E'\\xff00'      X'ff00'                X'ff00'
//	…T10:00:00Z   timestamp   '…T10:00:00Z'   '… 10:00:00'           '… 10:00:00'
//	NULL                      NULL            NULL                   NULL
//
// SAFETY. A quote inside a string is doubled, on every engine. A backslash is
// doubled where it may be an escape, and Postgres gets such a string as E'…',
// which reads the same whatever standard_conforming_strings says. So no value
// can end its literal early, in a statement dbc itself runs among others.

// SQLLiteral is the value at a result's row and column as a literal of d's SQL.
func SQLLiteral(r *model.Result, row, col int, d sqlsplit.Dialect) string {
	text := r.Rows[row][col]
	var raw any = text
	if row < len(r.Raw) && col < len(r.Raw[row]) {
		raw = r.Raw[row][col]
	}
	typ := ""
	if col < len(r.Types) {
		typ = r.Types[col]
	}
	switch v := raw.(type) {
	case nil:
		return "NULL"
	case bool:
		return strings.ToUpper(text)
	case float32:
		if d == sqlsplit.Postgres || d == sqlsplit.Bytdb {
			// in quotes it is read as a real, the column's type, which 0.1
			// alone is not: that is a numeric, and equals no real
			return sqlString(text, d)
		}
		return text
	case int64, int32, int16, int, uint64, uint32, float64:
		if f, ok := v.(float64); ok && (math.IsNaN(f) || math.IsInf(f, 0)) {
			if d == sqlsplit.SQLite && !math.IsNaN(f) {
				return strings.TrimSuffix(text, "Infinity") + "9e999" // SQLite's way to write it
			}
			return sqlString(text, d)
		}
		return text
	}
	switch base := typeBase(typ); {
	case numericTypes[base] && plainNumber(text):
		return text
	case binaryTypes[base] || base == "bit" && d == sqlsplit.MySQL, base == "" && notText(text):
		return sqlBytes(text, d)
	case (base == "datetime" || base == "timestamp") && (d == sqlsplit.MySQL || d == sqlsplit.SQLite):
		// neither takes RFC 3339 everywhere: MySQL refuses the Z, and SQLite
		// compares its times as text, most of them written by its own
		// CURRENT_TIMESTAMP
		if t, err := time.Parse(time.RFC3339Nano, text); err == nil {
			text = t.Format("2006-01-02 15:04:05.999999999")
		}
	case d == sqlsplit.Bytdb && castTypes[base]:
		// bytdb reads a string as the type it is compared with after an =, and
		// not in an IN, where it finds nothing and says nothing
		return sqlString(text, d) + "::" + base
	}
	return sqlString(text, d)
}

// numericTypes and binaryTypes are the types whose text is a number, or bytes,
// and castTypes those bytdb wants named (SQLLiteral).
var (
	numericTypes = typeSet(`int int2 int4 int8 integer tinyint smallint mediumint bigint
		numeric decimal float float4 float8 double real serial bigserial year`)
	castTypes   = typeSet(`date timestamp timestamptz uuid`)
	binaryTypes = typeSet(`bytea blob tinyblob mediumblob longblob binary varbinary`)
)

// textTypes are the types of columns of text, in which digits are a code (a
// ZIP, a part's number) and no amount.
var textTypes = typeSet(`text varchar char character nchar nvarchar citext name tinytext mediumtext longtext clob`)

// IsText reports whether result column col is known to hold text. It is not
// for a column of no known type, which a string of the driver's says nothing
// about: Postgres and MySQL hand over their decimals that way.
func IsText(r *model.Result, col int) bool {
	return col < len(r.Types) && textTypes[typeBase(r.Types[col])]
}

func typeSet(s string) map[string]bool {
	m := map[string]bool{}
	for w := range strings.FieldsSeq(s) {
		m[w] = true
	}
	return m
}

// typeBase is a type's first word: decimal of "decimal(10,2) unsigned". An
// array's is not its element's: "int4[]" is none of the types above.
func typeBase(typ string) string {
	if strings.HasSuffix(typ, "[]") {
		return "array"
	}
	if i := strings.IndexAny(typ, "( "); i > 0 {
		typ = typ[:i]
	}
	return strings.ToLower(typ)
}

// plainNumber reports whether s is a number as SQL writes one: no NaN, no hex.
func plainNumber(s string) bool {
	digits, point, exp := 0, false, false
	for i := 0; i < len(s); i++ {
		switch b := s[i]; {
		case b >= '0' && b <= '9':
			digits++
		case b == '-' && (i == 0 || s[i-1] == 'e' || s[i-1] == 'E'), b == '+' && i > 0 && (s[i-1] == 'e' || s[i-1] == 'E'):
		case b == '.' && !point && !exp:
			point = true
		case (b == 'e' || b == 'E') && digits > 0 && !exp:
			exp, digits = true, 0
		default:
			return false
		}
	}
	return digits > 0
}

// shownBytes are the bytes a text stands for when it is the hex a value that is
// no UTF-8 is shown as (db's bytesText).
func shownBytes(text string) ([]byte, bool) {
	h, ok := strings.CutPrefix(text, `\x`)
	if !ok || h == "" {
		return nil, false
	}
	b, err := hex.DecodeString(h)
	return b, err == nil
}

// notText reports whether a value of no known type can only have been bytes:
// its text is hex of what is no UTF-8. SQLite's expressions have no type.
func notText(text string) bool {
	b, ok := shownBytes(text)
	return ok && !utf8.Valid(b)
}

// sqlBytes is a binary value as a literal.
func sqlBytes(text string, d sqlsplit.Dialect) string {
	b, ok := shownBytes(text)
	if !ok {
		b = []byte(text) // bytes that happened to be UTF-8 are shown as they are
	}
	if d == sqlsplit.MySQL || d == sqlsplit.SQLite {
		return "X'" + hex.EncodeToString(b) + "'"
	}
	return sqlString(`\x`+hex.EncodeToString(b), d)
}

// sqlString is s as a string literal.
func sqlString(s string, d sqlsplit.Dialect) string {
	q := strings.ReplaceAll(s, "'", "''")
	switch d {
	case sqlsplit.MySQL:
		return "'" + mysqlEscapes.Replace(q) + "'"
	case sqlsplit.SQLite:
		if strings.ContainsRune(s, 0) { // its SQL ends at a NUL
			return "CAST(X'" + hex.EncodeToString([]byte(s)) + "' AS TEXT)"
		}
		return "'" + q + "'"
	}
	if strings.Contains(q, `\`) {
		return "E'" + strings.ReplaceAll(q, `\`, `\\`) + "'"
	}
	return "'" + q + "'"
}

var mysqlEscapes = strings.NewReplacer(`\`, `\\`, "\x00", `\0`)
