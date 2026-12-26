package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// Action is one line in the record of what was done to the park, by a person at
// the console or by a tool. An IP address is never in it, only the number of its
// source.
type Action struct {
	Time   time.Time `json:"time"`
	Who    string    `json:"who,omitempty"`
	Action string    `json:"action"`
	Target string    `json:"target"`
	OK     bool      `json:"ok"`
	Before string    `json:"before,omitempty"`
	After  string    `json:"after,omitempty"`
	Detail string    `json:"detail"`
	// Code is Detail for programs, where one of them reads it.
	Code string `json:"code,omitempty"`
	// helper is set while the account with limits acts. It is not kept.
	helper bool
}

// journal only ever adds lines.
type journal struct {
	mu    sync.Mutex
	store *store
	now   func() time.Time
}

func (j *journal) path() string { return filepath.Join(j.store.dir, "admin-log.jsonl") }

// notedLength is the most of a text that a line keeps. Tools pass on what their
// callers wrote, also when they refuse it.
const notedLength = 300

func shortened(text string) string {
	if runes := []rune(text); len(runes) > notedLength {
		return string(runes[:notedLength]) + "…"
	}
	return text
}

func (j *journal) note(action Action) {
	if j.store == nil {
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	action.Time = j.now().UTC()
	for _, text := range []*string{&action.Who, &action.Action, &action.Target, &action.Before, &action.After, &action.Detail} {
		*text = shortened(*text)
	}
	line, _ := json.Marshal(action)
	file, err := os.OpenFile(j.path(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		_, err = file.Write(append(line, '\n'))
		err = errors.Join(err, file.Sync(), file.Close())
	}
	if err != nil {
		log.Printf("console action was not recorded: %s: %v", line, err)
	}
}

// list answers all lines, newest first.
func (j *journal) list() []Action {
	list := []Action{}
	if j.store == nil {
		return list
	}
	j.mu.Lock()
	data, err := os.ReadFile(j.path())
	j.mu.Unlock()
	if err != nil {
		return list
	}
	for line := range bytes.Lines(data) {
		var action Action
		if json.Unmarshal(line, &action) == nil {
			list = append(list, action)
		}
	}
	slices.Reverse(list)
	return list
}
