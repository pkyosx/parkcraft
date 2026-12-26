package main

import (
	"testing"
	"time"
)

func TestFirstNumbers(t *testing.T) {
	dir := t.TempDir()
	open := func() *Resort {
		r := newResort()
		files := &store{dir: dir}
		r.load(files)
		if err := r.begin(files, "", 0, time.Hour); err != nil {
			t.Fatal(err)
		}
		r.controls.startNumbers(firstNumbers)
		return r
	}
	number := func(r *Resort, id string) int {
		s, err := r.controls.findSetting(id)
		if err != nil {
			t.Fatal(id, err)
		}
		return s.Value
	}
	r := open()
	for _, first := range firstNumbers {
		if got := number(r, first.id); got != first.n {
			t.Errorf("%s starts at %d, not %d", first.id, got, first.n)
		}
	}
	s, err := r.controls.findSetting(settingPerTrip)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.set(50); err != nil {
		t.Fatal(err)
	}
	if got := number(open(), settingPerTrip); got != 50 {
		t.Error("a restart has changed what somebody set:", got)
	}
}
