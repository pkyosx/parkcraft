package main

import (
	"slices"
	"testing"
	"time"
)

func TestStoryCounts(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	start := p.clock
	past := func(id string, minute int, avatars []AvatarRef, winners ...int) *Show {
		return &Show{ID: id, Kind: liveShow, Status: over, Game: Release{ID: "reversi"}, Avatars: avatars, Winners: winners, Ended: start.Add(time.Duration(minute) * time.Minute)}
	}
	a, a2, b, c := AvatarRef{ID: "a", Version: 1}, AvatarRef{ID: "a", Version: 2}, AvatarRef{ID: "b", Version: 1}, AvatarRef{ID: "c", Version: 1}
	show := past("now", 0, []AvatarRef{a2, b})
	show.Status, show.Start = playing, start.Add(10*time.Minute)
	s.active = append(s.active, show)
	s.played["reversi"] = []*Show{
		past("1", 1, []AvatarRef{a, b}, 1),
		// They have changed seats.
		past("2", 2, []AvatarRef{b, a}, 2),
		past("3", 3, []AvatarRef{a, c}),
		past("4", 4, []AvatarRef{a2, c}, 1),
		past("5", 5, []AvatarRef{b, a2}, 1),
		past("later", 11, []AvatarRef{a2, b}, 1),
	}
	// It was over before the start, but viewers had not seen the end yet.
	unseen := past("unseen", 0, []AvatarRef{a2, b}, 1)
	unseen.Ended = show.Start.Add(time.Second - liveDelay)
	s.played["reversi"] = slices.Insert(s.played["reversi"], 5, unseen)
	story, err := s.story("now")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Teller{"a", 2, 5, 3, 1, 1, -1, []int{1, 2}}); text(story.Players[0]) != text(want) {
		t.Error(text(story.Players[0]))
	}
	if want := (Teller{"b", 1, 3, 1, 0, 2, 1, []int{1}}); text(story.Players[1]) != text(want) {
		t.Error(text(story.Players[1]))
	}
	// The same avatar can sit in several places, even on both sides.
	teams := past("teams", 0, []AvatarRef{a, a, c, a})
	teams.Status, teams.Start, teams.Game.ID = playing, show.Start, "armies"
	s.active = append(s.active, teams)
	s.played["armies"] = []*Show{past("6", 1, []AvatarRef{a, b, a, c}, 1, 2), past("7", 2, []AvatarRef{b, c, a, a}, 3, 4)}
	mixed, err := s.story("teams")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Teller{"a", 1, 1, 1, 0, 0, 1, []int{1}}); text(mixed.Players[0]) != text(want) {
		t.Error(text(mixed.Players[0]))
	}
	if want := (Teller{"c", 1, 2, 0, 0, 2, -2, []int{1}}); text(mixed.Players[2]) != text(want) {
		t.Error(text(mixed.Players[2]))
	}
	if together := story.Together; together.Matches != 3 || text(together.Wins) != "[2,1]" || together.Last.Match != "5" || text(together.Last.Winners) != "[2]" || text(together.Last.Versions) != "[2,1]" {
		t.Error(text(together))
	}
	if story.Enough != 10 {
		t.Error(story.Enough)
	}
}

// Asked every second, the story of a show says the same from the schedule to the
// moment when viewers have seen the last move, and after it.
func TestStageStorySecrecy(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	p.enter(t, "one", "reversi")
	p.enter(t, "two", "reversi")
	id := p.wait(t, "one", scheduled).Show
	first, _ := s.story(id)
	if len(first.Players) != 2 || first.Players[0].Matches+first.Players[1].Matches != 0 || first.Together.Last != nil {
		t.Fatal(text(first))
	}
	for range 400 {
		var now Story
		if code := p.fetch("/api/story/"+id, &now); code != 200 || text(now) != text(first) {
			t.Fatal(p.status("one").State, code, text(now))
		}
		if state := p.status("one").State; state == idle || state == offline {
			break
		}
		p.pass(t, time.Second)
	}
	p.join(t, "one", "reversi")
	p.join(t, "two", "reversi")
	next, _ := s.story(p.wait(t, "one", scheduled).Show)
	if played := next.Players[0].Matches + next.Players[1].Matches; played == 0 {
		t.Error("the finished match is missing", text(next))
	}
	if p.fetch("/api/story/nothing", nil) != 404 {
		t.Error("a show that does not exist has a story")
	}
}

// The story is worked out anew only when a match has been finished before the start.
func TestStoryOnce(t *testing.T) {
	p := openPark(t, t.TempDir())
	s := p.arena.stage
	a, b := AvatarRef{ID: "a", Version: 1}, AvatarRef{ID: "b", Version: 1}
	past := func(ended time.Time) *Show {
		return &Show{ID: "p", Kind: liveShow, Status: over, Game: Release{ID: "reversi"}, Avatars: []AvatarRef{a, b}, Winners: []int{1}, Ended: ended}
	}
	show := &Show{ID: "now", Kind: liveShow, Status: scheduled, Game: Release{ID: "reversi"}, Avatars: []AvatarRef{a, b}}
	s.active = append(s.active, show)
	matches := func() int {
		story, err := s.story("now")
		if err != nil {
			t.Fatal(err)
		}
		return story.Together.Matches
	}
	early := p.clock.Add(-time.Hour)
	s.played["reversi"] = []*Show{past(early)}
	if n := matches(); n != 1 {
		t.Error(n)
	}
	worked := show.told.story
	if matches(); show.told.story != worked {
		t.Error("worked out twice with nothing new")
	}
	s.played["reversi"] = append(s.played["reversi"], past(early))
	if n := matches(); n != 2 {
		t.Error("a match before the start is missing", n)
	}
	show.Status, show.Start = playing, p.clock
	s.played["reversi"] = append(s.played["reversi"], past(early))
	if n := matches(); n != 3 || !show.told.final {
		t.Error(n)
	}
	worked = show.told.story
	s.played["reversi"] = append(s.played["reversi"], past(p.clock.Add(time.Minute)))
	if matches(); show.told.story != worked {
		t.Error("worked out again after the start")
	}
}

func TestStageNumbersOnce(t *testing.T) {
	p := openPark(t, t.TempDir())
	first := p.announced(t).ID
	if err := p.arena.stage.cancel(first); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	if again := p.announced(t).ID; again == first {
		t.Error("the number of a cancelled exhibition is given out again", again)
	}
}
