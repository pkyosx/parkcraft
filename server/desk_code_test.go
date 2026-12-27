package main

import "testing"

func TestCodeAt(t *testing.T) {
	// The examples of RFC 6238, of which the last six digits count.
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"} {
		if got := codeAt([]byte("12345678901234567890"), at/codeEvery); got != want {
			t.Errorf("at %d: %s, not %s", at, got, want)
		}
	}
}
