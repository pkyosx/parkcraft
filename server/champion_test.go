package main

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"ai-resort/internal/hearts"
)

// championPark has a guest with an approved program of its own at the desk of the reversi island.
func championPark(t *testing.T) (*park, *Entrant) {
	t.Helper()
	p, guests := bookable(t, "a1")
	p.flip(t, championSwitch, true)
	who := guests["a1"]
	if got := p.stores(who, "reversi", 1); got != "" {
		t.Fatal(got)
	}
	p.decide(t, avatarID(who.ID, "reversi"), approvedReview)
	p.put(who.ID, deskOf("reversi"))
	return p, who
}

// concluded is a challenge that is over, with the guest in the first seat.
func concluded(who *Entrant, winners ...int) *Show {
	return &Show{ID: "s1", Kind: challenge, Status: over, Game: Release{ID: "reversi", Kind: reversiKind}, Scores: []int{30, 34}, Winners: winners, Faults: []int{0, 0}, Avatars: []AvatarRef{
		{ID: avatarID(who.ID, "reversi"), Version: 1, Author: AuthorRef{who.ID, who.Name}},
		{ID: reversiChampion.avatar, Version: 7, House: true},
	}}
}

func (p *park) meets(who string, show *Show) string {
	p.arena.isles.mu.Lock()
	defer p.arena.isles.mu.Unlock()
	return p.arena.isles.afterChampion(who, show)
}

func (p *park) stamped(id, stamp string) (count int) {
	p.arena.isles.mu.Lock()
	defer p.arena.isles.mu.Unlock()
	for _, s := range p.arena.isles.holiday.memory(id).Stamps {
		if s.ID == stamp {
			count++
		}
	}
	return count
}

func TestChampionPrize(t *testing.T) {
	c := reversiChampion
	for name, test := range map[string]struct {
		edit  func(*Show)
		want  string
		prize bool
	}{
		"won":                    {func(s *Show) { s.Winners = []int{1} }, c.beaten, true},
		"won with a slip":        {func(s *Show) { s.Winners, s.Faults = []int{1}, []int{3, 0} }, c.beaten, true},
		"champion failed":        {func(s *Show) { s.Winners, s.Faults = []int{1}, []int{0, 1} }, "這次不算打敗牠", false},
		"drawn":                  {func(s *Show) { s.Winners = nil }, c.even, false},
		"shared the win":         {func(s *Show) { s.Winners = []int{1, 2} }, c.even, false},
		"lost":                   {func(s *Show) { s.Winners = []int{2} }, c.spare, false},
		"lost by failing":        {func(s *Show) { s.Winners, s.Faults = []int{2}, []int{4, 0} }, "有 4 回合出錯", false},
		"lent program":           {func(s *Show) { s.Winners, s.Avatars[0].ID = []int{1}, "reversi-search" }, "", false},
		"program of another":     {func(s *Show) { s.Winners, s.Avatars[0].ID = []int{1}, "guest-other-reversi" }, "", false},
		"another rival":          {func(s *Show) { s.Winners, s.Avatars[1].ID = []int{1}, "reversi-search" }, "", false},
		"champion plays for one": {func(s *Show) { s.Winners, s.Avatars[1].House = []int{1}, false }, "", false},
		"rematch":                {func(s *Show) { s.Winners, s.Kind = []int{1}, rematch }, "", false},
		"ranking":                {func(s *Show) { s.Winners, s.Kind = []int{1}, liveShow }, "", false},
		"called off":             {func(s *Show) { s.Winners, s.Status = []int{1}, calledOff }, "", false},
		"broken off":             {func(s *Show) { s.Winners, s.Error = []int{1}, "the match could not be played" }, "", false},
		"without a champion":     {func(s *Show) { s.Winners, s.Game.ID = []int{1}, "armies" }, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			p, who := championPark(t)
			show := concluded(who)
			test.edit(show)
			got := p.meets(who.ID, show)
			if test.want == "" && got != "" || !strings.Contains(got, test.want) {
				t.Errorf("%q, not %q", got, test.want)
			}
			if prize := p.stamped(who.ID, c.stamp) == 1; prize != test.prize || strings.Contains(got, c.beaten) != test.prize {
				t.Errorf("stamp %t, %q", prize, got)
			}
		})
	}
	t.Run("once, also after a restart", func(t *testing.T) {
		p, who := championPark(t)
		if got := p.meets(who.ID, concluded(who, 1)); !strings.Contains(got, c.beaten) {
			t.Fatal(got)
		}
		for range 2 {
			if got := p.meets(who.ID, concluded(who, 1)); got != c.says(c.again) || p.stamped(who.ID, c.stamp) != 1 {
				t.Fatal(got)
			}
			p.start(t)
		}
	})
	t.Run("closed", func(t *testing.T) {
		p, who := championPark(t)
		p.flip(t, championSwitch, false)
		for _, winner := range []int{1, 2} {
			if got := p.meets(who.ID, concluded(who, winner)); got != "" || p.stamped(who.ID, c.stamp) != 0 {
				t.Error(got)
			}
		}
	})
	t.Run("closed at first", func(t *testing.T) {
		if openPark(t, t.TempDir()).controls.allows(championSwitch) {
			t.Error("open")
		}
	})
}

