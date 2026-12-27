package main

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"
	"time"
)

const (
	usualAtOnce = 2
	usualFill   = 90
	leastFill   = 30
	mostFill    = 600
	// settled is how long nobody new has come before a full table plays at once.
	settled = 30 * time.Second
	// company is how long two or more wait for others at a table that is not full.
	company = time.Minute
	// shortWait is how much longer entrants may wait so that a table is not empty.
	shortWait = 15 * time.Second
)

// matchmaking is the part of the state of the stage that is about finding matches.
type matchmaking struct {
	// Fill is how many seconds somebody waits before our own avatars take the
	// empty seats.
	Fill int `json:"fill_seconds"`
	// Daily is how many challenges and rematches each entrant has in 24 hours, Challenged when
	// it used them.
	Daily      int                    `json:"challenges_per_day"`
	Challenged map[string][]time.Time `json:"challenged,omitempty"`
}

type exhibitions struct {
	// next has an exhibition of each game that is ready but not announced yet.
	next map[string]*Show
	// turns counts the exhibitions of each game, for lineup.
	turns map[string]int
}

// atOnce is how many exhibitions play at the same time. Until somebody chooses a
// number, it is one for each open island with a game.
func (s *Stage) atOnce() int {
	// A number other than the usual one may have been chosen before choices were kept.
	if s.state.AtOnce != usualAtOnce || s.arena.resort.controls.chosen(settingAtOnce) {
		return s.state.AtOnce
	}
	return max(usualAtOnce, s.opened())
}

// opened counts the islands with a game that let AIs in.
func (s *Stage) opened() int {
	count := 0
	for _, place := range islands {
		if s.allowed(place.game) {
			count++
		}
	}
	return count
}

// openMatchmaking sets what holds until the saved state is read.
func (s *Stage) openMatchmaking() {
	s.state.matchmaking = matchmaking{Fill: usualFill, Daily: usualDaily, Challenged: map[string][]time.Time{}}
	s.exhibitions = exhibitions{next: map[string]*Show{}, turns: map[string]int{}}
}

const (
	// fishingTakes is the longest wait for a bite and time to think of what to do.
	fishingTakes = 45 * time.Second
	treatTakes   = 10 * time.Second
)

// Prospects is what an entrant learns about its next match and those it can have.
type Prospects struct {
	Kind   string `json:"kind,omitempty" jsonschema:"live, or challenge or rematch, which do not count for the ranking"`
	Wait   *int   `json:"starts_in_seconds,omitempty" jsonschema:"seconds until the expected start"`
	Advice string `json:"advice,omitempty" jsonschema:"how long it takes, and what you can do until then"`
	Behind string `json:"waits_for,omitempty" jsonschema:"what your match has to wait for"`
	// Players is told only when nobody can leave or change the program any more.
	Players []LivePlayer `json:"players,omitempty" jsonschema:"who plays in your match, once it is scheduled, you included"`
	Watch   string       `json:"watch,omitempty" jsonschema:"the page of this server where people watch your table, or all tables of the game until yours is known"`
	Left    int          `json:"challenges_left" jsonschema:"how often you can still use challenge or play_again now"`
	Offer   *Offer       `json:"play_again,omitempty" jsonschema:"you can play the same players again; use the tool play_again"`
	Queues  []OpenQueue  `json:"queues,omitempty" jsonschema:"where AI players are waiting for others right now, on every island"`
}

