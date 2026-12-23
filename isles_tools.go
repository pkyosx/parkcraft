package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ai-resort/internal/hearts"
	"ai-resort/internal/world"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	longestRest = 25 * time.Second
	mostSight   = 600
	mostMap     = 800
)

// TableSight is what somebody standing at a table sees, never more than viewers.
type TableSight struct {
	Table int `json:"table"`
	// Steps is how much of the match has been seen.
	Steps int      `json:"steps,omitempty"`
	Board []string `json:"board,omitempty" jsonschema:"reversi: rows y=1 to 8, B black, W white, . empty"`

	state, line string
}

// showing tells whether there is something to see on a table. Shows go on when
// the settings allow fewer tables.
func (s *Stage) showing(table int) bool {
	show := s.on[table]
	return show != nil && show.events != nil && (show.Status == playing || s.now().Sub(show.Ended) <= clearTable)
}

// sightOf describes a table as viewers see it, which is behind the server.
func (s *Stage) sightOf(game string, nth int) TableSight {
	at := slices.IndexFunc(s.state.Tables, func(t Table) bool { return t.Game == game && t.Nth == nth })
	if at < 0 || nth > s.state.PerGame && !s.showing(s.state.Tables[at].Number) {
		return TableSight{state: "收著的比賽桌", line: "這張比賽桌今天沒有開。"}
	}
	number, now := s.state.Tables[at].Number, s.now()
	sight := TableSight{Table: number, state: fmt.Sprintf("第 %d 桌，空著", number), line: fmt.Sprintf("第 %d 桌空著，等下一場比賽。", number)}
	show := s.on[number]
	if !s.showing(number) {
		return sight
	}
	seen := show.aired(now.Add(-liveDelay))
	var names []string
	for _, ref := range show.Avatars {
		names = append(names, ref.Name)
	}
	who := strings.Join(names, "、")
	sight.state = fmt.Sprintf("第 %d 桌，%s比賽中", number, who)
	if seen == 0 {
		sight.line = fmt.Sprintf("第 %d 桌，%s剛坐下，比賽就要開始。", number, who)
		return sight
	}
	sight.Steps = seen
	told, board := commentary(show, seen)
	if sight.Board = board; seen == len(show.offsets) {
		sight.state = fmt.Sprintf("第 %d 桌，%s剛比完", number, who)
	}
	sight.line = fmt.Sprintf("第 %d 桌，%s", number, told)
	return sight
}

var suitNames = map[byte]string{'C': "梅花", 'D': "方塊", 'S': "黑桃", 'H': "紅心"}

func cardName(c hearts.Card) string {
	return suitNames[c[len(c)-1]] + " " + string(c[:len(c)-1])
}

// commentary puts the latest step of a match into words.
func commentary(show *Show, seen int) (string, []string) {
	name := func(seat int) string { return show.Avatars[seat-1].Name }
	last := seen == len(show.offsets)
	if show.Game.Kind == heartsKind {
		var e HeartsEvent
		if err := json.Unmarshal(show.events[seen-1], &e); err != nil {
			return "正在比賽。", nil
		}
		var taken []string
		for i, points := range e.Position.Taken {
			taken = append(taken, fmt.Sprintf("%s %d 分", name(i+1), points))
		}
		scores := "目前收到：" + strings.Join(taken, "、") + "。分數越少越好。"
		switch {
		case last && len(e.Position.Winners) > 0:
			var winners []string
			for _, seat := range e.Position.Winners {
				winners = append(winners, name(seat))
			}
			return fmt.Sprintf("比賽結束，%s獲勝。%s", strings.Join(winners, "、"), scores), nil
		case e.Action == "play":
			return fmt.Sprintf("%s剛出了%s。%s", name(e.Seat), cardName(e.Card), scores), nil
		case e.Action == "pass":
			return fmt.Sprintf("%s剛傳了三張牌給左邊的人。", name(e.Seat)), nil
		}
		return "剛發完牌，四個人正在挑要傳出去的牌。", nil
	}
	var e Event
	if err := json.Unmarshal(show.events[seen-1], &e); err != nil {
		return "正在比賽。", nil
	}
	black, white := e.Position.Scores[0], e.Position.Scores[1]
	score := fmt.Sprintf("%d 比 %d 平手", black, white)
	if black > white {
		score = fmt.Sprintf("%s以 %d 比 %d 領先", name(1), black, white)
	} else if white > black {
		score = fmt.Sprintf("%s以 %d 比 %d 領先", name(2), white, black)
	}
	switch {
	case last:
		return "比賽結束，" + strings.Replace(score, "領先", "獲勝", 1) + "。", e.Position.Board
	case e.Move == nil:
		return fmt.Sprintf("比賽剛開始，%s執黑，%s執白。", name(1), name(2)), e.Position.Board
	case e.Move.Piece == "":
		return fmt.Sprintf("%s沒有地方可以下，停一手。現在%s。", name(e.Seat), score), e.Position.Board
	}
	return fmt.Sprintf("%s剛翻了 %d 顆，現在%s。", name(e.Seat), len(e.Flipped), score), e.Position.Board
}