// TestStageChampionTells follows a match to its end: only the player hears from the champion,
// and not before viewers have seen the result.
func TestStageChampionTells(t *testing.T) {
	c := reversiChampion
	p, who := championPark(t)
	s := p.arena.stage
	other := p.visit(t, "other")
	other("look", struct{}{}, "")
	p.put("other", deskOf("reversi"))
	if _, err := s.duel(who.ID, internalSource, DuelInput{"reversi", c.avatar, avatarID(who.ID, "reversi")}); err != nil {
		t.Fatal(err)
	}
	p.wait(t, who.ID, playing)
	s.mu.Lock()
	show := s.showOf(who.ID)
	show.Winners, show.Faults = []int{show.seatOf(who.ID) + 1}, make([]int, 2)
	s.mu.Unlock()
	heard := func(id string) string {
		p.arena.isles.mu.Lock()
		defer p.arena.isles.mu.Unlock()
		return text(p.resident(id))
	}
	for p.clock.Before(show.end().Add(liveDelay - 2*time.Second)) {
		if p.stamped(who.ID, c.stamp) != 0 || strings.Contains(heard(who.ID), c.beaten) {
			t.Fatal("told before the result")
		}
		p.pass(t, time.Second)
	}
	for range 10 {
		p.pass(t, time.Second)
	}
	if p.stamped(who.ID, c.stamp) != 1 || !strings.Contains(heard(who.ID), c.beaten) {
		t.Error("the winner was not told:", heard(who.ID))
	}
	if strings.Contains(heard("other"), c.beaten) {
		t.Error("somebody else was told")
	}
	for _, path := range []string{"/api/islands", "/api/islands/reversi/1", "/api/matches/" + show.ID, "/api/residents/" + who.ID} {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
		if body := answer.Body.String(); strings.Contains(body, c.beaten) {
			t.Errorf("%s shows what the champion said: %s", path, body)
		}
	}
}

