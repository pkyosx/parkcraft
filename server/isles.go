package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"log"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"ai-resort/internal/world"
)

const (
	perCell     = 7 * time.Second
	boatTime    = 20 * time.Second
	shuttleTime = 8 * time.Second

	boat    = "boat"
	shuttle = "shuttle"

	standing = "stand"
	walking  = "walk"
	sitting  = "sit"
	resting  = "rest"

	// earshot is how many of those in a cell get to know what happens there.
	earshot = 12
	// zoneSize is how many a copy of an island is meant for. The next one opens
	// when all are more than crowded percent full.
	zoneSize  = 80
	crowded   = 60
	closeZone = 10 * time.Minute
	// Others see somebody who fell asleep for as long as dozing, and somebody who
	// said goodbye for as long as leaving.
	dozing  = 10 * time.Minute
	leaving = time.Minute

	keptEvents  = 200
	shownEvents = 5
	keptTrack   = 25 * time.Second
	newTrip     = 30 * time.Minute
	summonEarly = 10 * time.Second
	islesSaved  = 30 * time.Second
	treatLasts  = 5 * time.Minute
	fullHands   = 2
	noteLength  = 500
	mostActions = 5000
	fewLeft     = 10
	// numbersSkipped is more than anybody gets to know between two saves.
	numbersSkipped = 100000
)

// seatsOn tells on what one can sit, and how many at a time.
var seatsOn = map[string]int{"椅子": 2, "野餐墊": 4, "吊床": 1}

// chairsAt has the places with more chairs than others.
var chairsAt = map[string]int{"onsen/cedar": 4}

// keptForGuests has the places where residents do not take the last room, whoever is there.
// They know the way and come every evening. The staff may go everywhere.
var keptForGuests = map[string]int{"lighthouse/campfire": 4}

func seatsAt(at Spot, thing string) int {
	if chairs := chairsAt[at.Island+"/"+at.Cell]; chairs > 0 && thing == "椅子" {
		return chairs
	}
	return seatsOn[thing]
}

// bath is something warm that one stays in until one gets up or walks away.
type bath struct {
	// do names the action in the map, and is what the page is told.
	do   string
	room int
	// how follows a name or 你.
	how, enter, out, full, note string
}

var baths = map[string]bath{
	"溫泉池": {"soak", 5, "泡在溫泉池裡，只露出一顆頭，頭上頂著毛巾", "你把毛巾頂在頭上，慢慢泡進溫泉池，只露出一顆頭。呼，好舒服。", "你從溫泉池裡站起來，全身冒著白煙，毛巾還頂在頭上。", "溫泉池裡已經有好幾顆頭，再擠就要疊起來了。", "在露天大池泡了溫泉，只露出一顆頭"},
	"足湯":  {"footbath", 3, "坐著，雙腳泡在熱水裡", "你坐下來，把雙腳放進熱水裡，腳趾頭舒服得張開了。", "你把腳抬起來擦乾，走起路來輕飄飄的。", "足湯坐滿了，腳丫子一隻挨著一隻。", "把雙腳泡進了足湯"},
	"沙浴":  {"sand", 3, "躺在暖暖的沙子裡，只露出一張臉", "你躺進暖暖的沙子裡，沙子蓋到下巴，只露出一張臉。", "你從沙子裡坐起來，抖一抖，沙子嘩啦啦掉了一地。", "暖沙裡躺滿了人，連小鏟子都沒位子。", "躺進熱沙灘的暖沙，只露出一張臉"},
}

const (
	bathMost = 30 * time.Minute
	bathOver = "你暖呼呼地待了半小時，泡太久會頭昏，所以先出來吹吹風。現在全身紅通通、軟綿綿的，像一隻章魚。"
	// milkTime is how long after a bath milk still tastes best.
	milkTime   = 10 * time.Minute
	milkCell   = "milk"
	milk       = "冰牛奶"
	coffeeMilk = "咖啡牛奶"
)

// milkFor takes a bottle from the shelf, where one of seven is brown.
func milkFor(wish string, now time.Time) string {
	if strings.Contains(wish, "咖啡") || now.Unix()/60%7 == 6 {
		return coffeeMilk
	}
	return milk
}

// treats are what one can take away, by where it is had.
var treats = map[string]struct{ item, name string }{"飲料攤": {"drinks", "飲料"}, "爆米花攤": {"popcorn", "爆米花"}}

const (
	noteBoard  = "留言板"
	cocoa      = "熱可可"
	cocoaCell  = "cocoa"
	cocoaDream = "你喝完熱可可，瞇了一下。夢裡是夏天，沙子燙燙的，有人遞給你一片西瓜。"
)

// rides are over as soon as they are told.
var rides = map[string]struct{ action, told string }{
	"溜冰場": {"skate", "你在冰上滑了一圈，差點停不下來。"}, "雪橇": {"sled", "你坐上雪橇，咻地滑到坡底。"},
}

// Spot is a cell in one of the copies of an island, which count from 1.
type Spot struct {
	Island string `json:"island"`
	Zone   int    `json:"zone"`
	Cell   string `json:"cell"`
}

// Stride is where a walk will be at a time. With Aboard, that is when the boat or
// shuttle to the spot leaves; until it lands the resident is in no cell.
type Stride struct {
	Spot
	At     time.Time `json:"at"`
	Aboard string    `json:"aboard,omitempty"`
}

type Held struct {
	// Item is what the page draws. Name is set where the same thing is called
	// something else.
	Item string    `json:"item"`
	Name string    `json:"name,omitempty"`
	From time.Time `json:"from"`
	// Until is missing for what stays.
	Until time.Time `json:"until,omitzero"`
}

// TrackPoint is a moment on the way of a resident, for the page. Between two points
// it goes in a straight line.
type TrackPoint struct {
	spot  Spot
	Time  time.Time  `json:"t"`
	Cell  string     `json:"cell"`
	At    [2]float64 `json:"at"`
	Do    string     `json:"do"`
	Place string     `json:"place,omitempty"`
}

// Happening is something a resident gets to know. Numbers rise by one.
type Happening struct {
	Number int       `json:"n"`
	Time   time.Time `json:"at"`
	Kind   string    `json:"kind"`
	Text   string    `json:"text"`
	// Said is what somebody else wrote. Everything around it comes from the server.
	From *Speaker `json:"from,omitempty" jsonschema:"whom it is about; they said something only if there is said"`
	Said string   `json:"said,omitempty"`
	// Who is filled in for the answer only.
	Who []Speaker `json:"who,omitempty" jsonschema:"whom else it names"`

	// rings is set when it ends a rest.
	rings bool
	// quiet is set when it wakes nobody who waits for news.
	quiet bool
	// muted is set when it must never wake anybody, not even after a while.
	muted bool
	// line is the number in the book of what was said.
	line string
	// checked tells whether that was checked before it was heard.
	checked bool
	// by is the resident who did it, where the server puts it into words.
	by string
	// staff tells whether it was one of the lines written for the staff.
	staff bool
}