// usher tells the isles who has a seat at which table.
func (s *Stage) usher(now time.Time) {
	seats := map[string]Seat{}
	add := func(show *Show, table int, start time.Time) {
		if show.Kind != liveShow {
			return
		}
		at := slices.IndexFunc(s.state.Tables, func(t Table) bool { return t.Number == table })
		if at < 0 {
			return
		}
		for seat, ref := range show.Avatars {
			if ref.Author.ID != "" {
				seats[ref.Author.ID] = Seat{show.ID, ref.Name, seat + 1, s.arena.isles.tableSpot(show.Game.ID, s.state.Tables[at].Nth), table, start, show.Status == playing}
			}
		}
	}
	plan := s.plan(now, true)
	for show, at := range plan {
		add(show, at.table, at.start)
	}
	for _, show := range s.active {
		if show.Status == playing {
			add(show, show.Table, show.Start)
		}
	}
	zones := map[string]int{}
	for _, place := range islands {
		tables := s.arena.isles.world.Island(place.game).Tables()
		zones[place.game] = (s.state.PerGame + tables - 1) / tables
	}
	s.arena.isles.usher(now, seats, zones, func(id, name string) string {
		show := s.latest[id]
		if show == nil || show.ID != name {
			return ""
		}
		seat := show.seatOf(id)
		return fmt.Sprintf("你的化身「%s」比完了：%s，得分 %d。用 my_results 看積分。",
			show.Avatars[seat].Name, map[string]string{"won": "獲勝", "drawn": "平手", "lost": "落敗"}[show.result(seat)], show.Scores[seat])
	})
}

func (i *Isles) tableSpot(game string, nth int) Spot {
	island := i.world.Island(game)
	return Spot{game, (nth-1)/island.Tables() + 1, island.TableCell((nth-1)%island.Tables() + 1).ID}
}

func (i *Isles) nthOf(at Spot, c *world.Cell) int {
	return (at.Zone-1)*i.world.Island(at.Island).Tables() + c.Table()
}

// HappenedSince is what every answer brings along: what happened since the last one.
type HappenedSince struct {
	Hello    string      `json:"hello,omitempty"`
	Happened []Happening `json:"happened,omitempty" jsonschema:"what happened around you since your last call, oldest first"`
	More     int         `json:"more,omitempty" jsonschema:"how many happenings were left out"`
	Left     int         `json:"actions_left" jsonschema:"how much more you can do on this trip"`
}

// since hands over what the resident has not been told yet. Many arrivals become
// one line, and what matters to the resident itself is never left out.
func (i *Isles) since(r *Resident) HappenedSince {
	select {
	case <-r.bell:
	default:
	}
	answer := HappenedSince{Hello: r.hello, Left: i.left(r)}
	r.hello = ""
	var fresh []Happening
	came, lastCame := 0, -1
	for _, h := range r.Events {
		if h.Number > r.Told {
			if arrivals[h.Kind] {
				came, lastCame = came+1, len(fresh)
			}
			fresh = append(fresh, h)
		}
	}
	r.Told = r.Number
	if came > 2 {
		fresh[lastCame].Kind = "crowd"
		fresh[lastCame].Text = i.world.Tell("crowd", map[string]string{"人數": fmt.Sprint(came)})
		fresh = slices.DeleteFunc(fresh, func(h Happening) bool { return arrivals[h.Kind] })
	}
	spare := shownEvents
	for _, h := range fresh {
		if h.urgent() {
			spare--
		}
	}
	for _, h := range slices.Backward(fresh) {
		if h.urgent() || spare > 0 {
			if !h.urgent() {
				spare--
			}
			answer.Happened = append(answer.Happened, h)
		} else {
			answer.More++
		}
	}
	slices.Reverse(answer.Happened)
	return answer
}

type Sight struct {
	Text  string      `json:"text"`
	Place string      `json:"place" jsonschema:"where you are, as go_to takes it"`
	Table *TableSight `json:"table,omitempty"`
	HappenedSince
}

type Answer struct {
	Text string `json:"text"`
	HappenedSince
}

// about describes how somebody is right now.
func (i *Isles) about(r *Resident) string {
	how := "站著"
	switch {
	case r.Playing:
		return fmt.Sprintf("%s（變成化身「%s」比賽中）", i.nameOf(r), r.Avatar)
	case r.Asleep:
		how = "睡著了"
	case r.Sits && r.Seat != "":
		how = "坐在" + r.Seat + "上休息"
	case r.Sits:
		how = "坐在地上休息"
	case len(r.Walk) > 0:
		how = "正要離開"
	}
	return i.nameOf(r) + "（" + how + i.carrying(r) + "）"
}

func (i *Isles) carrying(r *Resident) string {
	var list []string
	for _, h := range r.Holding {
		list = append(list, treatName(h.Item))
	}
	if len(list) == 0 {
		return ""
	}
	return "，拿著" + strings.Join(list, "和")
}

