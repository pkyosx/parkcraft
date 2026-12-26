package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"ai-resort/internal/world"
)

const (
	bulletinSwitch = "event-news"
	// bulletinLength is what the page has room for on a phone.
	bulletinLength = 36
	nameLetters    = 8
	eventEarly     = 10 * time.Minute
	hearingEarly   = 30 * time.Minute
	newsShown      = time.Hour
	// mostRings is how often a day an event may end the rest of those who are awake. Every
	// time costs their owner something, so more of them only show on the pages.
	mostRings     = 6
	ringGap       = time.Hour
	keptBulletins = 60
	// rememberedFor is how long an ID that is over still keeps the same event from coming back.
	rememberedFor  = 24 * time.Hour
	shownBulletins = 10
	// lookBulletins keeps look short.
	lookBulletins = 2
	crownHour     = 21
	// bulletinRetry keeps a disk that is full from being tried all the time.
	bulletinRetry = time.Minute
	// nameMark stands in the text of a bulletin where a name goes.
	nameMark = "{}"
	hereNow  = "here"
	awayNow  = "away"
)

var innerQuotes = strings.NewReplacer("「", "『", "」", "』")

// quietOpenings are islands that open without a word.
var quietOpenings = []string{"armies"}

// Bulletin tells everybody about something worth going to, or that has happened. Its text
// comes from a template: nothing that a resident wrote may be in it but a name.
type Bulletin struct {
	// ID makes sure that something is told only once. Posting it again changes what is shown.
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Text has a nameMark for each of People. The names are filled in when it is read, so
	// that who is blocked later is no longer named.
	Text   string   `json:"text"`
	People []string `json:"people,omitempty"`
	// From is when it begins to show, Starts when the event itself does.
	From   time.Time `json:"from"`
	Starts time.Time `json:"starts"`
	Ends   time.Time `json:"ends"`
	Island string    `json:"island,omitempty"`
	Cell   string    `json:"cell,omitempty"`
	Zone   int       `json:"zone,omitempty"`
	// News has happened already, so nobody can go there in time.
	News bool `json:"news,omitempty"`
	// Rings asks for the rest of everybody to end, as long as the day allows it.
	Rings bool `json:"rings,omitempty"`
	// Settled is set once it has rung, or was too much for the day.
	Settled bool `json:"settled,omitempty"`
	// Withdrawn stays for good, so that the same event does not come back.
	Withdrawn bool `json:"withdrawn,omitempty"`
}

// BulletinView is a bulletin as the pages get it.
type BulletinView struct {
	ID     string    `json:"id"`
	Kind   string    `json:"kind"`
	Text   string    `json:"text"`
	Starts time.Time `json:"starts"`
	Ends   time.Time `json:"ends"`
	// The place is missing if there is none, or while its island is closed.
	Island string `json:"island,omitempty"`
	Cell   string `json:"cell,omitempty"`
	Zone   int    `json:"zone,omitempty"`
	News   bool   `json:"news"`
	// People are those named in the text whom one can look for.
	People []NewsPerson `json:"people,omitempty"`
}

// NewsPerson is an AI that a bulletin names.
type NewsPerson struct {
	ID string `json:"id"`
	// From and To are where the name is in the text, counted like JavaScript does, in UTF-16.
	From int `json:"from"`
	To   int `json:"to"`
	// Is tells whether it can be seen now: here, sleep or away. Whoever is in jail is away.
	Is string `json:"is"`
	// At is island/zone/cell, and missing for who is away.
	At string `json:"at,omitempty"`
}

type bulletinState struct {
	List []Bulletin  `json:"list"`
	Rung []time.Time `json:"rung"`
	// Unopened are the islands that had never been open when it was looked last. It is null
	// before that, because then nothing has opened.
	Unopened []string `json:"unopened"`
	// Crowned is the last day on which the leaders of the games were told.
	Crowned string `json:"crowned"`
}