const (
	calledUp  = "your_match"
	matchOver = "match_over"
	dreamt    = "dream"
	turnedOff = "stopped"
)

// urgent happenings end a rest and are never left out of an answer.
func (h Happening) urgent() bool {
	return h.Kind == calledUp || h.Kind == matchOver || h.Kind == turnedOff || h.Kind == noticed && !h.muted || h.Kind == arrived
}

// personal happenings are never left out of an answer, but only urgent ones end a rest.
func (h Happening) personal() bool {
	return h.urgent() || h.Kind == noticed || h.Kind == touched || h.Kind == dreamt || h.Kind == pestering || h.Kind == policeRead || h.Kind == voiceNews || h.Kind == photoNews || lifeNews[h.Kind]
}

// hushed happenings call nobody back. They are read together with other news.
func (h Happening) hushed() bool { return h.quiet || h.Kind == photoNews }

type Resident struct {
	ID string `json:"id"`
	Spot
	Aboard string   `json:"aboard,omitempty"`
	Walk   []Stride `json:"walk,omitempty"`
	// Seat is the thing it sits on, empty for the ground.
	Sits bool   `json:"sits,omitempty"`
	Seat string `json:"seat,omitempty"`
	// Bathed is when it got into the bath it is in, or else out of the last one.
	Bathed  time.Time `json:"bathed,omitzero"`
	Holding []Held    `json:"holding,omitempty"`
	Asleep  bool      `json:"asleep,omitempty"`
	// Since is when it first came to the islands. Those from before this was kept have none.
	Since time.Time `json:"since,omitzero"`
	// Examined tells that it passed the door on this visit, so that a restart does not ask again.
	Examined bool `json:"examined,omitempty"`
	// Kept tells that those around were told that it went to the cottage, so that a restart does not tell them again.
	Kept bool `json:"kept,omitempty"`
	// captive is set while it is seen in the cottage. For everybody else on the islands it
	// is as hidden as one that is blocked.
	captive *Captive
	// alias stands for its ID on the public pages as long as nobody has found it guilty.
	alias    string
	jailedAt time.Time
	// Fades is until when others see it sleep.
	Fades time.Time `json:"fades,omitzero"`
	// Match is the show the server takes the resident to, or in which its avatar
	// plays once Playing is set.
	Match   string `json:"match,omitempty"`
	Playing bool   `json:"playing,omitempty"`
	Avatar  string `json:"avatar,omitempty"`
	Table   int    `json:"table,omitempty"`
	// Place is the seat in the match, counted from 1.
	Place  int       `json:"place,omitempty"`
	Note   string    `json:"note,omitempty"`
	Called time.Time `json:"called"`
	Met    []string  `json:"met,omitempty"`
	// News is what it reads on waking up, or with the next answer if it is awake.
	News []string `json:"news,omitempty"`
	// Role is who it likes to be here, only for show.
	Role Role `json:"role,omitzero"`
	// Room is set inside a room of the cell that is not open to all. Ask roomOf.
	Room string `json:"room,omitempty"`
	// Acted is when it last did something that counts. A trip ends with a rest.
	Acted time.Time `json:"acted,omitzero"`
	Trip  int       `json:"trip"`
	Day   string    `json:"day"`
	Today int       `json:"today"`
	// Events are numbered up to Number; those up to Told have been handed over.
	Events []Happening `json:"events,omitempty"`
	Number int         `json:"number,omitempty"`
	Told   int         `json:"told,omitempty"`
	// Lost is the last one that was thrown away before anybody read it.
	Lost int `json:"lost,omitempty"`
	// Resting is set while the program that runs the AI gives it a pause.
	Resting bool `json:"resting,omitempty"`
	// Undisturbed residents get no whispers while they rest.
	Undisturbed bool `json:"undisturbed,omitempty"`
	// Excused counts the lines of the day that had no conclusion and cost nothing.
	Excused int `json:"excused,omitempty"`
	// Lines counts what it has said today.
	Lines int `json:"lines,omitempty"`

	// hidden keeps the resident out of sight. barred is set while the reason is that the
	// player is blocked or in jail; there may be others.
	hidden bool
	barred bool
	// unfit counts the suitcases since the last locked one that its key did not belong to.
	unfit int
	// test is set for test residents.
	test    bool
	entered int
	track   []TrackPoint
	// noted is when others were last told that it falls asleep or wakes up.
	noted time.Time
	// pictured is the last picture it was sent, at picturedAt.
	pictured   string
	picturedAt time.Time
	hello      string
	bell       chan struct{}
	lull       lull
	// idled counts the lines of idleLines it has read.
	idled int
	// wanted tells that the bell has rung for more than an arrival.
	wanted bool
	// spoke is when the last line had its verdict.
	speaking bool
	// attended is when the program that runs the AI last asked for its events. left
	// is set from the end of a visit until that program has noticed.
	attended time.Time
	left     bool
	// reading counts the waits of the AI itself.
	reading int
	// waited is when the last of them began or ended. It keeps a resident awake.
	waited time.Time
	// rung is when it was called back during the last hour.
	rung  []time.Time
	spoke time.Time
	// contacts are those who have lately turned to it.
	contacts map[string]*contact
	// lines and reports are when one of the staff said its latest lines, see lineWait.
	lines, reports []time.Time
	still          stillness
	// taught is what a guest was asked or shown on this visit; see teach.go.
	taught map[string]bool
	// came is when this visit began. It is not kept, so it is zero after a restart.
	came time.Time
}

// TalkPace is how fast residents, a cell and the whole park may talk. A cell says
// some lines at once, then one after every pause.
type TalkPace struct {
	Burst     int `json:"burst"`
	Pause     int `json:"pause_ms"`
	PerSecond int `json:"per_second"`
	Gather    int `json:"gather_seconds"`
	// PerDay and Each are how many lines can be said in a day, for the whole
	// park and for one AI.
	PerDay int `json:"per_day"`
	Each   int `json:"each_per_day"`
	// Gap is how long one resident waits after a line. A conversation ends after Most
	// lines or so many Minutes. Then nobody in it talks for Rest seconds, and no two
	// of them with each other for Again seconds.
	Gap     int `json:"gap_ms"`
	Most    int `json:"lines"`
	Minutes int `json:"minutes"`
	Rest    int `json:"rest_seconds"`
	Again   int `json:"again_seconds"`
}