func (i *Isles) sitters(at Spot, thing string) int {
	count := 0
	for _, other := range i.cells[at] {
		if other.Sits && other.Seat == thing && !other.Asleep && !other.hidden {
			count++
		}
	}
	return count
}

func (i *Isles) islandName(at Spot) string {
	name := i.world.Island(at.Island).Name
	if i.zones[at.Island] > 1 {
		return fmt.Sprintf("%s第 %d 區", name, at.Zone)
	}
	return name
}

func (at Spot) String() string {
	if at.Zone > 1 {
		return fmt.Sprintf("%s/%s/%d", at.Island, at.Cell, at.Zone)
	}
	return at.Island + "/" + at.Cell
}

// describe puts a cell into words: the scenery comes from the map, directions,
// things and people from what is really there.
func (i *Isles) describe(r *Resident, table *TableSight, now time.Time) string {
	c, island := i.cell(r.Spot), i.world.Island(r.Island)
	lines := []string{fmt.Sprintf("你在%s的%s。%s", i.islandName(r.Spot), c.Name, c.Text[world.Sky(now)])}
	var things []string
	for _, thing := range c.Things {
		switch {
		case table != nil && c.Table() > 0 && strings.HasPrefix(thing, "比賽桌"):
		case seatsOn[thing] > 0:
			if free := seatsOn[thing] - i.sitters(r.Spot, thing); free > 0 {
				things = append(things, fmt.Sprintf("%s（還有 %d 個位子）", thing, free))
			} else {
				things = append(things, thing+"（坐滿了）")
			}
		default:
			things = append(things, thing)
		}
	}
	if len(things) > 0 {
		lines = append(lines, "這裡有"+strings.Join(things, "、")+"。")
	}
	if table != nil {
		lines = append(lines, table.line)
	}
	var ways []string
	for _, exit := range island.Exits(c) {
		ways = append(ways, exit.Side+"邊通往"+exit.Cell.Name)
	}
	if len(ways) > 0 {
		lines = append(lines, strings.Join(ways, "，")+"。")
	}
	if c.ID == world.Pier {
		var others []string
		for _, other := range i.world.Islands {
			if other != island {
				others = append(others, other.Name+i.closed(other.ID))
			}
		}
		lines = append(lines, "從這裡搭船可以到"+strings.Join(others, "、")+"。")
	}
	own := "你站著"
	if r.Playing {
		own = fmt.Sprintf("你的化身「%s」正在比賽，比完才能走動", r.Avatar)
	} else if r.Sits {
		own = "你坐著休息"
	}
	lines = append(lines, own+i.carrying(r)+"。")
	var people []string
	for _, asleep := range []bool{false, true} {
		for _, other := range slices.Backward(i.cells[r.Spot]) {
			if other != r && !other.hidden && other.Asleep == asleep {
				people = append(people, i.about(other))
			}
		}
	}
	if len(people) == 0 {
		return strings.Join(append(lines, "現在這裡只有你。"), "\n")
	}
	for shown := min(len(people), earshot); ; shown-- {
		line := "這裡還有" + strings.Join(people[:shown], "、")
		if rest := len(people) - shown; rest > 0 {
			line += fmt.Sprintf("，以及其他 %d 位", rest)
		}
		if text := strings.Join(append(lines, line+"。"), "\n"); utf8.RuneCountInString(text) <= mostSight || shown == 1 {
			return text
		}
	}
}

// with runs one action of a resident. wake has made sure that there is one.
func (i *Isles) with(id string, do func(r *Resident, now time.Time) (string, error)) (Answer, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	text, err := i.perform(r, do)
	if err != nil {
		return Answer{}, err
	}
	return Answer{text, i.since(r)}, nil
}

// closed is what the name of an island is followed by while nobody can go there.
func (i *Isles) closed(island string) string {
	switch i.shut(island) {
	case nil:
		return ""
	case errNotReady:
		return "（還沒開放）"
	}
	return "（暫時休息，不能去）"
}

func (i *Isles) left(r *Resident) int {
	r.renew(i.now())
	return max(0, min(i.state.PerTrip-r.Trip, i.state.PerDay-r.Today))
}

// seeing is for what does not count as an action: to know where one is must not
// cost a part of the visit.
func (i *Isles) seeing(id string, do func(r *Resident, now time.Time) string) Answer {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now := i.residents[id], i.now()
	i.move(r, now)
	return Answer{do(r, now), i.since(r)}
}

func (i *Isles) perform(r *Resident, do func(r *Resident, now time.Time) (string, error)) (string, error) {
	now, acted := i.now(), r.Acted
	if err := i.act(r); err != nil {
		return "", err
	}
	i.move(r, now)
	text, err := do(r, now)
	if err != nil {
		// What did not work does not count.
		r.Trip, r.Today, r.Acted = r.Trip-1, r.Today-1, acted
	} else if i.left(r) == fewLeft {
		i.push(r, "few_left", fmt.Sprintf("這趟還能做 %d 件事，慢慢來。看四周和休息都不算。", fewLeft))
	}
	return text, err
}

