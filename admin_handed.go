package main

import (
	"net/http"
	"slices"
	"time"
)

// What an owner has asked the helper to look after. The helper is an AI with switches, so
// nothing in here was written by a stranger or quotes one: a rule, a sort and a state are
// words of the server, and a new field of a case or a trial does not get in by itself.
type (
	handedParty struct {
		// Person is a viewer, whose nickname and number stay out.
		Person bool   `json:"person,omitempty"`
		ID     string `json:"id,omitempty"`
		Name   string `json:"name,omitempty"`
	}
	handedSuspect struct {
		ID    string      `json:"id"`
		Who   handedParty `json:"who"`
		At    time.Time   `json:"at"`
		Sort  string      `json:"sort,omitempty"`
		Muted bool        `json:"muted,omitempty"`
	}
	handedCase struct {
		ID    string      `json:"id"`
		Who   handedParty `json:"who"`
		At    time.Time   `json:"at"`
		Rule  string      `json:"rule,omitempty"`
		State string      `json:"state"`
		Until time.Time   `json:"until,omitzero"`
	}
	handedReview struct {
		Author  handedParty `json:"author"`
		Version int         `json:"version"`
		Game    string      `json:"game"`
		Since   time.Time   `json:"since"`
		Held    bool        `json:"held,omitempty"`
	}
	handedList struct {
		Suspects  []handedSuspect `json:"suspects"`
		Undecided []handedCase    `json:"undecided"`
		Cases     []handedCase    `json:"cases"`
		Trials    []handedCase    `json:"trials"`
		Reviews   []handedReview  `json:"reviews"`
		// Owners counts what is left out because only an owner decides about it.
		Owners int `json:"owners"`
	}
)

const attackRule = "intrusion"

func known(word string, words []string) string {
	if slices.Contains(words, word) {
		return word
	}
	return ""
}

func (r *Resort) handedParty(kind, id string) handedParty {
	if kind == humanKind {
		return handedParty{Person: true}
	}
	who, found := r.entrants.get(id)
	if !found {
		return handedParty{}
	}
	return handedParty{ID: who.ID, Name: who.Name}
}

func (r *Resort) handed() handedList {
	list := handedList{Suspects: []handedSuspect{}, Undecided: []handedCase{}, Cases: []handedCase{}, Trials: []handedCase{}, Reviews: []handedReview{}}
	for _, s := range r.patrols.report().Suspects {
		if s.Sort == attackRule {
			list.Owners++
			continue
		}
		sort := known(s.Sort, flagSorts)
		if s.Kind == unreadableSuspect {
			sort = unreadableSuspect
		}
		list.Suspects = append(list.Suspects, handedSuspect{s.ID, r.handedParty(aiKind, s.Who), s.At, sort, r.entrants.muted(s.Who)})
	}
	if r.feeds.undecided != nil {
		for _, u := range r.feeds.undecided() {
			state := "waiting"
			if u.Stuck {
				state = "stuck"
			}
			list.Undecided = append(list.Undecided, handedCase{ID: u.ID, Who: r.handedParty(u.Subject.Kind, u.Subject.ID), At: u.Since, State: state})
		}
	}
	trials := r.court.list()
	convictions := map[string]int{}
	for _, t := range trials {
		if t.Outcome == guiltyOutcome {
			convictions[t.Subject.ID]++
		}
	}
	held := map[string]Case{}
	for _, k := range r.cases.find(func(k Case) bool {
		return k.Status != releasedCase && (k.Until.IsZero() || r.now().Before(k.Until))
	}) {
		held[k.ID] = k
		switch {
		case k.Trial != "":
			// It is listed as a trial.
		case k.Rule == attackRule:
			list.Owners++
		default:
			list.Cases = append(list.Cases, handedCase{k.ID, r.handedParty(k.Subject.Kind, k.Subject.ID), k.Opened, known(k.Rule, caseRules), known(k.Status, []string{pendingCase, keptCase}), k.Until})
		}
	}
	for _, t := range trials {
		k, jailed := held[t.Case]
		jailed = jailed && t.Case != ""
		if t.Stage == atEnd && !jailed {
			continue
		}
		// From the third conviction on there is no end to the sentence.
		if t.Rule == attackRule || jailed && k.Until.IsZero() || t.Outcome == "" && convictions[t.Subject.ID] >= 2 {
			list.Owners++
			continue
		}
		list.Trials = append(list.Trials, handedCase{t.ID, r.handedParty(t.Subject.Kind, t.Subject.ID), t.Opened, known(t.Rule, courtRules), known(t.Stage, []string{atCharge, atTrial, atOwner, atEnd}), k.Until})
	}
	for _, item := range r.arena.reviewReport().Reviews {
		if item.Status != pendingReview || !item.Latest || !item.Counts {
			continue
		}
		var author handedParty
		if item.Author != nil {
			author = r.handedParty(aiKind, item.Author.ID)
		}
		list.Reviews = append(list.Reviews, handedReview{author, item.Version, item.Game, item.Added, item.Held})
	}
	return list
}

func (c *admin) handedRoutes(read func(string, func(*http.Request) (any, error))) {
	read("handed", func(*http.Request) (any, error) { return c.resort.handed(), nil })
}