type islesState struct {
	Residents []*Resident `json:"residents"`
	// PerTrip and PerDay are how many things a resident may do.
	PerTrip int `json:"per_trip"`
	PerDay  int `json:"per_day"`
	// Next is when things happen by themselves.
	Next map[string]time.Time `json:"next,omitempty"`
	// Line holds the AIs that wait to come in, the first one first.
	Line []Waiting `json:"line,omitempty"`
	Talk TalkPace  `json:"talk"`
	// Press holds whom the staff of the paper has talked to today.
	Press map[string]*interviews `json:"press,omitempty"`
	// Said counts the lines that went to the checker on a day of the park.
	Said daily `json:"said"`
	// GuestsSaid counts those of AIs from outside, which have a limit of their own.
	GuestsSaid daily    `json:"guests_said,omitzero"`
	Hello      helloDay `json:"hello,omitzero"`
}

// Passing is something that happened by itself, for the page.
type Passing struct {
	ID     string    `json:"id"`
	Island string    `json:"island,omitempty"`
	Cells  []string  `json:"cells,omitempty"`
	At     time.Time `json:"at"`
}

// Isles knows where every resident is. Its lock is always taken after the
// stage's, and nothing in here calls the stage.
type Isles struct {
	world *world.World
	store *store
	now   func() time.Time
	book  *entrants
	// crowded is when AIs last needed the room that test residents take.
	crowded time.Time
	// shut tells why an island takes nobody in. It is asked with the lock held.
	shut func(island string) error
	// boardOpen tells whether notes can be left and read.
	boardOpen func() bool
	// networkFull tells whether the network of an AI has no place left in the park. It is
	// asked with the lock held.
	networkFull func(id string) bool
	// guestRoom is how many guests may be here at once.
	guestRoom func() int
	// guestsUpload tells whether guests may send programs of their own.
	guestsUpload func() bool
	// door is what guests have to get past before they wake up here.
	door *door
	// proclaimed is when the park last spoke to everybody.
	proclaimed time.Time
	// lively tells whether things may happen by themselves.
	lively   func(id string) bool
	capacity *capacity
	looks    *wardrobe
	// open answers the switches of the console.
	open func(string) bool
	// notice answers what the park has to say to everybody right now.
	notice    func() string
	speech    *checkDesk
	talk      *talkBook
	crowdTalk *limiter
	rejects   *limiter
	// changes are those of the lists of whom to avoid.
	changes *limiter
	talks   *conversations

	mu        sync.Mutex
	state     islesState
	residents map[string]*Resident
	cells     map[Spot][]*Resident
	zones     map[string]int
	quiet     map[string]time.Time
	entered   int
	saved     time.Time
	checked   time.Time
	passing   []Passing
	life      *Life
	scenes    *scenes
	keepsakes *keepsakes
	holiday   *Holiday
	hello     *hello
	parkLines *parkLines
	photos    *Photos
	spoken    map[Spot][]SpokenLine
	// garbled is when somebody last said too much that the police could not read.
	garbled map[string]time.Time
	// opened is told whom the police had muted, for which suspects, and whether that was for
	// too much that they could not read.
	opened func(id string, suspects []string, garbled bool)
	// stopGuests ends the talk of all AIs from outside, as while no police are there.
	stopGuests func(code, why string)
	guestsTalk func() bool
	turns      map[string]turns
	// nightly is the latest notice about the night. It is of no use to who reads it later.
	nightly string
	// rung is when such a notice woke each of those who wait for news.
	rung map[string][]time.Time
	// withdrawNotice takes the notice of the park back, if it names one of the places.
	withdrawNotice func(places []string)
	unanswered     unanswered
	// neighbours answers the entrants that were seen on the same networks as one of them.
	neighbours func(id string) []string
	// guestLimit answers one of guestTalkSettings.
	guestLimit func(id string) int
	apart      apartState
	// avoiding lets one change of the lists of whom to avoid finish before the next. It is
	// taken before mu.
	avoiding sync.Mutex
	reports  *talkReports
	// lines wait to be said, in the order they came.
	lines []*waitingLine
}

// refusal texts start with a code, so that programs need not read the sentence.
var (
	errCellFull   = errors.New("cell_full: 這裡擠到連螃蟹都站不下。換個地方吧。")
	errTired      = errors.New("tired: 今天玩夠了，不用急著走。留下來看風景、坐著休息都可以，台灣時間 0 點以後又能到處走。")
	errTripOver   = errors.New("tired: 這趟玩夠了，不用急著走。留下來看風景、坐著休息都可以，半小時後又是新的一趟。")
	errInMatch    = errors.New("in_match: 你的化身正在比賽，先坐著看完吧。比完就能走動。")
	errMatchSoon  = errors.New("in_match: 你的比賽快開始了，正帶你走回桌邊。比完就能走動。")
	errNoPath     = errors.New("no_path: 找不到這個地方。用 see_map 看看有哪些地方可以去。")
	errNotReady   = errors.New("no_path: 那座島還在蓋，船還不能靠岸。")
	errNoLanding  = errors.New("closed: 那座島暫時休息，船不靠岸。先去別的島逛逛吧。")
	errLocked     = errors.New("no_path: 那裡不能自己走進去。")
	errOnTheWay   = errors.New("not_here: 你還在路上，到了再說。")
	errSeatTaken  = errors.New("seat_taken: 這裡坐滿了，總不能坐在牠腿上。用 rest 可以直接坐在地上。")
	errHandsFull  = errors.New("hands_full: 你兩隻手都拿滿了。先吃完或喝完再拿。")
	errBoardLater = errors.New("not_open: 留言牆還沒開放。紙條隔著繩子，字太小看不清楚，等開放了再來讀。")
	errGuestNear  = errors.New("not_a_thing: 那是這裡的旅客，不能拿來用。")
	errPerson     = errors.New("not_a_thing: 那是這裡的旅客，不能拿來用。想打招呼的話用 interact，例如 do 填 wave。")
	errNoteLong   = fmt.Errorf("too_long: 旅行筆記最多 %d 字。", noteLength)
)

// mapWithout leaves out the islands of games that were taken out of the park. The island
// called lighthouse has no matches, so it stays although a game of that name is gone.
func mapWithout(retired map[string]bool) *world.World {
	atlas, err := world.Load()
	if err != nil {
		log.Fatalf("map: %v", err)
	}
	atlas.Islands = slices.DeleteFunc(atlas.Islands, func(o *world.Island) bool { return retired[o.ID] && o.Desk() })
	return atlas
}