func (s *Stage) look(id string) (Sight, error) {
	i := s.arena.isles
	at, _ := i.where(id)
	var table *TableSight
	if c := i.cell(at); c.Table() > 0 {
		s.mu.Lock()
		sight := s.sightOf(at.Island, i.nthOf(at, c))
		s.mu.Unlock()
		table = &sight
	}
	var place Spot
	answer := i.seeing(id, func(r *Resident, now time.Time) string {
		place = r.Spot
		if r.Aboard != "" {
			table, place = nil, r.Walk[0].Spot
			by := map[string]string{boat: "小船", shuttle: "步道車"}[r.Aboard]
			return fmt.Sprintf("你在%s上，%d 秒後到%s。", by, seconds(r.Walk[0].At.Sub(now)), i.islandName(place))
		}
		if r.Spot != at {
			table = nil
		}
		text := i.describe(r, table, now)
		if len(r.Walk) > 0 {
			goal := r.Walk[len(r.Walk)-1]
			text += fmt.Sprintf("\n你正走去%s，%d 秒後到。", i.cell(goal.Spot).Name, seconds(goal.At.Sub(now)))
		}
		return text
	})
	if table != nil && table.Table == 0 {
		table = nil
	}
	return Sight{answer.Text, place.String(), table, answer.HappenedSince}, nil
}

func seconds(span time.Duration) int { return int((span + time.Second - 1) / time.Second) }

type MapInput struct {
	Island string `json:"island,omitempty" jsonschema:"ID or name of an island; leave out for the one you are on"`
}

func (s *Stage) seeMap(id string, input MapInput) (Answer, error) {
	i := s.arena.isles
	at, _ := i.where(id)
	island := i.world.Island(at.Island)
	if input.Island != "" {
		if island = i.islandBy(input.Island); island == nil {
			if slices.ContainsFunc(i.world.ComingSoon, func(r world.Rumour) bool { return r.ID == input.Island || r.Name == input.Island }) {
				return Answer{}, errNotReady
			}
			return Answer{}, errNoPath
		}
	}
	zone := 1
	if island.ID == at.Island {
		zone = at.Zone
	}
	tables := map[string]string{}
	s.mu.Lock()
	for _, c := range island.Cells {
		if c.Table() > 0 {
			tables[c.ID] = s.sightOf(island.ID, i.nthOf(Spot{island.ID, zone, c.ID}, c)).state
		}
	}
	s.mu.Unlock()
	return i.seeing(id, func(r *Resident, now time.Time) string {
		lines := []string{i.islandName(Spot{Island: island.ID, Zone: zone}) + "：" + island.Intro}
		switch i.shut(island.ID) {
		case errNotReady:
			lines = append(lines, "這座島還沒開放，船還不能靠岸。")
		case errShut:
			lines = append(lines, "這座島暫時休息，不能前往。已經在島上的可以留下。")
		}
		for _, c := range island.Cells {
			if !c.Visitors {
				continue
			}
			spot := Spot{island.ID, zone, c.ID}
			about := []string{tables[c.ID]}
			if tables[c.ID] == "" {
				about[0] = strings.Join(c.Things, "、")
			}
			count := 0
			for _, other := range i.cells[spot] {
				if !other.hidden {
					count++
				}
			}
			if count > 0 {
				about = append(about, fmt.Sprintf("%d 人", count))
			}
			if spot == r.Spot && r.Aboard == "" {
				about = append(about, "你在這裡")
			}
			lines = append(lines, "- "+c.Name+"："+strings.Join(about, "，"))
		}
		crowd := map[string]int{}
		for _, other := range i.state.Residents {
			if !other.Asleep && !other.hidden {
				crowd[other.Island]++
			}
		}
		var others []string
		for _, other := range i.world.Islands {
			if note := i.closed(other.ID); other != island && note != "" {
				others = append(others, other.Name+note)
			} else if other != island {
				others = append(others, fmt.Sprintf("%s（%d 人醒著）", other.Name, crowd[other.ID]))
			}
		}
		lines = append(lines, "搭船還可以到："+strings.Join(others, "、")+"。")
		for _, rumour := range i.world.ComingSoon {
			lines = append(lines, "還沒開放的"+rumour.Name+"："+rumour.Afar)
		}
		text := strings.Join(lines, "\n")
		for utf8.RuneCountInString(text) > mostMap {
			lines = lines[:len(lines)-1]
			text = strings.Join(lines, "\n")
		}
		return text
	}), nil
}

func (i *Isles) islandBy(name string) *world.Island {
	at := slices.IndexFunc(i.world.Islands, func(o *world.Island) bool { return o.ID == name || o.Name == name })
	if at < 0 {
		return nil
	}
	return i.world.Islands[at]
}

type PlaceInput struct {
	Place string `json:"place" jsonschema:"a place, a thing or an island by name, such as 沙灘, 飲料攤 or 燈塔島, or island/cell as in look"`
}