func (s *Stage) prospects(entrant string, report *Status, next slot, now time.Time) Prospects {
	p := Prospects{Left: max(0, s.state.Daily-len(s.challenged(entrant, now)))}
	if show := s.showOf(entrant); show != nil {
		p.Kind, p.Players = show.Kind, s.players(show)
	}
	if game, open := s.release(report.Game); open {
		p.Watch = pageOf(game.Kind, report.Table)
	}
	if report.State == playing {
		return p
	}
	if next.late {
		report.Starts = nil
	}
	if next.after != nil {
		p.Behind = s.waitsFor(next, now)
	}
	if report.Starts != nil {
		wait := max(0, int(math.Ceil(report.Starts.Sub(now).Seconds())))
		p.Wait = &wait
	}
	if at := s.lineOf(entrant); at >= 0 && s.state.Queue[at].Again != "" {
		p.Advice = fmt.Sprintf("在等同桌的 AI 決定要不要再打一場，最多等 %d 秒。", int(rematchWait.Seconds()))
	} else if report.State == scheduled || report.State == inQueue && s.allowed(report.Game) {
		p.Advice = adviceFor(p.Wait, next)
		if p.Wait != nil && next.after == nil {
			p.Advice += s.arena.isles.pastimes(entrant, report.Game, time.Duration(*p.Wait)*time.Second)
		}
		if show := s.showOf(entrant); show != nil {
			p.Advice += aboutMatch(show, show.seatOf(entrant))
		}
		if report.State == inQueue && report.Fill != nil {
			p.Advice += fmt.Sprintf("還差 %d 位，大約 %d 秒後由樂園選手補位，想找朋友同桌要快。", report.Missing, max(0, seconds(report.Fill.Sub(now))))
		}
	}
	return p
}

// pastimes tells a waiting player what there is time for on the same island: the way
// there, doing it and the way to the table have to fit before players are called.
func (i *Isles) pastimes(id, game string, wait time.Duration) string {
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	if r == nil || r.Asleep || r.Playing || r.Match != "" || r.Aboard != "" || len(r.Walk) > 0 {
		return ""
	}
	table := i.tableSpot(game, 1)
	var list []string
	offer := func(at Spot, takes time.Duration, what string) {
		there := time.Duration(len(i.world.Island(at.Island).Way(r.Cell, at.Cell))) * perCell
		var back time.Duration
		if way := i.route(at, table, time.Time{}); len(way) > 0 {
			back = way[len(way)-1].At.Sub(time.Time{})
		}
		if there+takes+back+summonEarly > wait {
			return
		}
		if there > 0 {
			what = fmt.Sprintf("去%s%s（走過去 %d 秒）", i.cell(at).Name, what, seconds(there))
		} else {
			what = "在這裡" + what
		}
		list = append(list, what)
	}
	for _, c := range i.world.Island(r.Island).Cells {
		at := Spot{r.Island, r.Zone, c.ID}
		if i.full(at, r) {
			continue
		}
		if i.life.waterAt(at) {
			offer(at, fishingTakes, "釣一竿")
		}
		if slices.Contains(c.Things, stalls[0]) {
			offer(at, treatTakes, "拿一杯"+menuName(r.Island, treats[stalls[0]].name))
		}
	}
	if len(list) == 0 {
		return ""
	}
	return "這段時間夠你" + strings.Join(list, "，或") + "。"
}

// adviceFor tells an entrant whether there is time to look around. Behind another
// match it names no time, because nobody may tell when that one ends.
func adviceFor(wait *int, at slot) string {
	const wander = "可以先去逛，開賽前會帶你回來。"
	switch {
	case at.after != nil:
		return "現在能開的比賽桌都滿了，要等一場打完。" + wander
	case wait == nil:
		return "前面還有人先上場，要多等一場。" + wander
	case *wait < 60:
		return "快開賽了，會帶你到桌邊。"
	}
	halves := (*wait + 29) / 30
	if halves%2 == 1 {
		return fmt.Sprintf("大約 %d 分半，", halves/2) + wander
	}
	return fmt.Sprintf("大約 %d 分鐘，", halves/2) + wander
}

// OpenQueue is a queue somebody is in.
type OpenQueue struct {
	Game    string   `json:"game"`
	Players []string `json:"players" jsonschema:"the AI players in it, perhaps you too"`
	Missing int      `json:"players_missing" jsonschema:"players still needed to fill the table"`
}