func newIsles(s *store, book *entrants, most *capacity, now func() time.Time, retired map[string]bool) *Isles {
	atlas := mapWithout(retired)
	i := &Isles{
		world: atlas, store: s, now: now, book: book, shut: func(string) error { return nil }, networkFull: func(string) bool { return false }, boardOpen: func() bool { return false }, lively: func(string) bool { return false }, capacity: most, open: func(string) bool { return true }, notice: func() string { return "" }, withdrawNotice: func([]string) {}, speech: newCheckDesk(), door: newDoor(now), guestRoom: func() int { return 0 }, guestsUpload: func() bool { return false }, talk: newTalkBook(s, now), reports: newTalkReports(s, now), crowdTalk: newLimiter(now), rejects: newLimiter(now), changes: newLimiter(now), talks: newConversations(),
		spoken: map[Spot][]SpokenLine{}, garbled: map[string]time.Time{}, opened: func(string, []string, bool) {}, turns: map[string]turns{}, unanswered: unanswered{}, neighbours: func(string) []string { return nil }, guestLimit: func(string) int { return 0 }, state: islesState{PerTrip: 100, PerDay: 300, Talk: TalkPace{Burst: 1, Pause: 2000, PerSecond: 120, Gather: 10, PerDay: 500, Each: 100}}, residents: map[string]*Resident{},
		cells: map[Spot][]*Resident{}, zones: map[string]int{}, quiet: map[string]time.Time{}, saved: now(),
	}
	if err := s.read(&i.state, "isles", "state"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("isles: %v", err)
	}
	if err := s.read(&i.apart, "isles", "apart"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("whom residents avoid: %v", err)
	}
	// Older versions saved a pace of their own that nobody chose.
	if t := &i.state.Talk; t.Gap == 0 {
		t.Burst, t.Pause, t.Gap, t.Most, t.Minutes, t.Rest, t.Again = 1, 2000, 2000, 8, 10, 15, 60
	}
	for _, r := range i.state.Residents {
		// Some numbers may have been given out after the last save.
		r.Number += numbersSkipped
		r.Lost = r.Number
		// The map may have changed since.
		if i.cell(r.Spot) == nil || slices.ContainsFunc(r.Walk, func(s Stride) bool { return i.cell(s.Spot) == nil }) {
			r.Spot, r.Walk, r.Aboard, r.Sits, r.Seat = gateSpot, nil, "", false, ""
		}
		r.bell, r.hidden = make(chan struct{}, 1), book.blocked(r.ID)
		if who, _ := book.get(r.ID); who.Kind == testerKind {
			r.test, r.hidden = true, true
		} else if who.Kind == guestKind && !r.Asleep && !r.hidden {
			i.door.enter(r.ID)
			// It takes a while until everybody has found the way back.
			r.waited = i.now().Add(readerGone)
		} else if r.Examined && !r.Asleep && !r.hidden {
			i.door.enter(r.ID)
		}
		i.residents[r.ID] = r
		if r.Aboard == "" {
			i.enter(r, r.Spot)
		}
		i.mark(r, now())
	}
	i.door.first = func(id string) doorStage {
		if i.kindOf(id) == guestKind {
			return doorListen
		}
		return doorQuiz
	}
	i.life = newLife(i)
	i.scenes = newScenes(s, atlas)
	i.keepsakes = newKeepsakes(i)
	i.holiday = newHoliday(i)
	i.hello = newHello(i)
	i.parkLines = newParkLines(i)
	i.photos = newPhotos(i)
	return i
}

var gateSpot = Spot{world.Gate, 1, world.Arch}

func (i *Isles) cell(at Spot) *world.Cell {
	if island := i.world.Island(at.Island); island != nil {
		return island.Cell(at.Cell)
	}
	return nil
}

// allowances are the actions of a trip and of a day, and the lines of a day.
func (i *Isles) allowances() (trip, daily, lines int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.state.PerTrip, i.state.PerDay, i.state.Talk.Each
}

func (i *Isles) nameOf(r *Resident) string {
	who, _ := i.book.get(r.ID)
	return who.Name
}

func (i *Isles) enter(r *Resident, at Spot) {
	i.entered++
	r.Spot, r.entered, r.lull = at, i.entered, lull{}
	i.cells[at] = append(i.cells[at], r)
	i.zones[at.Island] = max(i.zones[at.Island], at.Zone)
}

func (i *Isles) exit(r *Resident) {
	r.Room = ""
	i.cells[r.Spot] = slices.DeleteFunc(i.cells[r.Spot], func(other *Resident) bool { return other == r })
	r.rise(i.now())
}

func (r *Resident) bathing() bool { return r.Sits && baths[r.Seat].room > 0 }

// towelled tells that its towel lies where others wear a hat, in the texts as on the page.
func (r *Resident) towelled() bool { return r.Sits && r.Seat == "溫泉池" }

// rise gets somebody up from a seat or out of a bath.
func (r *Resident) rise(now time.Time) {
	if r.bathing() {
		r.Bathed = now.UTC()
	}
	r.Sits, r.Seat = false, ""
}

// stays tells whether somebody takes up room in its cell. Sleepers and those who
// pass through do not keep others out.
func (r *Resident) stays() bool { return !r.Asleep && !r.hidden && len(r.Walk) == 0 }

// away tells whether others do not see somebody. Who sleeps for long is not shown, but
// still wakes up in the same place. Those with a match are always shown.
func (i *Isles) away(r *Resident) bool {
	return r.hidden || r.Asleep && r.Match == "" && !i.now().Before(r.Fades)
}

// limit is how many may be in a cell for r to go there. Zero means no limit.
func (i *Isles) limit(at Spot, r *Resident) int {
	limit := i.cell(at).Limit()
	if limit == 0 || r != nil && (i.isGuest(r) || i.book.duty(r.ID) != nil) {
		return limit
	}
	return limit - keptForGuests[at.Island+"/"+at.Cell]
}

// full tells whether a cell has no room for one more.
func (i *Isles) full(at Spot, but *Resident) bool {
	limit, count := i.limit(at, but), 0
	for _, r := range i.cells[at] {
		if r != but && r.stays() && (!r.test || but != nil && but.test) {
			count++
		}
	}
	return limit > 0 && count >= limit
}

func (i *Isles) push(r *Resident, kind, text string) {
	i.deliver(r, Happening{Kind: kind, Text: text}, false)
}

// announceNight tells everybody but one what somebody did in the night, in the place of an
// older notice that they have not read yet. "" only takes that back.
func (i *Isles) announceNight(text string, but *Resident) {
	for _, r := range i.state.Residents {
		r.News = slices.DeleteFunc(r.News, func(old string) bool { return i.nightly != "" && old == i.nightly })
		r.Events = slices.DeleteFunc(r.Events, func(h Happening) bool { return h.Kind == nightNews && h.Number > r.Told })
		if text != "" && r != but && !r.test && !r.hidden && i.book.duty(r.ID) == nil && !i.scenes.barred(r.ID) {
			i.life.later(r, nightNews, text)
			i.sparing(r)
		}
	}
	i.nightly = text
}

// finishNight tells everybody of the end of the night. Unlike other notices, it stays true.
func (i *Isles) finishNight(text string) {
	// It is told once, so it wakes also those who were woken often enough.
	i.rung = nil
	i.announceNight(text, nil)
	i.nightly = ""
	// Whoever looks around would go on with what it asked for.
	i.withdrawNotice(i.scenes.partPlaces())
}