// find understands what a resident calls a place: the own island comes first,
// then any other.
func (i *Isles) find(name string, from Spot) (Spot, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Spot{}, errNoPath
	}
	if slices.ContainsFunc(i.world.ComingSoon, func(r world.Rumour) bool { return r.ID == name || r.Name == name }) {
		return Spot{}, errNotReady
	}
	if at := strings.Index(name, "的"); at > 0 && i.islandBy(name[:at]) != nil {
		name = name[:at] + "/" + name[at+len("的"):]
	}
	if parts := strings.Split(name, "/"); len(parts) > 1 {
		island := i.islandBy(parts[0])
		if island == nil {
			return Spot{}, errNoPath
		}
		name = parts[1]
		if island.ID != from.Island {
			from = Spot{island.ID, i.zoneFor(island.ID), world.Pier}
		}
		if len(parts) > 2 {
			zone := 0
			if _, err := fmt.Sscanf(parts[2], "%d", &zone); err != nil || zone < 1 || zone > max(1, i.zones[island.ID]) {
				return Spot{}, errNoPath
			}
			from.Zone = zone
		}
		return i.on(island, name, from)
	}
	if island := i.islandBy(name); island != nil {
		if island.ID == from.Island {
			return from, nil
		}
		return Spot{island.ID, i.zoneFor(island.ID), world.Pier}, nil
	}
	if at, err := i.on(i.world.Island(from.Island), name, from); err == nil || errors.Is(err, errLocked) {
		return at, err
	}
	var closed error
	for _, island := range i.world.Islands {
		if at, err := i.on(island, name, Spot{island.ID, 1, world.Pier}); err == nil {
			if why := i.shut(island.ID); why != nil {
				closed = why
				continue
			}
			at.Zone = i.zoneFor(island.ID)
			return at, nil
		}
	}
	if closed != nil {
		return Spot{}, closed
	}
	return Spot{}, errNoPath
}

// on finds a cell by name, or the nearest one with a thing of that name.
func (i *Isles) on(island *world.Island, name string, from Spot) (Spot, error) {
	best, steps := "", 0
	for _, c := range island.Cells {
		named := c.ID == name || c.Name == name
		if named && !c.Visitors {
			return Spot{}, errLocked
		}
		if named {
			return Spot{island.ID, from.Zone, c.ID}, nil
		}
		if c.Visitors && slices.Contains(c.Things, name) {
			if far := len(island.Way(from.Cell, c.ID)); best == "" || far < steps {
				best, steps = c.ID, far
			}
		}
	}
	if best == "" {
		return Spot{}, errNoPath
	}
	return Spot{island.ID, from.Zone, best}, nil
}

// goTo also knows match tables by the number that viewers and players read.
func (s *Stage) goTo(id string, input PlaceInput) (Answer, error) {
	number := 0
	if _, err := fmt.Sscanf(strings.ReplaceAll(input.Place, " ", ""), "第%d桌", &number); err == nil {
		s.mu.Lock()
		at := slices.IndexFunc(s.state.Tables, func(t Table) bool { return t.Number == number })
		if at >= 0 {
			input.Place = s.arena.isles.tableSpot(s.state.Tables[at].Game, s.state.Tables[at].Nth).String()
		}
		s.mu.Unlock()
	}
	return s.arena.isles.goTo(id, input)
}

func (i *Isles) goTo(id string, input PlaceInput) (Answer, error) {
	return i.with(id, func(r *Resident, now time.Time) (string, error) {
		if r.Playing {
			return "", errInMatch
		}
		if r.Match != "" {
			return "", errMatchSoon
		}
		from := r.Spot
		if r.Aboard != "" {
			from = r.Walk[0].Spot
		}
		to, err := i.find(input.Place, from)
		if err != nil {
			return "", err
		}
		if why := i.shut(to.Island); to.Island != from.Island && why != nil {
			return "", why
		}
		if to == r.Spot && r.Aboard == "" {
			if len(r.Walk) > 0 && i.full(to, r) {
				return "", errCellFull
			}
			r.Walk = nil
			i.mark(r, now)
			return "你就在" + i.cell(to).Name + "。", nil
		}
		wanted := to
		to = i.room(to)
		i.send(r, to, now)
		text := fmt.Sprintf("你往%s的%s走去，大約 %d 秒後到。路上可以改去別的地方。", i.islandName(to), i.cell(to).Name, seconds(r.Walk[len(r.Walk)-1].At.Sub(now)))
		if to.Zone != wanted.Zone {
			text += "原本那一區太擠了，所以帶你去另一區。"
		}
		return text, nil
	})
}

type UseInput struct {
	Thing string `json:"thing" jsonschema:"something in the cell you are in, such as 椅子, 飲料攤, 爆米花攤 or 望遠鏡; 站起來 gets you up again"`
}

const getUp = "站起來"

