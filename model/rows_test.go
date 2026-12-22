package model

import "testing"

func TestCountRows(t *testing.T) {
	for n, want := range map[int]string{0: "0 rows", 1: "1 row", 2: "2 rows", 1000: "1000 rows"} {
		if got := CountRows(n); got != want {
			t.Errorf("CountRows(%d) = %q, want %q", n, got, want)
		}
		if got := CountRows(int64(n)); got != want {
			t.Errorf("CountRows(int64(%d)) = %q, want %q", n, got, want)
		}
	}
}