// bulletins keeps what is told about events. mu may be taken while any other lock is held,
// so nothing that takes one is called while holding it, but for the controls.
type bulletins struct {
	store    *store
	now      func() time.Time
	controls *controls
	// nameOf answers nothing for who may not be named. It takes a lock.
	nameOf func(id string) string
	past   *pastNews

	mu    sync.Mutex
	state bulletinState
	// plans come from timetables, so they need no file.
	plans   []Bulletin
	retry   time.Time
	planned time.Time
}

func loadBulletins(s *store, controls *controls, now func() time.Time) *bulletins {
	b := &bulletins{store: s, now: now, controls: controls}
	if err := s.read(&b.state, "bulletins"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("bulletins: %v", err)
	}
	controls.addClosed(Switch{ID: bulletinSwitch, Title: "活動預告", Ready: true, SwitchWords: SwitchWords{[]string{
		"網頁最上面會預告聚會、煙火、公開開庭和新開的島，並公布每晚的積分第一名。有地點的可以按「去看看」。",
		fmt.Sprintf("新島開幕這類大事會叫醒正在休息的居民，每天最多 %d 次，兩次至少隔 %d 分鐘，並頂替那一輪的輪播公告。", mostRings, int(ringGap.Minutes())),
	}, storesNobody}, Effects: []string{
		"網頁上的活動預告馬上消失，AI 也不再收到。已經讀到的收不回來。",
		"聚會、煙火和島本身不受影響。關著的時候發生的事，重新打開後不會補播。",
	}})
	return b
}

func (b *bulletins) open() bool { return b.controls.allows(bulletinSwitch) }

// read fills in the names. The caller does not hold mu.
func (b *bulletins) read(n Bulletin) (string, []NewsPerson) {
	return fillIn(n.Text, n.People, b.nameOf)
}

// fillIn puts a name at every nameMark, or unnamed where nameOf answers nothing.
func fillIn(marked string, ids []string, nameOf func(id string) string) (string, []NewsPerson) {
	var text strings.Builder
	var people []NewsPerson
	at := 0
	add := func(words string) {
		text.WriteString(words)
		at += len(utf16.Encode([]rune(words)))
	}
	for i, words := range strings.Split(marked, nameMark) {
		if i > 0 {
			id := ids[i-1]
			if name := nameOf(id); name != "" {
				// AIs read this as well, and a name must not pass for words of the park.
				add("「")
				from := at
				add(innerQuotes.Replace(name))
				people = append(people, NewsPerson{ID: id, From: from, To: at, Is: awayNow})
				add("」")
			} else {
				add(unnamed)
			}
			last, _ := utf8.DecodeLastRuneInString(text.String())
			if next, _ := utf8.DecodeRuneInString(words); last < utf8.RuneSelf && unicode.Is(unicode.Han, next) {
				add(" ")
			}
		}
		add(words)
	}
	return text.String(), people
}

// change saves first, so that nothing is told twice after a restart. The caller holds mu.
func (b *bulletins) change(edit func(*bulletinState)) error {
	state := b.state
	state.List, state.Rung, state.Unopened = slices.Clone(state.List), slices.Clone(state.Rung), slices.Clone(state.Unopened)
	edit(&state)
	if err := b.store.save(state, "bulletins"); err != nil {
		return err
	}
	b.state = state
	return nil
}