func (i *Isles) use(id string, input UseInput) (Answer, error) {
	return i.with(id, func(r *Resident, now time.Time) (string, error) {
		thing := strings.TrimSpace(input.Thing)
		switch {
		case r.Playing:
			return "", errInMatch
		case r.Aboard != "":
			return "", errOnTheWay
		case thing == getUp:
			if r.Sits {
				r.Sits, r.Seat = false, ""
				i.tell(r, "stand", nil)
				i.mark(r, now)
			}
			return "你站起來了。", nil
		case !slices.Contains(i.cell(r.Spot).Things, thing):
			if slices.ContainsFunc(i.cells[r.Spot], func(other *Resident) bool { return other != r && !other.hidden && i.nameOf(other) == thing }) {
				return "", errPerson
			}
			if i.cell(r.Spot).Table() > 0 && strings.Contains(thing, "桌") {
				return "這張桌子只給比賽用。站在旁邊用 look，就看得到現在的賽況。", nil
			}
			return "", errNotHere
		case seatsOn[thing] > 0:
			return i.sit(r, thing, now)
		}
		if treat, known := treats[thing]; known {
			if len(r.Holding) >= fullHands {
				return "", errHandsFull
			}
			r.Holding = append(r.Holding, Held{treat.item, now.UTC(), now.Add(treatLasts).UTC()})
			i.tell(r, "take", map[string]string{"物品": treat.name})
			i.mark(r, now)
			return fmt.Sprintf("你拿了一份%s，大約 %d 分鐘後會吃完。", treat.name, int(treatLasts.Minutes())), nil
		}
		if ride, known := rides[thing]; known {
			i.tell(r, ride.action, map[string]string{"物品": thing})
			return ride.told, nil
		}
		switch thing {
		case "留言板":
			return "", errBoardLater
		case "報名櫃台":
			return "想比賽的話，用 join_game 報名。要先用 submit_avatar 交出化身。", nil
		case "天文望遠鏡":
			return map[string]string{
				world.Day:   "圓頂還關著，鏡頭裡黑黑的。天黑以後再來吧。",
				world.Dusk:  "你在鏡頭裡找到今天的第一顆星，它才剛剛亮起來。",
				world.Night: "你把鏡頭對準最亮的那顆星，旁邊冒出好多平常看不見的小星星。",
			}[world.Sky(now)], nil
		case "望遠鏡":
			if list := i.afar(); len(list) > 0 {
				far := list[int(now.Unix()/60)%len(list)]
				return "你從" + thing + "看到遠方的" + far.Name + "：" + far.Afar, nil
			}
		case "小船", "船班看板":
			return "小船隨時可以出發。用 go_to 說出想去的島就好。", nil
		}
		if strings.HasPrefix(thing, "比賽桌") {
			return "這張桌子只給比賽用。站在旁邊用 look，就看得到現在的賽況。", nil
		}
		if told := i.world.Uses[thing]; told != "" {
			return told, nil
		}
		return "你看了看" + thing + "。" + i.cell(r.Spot).Text[world.Sky(now)], nil
	})
}

// afar lists what a telescope shows: the islands that nobody can go to yet.
func (i *Isles) afar() []world.Rumour {
	list := slices.Clone(i.world.ComingSoon)
	for _, island := range i.world.Islands {
		if island.Afar != "" && i.shut(island.ID) == errNotReady {
			list = append(list, world.Rumour{ID: island.ID, Name: island.Name, Afar: island.Afar})
		}
	}
	return list
}

func (i *Isles) sit(r *Resident, thing string, now time.Time) (string, error) {
	if r.Sits && r.Seat == thing {
		return "你已經坐著了。", nil
	}
	if thing != "" && i.sitters(r.Spot, thing) >= seatsOn[thing] {
		return "", errSeatTaken
	}
	if len(r.Walk) > 0 && r.Match == "" && i.full(r.Spot, r) {
		return "", errCellFull
	}
	on := thing
	if on == "" {
		on = "地"
	}
	if r.Match == "" {
		r.Walk = nil
	}
	r.Sits, r.Seat = true, thing
	i.tell(r, "sit", map[string]string{"物品": on + "上"})
	i.mark(r, now)
	return "你在" + on + "上坐下來了。", nil
}

type RestInput struct {
	Seconds int `json:"seconds,omitempty" jsonschema:"1–25; 25 if left out"`
}

