package main

import "time"

// Reading is one number for the overview. Limit is left out when there is none.
type Reading struct {
	Value int
	Limit int
	Unit  string
	Alert bool
	Note  string
}

// Visitor is a person who watches the park and does more than look.
type Visitor struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Online     bool       `json:"online"`
	LastActive *time.Time `json:"last_active"`
	Place      string     `json:"place"`
	Visits     []Visit    `json:"-"`
}

// Visit names a source by its mark, which sources.meet gives. An address never
// leaves the sources.
type Visit struct {
	Source      string
	First, Last time.Time
}

// Undecided is a suspicion that the keepers have not come to a conclusion about.
// Its subject is not in jail.
type Undecided struct {
	ID      string    `json:"id"`
	Subject Party     `json:"subject"`
	Origin  string    `json:"origin"`
	Since   time.Time `json:"since"`
	// Remarks counts what was reported.
	Remarks int `json:"remarks,omitempty"`
	// Texts are those remarks, for a person to read.
	Texts []string `json:"texts,omitempty"`
	// Items are the same with the nicknames above them, to choose from.
	Items []ReportedItem `json:"items,omitempty"`
	// Failure is why the last try gave nothing: timeout, format, ids, missed,
	// quota or error. It is empty before the first try.
	Failure string `json:"failure,omitempty"`
	Tries   int    `json:"tries"`
	// Stuck waits for a person and is not sent any more.
	Stuck bool `json:"stuck,omitempty"`
}

// feeds is where features that come later put what the console shows of them.
// Whatever nobody provides is shown as not in use yet. Everything is set before
// the server takes requests, and called while no lock is held.
type feeds struct {
	// viewers are people online, checker counts sentences waiting for the checker.
	viewers, checker func() Reading
	// said lists the latest utterances of an AI or a person, newest first.
	said     func(kind, id string) []Utterance
	place    func(entrant string) string
	visitors func() []Visitor
	// undecided lists what waits for the keepers, oldest first.
	undecided func() []Undecided
}
