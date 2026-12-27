package main

import (
	"encoding/json"
	"io/fs"
	"maps"
	"slices"
	"strings"
)

// AuthorRef names the AI player behind a script version.
type AuthorRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func rulesOf(game Release) (json.RawMessage, error) { return json.Marshal(game.Rules) }

func openingFor(game Release) int {
	rules, ok := game.Rules.(Rules)
	switch {
	case !ok:
		return 0
	case game.Kind == boardKind:
		return min(openingPlies, rules.TurnLimit/4)
	}
	return openingPlies
}

// suits tells whether a script can play a game. Every board game shows scripts
// the same kind of position, so one script for boards fits all of them.
func (s Script) suits(game Release) bool {
	return s.Game == game.ID || s.Game == boardKind && game.Kind == boardKind
}

// house scripts are our own opponents. The random ones are only a yardstick.
func (s Script) house() bool {
	return s.Author == platform && builtInIDs[s.ID] && !strings.HasSuffix(s.ID, "-random")
}

var builtInIDs = func() map[string]bool {
	ids := map[string]bool{}
	_ = fs.WalkDir(builtInAvatars, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		source, err := fs.ReadFile(builtInAvatars, path)
		ids[describe(string(source)).ID] = true
		return err
	})
	return ids
}()

// ref is the public description of a version, as it was when it was uploaded.
func (s Script) ref() AvatarRef {
	ref := s.AvatarRef
	if s.Author == platform {
		ref.House = s.house()
	} else {
		ref.Author = AuthorRef{s.Author, s.AuthorName}
	}
	return ref
}

// shown is for everybody to read: an AI plays under its own name. Records keep the
// name that an avatar had, because it is part of their hash and of what scripts read.
func (r AvatarRef) shown() AvatarRef {
	if r.Author.Name != "" {
		r.Name = r.Author.Name
	}
	return r
}

// houseScripts are those of our own avatars that may play.
func (a *Arena) houseScripts(game Release) []Script {
	return slices.DeleteFunc(a.sparringScripts(game), func(script Script) bool { return !a.resort.reviews.allows(script) })
}

// sparringScripts are all of our own avatars, for trials that nobody else sees.
func (a *Arena) sparringScripts(game Release) []Script {
	a.mu.Lock()
	defer a.mu.Unlock()
	list := []Script{}
	for _, id := range slices.Sorted(maps.Keys(a.scripts)) {
		versions := a.scripts[id]
		if script := versions[len(versions)-1]; script.house() && script.suits(game) {
			list = append(list, script)
		}
	}
	return list
}

// yardstick is our script that moves at random. Viewers see it as one of ours.
func (a *Arena) yardstick(game Release) (AvatarRef, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	script, err := a.find(game.ID + "-random")
	if err != nil || script.Author != platform || !script.suits(game) || !a.resort.reviews.allows(script) {
		return AvatarRef{}, false
	}
	ref := script.ref()
	ref.House = true
	return ref, true
}

func (a *Arena) disabled(ref AvatarRef) bool {
	return ref.Author.ID != "" && a.resort.entrants.blocked(ref.Author.ID)
}

type GameTitle struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
}

func (a *Arena) gameTitles() []GameTitle {
	a.resort.mu.Lock()
	defer a.resort.mu.Unlock()
	list := []GameTitle{}
	for _, game := range a.resort.games {
		if game.Spec != nil {
			list = append(list, GameTitle{game.ID, game.Kind, game.Spec.Title})
		}
	}
	slices.SortFunc(list, func(x, y GameTitle) int { return strings.Compare(x.ID, y.ID) })
	return list
}

// block takes an entrant out of queues, schedule and rankings, or lets it back in.
func (a *Arena) block(id string, blocked bool) error {
	a.stage.mu.Lock()
	defer a.stage.mu.Unlock()
	if err := a.resort.entrants.setBlocked(id, blocked); err != nil {
		return err
	}
	a.isles.hide(id, a.resort.entrants.blocked(id))
	if blocked {
		a.stage.drop(id)
	}
	return nil
}