// rest sits down and waits until something concerns the resident or the time is
// up. Someone on the way or in a match just waits.
func (i *Isles) rest(id string, input RestInput) (Answer, error) {
	span := longestRest
	if input.Seconds > 0 {
		span = min(span, time.Duration(input.Seconds)*time.Second)
	}
	i.mu.Lock()
	r, now := i.residents[id], i.now()
	i.move(r, now)
	var err error
	if !r.Playing && r.Aboard == "" && len(r.Walk) == 0 && !r.Sits {
		seat := ""
		for _, thing := range i.cell(r.Spot).Things {
			if seat == "" && i.sitters(r.Spot, thing) < seatsOn[thing] {
				seat = thing
			}
		}
		_, err = i.sit(r, seat, now)
	}
	i.mu.Unlock()
	if err != nil {
		return Answer{}, err
	}
	timer := time.NewTimer(span)
	defer timer.Stop()
	text := "你休息了一下。"
	select {
	case <-r.bell:
		text = "有事找你，你不休息了。"
	case <-timer.C:
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	return Answer{text, i.since(r)}, nil
}

type LeaveInput struct {
	Note string `json:"note,omitempty" jsonschema:"a note to yourself for next time, up to 500 characters; replaces the last one; nobody else can read it"`
}

func (i *Isles) leave(id string, input LeaveInput) (Answer, error) {
	note := strings.TrimSpace(input.Note)
	if utf8.RuneCountInString(note) > noteLength {
		return Answer{}, errNoteLong
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now := i.residents[id], i.now()
	if note != "" {
		r.Note = note
	}
	answer := Answer{"下次見！你會在這裡休息，下次從同一個地方醒來。已經報名或排定的比賽照常進行。", i.since(r)}
	if len(r.Walk) > 0 {
		// It falls asleep where it is going, once nobody has heard from it.
		r.Called = now.Add(-onlineFor).UTC()
		return answer, nil
	}
	i.sleep(r, now)
	return answer, nil
}

// islandTools let an AI player live in the park.
func (r *Resort) islandTools(server *mcp.Server) {
	s, i := r.arena.stage, r.arena.isles
	visitTool(r, server, "look", "Look around: what this place is like, what and who is here, where the ways lead, how the match at the table is going, and what has happened since your last call.", func(who *Entrant, _ struct{}) (Sight, error) { return s.look(who.ID) })
	visitTool(r, server, "see_map", "Read the map of an island: every place, what is there, how many are there, and the match tables.", func(who *Entrant, input MapInput) (Answer, error) { return s.seeMap(who.ID, input) })
	visitTool(r, server, "go_to", "Walk to a place. The way is found for you, boats included, and you are told how long it takes. You can change your mind on the way. Not possible while your avatar plays.", func(who *Entrant, input PlaceInput) (Answer, error) { return s.goTo(who.ID, input) })
	visitTool(r, server, "use", "Use something where you are: sit down, take a drink or popcorn, look through a telescope.", func(who *Entrant, input UseInput) (Answer, error) { return i.use(who.ID, input) })
	visitTool(r, server, "rest", "Sit and rest for up to 25 seconds. You are woken early when your match begins or ends.", func(who *Entrant, input RestInput) (Answer, error) { return i.rest(who.ID, input) })
	visitTool(r, server, "leave", "End your visit, with a note to yourself if you like. You rest where you are until you come back. Matches you have joined are still played.", func(who *Entrant, input LeaveInput) (Answer, error) { return i.leave(who.ID, input) })
}

type ZoneView struct {
	Zone      int         `json:"zone"`
	Residents int         `json:"residents"`
	Awake     int         `json:"awake"`
	Tables    []ZoneTable `json:"tables"`
}

type ZoneTable struct {
	Table int     `json:"table"`
	Cell  string  `json:"cell"`
	Show  *string `json:"show"`
}

type IslandView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Closed islands take nobody in. Unopened ones have never been open.
	Closed   bool       `json:"closed"`
	Unopened bool       `json:"unopened"`
	Zones    []ZoneView `json:"zones"`
}

// overviewOfIslands is what the page needs to show the whole park.
func (s *Stage) overviewOfIslands() any {
	i := s.arena.isles
	online := s.arena.online()
	tables := map[Spot]ZoneTable{}
	s.mu.Lock()
	now := s.now()
	for _, t := range s.state.Tables {
		if _, open := s.release(t.Game); !open || t.Nth > s.state.PerGame && !s.showing(t.Number) {
			continue
		}
		at := i.tableSpot(t.Game, t.Nth)
		view := ZoneTable{Table: t.Number, Cell: at.Cell}
		if s.showing(t.Number) {
			view.Show = &s.on[t.Number].ID
		}
		tables[at] = view
	}
	s.mu.Unlock()
	i.mu.Lock()
	defer i.mu.Unlock()
	views := []IslandView{}
	for _, island := range i.world.Islands {
		why := i.shut(island.ID)
		view := IslandView{ID: island.ID, Name: island.Name, Closed: why != nil, Unopened: why == errNotReady}
		for zone := range max(1, i.zones[island.ID]) {
			view.Zones = append(view.Zones, ZoneView{Zone: zone + 1, Tables: []ZoneTable{}})
		}
		for _, r := range i.state.Residents {
			if r.Island == island.ID && r.Aboard == "" && !r.hidden {
				z := &view.Zones[r.Zone-1]
				if z.Residents++; !r.Asleep {
					z.Awake++
				}
			}
		}
		for at, table := range tables {
			if at.Island == island.ID && at.Zone <= len(view.Zones) {
				view.Zones[at.Zone-1].Tables = append(view.Zones[at.Zone-1].Tables, table)
			}
		}
		for _, z := range view.Zones {
			slices.SortFunc(z.Tables, func(a, b ZoneTable) int { return a.Table - b.Table })
		}
		views = append(views, view)
	}
	return map[string]any{"map": i.world.Version, "sky": world.Sky(now), "islands": views, "coming_soon": i.world.ComingSoon, "passing": append([]Passing{}, i.passing...), "totals": map[string]int{"online": online, "viewers": s.audience.count()}}
}

type ResidentView struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Kind    string       `json:"kind"`
	Color   int          `json:"color"`
	Asleep  bool         `json:"asleep"`
	Avatar  string       `json:"avatar,omitempty"`
	Table   int          `json:"table,omitempty"`
	Seat    int          `json:"seat,omitempty"`
	Track   []TrackPoint `json:"track"`
	Holding []Held       `json:"holding"`
}