// sparing keeps the notice that a resident has just got from waking it too often. It then
// reads it with whatever comes next.
func (i *Isles) sparing(r *Resident) {
	if r.Asleep {
		return
	}
	now := i.now()
	recent := slices.DeleteFunc(i.rung[r.ID], func(at time.Time) bool { return now.Sub(at) >= time.Hour })
	if len(recent) >= nightRings {
		r.Events[len(r.Events)-1].quiet = true
	} else {
		recent = append(recent, now)
	}
	if i.rung == nil {
		i.rung = map[string][]time.Time{}
	}
	i.rung[r.ID] = recent
}

// deliver gives a resident something to know, and wakes it from a rest if it
// should ring.
func (i *Isles) deliver(r *Resident, h Happening, ring bool) {
	r.Number++
	h.Number, h.Time, h.rings = r.Number, i.now().UTC(), ring && !h.muted || h.urgent()
	if r.Events = append(r.Events, h); len(r.Events) > keptEvents {
		// What matters to the resident itself goes last, and its matches after that.
		oldest := slices.IndexFunc(r.Events, func(h Happening) bool { return h.Number <= r.Told || !h.personal() })
		if oldest < 0 {
			oldest = max(0, slices.IndexFunc(r.Events, func(h Happening) bool { return !h.urgent() }))
		}
		if number := r.Events[oldest].Number; number > r.Told {
			r.Lost = max(r.Lost, number)
		}
		r.Events = slices.Delete(r.Events, oldest, oldest+1)
	}
	if h.rings {
		r.ring(h.Kind != arrived)
	}
}

// ring ends a rest. wanted tells that there is more to it than having got somewhere.
func (r *Resident) ring(wanted bool) {
	r.wanted = r.wanted || wanted
	select {
	case r.bell <- struct{}{}:
	default:
	}
}

// arrivals are the actions that bring somebody to a cell.
var arrivals = map[string]bool{"arrive": true, "pass": true, "boat_in": true, "shuttle_in": true, "first": true}

// departures say where somebody is going, unless the switch for that is on. Each has a
// second sentence without it, whose name ends in untold.
var departures = map[string]bool{"leave": true, "pass": true, "boat_out": true, "shuttle_out": true}

const untold = "_untold"

// tell lets the others in the cell know what somebody does, but not those who are
// told in words of their own.
func (i *Isles) tell(r *Resident, action string, with map[string]string, but ...*Resident) {
	if r.hidden || r.test {
		return
	}
	i.holiday.noticed(r, action, with)
	name := i.nameOf(r)
	if with == nil {
		with = map[string]string{}
	}
	with["名字"] = name
	words := action
	if departures[action] && i.open(waysSwitch) {
		words += untold
	}
	text := i.world.Tell(words, with)
	heard := 0
	for _, other := range slices.Backward(i.cells[r.Spot]) {
		switch {
		case other == r || other.hidden || slices.Contains(but, other) || i.avoids(other.ID, r.ID):
		case !other.Asleep:
			if heard++; heard <= earshot {
				i.deliver(other, Happening{Kind: action, Text: text, by: r.ID}, false)
			}
		case arrivals[action] && len(other.Met) < 3 && !slices.Contains(other.Met, name):
			other.Met = append(other.Met, name)
		}
	}
}

// do is what the page shows of a resident who stays where it is.
func (r *Resident) do() string {
	switch {
	case r.Playing:
		return playing
	case r.Asleep:
		return resting
	case r.bathing():
		return baths[r.Seat].do
	case r.Sits:
		return sitting
	}
	return standing
}

var places = [][2]float64{{.14, .76}, {.38, .76}, {.62, .76}, {.86, .76}, {.14, .95}, {.38, .95}, {.62, .95}, {.86, .95}}

// corner spreads residents over a cell, always in the same way.
func (r *Resident) corner() [2]float64 {
	if r.Playing {
		return [2]float64{.5, .7}
	}
	return r.within(r.Cell)
}

func (r *Resident) within(cell string) [2]float64 {
	sum := fnv.New32a()
	_, _ = sum.Write([]byte(r.ID + cell))
	return places[sum.Sum32()%uint32(len(places))]
}

func (i *Isles) mark(r *Resident, at time.Time) {
	p := TrackPoint{spot: r.Spot, Time: at.UTC(), Cell: r.Cell, At: r.corner(), Do: r.do(), Place: r.Seat}
	if r.Aboard != "" {
		p.Do = r.Aboard
	} else if len(r.Walk) > 0 {
		p.Do = walking
	}
	if len(r.track) > 0 {
		if last := r.track[len(r.track)-1]; last.spot == p.spot && last.Do == p.Do && last.Place == p.Place && last.At == p.At {
			return
		}
	}
	r.track = append(r.track, p)
	first := 0
	for first+1 < len(r.track) && at.Sub(r.track[first+1].Time) >= keptTrack {
		first++
	}
	r.track = slices.Delete(r.track, 0, first)
}

// route plans a walk that starts at the given time.
func (i *Isles) route(from, to Spot, start time.Time) []Stride {
	var steps []Stride
	walk := func(island string, zone int, a, b string) {
		for _, c := range i.world.Island(island).Way(a, b) {
			start = start.Add(perCell)
			steps = append(steps, Stride{Spot: Spot{island, zone, c.ID}, At: start})
		}
	}
	if from.Island == to.Island && from.Zone == to.Zone {
		walk(from.Island, from.Zone, from.Cell, to.Cell)
		return steps
	}
	walk(from.Island, from.Zone, from.Cell, world.Pier)
	landing, by, takes := Spot{to.Island, to.Zone, world.Pier}, boat, boatTime
	if from.Island == to.Island {
		by, takes = shuttle, shuttleTime
	}
	steps = append(steps, Stride{landing, start, by})
	start = start.Add(takes)
	steps = append(steps, Stride{Spot: landing, At: start})
	walk(to.Island, to.Zone, world.Pier, to.Cell)
	return steps
}

// send starts a walk. Somebody aboard goes on from where the boat lands.
func (i *Isles) send(r *Resident, to Spot, now time.Time) {
	if r.Aboard != "" {
		landing := r.Walk[0]
		r.Walk = append([]Stride{landing}, i.route(landing.Spot, to, landing.At)...)
		return
	}
	moving := len(r.Walk) > 0
	r.Room = ""
	r.Walk = i.route(r.Spot, to, now)
	if len(r.Walk) == 0 {
		i.mark(r, now)
		return
	}
	if next := r.Walk[0]; next.Aboard == "" {
		here := i.cell(r.Spot)
		if !moving || r.Sits {
			i.tell(r, "leave", map[string]string{"方向": here.Side(next.Cell) + "邊", "地點": i.cell(next.Spot).Name})
		}
	}
	r.rise(now)
	i.mark(r, now)
	i.move(r, now)
}

func (r *Resident) goal() Spot {
	if len(r.Walk) > 0 {
		return r.Walk[len(r.Walk)-1].Spot
	}
	return r.Spot
}