func TestChampionInvites(t *testing.T) {
	c := reversiChampion
	invited := func(p *park, id string, at Spot) string {
		i := p.arena.isles
		p.put(id, at)
		i.mu.Lock()
		defer i.mu.Unlock()
		r := i.residents[id]
		before := len(r.Events)
		i.holiday.noticed(r, "arrive", nil)
		text := ""
		for _, h := range r.Events[before:] {
			if strings.Contains(h.Text, c.name) {
				text += h.Text
			}
		}
		return text
	}
	square := Spot{"reversi", 1, "cloister"}
	fresh := func(t *testing.T) (*park, *Entrant) {
		p, guests := bookable(t, "a1")
		p.flip(t, championSwitch, true)
		return p, guests["a1"]
	}
	how := "opponent 填 " + c.avatar
	p, who := fresh(t)
	if got := invited(p, who.ID, square); !slices.ContainsFunc(c.invite, func(line string) bool { return got == c.says(line) }) {
		t.Errorf("on the island: %q", got)
	}
	if got := invited(p, who.ID, deskOf("reversi")); !strings.HasPrefix(got, "想挑戰館主") || !strings.Contains(got, how) || !strings.Contains(got, avatarID(who.ID, "reversi")) {
		t.Errorf("at the desk: %q", got)
	}
	for _, at := range []Spot{square, deskOf("reversi")} {
		if got := invited(p, who.ID, at); got != "" {
			t.Errorf("again: %q", got)
		}
	}
	for name, edit := range map[string]func(*park, *Entrant){
		"closed":            func(p *park, _ *Entrant) { p.flip(t, championSwitch, false) },
		"without uploads":   func(p *park, _ *Entrant) { p.flip(t, guestUploadSwitch, false) },
		"without duels":     func(p *park, _ *Entrant) { p.flip(t, guestDuelSwitch, false) },
		"beaten once":       func(p *park, who *Entrant) { p.put(who.ID, deskOf("hearts")); p.meets(who.ID, concluded(who, 1)) },
		"on another island": nil,
	} {
		p, who := fresh(t)
		at := deskOf("reversi")
		if edit == nil {
			at = deskOf("hearts")
		} else {
			edit(p, who)
		}
		if got := invited(p, who.ID, at); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestHeartsAdvice(t *testing.T) {
	trick := func(number, winner, points int, cards ...hearts.Card) json.RawMessage {
		plays := []hearts.Play{}
		for i, card := range cards {
			plays = append(plays, hearts.Play{Seat: i + 1, Card: card})
		}
		data, err := json.Marshal(HeartsEvent{Action: "play", Position: HeartsPosition{Trick: &hearts.Trick{Number: number, Plays: plays, Winner: winner, Points: points}}})
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	for name, test := range map[string]struct {
		scores []int
		events []json.RawMessage
		want   string
	}{
		"took the queen": {[]int{14, 5, 5, 2}, []json.RawMessage{trick(3, 1, 1, "KH", "2H", "3H", "4H"), trick(9, 1, 13, "KS", "QS", "3S", "4S")}, "你第 9 墩用黑桃 K 收下了黑桃 Q"},
		"many hearts":    {[]int{4, 13, 5, 4}, []json.RawMessage{trick(3, 1, 4, "KH", "2H", "3H", "4H"), trick(9, 2, 13, "2S", "KS", "3S", "QS")}, "你收最多分的是第 3 墩，用紅心 K 收了 4 分"},
		"shot the moon":  {[]int{26, 0, 26, 26}, nil, "有人把 26 分全收走了"},
		"nothing":        {[]int{0, 13, 13, 0}, []json.RawMessage{trick(3, 2, 4, "2H", "KH", "3H", "4H")}, ""},
		"unfinished":     {[]int{1, 1, 1, 1}, []json.RawMessage{trick(3, 0, 1, "KH", "2H")}, ""},
		"unreadable":     {[]int{1, 1, 1, 1}, []json.RawMessage{json.RawMessage("[")}, ""},
	} {
		got := heartsAdvice(&Show{Scores: test.scores, events: test.events}, 1)
		if !strings.HasPrefix(got, test.want) || test.want == "" && got != "" {
			t.Errorf("%s: %q, not %q", name, got, test.want)
		}
		if utf8.RuneCountInString(got) > 60 {
			t.Errorf("%s: %d characters", name, utf8.RuneCountInString(got))
		}
	}
}

func TestReversiAdvice(t *testing.T) {
	move := func(seat, x, y, one, two int) json.RawMessage {
		data, err := json.Marshal(Event{Seat: seat, Move: &Move{To: Cell{x, y}}, Position: Position{Scores: [2]int{one, two}}})
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	pass := json.RawMessage(`{"seat":2,"position":{}}`)
	var ahead []json.RawMessage
	for n := range 24 {
		ahead = append(ahead, move(n%2+1, 4, 4, 20, 10))
	}
	for name, test := range map[string]struct {
		events []json.RawMessage
		want   string
	}{
		"gave a corner": {[]json.RawMessage{move(1, 3, 3, 4, 1), pass, move(1, 7, 2, 5, 3), move(2, 8, 1, 3, 6)}, "你第 2 手下在 (7,2)，後來 (8,1) 的角"},
		"fewer corners": {[]json.RawMessage{move(2, 1, 8, 1, 4), move(1, 8, 8, 3, 3), move(2, 1, 1, 2, 5)}, "我拿了 2 個角，你拿了 1 個"},
		"lost a lead":   {ahead, "你到第 24 手都還領先"},
		"nothing":       {[]json.RawMessage{move(1, 3, 3, 4, 1)}, ""},
		"no events":     {nil, ""},
		"unreadable":    {[]json.RawMessage{json.RawMessage(`[`)}, ""},
	} {
		got := reversiAdvice(&Show{events: test.events}, 1)
		if !strings.HasPrefix(got, test.want) || test.want == "" && got != "" {
			t.Errorf("%s: %q, not %q", name, got, test.want)
		}
		if utf8.RuneCountInString(got) > 60 {
			t.Errorf("%s: %d characters", name, utf8.RuneCountInString(got))
		}
	}
}

// TestChampionsComplete keeps every champion playable: one of our avatars, a stamp of its
// own and all of its lines.
func TestChampionsComplete(t *testing.T) {
	p := openPark(t, t.TempDir())
	for game, c := range champions {
		release, _ := p.arena.stage.release(game)
		if !slices.ContainsFunc(p.arena.houseScripts(release), func(s Script) bool { return s.ID == c.avatar }) {
			t.Error(game, "has no avatar", c.avatar)
		}
		p.flip(t, championSwitch, true)
		if there := p.arena.isles.championOf(game) != nil; there != slices.Contains(examinedGames, game) {
			t.Error(game, "has a champion:", there)
		}
		p.flip(t, championSwitch, false)
		if stampOf(c.stamp).id == "" || len(c.invite) == 0 || len(c.lost) == 0 || slices.Contains(slices.Concat(c.invite, c.lost, []string{c.name, c.beaten, c.again, c.even, c.spare}), "") || c.advice == nil {
			t.Error(game, "lacks something")
		}
	}
}

// TestChampionInvitesAlone keeps the park from asking as well where a champion has asked.
func TestChampionInvitesAlone(t *testing.T) {
	p, guests := bookable(t, "a1")
	p.flip(t, teachSwitch, true)
	who, s := guests["a1"], p.arena.stage
	square, desk := Spot{"reversi", 1, "cloister"}, deskOf("reversi")
	asked := func(at Spot) bool {
		p.put(who.ID, at)
		i := p.arena.isles
		i.mu.Lock()
		i.residents[who.ID].taught = nil
		i.mu.Unlock()
		return s.invites(who.ID, at) != ""
	}
	for _, open := range []bool{false, true} {
		p.flip(t, championSwitch, open)
		if asked(square) == open || !asked(desk) {
			t.Error("champions open:", open)
		}
	}
	p.meets(who.ID, concluded(who, 1))
	if !asked(square) {
		t.Error("nobody asks one that has beaten the champion")
	}
}