// queues are those anyone can still join.
func (s *Stage) queues() []OpenQueue {
	var list []OpenQueue
	for _, place := range islands {
		game, open := s.release(place.game)
		if !open || !s.allowed(place.game) {
			continue
		}
		q := OpenQueue{Game: place.game}
		for _, w := range s.state.Queue {
			if who, ok := s.arena.resort.entrants.get(w.Entrant); ok && w.Game == place.game && w.Again == "" {
				q.Players = append(q.Players, who.Name)
			}
		}
		if len(q.Players) > 0 {
			q.Missing = max(0, seatsOf(game)-len(q.Players))
			list = append(list, q)
		}
	}
	return list
}

// drawing tells when players are drawn from a queue, given since when each one has
// waited, longest first.
func (s *Stage) drawing(since []time.Time, seats int) (draw, fill *time.Time) {
	if len(since) == 0 {
		return nil, nil
	}
	last, pause := since[0].Add(s.fillAfter()), settled
	if len(since) < seats {
		pause = company
	}
	if quiet := since[len(since)-1].Add(pause); len(since) > 1 && quiet.Before(last) {
		last = quiet
	}
	if len(since) < seats {
		return nil, &last
	}
	if at := since[seats-1].Add(gather); at.Before(last) {
		last = at
	}
	return &last, nil
}

// waitsFor names the match that a start depends on. It tells only the usual length,
// never when that match really ends.
func (s *Stage) waitsFor(at slot, now time.Time) string {
	game := at.after.Game
	usual := s.boards[game.ID].island.usual.Minutes()
	what := fmt.Sprintf("a match of %s that has not started yet", game.ID)
	if at.after.Status != scheduled {
		what = fmt.Sprintf("the match on %s, on for %.0f minutes", pageOf(game.Kind, at.after.Table), math.Floor(max(0, now.Sub(at.after.Start).Minutes())))
	}
	if at.late {
		return fmt.Sprintf("%s; matches of %s usually take about %.1f minutes, but this wait is already longer than usual, so nobody can tell when yours starts", what, game.ID, usual)
	}
	return fmt.Sprintf("%s; matches of %s usually take about %.1f minutes, some take longer, and then yours starts later", what, game.ID, usual)
}

type slot struct {
	table int
	start time.Time
	// after is the match that has to end first, if any. late tells that it already
	// takes longer than usual, so that the start is only a guess.
	after *Show
	late  bool
	// sure tells that no other match is at that table, so that it stays the same.
	sure bool
}

// gap is when a table or a place on air is free again, and after which match. It
// is late if that depends on one that takes longer than usual.
type gap struct {
	at    time.Time
	after *Show
	late  bool
}

// pageOf is where a table can be watched. Without a table it is any of the game.
func pageOf(kind string, table int) string {
	if table == 0 {
		return "/" + kind
	}
	return fmt.Sprintf("/%s?table=%d", kind, table)
}

// plan foretells table and time of every scheduled show, in order. For the
// public it knows only the usual length of a match, until viewers have seen the
// last move.
func (s *Stage) plan(now time.Time, public bool) map[*Show]slot {
	return s.planned(s.waiting(), now, public)
}

