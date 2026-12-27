package main

import (
	"os"
	"time"
)

// parkVersion is shown to viewers. Raise it with every release.
const parkVersion = "v0.38.0"

// commit is filled in when a release is built:
//
//	go build -ldflags "-X main.commit=$(git rev-parse --short HEAD)" -o local/resort ./server
var commit string

type Installed struct {
	Version string     `json:"version"`
	Commit  string     `json:"commit"`
	Time    *time.Time `json:"installed"`
}

// installed tells the console what runs. The time is that of the program file.
func installed() Installed {
	found := Installed{Version: parkVersion, Commit: commit}
	if path, err := os.Executable(); err == nil {
		if file, err := os.Stat(path); err == nil {
			at := file.ModTime().UTC()
			found.Time = &at
		}
	}
	return found
}
