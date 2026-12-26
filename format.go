package main

import (
	"errors"
	"fmt"
	"io/fs"
)

// dataFormat is the form in which this version saves its data. A program leaves out
// fields it does not know when it saves a file again, so an older one would lose what a
// newer one has added, without an error. Raise this number whenever going back to the
// version before would lose or misread something that matters.
//
// readsFormat is the newest form that this version can work with and save again without
// a loss. Raise it one version earlier than dataFormat: then there is a version to go
// back to. It is never lower than dataFormat.
//
// cmd/pack reads both lines and puts them into park.json of a package.
const (
	dataFormat  = 2
	readsFormat = 2
)

type savedFormat struct {
	Format int `json:"format"`
}

// claim makes sure that this version can work with the data, before anything reads or
// changes it, and marks the data as its own. When it refuses, every file is as before.
func (s *store) claim() error {
	var saved savedFormat
	// Data from before there was a number is in the first form.
	if err := s.read(&saved, "format"); errors.Is(err, fs.ErrNotExist) {
		saved.Format = 1
	} else if err != nil || saved.Format < 1 {
		return fmt.Errorf("format.json in %s does not tell the form of the data, so nothing was read or changed; restore that file from the last backup", s.dir)
	} else if saved.Format >= dataFormat && saved.Format <= readsFormat {
		// A higher number stays: what a newer version has saved is still in there.
		return nil
	}
	if saved.Format > readsFormat {
		return fmt.Errorf("a newer version saved the data in %s: it is in form %d and this version knows up to %d. Nothing was read or changed. Start the newer version again, or restore the backup from before the update", s.dir, saved.Format, readsFormat)
	}
	// Before the first new field is saved: otherwise a crash in between would leave new
	// data that an older version takes for its own.
	return s.save(savedFormat{dataFormat}, "format")
}