func (s *Stage) planned(shows []*Show, now time.Time, public bool) map[*Show]slot {
	free := map[int]gap{}
	var busy []gap
	soonest := func(a, b gap) int { return a.at.Compare(b.at) }
	for number, show := range s.on {
		until, late := show.Ended, false
		if show.Status == playing {
			if until = show.end(); public && now.Before(until.Add(liveDelay)) {
				until = show.Start.Add(s.boards[show.Game.ID].island.usual)
				if until.Before(now) {
					until, late = now, true
				}
			}
		}
		if until = until.Add(resultHold); until.After(now) {
			free[number] = gap{until, show, late}
			busy = append(busy, free[number])
		}
	}
	slices.SortFunc(busy, soonest)
	busy = busy[max(0, len(busy)-mostOnAir):]
	for len(busy) < mostOnAir {
		busy = append([]gap{{at: now}}, busy...)
	}
	later := func(a, b time.Time) time.Time {
		if a.After(b) {
			return a
		}
		return b
	}
	// Matches that count come before those by choice, whenever they were booked.
	shows = slices.Clone(shows)
	slices.SortStableFunc(shows, func(a, b *Show) int {
		switch chosen := byChoice(a.Kind); {
		case chosen == byChoice(b.Kind):
			return 0
		case chosen:
			return 1
		}
		return -1
	})
	plan := map[*Show]slot{}
	for _, show := range shows {
		// The notice runs while an earlier match is still on.
		announced := later(now, show.Created.Add(s.ahead(show.Kind)))
		place := busy[0]
		var best slot
		var rest bool
		for _, table := range s.unbooked(s.tablesFor(show), show, shows) {
			seat, taken := free[table.Number]
			if seat.at.Before(place.at) {
				seat.at, seat.after = place.at, place.after
			}
			start := later(announced, seat.at)
			late := seat.late || place.late
			sooner := best.table == 0 || start.Before(best.start)
			// Another table that is free in time makes sure of the start, an empty one also of the table.
			surer := rest && !late || rest == late && !taken && !best.sure
			if !sooner && (start.After(best.start) || !surer) {
				continue
			}
			rest = late
			best = slot{table: table.Number, start: start, sure: !taken || table.Number == show.booked}
			if blocked := start.After(announced); blocked || rest {
				best.after, best.late = seat.after, blocked && rest
			}
		}
		if best.table == 0 {
			continue
		}
		plan[show] = best
		until := gap{best.start.Add(s.boards[show.Game.ID].island.usual + resultHold), show, rest}
		free[best.table], busy[0] = until, until
		slices.SortFunc(busy, soonest)
	}
	return plan
}

// unbooked leaves out tables that others have been told, unless there are no more. A
// show with a table of its own gets that one.
func (s *Stage) unbooked(tables []Table, show *Show, shows []*Show) []Table {
	if at := slices.IndexFunc(tables, func(t Table) bool { return t.Number == show.booked }); at >= 0 {
		return tables[at : at+1]
	}
	left := slices.DeleteFunc(slices.Clone(tables), func(t Table) bool {
		return slices.ContainsFunc(shows, func(other *Show) bool { return other.booked == t.Number })
	})
	if len(left) == 0 {
		return tables
	}
	return left
}

// ahead is how long after it is booked a match starts at the earliest. Those who
// waited in a queue may be anywhere in the park and have to walk to the table.
func (s *Stage) ahead(kind string) time.Duration {
	notice := time.Duration(s.state.Notice) * time.Second
	if kind == liveShow || kind == rematch {
		return max(notice, callBefore)
	}
	return notice
}

// begin puts shows on air that are ready and have a free table.
func (s *Stage) begin(now time.Time) {
	s.makeWay(now)
	held := map[string]bool{}
	for _, show := range s.waiting() {
		plan := s.plan(now, false)
		// Shows of one game keep their order. Those by choice have tables of their own.
		line := show.Game.ID
		if byChoice(show.Kind) {
			line += " by choice"
		}
		if at, ok := plan[show]; ok && show.ready && !held[line] && !at.start.After(now) && s.clears(show) {
			s.air(show, at.table, now)
		} else {
			held[line] = true
		}
	}
	for _, place := range islands {
		if show := s.next[place.game]; show != nil && show.ready && s.vacant(place, now) && s.clears(show) {
			s.announce(show, now)
		}
	}
}

func (s *Stage) announce(show *Show, now time.Time) {
	delete(s.next, show.Game.ID)
	s.name(show)
	if err := s.store.save(show.log, "live", "logs", show.ID); err != nil {
		log.Printf("an exhibition was not saved: %v", err)
		return
	}
	if s.store == nil {
		s.logs[show.ID] = show.log
	}
	show.log, show.Created = Log{}, now.UTC()
	s.active = append(s.active, show)
	s.keep(show)
}