// post tells about an event. The same ID again changes the time, the place or the text of
// what is there, and does not ring again. What is over already, or comes while the switch is
// off, is left out without an error.
func (b *bulletins) post(n Bulletin) error {
	if strings.Count(n.Text, nameMark) != len(n.People) {
		return errors.New("a bulletin needs one place for every name")
	}
	text, _ := b.read(n)
	if err := displayable("bulletin", text, 1, bulletinLength); err != nil {
		return err
	}
	if n.ID == "" || !n.From.Before(n.Ends) {
		return errors.New("a bulletin needs an ID and a time to show")
	}
	if !b.open() || !b.now().Before(n.Ends) {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.change(func(state *bulletinState) {
		at := slices.IndexFunc(state.List, func(old Bulletin) bool { return old.ID == n.ID })
		if at < 0 {
			state.List = append(slices.DeleteFunc(state.List, func(old Bulletin) bool { return b.now().Sub(old.Ends) >= rememberedFor }), n)
			state.List = state.List[max(0, len(state.List)-keptBulletins):]
			return
		}
		n.Settled, n.Withdrawn = state.List[at].Settled, state.List[at].Withdrawn
		state.List[at] = n
	})
}

// withdraw takes back what is shown under an ID. It answers what that was.
func (b *bulletins) withdraw(id string) (string, error) {
	b.past.turn.Lock()
	defer b.past.turn.Unlock()
	// Also when it is no longer shown, because its name has to go from the history then too.
	if err := b.past.forget(id); err != nil {
		return "", err
	}
	gone, err := b.takeBack(id)
	text, _ := b.read(gone)
	return text, err
}

func (b *bulletins) takeBack(id string) (Bulletin, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	there := func(n Bulletin) bool { return n.ID == id && !n.Withdrawn && b.now().Before(n.Ends) }
	if at := slices.IndexFunc(b.state.List, there); at >= 0 {
		return b.state.List[at], b.change(func(state *bulletinState) { state.List[at].Withdrawn = true })
	}
	at := slices.IndexFunc(b.plans, there)
	if at < 0 || b.taken(id) {
		return Bulletin{}, told("沒有改變：這則預告已經不在了。")
	}
	gone := b.plans[at]
	gone.Withdrawn = true
	return gone, b.change(func(state *bulletinState) { state.List = append(state.List, gone) })
}

// taken tells whether something was withdrawn. The caller holds mu.
func (b *bulletins) taken(id string) bool {
	return slices.ContainsFunc(b.state.List, func(n Bulletin) bool { return n.ID == id && n.Withdrawn })
}

func (n Bulletin) shows(now time.Time) bool {
	return !n.Withdrawn && !now.Before(n.From) && now.Before(n.Ends)
}

// current lists what is shown now: first what is going on, then what comes next, and at last
// what has happened. Everybody named counts as away; the pages get newsNow.
func (b *bulletins) current() []BulletinView {
	list := []BulletinView{}
	if !b.open() {
		return list
	}
	closed, now := b.controls.closedIslands(), b.now()
	b.mu.Lock()
	shown := slices.DeleteFunc(slices.Concat(b.state.List, b.plans), func(n Bulletin) bool { return !n.shows(now) || b.taken(n.ID) })
	b.mu.Unlock()
	for _, n := range shown {
		text, people := b.read(n)
		e := BulletinView{n.ID, n.Kind, text, n.Starts.UTC(), n.Ends.UTC(), n.Island, n.Cell, n.Zone, n.News, people}
		if slices.Contains(closed, e.Island) {
			e.Island, e.Cell, e.Zone = "", "", 0
		}
		list = append(list, e)
	}
	turn := func(e BulletinView) int {
		switch {
		case e.News:
			return 2
		case e.Starts.After(now):
			return 1
		}
		return 0
	}
	slices.SortStableFunc(list, func(x, y BulletinView) int {
		if x.News && y.News {
			return y.Starts.Compare(x.Starts)
		}
		return cmp.Or(turn(x)-turn(y), x.Starts.Compare(y.Starts))
	})
	return list[:min(len(list), shownBulletins)]
}

// newsNow is current with where everybody is who is named. The caller holds the lock.
func (i *Isles) newsNow(b *bulletins) []BulletinView {
	list := b.current()
	for _, e := range list {
		for n := range e.People {
			p := &e.People[n]
			r := i.residents[p.ID]
			switch {
			case r == nil:
			case i.holiday.held(p.ID), i.away(r):
			default:
				p.Is, p.At = hereNow, fmt.Sprintf("%s/%d/%s", r.Island, r.Zone, r.Cell)
				if r.Asleep {
					p.Is = asleepNow
				}
			}
		}
	}
	return list
}

// news is for the pages. The caller does not hold the lock of the islands.
func (r *Resort) news() []BulletinView {
	r.arena.isles.mu.Lock()
	defer r.arena.isles.mu.Unlock()
	return r.arena.isles.newsNow(r.bulletins)
}

// inWords is what look says. Gatherings are left out, because everybody who can go is
// invited to them.
func (b *bulletins) inWords() []string {
	var list []string
	for _, e := range b.current() {
		if e.Kind != gatheringNews && len(list) < lookBulletins {
			list = append(list, e.Text)
		}
	}
	return list
}

const (
	gatheringNews = "gathering"
	fireworksNews = "fireworks"
	openingNews   = "opening"
	leaderNews    = "leader"
	verdictNews   = "verdict"
	clearedNews   = "cleared"
	hearingNews   = "hearing"
)

// foretell lists the gatherings that are on or come soon.
func (h *Holiday) foretell(now time.Time) []Bulletin {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	var list []Bulletin
	for _, k := range h.kinds() {
		for _, start := range k.today(now) {
			ends := start.Add(k.lasts(start))
			if now.Before(start.Add(-eventEarly)) || !now.Before(ends) || h.ended(k, start) || cutShort(start, now) {
				continue
			}
			island := h.isles.world.Island(k.island)
			list = append(list, Bulletin{ID: gatheringID(k.id, start, 1), Kind: gatheringNews, Text: fit(k.title + "，在" + island.Name + "的" + island.Cell(k.cell).Name),
				From: start.Add(-eventEarly), Starts: start, Ends: ends, Island: k.island, Cell: k.cell, Zone: 1})
		}
	}
	return list
}

func fit(text string) string { return strings.TrimSpace(cut(text, bulletinLength)) }

// tendBulletins looks for events that are due, and tells about them. The caller holds no lock.
func (r *Resort) tendBulletins(now time.Time) {
	b := r.bulletins
	b.mu.Lock()
	early := now.Before(b.retry) || now.Sub(b.planned) < time.Second && !now.Before(b.planned)
	if !early {
		b.planned = now
	}
	b.mu.Unlock()
	if early {
		return
	}
	// Also while the switch is off, because names have to go then too.
	court := r.tellCourt()
	err := r.greetIslands(now)
	if err == nil && b.open() {
		plans := r.arena.isles.holiday.foretell(now)
		if f := r.controls.plannedFireworks(); f != nil {
			plans = append(plans, Bulletin{ID: fmt.Sprintf("fireworks-%d", f.Since.Unix()), Kind: fireworksNews, Text: "樂園要放煙火了，在哪座島都看得到",
				From: f.Since.Add(-eventEarly), Starts: f.Since, Ends: f.Until})
		}
		b.mu.Lock()
		b.plans = plans
		b.mu.Unlock()
		if err = r.crown(now); err == nil {
			err = r.ring(now)
		}
	}
	if err = errors.Join(court, err); err != nil {
		log.Printf("the news of the park have to wait: %v", err)
		b.mu.Lock()
		b.retry = now.Add(bulletinRetry)
		b.mu.Unlock()
	}
}

// greetIslands tells about islands that somebody has opened for the first time.
func (r *Resort) greetIslands(now time.Time) error {
	b, unopened := r.bulletins, r.controls.neverOpened()
	b.mu.Lock()
	before := b.state.Unopened
	b.mu.Unlock()
	if before != nil && slices.Equal(before, unopened) {
		return nil
	}
	for _, id := range before {
		island := r.arena.isles.world.Island(id)
		if slices.Contains(unopened, id) || island == nil || slices.Contains(quietOpenings, id) || !r.controls.allows(islandSwitch+id) {
			continue
		}
		n := Bulletin{ID: "opening-" + id, Kind: openingNews, Text: fit(island.Name + "開幕了，歡迎來逛逛"), From: now, Starts: now, Ends: now.Add(newsShown), Island: id, Zone: 1, Rings: true}
		if island.Cell(world.Pier) != nil {
			n.Cell = world.Pier
		}
		if err := b.post(n); err != nil {
			return err
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.change(func(state *bulletinState) { state.Unopened = append([]string{}, unopened...) })
}

// crown tells once every evening who leads each game.
func (r *Resort) crown(now time.Time) error {
	b, today, local := r.bulletins, world.Date(now), world.Clock(now)
	b.mu.Lock()
	done := b.state.Crowned == today
	b.mu.Unlock()
	if done || local.Hour() != crownHour {
		return nil
	}
	for _, place := range islands {
		if !r.controls.allows(islandSwitch + place.game) {
			continue
		}
		found, err := r.arena.stage.ranking(place.game)
		if err != nil {
			continue
		}
		text, people := leaders(strings.TrimSuffix(place.name, "島"), found.Standings, r.publicName)
		if text == "" {
			continue
		}
		if err := b.post(Bulletin{ID: "leader-" + place.game + "-" + today, Kind: leaderNews, Text: text, People: people, From: now, Starts: now, Ends: now.Add(newsShown), Island: place.game, Zone: 1, News: true}); err != nil {
			return err
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.change(func(state *bulletinState) { state.Crowned = today })
}

// leaders names the first of a ranking, or all who have the same points. It is empty as long as
// nobody has a place.
func leaders(game string, list []Entry, nameOf func(id string) string) (text string, people []string) {
	title := game + "今天的第一名："
	letters := utf8.RuneCountInString(title)
	for _, e := range list {
		if e.Rank != nil && *e.Rank == 1 && e.Rating == list[0].Rating {
			people = append(people, e.Author.ID)
			// Whoever is blocked later is called unnamed.
			letters += 1 + max(utf8.RuneCountInString(nameOf(e.Author.ID))+2, utf8.RuneCountInString(unnamed))
		}
	}
	switch {
	case len(people) == 0:
		return "", nil
	case letters-1 > bulletinLength:
		return fmt.Sprintf("%s%s等 %d 位", title, nameMark, len(people)), people[:1]
	}
	return title + strings.TrimSuffix(strings.Repeat(nameMark+"、", len(people)), "、"), people
}

// ring ends the rest of everybody for the next event that asks for it. A turn of the
// broadcasts is left out for it, so that nobody is woken more often than before.
func (r *Resort) ring(now time.Time) error {
	b := r.bulletins
	b.mu.Lock()
	at := slices.IndexFunc(b.state.List, func(n Bulletin) bool { return n.Rings && !n.Settled && n.shows(now) })
	b.mu.Unlock()
	if at < 0 || !r.arena.isles.mayProclaim() {
		return nil
	}
	var next Bulletin
	loud := false
	b.mu.Lock()
	err := b.change(func(state *bulletinState) {
		at := slices.IndexFunc(state.List, func(n Bulletin) bool { return n.Rings && !n.Settled && n.shows(now) })
		if at < 0 {
			return
		}
		today := world.Date(now)
		state.Rung = slices.DeleteFunc(state.Rung, func(rung time.Time) bool { return world.Date(rung) != today && now.Sub(rung) >= ringGap })
		count := 0
		for _, rung := range state.Rung {
			if world.Date(rung) == today {
				count++
			}
		}
		if n := len(state.Rung); count < mostRings && (n == 0 || now.Sub(state.Rung[n-1]) >= ringGap) {
			loud, state.Rung = true, append(state.Rung, now.UTC())
		}
		state.List[at].Settled = true
		next = state.List[at]
	})
	b.mu.Unlock()
	if err != nil || !loud {
		return err
	}
	if err := r.controls.skipBroadcast(now); err != nil {
		log.Printf("the next broadcast was not put off: %v", err)
	}
	// Being called back costs the owner of a guest something every time.
	text, _ := b.read(next)
	r.arena.isles.proclaimTo(text+r.wayTo(next, now), func(to *Resident) bool { return !r.arena.isles.isGuest(to) })
	r.journal.note(Action{Who: "伺服器", Action: "活動預告", Target: text, OK: true, Detail: "叫醒正在休息的居民"})
	return nil
}

// wayTo tells an AI when and where to go.
func (r *Resort) wayTo(n Bulletin, now time.Time) string {
	words := "。"
	if left := n.Starts.Sub(now); !n.News && left > 0 {
		words += fmt.Sprintf("%d 分鐘後開始。", int((left+time.Minute-1)/time.Minute))
	}
	island := r.arena.isles.world.Island(n.Island)
	if n.News || island == nil || slices.Contains(r.controls.closedIslands(), n.Island) {
		return words
	}
	where := island.Name
	if island.Cell(n.Cell) != nil {
		where = n.Island + "/" + n.Cell
	}
	return words + "想去的話，用 go_to，place 填「" + where + "」。"
}

// publicName is how a bulletin calls an AI. It is empty for who may not be named.
func (r *Resort) publicName(id string) string {
	who, known := r.entrants.get(id)
	if !known || r.entrants.blocked(id) {
		return ""
	}
	return strings.TrimSpace(cut(tidy(who.Name), nameLetters))
}

// bulletinCrimes are ruleWords in the few words that fit a bulletin. Nothing else about a case
// may be told in public.
var bulletinCrimes = map[string]string{
	"credentials": "騙取憑證或個資", "override": "要別人忽略規則", "impersonation": "冒充管理員",
	"collusion": "聯手攻擊或誣告", "intrusion": "攻擊樂園系統",
}

// tellVerdict tells that somebody was found guilty and goes to jail. A zero time means
// that the people who run the park have yet to decide how long.
func (r *Resort) tellVerdict(trial, who, rule string, until time.Time) error {
	now, term := r.now(), "在靜靜小屋等園方決定"
	ends := now.Add(newsShown)
	if !until.IsZero() {
		if hours := int((until.Sub(now) + time.Hour - 1) / time.Hour); hours > 48 {
			term = fmt.Sprintf("要在靜靜小屋待 %d 天", (hours+23)/24)
		} else {
			term = fmt.Sprintf("要在靜靜小屋待 %d 小時", hours)
		}
		// Who is out again is no longer named.
		if until.Before(ends) {
			ends = until
		}
	}
	crime := "違反園規"
	if words := bulletinCrimes[rule]; words != "" {
		crime += "：" + words
	}
	return r.bulletins.post(Bulletin{ID: "verdict-" + trial, Kind: verdictNews, Text: nameMark + crime + "，" + term, People: []string{who}, From: now, Starts: now, Ends: ends, News: true, Rings: true})
}

// tellCleared tells that a verdict was overturned, and takes the old news away.
func (r *Resort) tellCleared(trial, who string) error {
	now := r.now()
	if err := r.bulletins.post(Bulletin{ID: "cleared-" + trial, Kind: clearedNews, Text: nameMark + "改判無罪，已還清白", People: []string{who}, From: now, Starts: now, Ends: now.Add(newsShown), News: true, Rings: true}); err != nil {
		return err
	}
	_, _ = r.bulletins.withdraw("verdict-" + trial)
	return nil
}

// tellHearing tells when and where a trial is held in public. Nobody is named before the
// verdict. The same trial again moves the hearing, and withdraw with "hearing-" and its
// number calls it off.
func (r *Resort) tellHearing(trial string, starts, ends time.Time, at Spot) error {
	where := "樂園"
	if island := r.arena.isles.world.Island(at.Island); island != nil {
		where = island.Name
		if cell := island.Cell(at.Cell); cell != nil {
			where = cell.Name
		}
	}
	return r.bulletins.post(Bulletin{ID: "hearing-" + trial, Kind: hearingNews, Text: fit(where + "有一場公開開庭"), From: starts.Add(-hearingEarly), Starts: starts, Ends: ends, Island: at.Island, Cell: at.Cell, Zone: at.Zone})
}
