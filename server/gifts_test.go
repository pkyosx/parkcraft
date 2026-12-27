package main

import (
	"slices"
	"testing"
	"time"
)

func TestGiftOf(t *testing.T) {
	first := time.Date(2026, 12, 25, 0, 0, 0, 0, taiwan)
	last := time.Date(2027, 1, 4, 0, 0, 0, 0, taiwan).Add(-time.Second)
	for at, want := range map[time.Time]string{first.Add(-time.Second): "", last.Add(time.Second): giftsGone, first.AddDate(1, 0, 0): giftsGone} {
		if got := giftOf(1, at); got != want {
			t.Errorf("%s: %q, not %q", at, got, want)
		}
	}
	for n, want := range append(slices.Clone(gifts), gifts[0]) {
		for _, at := range []time.Time{first, first.AddDate(0, 0, 1), first.AddDate(0, 0, 7), last.UTC()} {
			if got := giftOf(n+1, at); got != want {
				t.Errorf("number %d gets %q at %s, not %q", n+1, got, at, want)
			}
		}
	}
}