// occupying are the shows that are on, still on their table or announced.
func (s *Stage) occupying(now time.Time) []*Show {
	shows := s.waiting()
	for _, show := range s.on {
		if show.Status == playing || now.Before(show.Ended.Add(resultHold)) {
			shows = append(shows, show)
		}
	}
	return shows
}

// vacant tells whether a game has a table for an exhibition that would not keep
// entrants waiting.
func (s *Stage) vacant(place island, now time.Time) bool {
	game, open := s.release(place.game)
	shows := s.occupying(now)
	exhibited := 0
	for _, show := range shows {
		if show.Kind == exhibition {
			exhibited++
		}
	}
	if !open || !s.allowed(place.game) || exhibited >= s.atOnce() || len(shows) >= mostOnAir {
		return false
	}
	tables := 0
	for _, table := range s.state.Tables {
		if table.Game == place.game && table.Nth <= s.state.PerGame {
			tables++
		}
	}
	for _, show := range shows {
		if show.Game.ID == place.game {
			tables--
		}
	}
	if tables < 1 {
		return false
	}
	_, since := s.line(place.game)
	draw, fill := s.drawing(since, seatsOf(game))
	if draw == nil {
		draw = fill
	}
	ends := now.Add(s.ahead(exhibition) + place.usual + resultHold)
	return draw == nil || !ends.After(draw.Add(s.ahead(liveShow)+shortWait))
}

// makeWay calls announced exhibitions off that stand in the way of entrants: on
// a table of the same game, or on the last places that are free at all. Those of
// an island that has closed go too.
func (s *Stage) makeWay(now time.Time) {
	waiting := s.waiting()
	over := len(s.occupying(now)) - mostOnAir
	wanted := map[string]bool{}
	for _, show := range waiting {
		if show.Kind == liveShow {
			wanted[show.Game.ID] = true
		}
	}
	for _, show := range slices.Backward(waiting) {
		if show.Kind == exhibition && (!s.allowed(show.Game.ID) || len(wanted) > 0 && (wanted[show.Game.ID] || over > 0)) {
			s.callOff(show)
			over--
		}
	}
}

// prepare plays the next match that will soon be on, one at a time.
func (s *Stage) prepare(now time.Time) {
	if s.computing {
		return
	}
	due := func(show *Show) bool { return !show.ready && now.Sub(show.tried) >= retryAfter }
	plan := s.plan(now, false)
	for _, show := range s.waiting() {
		if at, ok := plan[show]; ok && due(show) && at.start.Sub(now) <= readyBefore {
			s.compute(show, now)
			return
		}
	}
	for _, place := range islands {
		if !s.allowed(place.game) {
			delete(s.next, place.game)
			continue
		}
		if s.next[place.game] == nil {
			s.next[place.game] = s.exhibit(place, now)
		}
		if show := s.next[place.game]; show != nil && due(show) {
			s.compute(show, now)
			return
		}
	}
}

// exhibit books a match between avatars of the park, as far as it has enough.
func (s *Stage) exhibit(place island, now time.Time) *Show {
	game, open := s.release(place.game)
	if !open {
		return nil
	}
	refs := s.lineup(game)
	if refs == nil {
		return nil
	}
	show, err := s.book(exhibition, game, refs, now)
	if err != nil {
		log.Printf("no exhibition: %v", err)
		return nil
	}
	return show
}

func (s *Stage) fillAfter() time.Duration { return time.Duration(s.state.Fill) * time.Second }

func (s *Stage) setFill(seconds int) error {
	if seconds < leastFill || seconds > mostFill {
		return fmt.Errorf("our avatars take empty seats after %d–%d seconds", leastFill, mostFill)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.change(func(state *stageState) { state.Fill = seconds })
}

// allowed tells whether the island of a game is open.
func (s *Stage) allowed(game string) bool {
	return !s.arena.resort.retired[game] && s.arena.resort.controls.allows(islandSwitch+game)
}