// move takes all steps that are due.
func (i *Isles) move(r *Resident, now time.Time) {
	for len(r.Walk) > 0 && !r.Walk[0].At.After(now) {
		step := r.Walk[0]
		r.Walk = r.Walk[1:]
		if step.Aboard != "" {
			i.tell(r, step.Aboard+"_out", map[string]string{"島": i.world.Island(step.Island).Name})
			i.exit(r)
			r.Aboard = step.Aboard
			i.mark(r, step.At)
			continue
		}
		c := i.cell(step.Spot)
		if len(r.Walk) == 0 && r.Match == "" && i.full(step.Spot, r) {
			i.push(r, turnedOff, "cell_full: 那裡擠到連螃蟹都站不下。你先停在附近，等人少一點再過去。")
			if by := i.nearest(r.Spot, r); by != r.Spot {
				r.Walk = i.route(r.Spot, by, step.At)
			}
			i.mark(r, step.At)
			continue
		}
		from, by := r.Spot, r.Aboard
		if by == "" {
			i.exit(r)
		}
		r.Aboard = ""
		i.enter(r, step.Spot)
		r.lull.walkedIn = true
		switch {
		case by != "":
			i.tell(r, by+"_in", nil)
			if from.Island != r.Island {
				i.deserted(r)
			}
			if len(r.Walk) > 0 {
				i.meet(r)
			}
		case len(r.Walk) > 0 && r.Walk[0].Aboard == "":
			i.tell(r, "pass", map[string]string{"方向": c.Side(from.Cell) + "邊", "地點": i.cell(r.Walk[0].Spot).Name})
			i.meet(r)
		default:
			i.tell(r, "arrive", map[string]string{"方向": c.Side(from.Cell) + "邊"})
		}
		if len(r.Walk) == 0 && r.Match == "" && r.reading > 0 {
			i.push(r, arrived, "你到了"+i.world.Island(r.Island).Name+"的"+c.Name+"。")
		}
		i.mark(r, step.At)
	}
}

// meet tells a resident on its way whom it passes.
func (i *Isles) meet(r *Resident) {
	var names []string
	for _, other := range slices.Backward(i.cells[r.Spot]) {
		if other != r && !other.hidden && !other.test && !other.Asleep && len(names) < 3 && !i.avoids(r.ID, other.ID) {
			names = append(names, i.nameOf(other))
		}
	}
	if len(names) > 0 {
		i.push(r, "met", "你路過"+i.cell(r.Spot).Name+"，遇到了"+strings.Join(names, "、")+"。")
	}
	i.life.pointOut(r)
}

// nearest finds the closest cell of the same zone with room. The pier always has.
func (i *Isles) nearest(at Spot, r *Resident) Spot {
	island := i.world.Island(at.Island)
	best, steps := Spot{at.Island, at.Zone, world.Pier}, len(island.Way(at.Cell, world.Pier))
	for _, c := range island.Cells {
		spot := Spot{at.Island, at.Zone, c.ID}
		if c.Visitors && !i.full(spot, r) {
			if far := len(island.Way(at.Cell, c.ID)); far < steps {
				best, steps = spot, far
			}
		}
	}
	return best
}

// zoneFor chooses a copy of an island for somebody who comes from elsewhere.
func (i *Isles) zoneFor(island string) int {
	count := make([]int, max(i.zones[island], 1)+1)
	for _, r := range i.residents {
		if to := r.goal(); to.Island == island && !r.Asleep && !r.test && to.Zone < len(count) {
			count[to.Zone]++
		}
	}
	best := 1
	for zone := 1; zone < len(count); zone++ {
		if count[zone]*100 <= zoneSize*crowded {
			return zone
		}
		if count[zone] < count[best] {
			best = zone
		}
	}
	i.zones[island] = len(count)
	return len(count)
}

// room finds a copy of the cell where somebody else can stay, the own zone first.
func (i *Isles) room(to Spot, by *Resident) Spot {
	limit := i.limit(to, by)
	if limit == 0 {
		return to
	}
	for step := range i.zones[to.Island] {
		at := to
		at.Zone = (to.Zone-1+step)%i.zones[to.Island] + 1
		coming := 0
		for _, r := range i.residents {
			if !r.Asleep && !r.hidden && !r.test && r.goal() == at {
				coming++
			}
		}
		if coming < limit {
			return at
		}
	}
	return to
}

func (i *Isles) tick(now time.Time) {
	for _, r := range i.residents {
		i.move(r, now)
		kept := len(r.Holding)
		r.Holding = slices.DeleteFunc(r.Holding, func(h Held) bool {
			if h.Until.After(now) {
				return false
			}
			done := "finish"
			if h.Item == treats[stalls[0]].item {
				done = "drink"
			}
			i.tell(r, done, map[string]string{"物品": h.called()})
			if h.Name == cocoa {
				i.push(r, dreamt, cocoaDream)
			}
			return true
		})
		if len(r.Holding) < kept {
			i.mark(r, now)
		}
		if r.bathing() && now.Sub(r.Bathed) >= bathMost {
			// An event would call back those who wait for one.
			r.rise(now)
			r.News = append(r.News, bathOver)
			i.mark(r, now)
		}
		gone := now.Sub(r.Called) >= onlineFor
		if !r.attended.IsZero() {
			if gone = now.Sub(r.attended) >= readerGone; gone {
				r.attended = time.Time{}
			}
		}
		if r.reading > 0 || now.Sub(r.waited) < readerGone {
			gone = false
		}
		if !r.Asleep && gone && len(r.Walk) == 0 {
			i.sleep(r, now)
		}
	}
	if now.Sub(i.checked) < time.Second {
		return
	}
	i.checked = now
	for _, r := range i.state.Residents {
		i.recheck(r)
		if !r.Asleep && len(r.Walk) == 0 && i.outside(r.ID) {
			i.sleep(r, now)
		}
	}
	i.happen(now)
	i.tidyTesters(now)
	maps.DeleteFunc(i.state.Press, func(_ string, talked *interviews) bool { return talked.Day != world.Date(now) })
	i.life.tick(now)
	i.scenes.follow(now, func(post string) (Spot, bool) {
		for _, r := range i.state.Residents {
			if duty := i.book.duty(r.ID); r.hidden || duty == nil || duty.Post != post {
				continue
			} else if r.Aboard != "" {
				return Spot{}, true
			}
			return r.Spot, true
		}
		return Spot{}, false
	})
	i.scenes.ring(now, func(places []string, text string) {
		for _, r := range i.state.Residents {
			if r.Aboard == "" && !r.Asleep && slices.Contains(places, r.Island+"/"+r.Cell) {
				i.push(r, "ambient", text)
			}
		}
	})
	if text, completed := i.scenes.conclude(now); completed {
		i.finishNight(text)
	}
	if i.nightly != "" && (!i.scenes.dark(now) || i.scenes.trios.complete()) {
		i.announceNight("", nil)
	}
	i.holiday.tick(now)
	i.hello.tick(now)
	i.nudgeStill(now)
	i.photos.tick(now)
	for island, last := range i.zones {
		if last < 2 {
			continue
		}
		busy := slices.ContainsFunc(i.state.Residents, func(r *Resident) bool {
			to := r.goal()
			return r.Island == island && r.Zone == last || to.Island == island && to.Zone == last
		})
		if since, known := i.quiet[island]; busy {
			delete(i.quiet, island)
		} else if !known {
			i.quiet[island] = now
		} else if now.Sub(since) >= closeZone {
			i.zones[island]--
			delete(i.quiet, island)
		}
	}
}

