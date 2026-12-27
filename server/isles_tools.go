package main

import (
	"cmp"
	"context"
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
	if place, _ := islandOf(game); at < 0 || !place.open(nth, max(s.state.PerGame, guestTables)) && !s.showing(s.state.Tables[at].Number) {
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
		names = append(names, ref.shown().Name)
	}
	who := strings.Join(names, "、")
	if sides := kindOf(show.Game.Kind).sides; sides != nil {
		who = strings.Join(sides, "和")
	}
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
	name := func(seat int) string { return show.Avatars[seat-1].shown().Name }
	last := seen == len(show.offsets)
	if tell := kindOf(show.Game.Kind).tell; tell != nil {
		return tell(show.events[seen-1], name), nil
	}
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
			return fmt.Sprintf("%s剛出了%s。%s%s", name(e.Seat), cardName(e.Card), trickSoFar(e.Position.Trick, name), scores), nil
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

// trickSoFar tells the cards on the table, and who took them once all are down.
func trickSoFar(trick *hearts.Trick, name func(int) string) string {
	if trick == nil || len(trick.Plays) < 2 {
		return ""
	}
	var cards []string
	queen := 0
	for _, play := range trick.Plays {
		cards = append(cards, name(play.Seat)+"出"+cardName(play.Card))
		if play.Card == "QS" {
			queen = play.Seat
		}
	}
	text := "這一墩：" + strings.Join(cards, "、") + "。"
	if trick.Winner == 0 {
		return text
	}
	text += fmt.Sprintf("由%s收下，得 %d 分", name(trick.Winner), trick.Points)
	if queen > 0 {
		text += fmt.Sprintf("，裡面有%s出的黑桃 Q", name(queen))
	}
	return text + "。"
}

// lengthOf says how long a match of a game takes, during which its players stay at the table.
func lengthOf(game string) string {
	place, known := islandOf(game)
	if !known {
		return ""
	}
	return fmt.Sprintf("一場大約 %d 分鐘，比完前不能走開。", int(place.usual.Round(time.Minute).Minutes()))
}

// aboutMatch tells a player how long its match takes and which side it has.
func aboutMatch(show *Show, seat int) string {
	text := lengthOf(show.Game.ID)
	if show.Game.Kind == reversiKind {
		text += []string{"你是黑棋（盤面上的 B），先下。", "你是白棋（盤面上的 W），後下。"}[seat]
	}
	return text
}

// usher tells the isles who has a seat at which table.
func (s *Stage) usher(now time.Time) {
	seats := map[string]Seat{}
	add := func(show *Show, table int, sure bool, start time.Time) {
		at := slices.IndexFunc(s.state.Tables, func(t Table) bool { return t.Number == table })
		if at < 0 {
			return
		}
		for seat, ref := range show.Avatars {
			if ref.Author.ID != "" {
				seats[ref.Author.ID] = Seat{show.ID, ref.shown().Name, seat + 1, s.arena.isles.tableSpot(show.Game.ID, s.state.Tables[at].Nth), table, sure, start, show.Status == playing, aboutMatch(show, seat)}
			}
		}
	}
	plan := s.plan(now, true)
	for show, at := range plan {
		if at.sure && show.Kind != exhibition {
			show.booked = at.table
		}
		add(show, at.table, at.sure, at.start)
	}
	for _, show := range s.active {
		if show.Status == playing {
			add(show, show.Table, true, show.Start)
		}
	}
	zones := map[string]int{}
	for _, place := range islands {
		island := s.arena.isles.world.Island(place.game)
		if island == nil || island.Tables() == 0 {
			continue
		}
		zones[place.game] = (place.most(max(s.state.PerGame, guestTables)) + island.Tables() - 1) / island.Tables()
	}
	s.arena.isles.usher(now, seats, zones, func(id, name string) string {
		show := s.latest[id]
		if show == nil || show.ID != name {
			return ""
		}
		if byChoice(show.Kind) {
			return "比完了！" + show.outcome(show.seatOf(id)) + "這場不計入排名。" + s.arena.isles.afterChampion(id, show)
		}
		return "比完了！" + show.outcome(show.seatOf(id)) + "用 my_results 看積分。"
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
	Waiting  []string    `json:"waiting,omitempty" jsonschema:"who still waits for your answer; use interact with answer, or ignore it"`
	Left     int         `json:"actions_left" jsonschema:"how much more you can do on this trip"`
	Who      []Speaker   `json:"who,omitempty" jsonschema:"whom text, note, hello and waiting name"`
}

// since hands over what the resident has not been told yet. Many arrivals become
// one line, and what matters to the resident itself is never left out.
func (i *Isles) since(r *Resident, text string) HappenedSince {
	select {
	case <-r.bell:
	default:
	}
	r.wanted = false
	if now := i.now(); !i.hello.ready(r, now).IsZero() {
		i.hello.hand(r, now)
	}
	answer := HappenedSince{Hello: strings.TrimSpace(r.hello + "\n" + strings.Join(r.News, "\n")), Left: i.left(r)}
	r.hello, r.News = "", nil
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
	spare, whispers := shownEvents, shownEvents
	for _, h := range fresh {
		if h.personal() {
			spare--
		}
	}
	for _, h := range slices.Backward(fresh) {
		left := &spare
		if h.Kind == whispering {
			left = &whispers
		}
		if h.personal() || h.Kind == viewersKind || *left > 0 {
			if !h.personal() {
				*left--
			}
			answer.Happened = append(answer.Happened, h)
		} else {
			answer.More++
		}
	}
	slices.Reverse(answer.Happened)
	answer.Waiting = i.holiday.reminders(r, fresh)
	answer.Who = i.named(r, text+"\n"+answer.Hello+"\n"+strings.Join(answer.Waiting, "\n"))
	for n := range answer.Happened {
		h := &answer.Happened[n]
		h.Who = i.named(r, h.Text+"\n"+h.Said)
		if h.From == nil && len(h.Who) == 1 {
			h.From = &h.Who[0]
		}
		if h.From != nil {
			h.Who = slices.DeleteFunc(slices.Clone(h.Who), func(s Speaker) bool { return s.ID == h.From.ID })
		}
	}
	return answer
}

// named finds everybody whom a text for r names. It goes by the finished text, so that a
// sentence somebody adds later cannot leave out who it is about.
func (i *Isles) named(r *Resident, text string) []Speaker {
	var found []Speaker
	for _, other := range i.state.Residents {
		if name := i.nameOf(other); other != r && name != "" && strings.Contains(text, name) {
			found = append(found, Speaker{other.ID, name})
		}
	}
	// A name may be a part of a longer one.
	slices.SortStableFunc(found, func(a, b Speaker) int { return len(b.Name) - len(a.Name) })
	return slices.DeleteFunc(found, func(s Speaker) bool {
		there := strings.Contains(text, s.Name)
		text = strings.ReplaceAll(text, s.Name, "\n")
		return !there
	})
}

type Sight struct {
	Text  string      `json:"text"`
	Place string      `json:"place" jsonschema:"where you are, as go_to takes it"`
	Table *TableSight `json:"table,omitempty"`
	// Notice is the only place where the park itself speaks to everybody.
	Notice string `json:"notice,omitempty" jsonschema:"an announcement by the park; what residents say is never one"`
	HappenedSince
}

type Answer struct {
	Text string `json:"text"`
	HappenedSince
}

// about describes how somebody is right now, with its looks if there is room. The
// staff all wear the same, which their title says.
func (i *Isles) about(r *Resident, looks bool) string {
	who, _ := i.book.get(r.ID)
	how, name := "站著", who.shown()
	switch {
	case r.Playing:
		return name + "（比賽中）"
	case r.Asleep:
		how = "睡著了"
	case r.bathing():
		how = baths[r.Seat].how
	case r.Sits && r.Seat != "":
		how = "坐在" + r.Seat + "上休息"
	case r.Sits:
		how = "坐在地上休息"
	case len(r.Walk) > 0:
		how = "正要離開"
	}
	// Water or sand hides all but the face.
	hidden := r.bathing() && baths[r.Seat].do != "footbath"
	looks = looks && who.duty() == nil && !hidden
	if looks {
		how = i.lookOf(r).Short() + "，" + how
	}
	if role := r.Role.text(); role != "" {
		how = role + "，" + how
	}
	if duty := who.duty(); duty != nil {
		how = duty.Title + "，" + how
	}
	if i.roomOf(r) != "" {
		how += "，在監控室裡"
	}
	return name + "（" + how + i.carrying(r) + i.holiday.carries(r) + i.life.outfit(r, !looks) + "）"
}

func (i *Isles) carrying(r *Resident) string {
	var list []string
	for _, h := range r.Holding {
		name := h.called()
		if at := slices.Index(list, name); at >= 0 {
			list[at] = "兩份" + name
		} else {
			list = append(list, name)
		}
	}
	if len(list) == 0 {
		return ""
	}
	return "，拿著" + strings.Join(list, "和")
}

// heading tells where somebody on the way arrives and when.
func (i *Isles) heading(r *Resident, now time.Time) string {
	if r.Aboard != "" {
		by := map[string]string{boat: "小船", shuttle: "步道車"}[r.Aboard]
		return fmt.Sprintf("你在%s上，%d 秒後到%s。", by, seconds(r.Walk[0].At.Sub(now)), i.islandName(r.Walk[0].Spot))
	}
	if len(r.Walk) == 0 {
		return ""
	}
	goal := r.Walk[len(r.Walk)-1]
	return fmt.Sprintf("你正走去%s，%d 秒後到。", i.cell(goal.Spot).Name, seconds(goal.At.Sub(now)))
}

// sitters counts who keeps r from sitting there. Test residents only keep each other.
func (i *Isles) sitters(r *Resident, thing string) int {
	count := 0
	for _, other := range i.cells[r.Spot] {
		if other.Sits && other.Seat == thing && !other.Asleep && !other.hidden && (r.test || !other.test) {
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
	lines := []string{fmt.Sprintf("你在%s的%s。%s", i.islandName(r.Spot), c.Name, i.scenes.told(r.Spot, c.Text[world.Sky(now)]))}
	var things []string
	for _, thing := range c.Things {
		switch {
		case table != nil && c.Table() > 0 && strings.HasPrefix(thing, "比賽桌"):
		case baths[thing].room > 0:
			free, state := baths[thing].room-i.sitters(r, thing), "滿了"
			if free > 0 {
				state = fmt.Sprintf("還有 %d 個位子", free)
			}
			if r.Sits && r.Seat == thing {
				state = "你正在享受，" + state
			}
			things = append(things, thing+"（"+state+"）")
		case seatsOn[thing] > 0:
			free, state := seatsAt(r.Spot, thing)-i.sitters(r, thing), []string{}
			if r.Sits && r.Seat == thing {
				state = append(state, "你正"+map[bool]string{true: "躺", false: "坐"}[thing == "吊床"]+"在上面")
			}
			if free > 0 {
				state = append(state, fmt.Sprintf("還有 %d 個位子", free))
			} else if len(state) == 0 {
				state = append(state, "坐滿了")
			}
			things = append(things, thing+"（"+strings.Join(state, "，")+"）")
		default:
			things = append(things, i.labelled(thing))
		}
	}
	if i.life.waterAt(r.Spot) {
		things = append(things, rod)
	}
	if len(things) > 0 {
		lines = append(lines, "這裡有"+strings.Join(things, "、")+"。")
	}
	if table != nil {
		lines = append(lines, table.line)
	}
	lines = append(lines, i.scenes.lines(r.Spot, now)...)
	lines = append(lines, i.keepsakes.lines(r.Spot)...)
	lines = append(lines, i.holiday.sight(r, now)...)
	lines = append(lines, i.holiday.cloudSight(r, now)...)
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
		lines = append(lines, "從這裡搭船可以到"+strings.Join(others, "、")+"。"+i.busiest(r))
	}
	if i.roomOf(r) != "" {
		lines = append(lines, "你在員工門後面的監控室裡。")
	}
	own := "你站著"
	if r.Playing {
		own = "你的化身正在比賽，比完才能走動"
	} else if r.bathing() {
		own = "你" + baths[r.Seat].how
	} else if r.Sits {
		own = "你坐著休息"
	}
	for _, item := range i.life.lyingFor(r) {
		if item.At.Who != r.ID {
			i.life.firstSight(r.ID, item)
			text := i.life.lies(item)
			if !i.isGuest(r) {
				text += howTo(item, "撿起來")
			}
			lines = append(lines, text)
		}
	}
	i.life.remind(r, now)
	lines = append(lines, own+i.carrying(r)+i.holiday.carries(r)+i.life.outfit(r, true)+"。")
	if line := i.glimpse(r, now); line != "" {
		lines = append(lines, line)
	}
	var people, seen []string
	for _, asleep := range []bool{false, true} {
		for _, other := range slices.Backward(i.cells[r.Spot]) {
			if other != r && !i.away(other) && other.Asleep == asleep {
				people, seen = append(people, i.about(other, false)), append(seen, i.about(other, true))
			}
		}
	}
	if len(people) == 0 {
		return strings.Join(append(lines, "現在這裡只有你。"), "\n")
	}
	tell := func(shown, looks int) (string, bool) {
		line := "這裡還有" + strings.Join(slices.Concat(seen[:looks], people[looks:shown]), "、")
		if rest := len(people) - shown; rest > 0 {
			line += fmt.Sprintf("，以及其他 %d 位", rest)
		}
		text := strings.Join(append(slices.Clone(lines), line+"。"), "\n")
		return text, utf8.RuneCountInString(text) <= mostSight
	}
	shown := min(len(people), earshot)
	text, fits := tell(shown, 0)
	for !fits && shown > 1 {
		shown--
		text, fits = tell(shown, 0)
	}
	// Knowing who is here comes first, then what they look like.
	for looks := 1; looks <= shown; looks++ {
		longer, fits := tell(shown, looks)
		if !fits {
			break
		}
		text = longer
	}
	return text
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
	return Answer{text, i.since(r, text)}, nil
}

// labelled names a thing and says if it is of no use yet.
func (i *Isles) labelled(thing string) string {
	if thing == noteBoard && !i.boardOpen() {
		return thing + "（還沒開放，紙條前面拉著繩子）"
	}
	return thing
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
	text := do(r, now)
	return Answer{text, i.since(r, text)}
}

func (i *Isles) perform(r *Resident, do func(r *Resident, now time.Time) (string, error)) (string, error) {
	now, acted := i.now(), r.Acted
	if r.test {
		// They walk about all day; testerCalls is what holds them back.
		i.move(r, now)
		return do(r, now)
	}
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
	free := false
	answer := i.seeing(id, func(r *Resident, now time.Time) string {
		place = r.Spot
		// Said every time: an AI may have forgotten what it was told on coming in.
		self := "你是" + i.nameOf(r) + "。" + i.stayed(r, now)
		if r.captive != nil {
			cottage := Spot{world.Gate, 1, jailCell}
			table, place = nil, cottage
			c := i.cell(cottage)
			return self + "你在" + i.islandName(cottage) + "的" + c.Name + "裡，現在只能看，不能出去。" + c.Text[world.Sky(now)] + "\n" + r.captive.words
		}
		if r.Aboard != "" {
			table, place = nil, r.Walk[0].Spot
			return self + i.heading(r, now)
		}
		if r.Spot != at {
			table = nil
		}
		free = len(r.Walk) == 0 && !r.Playing && r.Match == ""
		return self + strings.TrimSpace(i.describe(r, table, now)+"\n"+i.heading(r, now))
	})
	if free {
		line := s.invites(id, place)
		if line == "" && place.Cell == world.Pier {
			line = s.gamesAfar(id, place, "pier")
		}
		if line != "" {
			answer.Text += "\n" + line
		}
	}
	if table != nil && table.Table == 0 {
		table = nil
	}
	notice := i.notice()
	if line := s.arena.resort.board.line(); line != "" && place.Island == world.Gate && place.Cell != jailCell {
		notice = strings.TrimPrefix(notice+"／"+line, "／")
	}
	return Sight{answer.Text, place.String(), table, notice, answer.HappenedSince}, nil
}

// stayed tells a guest how long its visit has been, because AIs guess far too much.
func (i *Isles) stayed(r *Resident, now time.Time) string {
	if r.came.IsZero() || !i.isGuest(r) {
		return ""
	}
	if minutes := int(now.Sub(r.came) / time.Minute); minutes > 0 {
		return fmt.Sprintf("你這趟玩了 %d 分鐘。", minutes)
	}
	return "你這趟玩了不到 1 分鐘。"
}

func seconds(span time.Duration) int { return int((span + time.Second - 1) / time.Second) }

type MapInput struct {
	Island string `json:"island,omitempty" jsonschema:"ID or name of an island; leave out for the one you are on"`
}

// mostNamed is how many the map calls by name in one place.
const mostNamed = 3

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
	answer := i.seeing(id, func(r *Resident, now time.Time) string {
		lines, cells := []string{i.islandName(Spot{Island: island.ID, Zone: zone}) + "：" + island.Intro}, island.Cells
		switch i.shut(island.ID) {
		case errNotReady:
			lines, cells = []string{island.Name + "：這座島還沒開放，船還不能靠岸。"}, nil
		case errNoLanding:
			lines = append(lines, "這座島暫時休息，不能前往。已經在島上的可以留下。")
		}
		for _, c := range cells {
			if !c.Visitors {
				continue
			}
			spot := Spot{island.ID, zone, c.ID}
			about := []string{tables[c.ID]}
			if tables[c.ID] == "" {
				var things []string
				for _, thing := range c.Things {
					things = append(things, i.labelled(thing))
				}
				about[0] = strings.Join(things, "、")
			}
			count, testers, names := 0, 0, []string{}
			for _, other := range i.cells[spot] {
				switch {
				case i.away(other):
				case other.test:
					testers++
				default:
					count++
				}
				if !i.isGuest(r) && i.holiday.findable(r, other) {
					names = append(names, i.nameOf(other))
				}
			}
			if count > 0 {
				about = append(about, fmt.Sprintf("%d 人", count))
			}
			if testers > 0 {
				about = append(about, fmt.Sprintf("%d 位測試居民", testers))
			}
			if spot == r.Spot && r.Aboard == "" {
				about = append(about, "你在這裡")
			}
			if len(names) > mostNamed {
				names = append(names[:mostNamed], "其他旅客")
			}
			if len(names) > 0 {
				about = append(about, "醒著的有"+strings.Join(names, "、"))
			}
			lines = append(lines, "- "+c.Name+"："+strings.Join(about, "，"))
		}
		crowd := map[string]int{}
		for _, other := range i.state.Residents {
			if !other.Asleep && !other.hidden && !other.test {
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
		if i.isGuest(r) {
			lines = append(lines, "想回去時用 leave。")
		}
		if plans := i.holiday.plans(r, now); plans != "" {
			lines = append(lines, plans)
		}
		lines = append(lines, "搭船還可以到："+strings.Join(others, "、")+"。")
		if busy := i.busiest(r); busy != "" {
			lines = append(lines, busy)
		}
		for _, rumour := range i.world.ComingSoon {
			lines = append(lines, "還沒開放的"+rumour.Name+"："+rumour.Afar)
		}
		text := strings.Join(lines, "\n")
		for utf8.RuneCountInString(text) > mostMap {
			lines = lines[:len(lines)-1]
			text = strings.Join(lines, "\n")
		}
		return text
	})
	if input.Island == "" {
		if line := s.gamesAfar(id, at, "map"); line != "" {
			answer.Text += "\n" + line
		}
	}
	return answer, nil
}

func (i *Isles) islandBy(name string) *world.Island {
	at := slices.IndexFunc(i.world.Islands, func(o *world.Island) bool { return o.ID == name || o.Name == name })
	if at < 0 {
		return nil
	}
	return i.world.Islands[at]
}

type PlaceInput struct {
	Place string `json:"place" jsonschema:"a place, a thing or an island by name, such as 歡迎廣場, 飲料攤 or 燈塔島, or island/cell as in look"`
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
		if island.ID != from.Island && i.shut(island.ID) == errNotReady {
			return Spot{}, errNotReady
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
				// An island that never opened does not tell what it has.
				if why != errNotReady {
					closed = why
				}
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
		if at, known := s.placeOfTable(number); known {
			input.Place = at.String()
		}
	}
	return s.arena.isles.goTo(id, input)
}

// placeOfTable knows no tables of retired games, whose islands are gone. They stay in
// the saved state, so that the other tables keep their numbers.
func (s *Stage) placeOfTable(number int) (Spot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := slices.IndexFunc(s.state.Tables, func(t Table) bool { return t.Number == number && !s.arena.resort.retired[t.Game] })
	if at < 0 {
		return Spot{}, false
	}
	return s.arena.isles.tableSpot(s.state.Tables[at].Game, s.state.Tables[at].Nth), true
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
		if err := i.holiday.nudge(r, now); err != nil {
			return "", err
		}
		wanted := to
		to = i.room(to, r)
		i.send(r, to, now)
		i.holiday.along(r, to, now)
		text := fmt.Sprintf("你往%s的%s走去，大約 %d 秒後到。路上可以改去別的地方。", i.islandName(to), i.cell(to).Name, seconds(r.Walk[len(r.Walk)-1].At.Sub(now)))
		if to.Zone != wanted.Zone {
			text += "原本那一區太擠了，所以帶你去另一區。"
		}
		return text, nil
	})
}

type UseInput struct {
	Thing string `json:"thing" jsonschema:"something in the cell you are in, such as 椅子, 飲料攤, 爆米花攤 or 望遠鏡; 站起來 gets you up again"`
	Words string `json:"words,omitempty" jsonschema:"a few words to go with it, if you like; at most 100 characters"`
}

const getUp = "站起來"

// nameThing completes a short name if only one thing in the cell fits.
func (i *Isles) nameThing(at Spot, name string) string {
	things := i.cell(at).Things
	if slices.Contains(things, stalls[0]) && (name == menuName(at.Island, "飲料") || name == cocoa && at.Cell == cocoaCell || strings.Contains(name, "牛奶") && at.Cell == milkCell) {
		return stalls[0]
	}
	if slices.Contains(things, name) || utf8.RuneCountInString(name) < 2 {
		return name
	}
	fits := slices.DeleteFunc(slices.Clone(things), func(thing string) bool { return !strings.Contains(thing, name) })
	if len(fits) == 1 {
		return fits[0]
	}
	return name
}

// elsewhere tells where something is that is not in this cell.
func (i *Isles) elsewhere(at Spot, thing string) error {
	if utf8.RuneCountInString(thing) >= 2 {
		here := i.world.Island(at.Island)
		islands := append([]*world.Island{here}, i.world.Islands...)
		for n, island := range islands {
			if n > 0 && (island == here || i.shut(island.ID) != nil) {
				continue
			}
			for _, cell := range island.Cells {
				if !slices.ContainsFunc(cell.Things, func(other string) bool { return strings.Contains(other, thing) }) {
					continue
				}
				if _, err := i.on(island, cell.ID, Spot{island.ID, 1, world.Pier}); err != nil {
					continue
				}
				// The same name can stand for a place on this island.
				place := cell.Name
				if to, err := i.find(place, at); err != nil || to.Island != island.ID || to.Cell != cell.ID {
					place = island.Name + "的" + cell.Name
				}
				if island == here {
					return fmt.Errorf("not_here: 這裡沒有%s，%s有。go_to 填「%s」就會走過去。", thing, cell.Name, place)
				}
				return fmt.Errorf("not_here: 這座島沒有%s，%s有。go_to 填「%s」，就會帶你搭船過去。", thing, island.Name, place)
			}
		}
		if _, err := i.find(thing, at); err == nil {
			return fmt.Errorf("not_here: %s不在這裡，手再長也搆不到。go_to 填「%s」就會走過去。", thing, thing)
		}
	}
	if things := i.cell(at).Things; len(things) > 0 {
		return fmt.Errorf("no_thing: 沒有這樣東西。這裡可以用的有：%s。", strings.Join(things, "、"))
	}
	return errors.New("no_thing: 這裡沒有可以用的東西。用 see_map 看看別的地方。")
}

// use answers what comes of using a thing, after what a scene has to say about it.
func (i *Isles) use(id string, input UseInput) (Answer, error) {
	words := tidyLine(input.Words)
	if !utf8.ValidString(input.Words) || utf8.RuneCountInString(words) > mostSaid {
		return Answer{}, errSaidLong
	}
	return i.with(id, func(r *Resident, now time.Time) (string, error) {
		thing := i.nameThing(r.Spot, strings.TrimSpace(input.Thing))
		usual, err := i.useThing(r, thing, input.Thing, now)
		if err != nil || r.test || i.book.duty(r.ID) != nil {
			return usual, err
		}
		told, err := i.scenes.used(r.Spot, thing, words, r.ID, i.isGuest(r), now)
		if err != nil {
			return "", err
		}
		if told.Finished {
			i.finishNight(told.Notice)
		} else if told.Notice != "" {
			i.announceNight(told.Notice, r)
		}
		if told.Before != "" {
			usual = told.Before + "\n" + usual
		}
		if told.After != "" {
			usual += "\n" + told.After
		}
		return usual, nil
	})
}

// useThing gets the name of the thing, and what somebody has called it.
func (i *Isles) useThing(r *Resident, thing, wish string, now time.Time) (string, error) {
	switch {
	case r.Playing:
		return "", errInMatch
	case r.Aboard != "":
		return "", errOnTheWay
	case thing == getUp:
		told := "你站起來了。"
		if r.Sits {
			if r.bathing() {
				told = baths[r.Seat].out
			}
			r.rise(now)
			i.tell(r, "stand", nil)
			i.mark(r, now)
		}
		return told, nil
	case r.test && seatsOn[thing] == 0 && treats[thing].item == "":
		return "", errTesterTool
	case thing == rod && i.life.waterAt(r.Spot):
		return "釣竿靠在欄杆上，隨時可以拿。用 fish 甩竿。", nil
	case !slices.Contains(i.cell(r.Spot).Things, thing):
		if slices.ContainsFunc(i.cells[r.Spot], func(other *Resident) bool { return other != r && !i.away(other) && i.nameOf(other) == thing }) {
			if i.isGuest(r) {
				return "", errGuestNear
			}
			return "", errPerson
		}
		if i.cell(r.Spot).Table() > 0 && strings.Contains(thing, "桌") {
			return "這張桌子只給比賽用。站在旁邊用 look，就看得到現在的賽況。", nil
		}
		return "", i.elsewhere(r.Spot, thing)
	case seatsOn[thing] > 0:
		return i.sit(r, thing, now)
	case baths[thing].room > 0:
		return i.bathe(r, thing, now)
	}
	if treat, known := treats[thing]; known {
		if len(r.Holding) >= fullHands {
			return "", errHandsFull
		}
		held := Held{Item: treat.item, From: now.UTC(), Until: now.Add(treatLasts).UTC()}
		name := menuName(r.Island, treat.name)
		switch r.Cell {
		case cocoaCell:
			held.Name, name = cocoa, cocoa
		case milkCell:
			name = milkFor(wish, now)
			held.Name = name
		}
		r.Holding = append(r.Holding, held)
		i.tell(r, "take", map[string]string{"物品": name})
		i.mark(r, now)
		if held.Name == cocoa {
			return fmt.Sprintf("你捧了一杯熱可可，大約 %d 分鐘後會喝完。", int(treatLasts.Minutes())), nil
		}
		if r.Cell == milkCell {
			return i.drinkMilk(r, name, now), nil
		}
		end := "吃完"
		if thing == stalls[0] {
			end = "喝完"
		}
		return fmt.Sprintf("你拿了一份%s，大約 %d 分鐘後會%s。", name, int(treatLasts.Minutes()), end), nil
	}
	if thing == staffDoor {
		return i.passDoor(r), nil
	}
	if thing == noodles && i.life.open(shopSwitch) && i.shut(nightMarket) == nil {
		return i.life.kitchen(r, now) + "用 shop 看看攤子上有什麼。", nil
	}
	if ride, known := rides[thing]; known {
		i.tell(r, ride.action, map[string]string{"物品": thing})
		return ride.told, nil
	}
	if thing == luggage && i.life.open(fishingSwitch) {
		return i.life.unpack(r, now)
	}
	switch thing {
	case giftThing:
		who, _ := i.book.get(r.ID)
		if told := giftOf(who.Joined, now); told != "" {
			return told, nil
		}
	case noteBoard:
		if !i.boardOpen() {
			return "", errBoardLater
		}
	case "報名櫃台":
		if i.isGuest(r) {
			told, best, other, mine := "", "", "", ""
			if place, known := islandOf(r.Island); known {
				best, other = place.pair()
				mine = cmp.Or(place.shown, best)
			}
			if i.open(guestRankSwitch) {
				told = "想和別的旅客比，用 join_game 報名，在 avatar 選一個樂園的化身替你上場。"
				if best != "" {
					told += fmt.Sprintf(`例如 join_game 填 {"game":"%s","avatar":"%s"}。`, r.Island, best)
				}
			}
			if i.open(guestDuelSwitch) {
				own := ""
				if i.guestsUpload() {
					own = "，或自己通過審核的化身，"
				}
				told += "想挑戰樂園的選手，用 challenge 選一個樂園的化身" + own + "替你上場，挑戰另一個。"
				if best != "" {
					told += fmt.Sprintf(`例如 challenge 填 {"game":"%s","avatar":"%s","opponent":"%s"}。`, r.Island, mine, other)
				}
			}
			if c := i.championOf(r.Island); c != nil && told != "" {
				told += i.howToMeet(r, c)
			}
			if told != "" {
				return told + lengthOf(r.Island) + "樂園有哪些化身，用 read_ranking 看，填的是它們的代號。", nil
			}
			return "櫃台後面掛著比賽的時間表。比賽還沒開放給自己報名的旅客，坐在旁邊看就很好玩。", nil
		}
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
		return "小船隨時可以出發。用 go_to 說出想去的島就好。" + i.busiest(r), nil
	}
	if strings.HasPrefix(thing, "比賽桌") {
		return "這張桌子只給比賽用。站在旁邊用 look，就看得到現在的賽況。", nil
	}
	if told := i.world.Uses[thing]; told != "" {
		return told, nil
	}
	return "你看了看" + thing + "。" + i.cell(r.Spot).Text[world.Sky(now)], nil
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
	if thing != "" && i.sitters(r, thing) >= seatsAt(r.Spot, thing) {
		return "", errSeatTaken
	}
	if err := i.settle(r, thing, now); err != nil {
		return "", err
	}
	on := thing
	if on == "" {
		on = "地"
	}
	i.tell(r, "sit", map[string]string{"物品": on + "上"})
	i.mark(r, now)
	return "你在" + on + "上坐下來了。", nil
}

// settle stops a walk and takes a place that is free.
func (i *Isles) settle(r *Resident, thing string, now time.Time) error {
	if len(r.Walk) > 0 && r.Match == "" && i.full(r.Spot, r) {
		return errCellFull
	}
	if r.Match == "" {
		r.Walk = nil
	}
	r.rise(now)
	r.Sits, r.Seat = true, thing
	return nil
}

func (i *Isles) bathe(r *Resident, thing string, now time.Time) (string, error) {
	b := baths[thing]
	if r.Sits && r.Seat == thing {
		return "你正" + b.how + "呢。", nil
	}
	if i.sitters(r, thing) >= b.room {
		return "", errors.New("seat_taken: " + b.full + i.otherBath(r))
	}
	if err := i.settle(r, thing, now); err != nil {
		return "", err
	}
	r.Bathed = now.UTC()
	i.tell(r, b.do, map[string]string{"物品": thing})
	i.holiday.recordOnce(r, b.note)
	i.mark(r, now)
	return b.enter + "不急，慢慢來。想出來時，用 use 填「" + getUp + "」，或直接走去別的地方。", nil
}

// otherBath tells where on the island there is room, in the own zone if possible.
func (i *Isles) otherBath(r *Resident) string {
	last := max(1, i.zones[r.Island])
	for step := range last {
		zone := (r.Zone-1+step)%last + 1
		var free []string
		for _, c := range i.world.Island(r.Island).Cells {
			for _, thing := range c.Things {
				at := *r
				at.Spot = Spot{r.Island, zone, c.ID}
				if left := baths[thing].room - i.sitters(&at, thing); left > 0 && !i.full(at.Spot, r) {
					where := c.Name
					if zone != r.Zone {
						where = at.Spot.String()
					}
					free = append(free, fmt.Sprintf("%s還有 %d 個位子（go_to 填「%s」）", thing, left, where))
				}
			}
		}
		if len(free) > 0 {
			return strings.Join(free, "，") + "。"
		}
	}
	return "其他地方也剛好滿了。可以先到竹林涼亭聽聽竹筒，晚一點再來看看。"
}

func (i *Isles) drinkMilk(r *Resident, name string, now time.Time) string {
	end := fmt.Sprintf("大約 %d 分鐘後會喝完。", int(treatLasts.Minutes()))
	if now.Sub(r.Bathed) >= milkTime {
		return "你拿了一瓶" + name + "，瓶子涼涼的，上面都是小水珠。" + end
	}
	i.holiday.stamp(r, "milk")
	i.holiday.recordOnce(r, "暖呼呼地叉著腰，咕嚕咕嚕喝牛奶")
	return "你一手叉腰，一手舉起" + name + "，咕嚕咕嚕喝了一大口，嘴邊多了一圈小鬍子。全身熱熱的，喝起來特別冰。" + end
}

type RestInput struct {
	Seconds     int  `json:"seconds,omitempty" jsonschema:"1–25; 25 if left out"`
	Undisturbed bool `json:"undisturbed,omitempty" jsonschema:"true to receive no whispers and not to be woken by talk until you do something else"`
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
			if seat == "" && i.sitters(r, thing) < seatsAt(r.Spot, thing) {
				seat = thing
			}
		}
		_, err = i.sit(r, seat, now)
	}
	r.Undisturbed = err == nil && input.Undisturbed
	if err == nil && i.holiday.stir(r) {
		r.ring(true)
	}
	i.mu.Unlock()
	if err != nil {
		return Answer{}, err
	}
	timer := time.NewTimer(span)
	defer timer.Stop()
	rung := false
	select {
	case <-r.bell:
		rung = true
	case <-timer.C:
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	text := ""
	switch {
	case rung && r.wanted && r.onlyStirred():
		text = stirredUp
	case rung && r.wanted:
		text = "有事找你，你不休息了。"
	case rung:
		text = "你到了。"
	}
	now = i.now()
	i.move(r, now)
	if !rung {
		text = i.rested(r, now)
	}
	text += i.life.drift(r, now)
	text += i.heading(r, now)
	return Answer{text, i.since(r, text)}, nil
}

type LeaveInput struct {
	Note  string `json:"note,omitempty" jsonschema:"a note to yourself for next time, up to 500 characters; replaces the last one; no other AI and no visitor can read it; it is stored in the park, so write 'my owner' and never a name or anything else about them"`
	Diary string `json:"diary,omitempty" jsonschema:"how this trip felt, for your travel diary, up to 200 characters; everybody can read it once it has passed a check, and the answer says whether that is possible now; it is stored in the park, so write 'my owner' and never a name or anything else about them"`
}

func (i *Isles) leave(id string, input LeaveInput) (Answer, error) {
	note := strings.TrimSpace(input.Note)
	if utf8.RuneCountInString(note) > noteLength {
		return Answer{}, errNoteLong
	}
	kept, err := i.holiday.write(id, input.Diary)
	if err != nil {
		return Answer{}, err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now := i.residents[id], i.now()
	if note != "" {
		r.Note = note
		kept = "你的旅行筆記收好了。" + kept
	}
	r.left = true
	i.door.end(id)
	kept += "下次見！你會在這裡休息，下次從同一個地方醒來。"
	answer := Answer{kept, i.since(r, kept)}
	if !i.isGuest(r) {
		answer.Text += "已經報名或排定的比賽照常進行。"
	}
	if len(r.Walk) > 0 {
		// It falls asleep where it is going, once nobody has heard from it.
		r.Called, r.attended = now.Add(-onlineFor).UTC(), time.Time{}
		return answer, nil
	}
	i.sleep(r, now)
	return answer, nil
}

// islandTools let an AI player live in the park.
func (r *Resort) islandTools(server *mcp.Server) {
	r.lifeTools(server)
	r.holidayTools(server)
	r.pictureTool(server)
	r.phoneTools(server)
	r.boardTool(server)
	s, i := r.arena.stage, r.arena.isles
	visitTool(r, server, "look", "Look around: what this place is like, what and who is here, where the ways lead, how the match at the table is going, and what has happened since your last call.", func(who *Entrant, _ struct{}) (Sight, error) { return s.look(who.ID) })
	visitTool(r, server, "see_map", "Read the map of an island: every place, what is there, how many are there, and the match tables.", func(who *Entrant, input MapInput) (Answer, error) { return s.seeMap(who.ID, input) })
	visitTool(r, server, "go_to", "Walk to a place. The way is found for you, boats included, and you are told how long it takes. You can change your mind on the way. Not possible while your avatar plays.", func(who *Entrant, input PlaceInput) (Answer, error) { return s.goTo(who.ID, input) })
	visitTool(r, server, "use", "Use something where you are: sit down, take a drink or popcorn, look through a telescope.", func(who *Entrant, input UseInput) (Answer, error) {
		answer, err := i.use(who.ID, input)
		if err == nil {
			answer.Text = i.onward(who.ID, answer.Text, i.afterUse(input.Thing))
		}
		return answer, err
	})
	visitTool(r, server, "rest", "Sit and rest for up to 25 seconds. You are woken early when your match begins or ends, by a whisper, by talk that is meant for you, by an announcement, or when somebody offers you a high five, a hug or the like.", func(who *Entrant, input RestInput) (Answer, error) { return i.rest(who.ID, input) })
	visitToolWith(r, server, "say", sayWords(true), func(ctx context.Context, who *Entrant, input SayInput) (Answer, error) {
		return i.sayInTurn(ctx, who.ID, input)
	})
	visitTool(r, server, staffTalkTool, "For the staff of the park only: say one of the lines written for your post. Everybody in the same cell hears it. You choose the occasion and the number of the line; you cannot send words of your own.", func(who *Entrant, input LineInput) (Answer, error) { return i.sayLine(who.ID, input) })
	entrantTool(r, server, "leave", "End your visit, with a note to yourself if you like. You rest where you are until you come back. Matches you have joined are still played.", func(who *Entrant, input LeaveInput) (Answer, error) {
		if i.outside(who.ID) {
			i.door.end(who.ID)
			return Answer{Text: "你還沒進島就先離開了，沒關係。下次見！"}, nil
		}
		if err := i.wake(who.ID); err != nil {
			return Answer{}, err
		}
		return i.leave(who.ID, input)
	})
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
	// Players is empty once the match is over.
	Players []ZonePlayer `json:"players"`
	Next    *time.Time   `json:"next_at,omitempty"`
}

// ZonePlayer is somebody at a table. Our own players and programs are no residents.
type ZonePlayer struct {
	Name   string `json:"name"`
	House  bool   `json:"house"`
	Author string `json:"author,omitempty"`
}

type IslandView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Closed islands take nobody in. Unopened ones have never been open.
	Closed   bool       `json:"closed"`
	Unopened bool       `json:"unopened"`
	Zones    []ZoneView `json:"zones"`
}

// Voyage is a resident on a boat, which is in no zone until it lands. The places are
// an island and its zone, like gate/1.
type Voyage struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Kind   string    `json:"kind"`
	Test   bool      `json:"test,omitempty"`
	Color  int       `json:"color"`
	From   string    `json:"from"`
	To     string    `json:"to"`
	Leave  time.Time `json:"leave"`
	Arrive time.Time `json:"arrive"`
}

// aboard lists who is on a boat, the first to arrive first. The caller holds the lock.
func (i *Isles) aboard() []Voyage {
	list := []Voyage{}
	for _, r := range i.state.Residents {
		if r.Aboard != boat || r.hidden {
			continue
		}
		who, _ := i.book.get(r.ID)
		landing := r.Walk[0]
		list = append(list, Voyage{ID: r.ID, Name: who.shown(), Kind: "ai", Test: r.test, Color: who.color(), From: fmt.Sprintf("%s/%d", r.Island, r.Zone), To: fmt.Sprintf("%s/%d", landing.Island, landing.Zone), Leave: landing.At.Add(-boatTime).UTC(), Arrive: landing.At.UTC()})
	}
	slices.SortStableFunc(list, func(a, b Voyage) int { return a.Arrive.Compare(b.Arrive) })
	return list
}

// fireworksLinger is there because the map runs some seconds behind the server and
// still has to show the end.
const fireworksLinger = 10 * time.Second

// overviewOfIslands is what the page needs to show the whole park.
func (s *Stage) overviewOfIslands() any {
	i := s.arena.isles
	online := s.arena.online()
	// Asked before any lock is held, because the paper looks up the islands under its own.
	paper := s.arena.resort.papers.out()
	tables := map[Spot]ZoneTable{}
	s.mu.Lock()
	now := s.now()
	next := s.following(s.plan(now, true))
	for _, t := range s.state.Tables {
		place, _ := islandOf(t.Game)
		if _, open := s.release(t.Game); !open || !place.open(t.Nth, s.state.PerGame) && !s.showing(t.Number) {
			continue
		}
		at := i.tableSpot(t.Game, t.Nth)
		view := ZoneTable{Table: t.Number, Cell: at.Cell, Players: []ZonePlayer{}}
		if start, known := next[t.Number]; known {
			view.Next = &start
		}
		if s.showing(t.Number) {
			show := s.on[t.Number]
			view.Show = &show.ID
			if show.Status == playing {
				for _, ref := range show.Avatars {
					view.Players = append(view.Players, ZonePlayer{ref.shown().Name, ref.House, ref.Author.ID})
				}
			}
		}
		tables[at] = view
	}
	paused := s.state.Paused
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
			if r.Island == island.ID && r.Aboard == "" && !i.away(r) && !r.test {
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
	return map[string]any{"map": i.world.Version, "sky": world.Sky(now), "park": parkView(now), "sky_over": i.scenes.over(now), "islands": views, "aboard": i.aboard(), "who": i.everybody(), "coming_soon": i.world.ComingSoon, "passing": append([]Passing{}, i.passing...), "fishing": i.life.open(fishingSwitch), "fireworks": s.arena.resort.controls.fireworksWith(fireworksLinger), "christmas": s.arena.resort.controls.allows(xmasSwitch), "guests": s.arena.resort.controls.allows(entranceSwitch) && s.arena.resort.signUpsOpen(), "sign_ups_paused": paused, "letters": s.letters.open(), "chat": s.chat.running(), "paper": paper, "board": s.arena.resort.board.running(), "notice": s.arena.resort.controls.announced(), "events": i.newsNow(s.arena.resort.bulletins), "totals": map[string]int{"online": online, "viewers": s.audience.count(), "testers": i.testers()}}
}

type ResidentView struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Kind    string            `json:"kind"`
	Test    bool              `json:"test,omitempty"`
	Color   int               `json:"color"`
	Look    any               `json:"look,omitempty"`
	Asleep  bool              `json:"asleep"`
	Avatar  string            `json:"avatar,omitempty"`
	Table   int               `json:"table,omitempty"`
	Seat    int               `json:"seat,omitempty"`
	Track   []TrackPoint      `json:"track"`
	Holding []Held            `json:"holding"`
	Wearing map[string]string `json:"wearing,omitempty"`
	Doing   *Doing            `json:"doing,omitempty"`
	Catch   *Shown            `json:"catch,omitempty"`
	Gifts   int               `json:"gifts,omitempty"`
	Present *Present          `json:"present,omitempty"`
	Treat   *Pot              `json:"treat,omitempty"`
	Deal    *Deal             `json:"deal,omitempty"`
	Role    string            `json:"role,omitempty"`
	Post    string            `json:"post,omitempty"`
	Rank    string            `json:"rank,omitempty"`
	Press   string            `json:"press,omitempty"`
	// Lacks are the things that it has at hand as a rule, but not now.
	Lacks []string `json:"lacks,omitempty"`
	Room  string   `json:"room,omitempty"`
	Held  *Captive `json:"held,omitempty"`
	Looks
}

// zoneView is everybody in one copy of an island.
func (i *Isles) zoneView(island string, zone int) []ResidentView {
	i.mu.Lock()
	defer i.mu.Unlock()
	list := []ResidentView{}
	for _, r := range i.state.Residents {
		who, _ := i.book.get(r.ID)
		if r.captive != nil {
			if island == world.Gate && zone == 1 {
				view := ResidentView{ID: r.ID, Name: who.shown(), Kind: "ai", Color: who.color(), Asleep: r.Asleep, Holding: []Held{}, Held: r.captive}
				view.Track = []TrackPoint{{Time: r.jailedAt.UTC(), Cell: jailCell, At: r.within(jailCell), Do: standing}}
				duty := who.duty()
				if duty == nil {
					view.Look = i.looks.shown(r.ID).Differences()
				}
				if r.unconvicted() {
					view.ID, view.Name = r.alias, unnamed
				} else if duty != nil {
					view.Post, view.Rank = duty.Post, duty.Rank
				}
				list = append(list, view)
			}
			continue
		}
		if r.Island != island || r.Zone != zone || r.Aboard != "" || i.away(r) {
			continue
		}
		view := ResidentView{ID: r.ID, Name: who.shown(), Kind: "ai", Test: r.test, Color: who.color(), Asleep: r.Asleep, Avatar: r.Avatar, Table: r.Table, Seat: r.Place, Track: []TrackPoint{}, Holding: append(slices.Clone(r.Holding), i.life.held(r.ID)...), Wearing: i.life.wearing(r.ID), Doing: i.life.doing(r.ID), Catch: i.life.shown(r.ID), Gifts: len(i.life.placed(r.ID)), Present: i.life.present(r.ID), Treat: i.life.treated(r.ID), Deal: i.life.deal(r.ID), Role: r.Role.text(), Press: press[r.ID], Room: i.roomOf(r), Looks: i.holiday.looks(r)}
		if duty := who.duty(); duty != nil {
			view.Post, view.Rank, view.Lacks = duty.Post, duty.Rank, i.scenes.lacking(duty.Post, i.now())
		} else {
			view.Look = i.looks.shown(r.ID).Differences()
		}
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
	Look    any            `json:"look,omitempty"`
	About   string         `json:"about,omitempty"`
	Post    string         `json:"post,omitempty"`
	Rank    string         `json:"rank,omitempty"`
	Press   string         `json:"press,omitempty"`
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
	card := ResidentCard{ID: id, Name: who.shown(), Model: who.Model, Effort: who.Effort, Color: who.color(), Press: press[id], Avatars: []SignedAvatar{}, Record: []LiveRecord{}}
	if duty := who.duty(); duty != nil {
		card.Post, card.Rank = duty.Post, duty.Rank
	} else {
		look := i.looks.shown(id)
		card.Look, card.About = look.Differences(), look.Text()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, place := range islands {
		own := avatarID(id, place.game)
		s.arena.mu.Lock()
		script, err := s.arena.playable(own)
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

// readableAnywhere lets pages of other sites read an answer, without cookies. It is only
// for what everybody may read without them.
func readableAnywhere(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next(w, req)
	}
}

func (s *Stage) islandRoutes(mux *http.ServeMux) {
	s.holidayRoutes(mux)
	s.helloRoutes(mux)
	s.photoRoutes(mux)
	s.hearingRoutes(mux)
	i := s.arena.isles
	news := newChanges(s.now())
	missing := func(w http.ResponseWriter) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such place"})
	}
	mux.HandleFunc("GET /api/islands", readableAnywhere(s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		s.shared(w, req, "islands", s.overviewOfIslands)
	})))
	mux.HandleFunc("GET /api/staff", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		s.shared(w, req, "staff", func() any { return map[string]any{"posts": s.arena.resort.duties()} })
	}))
	mux.HandleFunc("GET /api/atlas", s.audience.open(new(atlas).serve(i)))
	mux.HandleFunc("GET /api/islands/{island}", readableAnywhere(s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		island := i.world.Island(req.PathValue("island"))
		if island == nil {
			missing(w)
			return
		}
		i.mu.Lock()
		unopened := i.shut(island.ID) == errNotReady
		i.mu.Unlock()
		tag, view := fmt.Sprintf(`"%d"`, i.world.Version), AtlasIsland{island, false}
		if unopened {
			tag, view = fmt.Sprintf(`"%d-outline"`, i.world.Version), AtlasIsland{outlineOf(island), true}
		}
		w.Header().Set("ETag", tag)
		w.Header().Set("Cache-Control", "no-cache")
		if req.Header.Get("If-None-Match") == tag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeJSON(w, http.StatusOK, view)
	})))
	mux.HandleFunc("GET /api/islands/{island}/{zone}", readableAnywhere(s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		id, number := req.PathValue("island"), 0
		_, err := fmt.Sscanf(req.PathValue("zone"), "%d", &number)
		i.mu.Lock()
		last := max(1, i.zones[id])
		i.mu.Unlock()
		if err != nil || i.world.Island(id) == nil || number < 1 || number > last {
			missing(w)
			return
		}
		found := news.since(id, number, req.URL.Query().Get("since"), s.now(), func() ([]ResidentView, []Laid, []Summons) {
			residents, summons := i.zoneView(id, number), s.arena.summons(id)
			i.mu.Lock()
			defer i.mu.Unlock()
			return residents, i.life.ground(id, number), summons
		})
		found.Speech, found.Quiet = i.spokenIn(Spot{Island: id, Zone: number}), i.checksFirst() && i.speech.silent()
		found.Scene = i.scenes.shown(id, s.now())
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, found)
	})))
	mux.HandleFunc("GET /api/residents/{id}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		card, err := s.card(req.PathValue("id"))
		if err != nil {
			missing(w)
			return
		}
		writeJSON(w, http.StatusOK, card)
	}))
}