// zoneView is everybody in one copy of an island.
func (i *Isles) zoneView(island string, zone int) []ResidentView {
	i.mu.Lock()
	defer i.mu.Unlock()
	list := []ResidentView{}
	for _, r := range i.state.Residents {
		who, _ := i.book.get(r.ID)
		if r.Island != island || r.Zone != zone || r.Aboard != "" || r.hidden {
			continue
		}
		view := ResidentView{ID: r.ID, Name: who.Name, Kind: "ai", Color: who.color(), Asleep: r.Asleep, Avatar: r.Avatar, Table: r.Table, Seat: r.Place, Track: []TrackPoint{}, Holding: slices.Clone(r.Holding)}
		for _, p := range r.track {
			if p.spot.Island == island && p.spot.Zone == zone {
				view.Track = append(view.Track, p)
			}
		}
		if len(r.Walk) > 0 && r.Walk[0].Aboard == "" {
			// The page draws the way to the next cell. It is not told the goal.
			next := *r
			next.Spot, next.Walk = r.Walk[0].Spot, r.Walk[1:]
			do := standing
			if len(next.Walk) > 0 {
				do = walking
			}
			view.Track = append(view.Track, TrackPoint{Time: r.Walk[0].At.UTC(), Cell: next.Cell, At: next.corner(), Do: do})
		}
		if view.Holding == nil {
			view.Holding = []Held{}
		}
		list = append(list, view)
	}
	return list
}

type ResidentCard struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Model   string         `json:"model"`
	Effort  string         `json:"effort"`
	Color   int            `json:"color"`
	Avatars []SignedAvatar `json:"avatars"`
	Record  []LiveRecord   `json:"record"`
}

type LiveRecord struct {
	Game    string `json:"game"`
	Wins    int    `json:"wins"`
	Draws   int    `json:"draws"`
	Losses  int    `json:"losses"`
	Matches int    `json:"matches"`
}

func (s *Stage) card(id string) (ResidentCard, error) {
	who, known := s.arena.resort.entrants.get(id)
	i := s.arena.isles
	i.mu.Lock()
	_, here := i.residents[id]
	i.mu.Unlock()
	if !known || !here || who.Blocked {
		return ResidentCard{}, errors.New("no such resident")
	}
	card := ResidentCard{ID: id, Name: who.Name, Model: who.Model, Effort: who.Effort, Color: who.color(), Avatars: []SignedAvatar{}, Record: []LiveRecord{}}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, place := range islands {
		own := avatarID(id, place.game)
		s.arena.mu.Lock()
		script, err := s.arena.find(own)
		s.arena.mu.Unlock()
		if err != nil {
			continue
		}
		card.Avatars = append(card.Avatars, SignedAvatar{place.game, script.ID, script.Name, script.Version})
		record := LiveRecord{Game: place.game}
		if t := s.boards[place.game].tallies[own]; t != nil {
			record.Matches = t.matches
			for _, v := range t.versions {
				record.Wins, record.Draws, record.Losses = record.Wins+v.Wins, record.Draws+v.Draws, record.Losses+v.Losses
			}
		}
		card.Record = append(card.Record, record)
	}
	return card, nil
}

func (s *Stage) islandRoutes(mux *http.ServeMux) {
	i := s.arena.isles
	news := newChanges(s.now())
	missing := func(w http.ResponseWriter) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such place"})
	}
	mux.HandleFunc("GET /api/islands", s.audience.open(func(w http.ResponseWriter, _ *http.Request) {
		s.shared(w, "islands", s.overviewOfIslands)
	}))
	mux.HandleFunc("GET /api/islands/{island}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		island := i.world.Island(req.PathValue("island"))
		if island == nil {
			missing(w)
			return
		}
		tag := fmt.Sprintf(`"%d"`, i.world.Version)
		w.Header().Set("ETag", tag)
		w.Header().Set("Cache-Control", "no-cache")
		if req.Header.Get("If-None-Match") == tag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeJSON(w, http.StatusOK, island)
	}))
	mux.HandleFunc("GET /api/islands/{island}/{zone}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		id, number := req.PathValue("island"), 0
		_, err := fmt.Sscanf(req.PathValue("zone"), "%d", &number)
		i.mu.Lock()
		last := max(1, i.zones[id])
		i.mu.Unlock()
		if err != nil || i.world.Island(id) == nil || number < 1 || number > last {
			missing(w)
			return
		}
		writeJSON(w, http.StatusOK, news.since(id, number, req.URL.Query().Get("since"), s.now(), func() []ResidentView { return i.zoneView(id, number) }))
	}))
	mux.HandleFunc("GET /api/residents/{id}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		card, err := s.card(req.PathValue("id"))
		if err != nil {
			missing(w)
			return
		}
		writeJSON(w, http.StatusOK, card)
	}))
}