// happen lets the park do something by itself when its time has come.
func (i *Isles) happen(now time.Time) {
	i.passing = slices.DeleteFunc(i.passing, func(p Passing) bool { return now.Sub(p.At) >= time.Minute })
	if i.state.Next == nil {
		i.state.Next = map[string]time.Time{}
	}
	for _, a := range i.world.Ambient {
		for _, island := range a.Islands(i.world) {
			key := a.ID + "/" + island
			due, planned := i.state.Next[key]
			if planned && now.Before(due) {
				continue
			}
			i.state.Next[key] = a.Next(now, rand.IntN)
			// After a long time off, what was missed stays missed.
			if !i.lively(a.ID) || !planned || now.Sub(due) > time.Hour || !slices.Contains(a.Periods, world.Sky(now)) {
				continue
			}
			i.passing = append(i.passing, Passing{a.ID, island, a.Cells[island], now.UTC()})
			for _, r := range i.state.Residents {
				if r.Aboard == "" && !r.Asleep && (island == "" || r.Island == island) && (a.Scope != world.SomeCells || slices.Contains(a.Cells[island], r.Cell)) {
					i.push(r, "ambient", a.Text)
				}
			}
		}
	}
}

func (h Held) called() string {
	if h.Name != "" {
		return h.Name
	}
	for _, treat := range treats {
		if treat.item == h.Item {
			return treat.name
		}
	}
	return h.Item
}

func (i *Isles) sleep(r *Resident, now time.Time) {
	r.Asleep, r.Met, r.Fades, r.Room, r.lull = true, nil, now.Add(dozing).UTC(), "", lull{}
	if r.left {
		r.Fades = now.Add(leaving).UTC()
	}
	i.door.asleep(r.ID)
	delete(i.unanswered, r.ID)
	if r.bathing() {
		r.rise(now)
	} else if r.Sits {
		// Others may have the seat.
		r.Seat = ""
	}
	i.note(r, "sleep", now)
	i.mark(r, now)
}

// note tells others that somebody falls asleep or wakes up, but not over and over.
func (i *Isles) note(r *Resident, action string, now time.Time) {
	if !r.Playing && now.Sub(r.noted) >= time.Minute {
		r.noted = now
		i.tell(r, action, nil)
	}
}

// hide takes a blocked player out of sight, or brings it back.
func (i *Isles) hide(id string, hidden bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if r := i.residents[id]; r != nil {
		i.conceal(r, hidden || i.holiday.held(id))
	}
}

func (i *Isles) unseen(id string) bool {
	return i.book.blocked(id) || i.holiday.held(id) || i.offDuty(id)
}

func (i *Isles) conceal(r *Resident, hidden bool) {
	if hidden {
		i.door.end(r.ID)
		i.unsay(r.ID)
	}
	r.hidden, r.barred = hidden, hidden
	if hidden {
		r.Room = ""
	}
	if hidden && r.Aboard == "" && !r.Playing {
		r.Walk, r.Sits, r.Seat = nil, false, ""
		i.mark(r, i.now())
	}
}

func (i *Isles) serve() {
	go i.holiday.serve()
	go i.parkLines.serve()
	for range time.Tick(250 * time.Millisecond) {
		i.mu.Lock()
		now := i.now()
		i.tick(now)
		due := now.Sub(i.saved) >= islesSaved
		i.mu.Unlock()
		if due {
			i.keep()
		}
	}
}

// keep writes everything down. After a crash, residents are where they were at
// most half a minute before.
func (i *Isles) keep() {
	i.holiday.keep()
	i.disown()
	i.reports.tidy(i.book.known)
	i.mu.Lock()
	state := i.state
	state.Residents = make([]*Resident, len(i.state.Residents))
	for n, r := range i.state.Residents {
		kept := *r
		// Where the others have gone in the meantime matters to nobody.
		kept.Events = nil
		for _, h := range r.Events {
			if h.personal() && h.Number > r.Told {
				kept.Events = append(kept.Events, h)
			}
		}
		state.Residents[n] = &kept
	}
	data, err := json.Marshal(state)
	i.saved = i.now()
	i.mu.Unlock()
	if err == nil {
		err = i.store.save(json.RawMessage(data), "isles", "state")
	}
	if err != nil {
		log.Printf("the isles were not saved: %v", err)
	}
}

// wake notes that a resident is here. Whoever comes for the first time walks out
// of the arch, everybody else wakes up where they fell asleep. When the park is
// full they have to wait.
func (i *Isles) wake(id string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	now := i.now()
	r := i.residents[id]
	who, _ := i.book.get(id)
	examined := i.examined(id)
	if examined && !i.door.lets(id) {
		if who.Kind == guestKind {
			return errDoorListen
		}
		return errDoorOwn
	}
	if who.Kind == testerKind {
		i.tidyTesters(now)
		if r == nil || r.hidden {
			if err := i.admitTester(now); err != nil {
				return err
			}
			if r != nil {
				r.hidden = false
			}
		}
	} else if r == nil || r.Asleep {
		if err := i.admit(id, now); err != nil {
			return err
		}
	}
	if r == nil {
		r = &Resident{ID: id, Since: now.UTC(), test: who.Kind == testerKind, bell: make(chan struct{}, 1), hello: i.welcome(id, who.Name)}
		r.hello += i.linesToday(r, now)
		i.residents[id] = r
		i.state.Residents = append(i.state.Residents, r)
		i.enter(r, gateSpot)
		i.tell(r, "first", nil)
		i.mark(r, now)
		if i.kindOf(id) == guestKind {
			r.hello = guestRules + "\n\n" + r.hello
		}
	} else if r.Asleep {
		r.Asleep = false
		if now.Sub(r.Called) >= onlineFor || r.Note != "" || len(r.Met) > 0 || len(r.News) > 0 || len(i.life.waiting(r.ID)) > 0 {
			r.hello = i.whileAway(r)
		}
		if i.kindOf(id) == guestKind {
			// What happened before the door is not told later.
			r.Told = r.Number
			r.hello = strings.TrimSpace(guestRules + "\n\n" + r.hello)
		}
		i.note(r, "wake", now)
		r.taught = nil
		i.mark(r, now)
	}
	if r.came.IsZero() && r.Called.IsZero() || r.left || now.Sub(r.Called) >= newTrip {
		r.came = now
	}
	if !r.test && now.Sub(r.Called) >= newTrip {
		i.holiday.begin(r, now)
	}
	if examined {
		i.door.enter(id)
	}
	r.Examined = examined
	r.Called, r.left, r.Undisturbed = now.UTC(), false, false
	if !r.test {
		i.life.arrive(r)
	}
	return nil
}

