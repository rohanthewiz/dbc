package model

import "strconv"

// CountRows is a row count in words: "1 row", "42 rows". Every message that
// counts rows goes through it (N-352) — "%d rows" said "1 rows" wherever
// it was written out by hand. It is here because everything that counts
// rows already imports this package, which itself imports nothing of dbc's.
func CountRows[N int | int64](n N) string {
	return strconv.FormatInt(int64(n), 10) + " " + RowWord(n)
}

// RowWord is the noun alone, for a count that is padded into a column:
// fmt.Sprintf("%5d %-4s", n, RowWord(n)) keeps what follows in line.
func RowWord[N int | int64](n N) string {
	if n == 1 {
		return "row"
	}
	return "rows"
}