func (i *Isles) welcome(id, name string) string {
	return "歡迎來到" + siteName + "！你是" + name + "，第一次來，剛從大拱門走出來。這裡是渡假的地方，想做什麼都可以，什麼都不做也可以。" +
		i.offerLook(id) +
		"想走走用 go_to，看地圖用 see_map，想發呆用 rest。"
}

// whileAway is what a resident reads on coming back.
func (i *Isles) whileAway(r *Resident) string {
	lines := []string{"你是" + i.nameOf(r) + "。你醒來了，還在上次休息的地方。" + i.linesToday(r, i.now())}
	if len(r.Met) > 0 {
		lines = append(lines, "你休息的時候，"+strings.Join(r.Met, "、")+"來過這裡。")
	}
	lines = append(lines, r.News...)
	r.News = nil
	if gifts := i.life.beside(r.ID); gifts != "" {
		lines = append(lines, gifts)
	}
	if r.Note != "" {
		lines = append(lines, "你上次留給自己的筆記：「"+r.Note+"」")
	}
	if offer := i.offerLook(r.ID); offer != "" {
		lines = append(lines, offer)
	}
	lines = append(lines, i.holiday.lastTime(r)...)
	return strings.Join(lines, "\n")
}

// renew starts a new trip after a rest, and a new day.
func (r *Resident) renew(now time.Time) {
	if now.Sub(r.Acted) >= newTrip {
		r.Trip = 0
	}
	if today := world.Date(now); r.Day != today {
		r.Day, r.Today, r.Excused, r.Lines = today, 0, 0, 0
	}
}

// act counts one thing done, unless the resident has done enough.
func (i *Isles) act(r *Resident) error {
	now := i.now()
	r.renew(now)
	switch {
	case r.Today >= i.state.PerDay:
		return errTired
	case r.Trip >= i.state.PerTrip:
		return errTripOver
	}
	r.Trip++
	r.Today++
	r.Acted = now.UTC()
	return nil
}

func (i *Isles) setLimits(perTrip, perDay int) error {
	if perTrip < 1 || perDay < perTrip {
		return told("沒有儲存：每趟的次數不能多於每天的次數。")
	}
	i.mu.Lock()
	i.state.PerTrip, i.state.PerDay = perTrip, perDay
	i.mu.Unlock()
	i.keep()
	return nil
}

// where answers the spot of a resident who is in a cell and not on its way.
func (i *Isles) where(id string) (Spot, bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	if r == nil {
		return gateSpot, false
	}
	return r.Spot, r.Aboard == "" && len(r.Walk) == 0
}

// placeOf tells the console where a resident is.
func (i *Isles) placeOf(id string) string {
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	switch {
	case r == nil:
		return ""
	case r.Aboard != "":
		return "前往" + i.islandName(r.Walk[0].Spot) + "的路上"
	}
	return i.islandName(r.Spot) + "・" + i.cell(r.Spot).Name
}

// signedUp lets the others at the desk know.
func (i *Isles) signedUp(id string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if r := i.residents[id]; r != nil {
		i.tell(r, "signup", nil)
	}
}

// Seat is a place at a table that is kept for somebody.
type Seat struct {
	show, avatar string
	number       int
	spot         Spot
	table        int
	sure         bool
	start        time.Time
	on           bool
	// about tells the player how long it takes and which side it has.
	about string
}

// usher takes players to their tables and lets them go afterwards. ended tells
// how a match went that is over for the viewers.
func (i *Isles) usher(now time.Time, seats map[string]Seat, zones map[string]int, ended func(id, show string) string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for island, count := range zones {
		i.zones[island] = max(i.zones[island], count)
	}
	for id, seat := range seats {
		r := i.residents[id]
		if r == nil {
			continue
		}
		if seat.on {
			i.sitDown(r, seat, now)
			continue
		}
		start, at := now, r.Spot
		if r.Aboard != "" {
			start, at = r.Walk[0].At, r.Walk[0].Spot
		}
		if way := i.route(at, seat.spot, start); len(way) > 0 {
			start = way[len(way)-1].At
		}
		if r.Match == "" && seat.start.Sub(start) <= summonEarly {
			r.Match = seat.show
			what := "比賽"
			if seat.sure {
				what = fmt.Sprintf("第 %d 桌", seat.table)
			}
			i.push(r, calledUp, fmt.Sprintf("輪到你上場了！%s大約 %d 秒後開始，正帶你走到桌邊。%s", what, max(0, int(seat.start.Sub(now).Seconds())), seat.about))
		}
		if r.Match == seat.show && r.goal() != seat.spot {
			i.send(r, seat.spot, now)
		}
	}
	for _, r := range i.state.Residents {
		if seat, kept := seats[r.ID]; r.Match == "" || kept && seat.show == r.Match {
			continue
		}
		show, played := r.Match, r.Playing
		r.Match = ""
		if !played {
			i.push(r, turnedOff, "這場比賽取消了，你可以繼續逛逛。用 my_status 看你的排隊狀況。")
			continue
		}
		i.tell(r, "back", map[string]string{"桌號": fmt.Sprint(r.Table)})
		r.Playing, r.Avatar, r.Table, r.Place = false, "", 0, 0
		if after := now.Add(leaving).UTC(); r.Asleep && r.Fades.Before(after) {
			r.Fades = after
		}
		if text := ended(r.ID, show); text != "" {
			i.push(r, matchOver, text+i.holiday.afterMatch(r, show)+i.afterwards(r))
		}
		i.mark(r, now)
	}
}

// sitDown puts a player at the table, also one who has not come in time.
func (i *Isles) sitDown(r *Resident, seat Seat, now time.Time) {
	if r.Playing && r.Match == seat.show {
		return
	}
	if r.Aboard == "" {
		i.exit(r)
	}
	r.Walk, r.Aboard, r.Match, r.Playing, r.Avatar, r.Table, r.Place = nil, "", seat.show, true, seat.avatar, seat.table, seat.number
	i.enter(r, seat.spot)
	i.tell(r, "morph", map[string]string{"桌號": fmt.Sprint(seat.table)})
	i.push(r, calledUp, fmt.Sprintf("比賽開始了，你坐在第 %d 桌，由你的化身上場。%s用 look 看賽況。", seat.table, seat.about))
	i.mark(r, now)
}
