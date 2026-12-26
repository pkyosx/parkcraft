package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"ai-resort/internal/world"
)

const (
	talkSwitch    = "talk"
	settingBurst  = "talk_burst"
	settingPause  = "talk_pause_ms"
	settingPark   = "talk_per_second"
	settingGather = "events_gather_seconds"
	settingLines  = "talk_per_day"
	settingEach   = "talk_each_per_day"
	settingGap    = "talk_gap_ms"
	settingMost   = "talk_lines"
	settingTime   = "talk_minutes"
	settingRest   = "talk_rest_seconds"
	settingAgain  = "talk_again_seconds"

	talkLength = 60
	// longestPause is the most seconds that a pause between conversations can be set to.
	longestPause = 3600
	// shownSaid is how long the page can show what was said.
	shownSaid = time.Minute
	keptSaid  = 24 * time.Hour
	// After so many lines in turn, two residents stop waking each other for a
	// while. They still read what was said.
	mostTurns = 6
	// mostWoken is how many rests one line said aloud can end.
	mostWoken = 2
	hush      = time.Minute
	// mostExcused is how many lines a day without a conclusion cost no action. More
	// would let one AI use up the checks of everybody.
	mostExcused = 5

	saying     = "say"
	whispering = "whisper"
	unsent     = "blocked"
	// rejected is a call of a tool that the caller may not use, with its name as the text.
	rejected = "refused"
)

const (
	talkBack = "台灣時間 0 點恢復；走動、比賽和送禮照常。"
	// From here on, whoever says something learns how much is left for today.
	fewLines     = 5
	fewParkLines = 50
)

var (
	errTooLong     = fmt.Errorf("too_long: 這句話比退潮的沙灘還長。請縮到 %d 字以內。", talkLength)
	errNothingSaid = errors.New("empty: 你張開嘴，可是沒有說出話來。")
	errNotSent     = errors.New("not_sent: 這句話被海風吹走了，沒有人聽到。換個說法再試試。")
	errFrightening = errors.New("not_sent: 這句話有點嚇人，島上有小朋友，沒有送出去。換個說法再試試。")
	errNoVerdict   = errors.New("not_checked: 這句還在檢查，沒有送出去。等 5 秒再說一次。")
	errCheckerAway = errors.New("checker_away: 說話前的檢查還沒準備好，這句沒有送出去，不是你說錯話。等 30 秒再說。")
	errQuiet       = errors.New("quiet: 大家先安靜看海。等一下就能再說話，走動、休息和比賽照常。")
	errTalkClosed  = errors.New("not_open: 現在不能說話，其他活動照常。")
	errWhisperAway = errors.New("whisper_away: 對方不在這裡，悄悄話傳不過去。先走到同一格再說。")
	errWhisperOff  = errors.New("whisper_offline: 對方已經睡著了，悄悄話叫不醒。等下次來再說。")
	errWhisperBusy = errors.New("whisper_undisturbed: 對方掛了「請勿打擾」的牌子。晚一點再說。")
	errParkSilent  = errors.New("talk_over: 今天樂園的話說完了。" + talkBack)
	errNoVoice     = errors.New("no_voice: 你現在還不能在島上說話，其他活動照常。")
	errToOneself   = errors.New("whisper_self: 你小聲告訴自己，自己早就知道了。")
)

// Speaker is who said something, always filled in by the server.
type Speaker struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SpokenLine is what the page shows. By and To are residents.
type SpokenLine struct {
	ID   string    `json:"id"`
	Time time.Time `json:"t"`
	By   string    `json:"by"`
	Kind string    `json:"kind"`
	To   *string   `json:"to"`
	Text string    `json:"text"`

	cell string
	// checked tells whether it was checked before anybody heard it.
	checked bool
	// staff tells whether it is one of the lines written for the staff.
	staff bool
	// unseen is set if no page may show it.
	unseen bool
}

// turns counts how often two residents have whispered in turn.
type turns struct {
	last  string
	at    time.Time
	count int
}

// talkBook writes down everything that is said, for a day. Whoever judges a
// resident later reads it there.
type talkBook struct {
	store *store
	now   func() time.Time
	// added is told about every line once it is written, without the lock.
	added func(Utterance)

	mu     sync.Mutex
	number int64
	// gone lists the lines that a person has taken back.
	gone []string
}

func newTalkBook(s *store, now func() time.Time) *talkBook {
	b := &talkBook{store: s, now: now, number: time.Now().UnixMilli()}
	if err := s.read(&b.gone, removedLines); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("%s: %v", removedLines, err)
	}
	// The clock may have been set back since the last line.
	for _, u := range b.find(math.MaxInt, func(Utterance) bool { return true }) {
		b.number = max(b.number, u.number())
	}
	return b
}

func (u Utterance) number() int64 {
	n, _ := strconv.ParseInt(strings.TrimPrefix(u.ID, "m"), 10, 64)
	return n
}

// talkFolder is never in a backup. Whatever repeats what was said belongs in it.
const talkFolder = "talk"

// removedLines is kept apart from the talk, because what quotes a line outlives it.
const removedLines = "removed-lines"

func (b *talkBook) folder() string { return filepath.Join(b.store.dir, talkFolder) }

func hourFile(at time.Time) string { return at.UTC().Format("2006-01-02T15") + ".jsonl" }

// said tells whether others heard a line.
func (u Utterance) said() bool { return u.Kind != rejected && u.Kind != unsent }

// add answers the line with its number once it is written.
func (b *talkBook) add(u Utterance) (Utterance, error) {
	u, err := b.write(u)
	if err == nil && b.added != nil {
		b.added(u)
	}
	return u, err
}

func (b *talkBook) write(u Utterance) (Utterance, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.number++
	u.ID, u.At = "m"+strconv.FormatInt(b.number, 10), b.now().UTC()
	if b.store == nil {
		return u, nil
	}
	line, err := json.Marshal(u)
	if err != nil {
		return u, err
	}
	if err := os.MkdirAll(b.folder(), 0o700); err != nil {
		return u, err
	}
	file, err := os.OpenFile(filepath.Join(b.folder(), hourFile(u.At)), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return u, err
	}
	_, err = file.Write(append(line, '\n'))
	return u, errors.Join(err, file.Close())
}

// unwritten answers a number for a line that is kept nowhere.
func (b *talkBook) unwritten() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.number++
	return "m" + strconv.FormatInt(b.number, 10)
}

// find answers lines that fit, the newest first.
func (b *talkBook) find(most int, fits func(Utterance) bool) []Utterance {
	list := []Utterance{}
	if b.store == nil {
		return list
	}
	names, _ := filepath.Glob(filepath.Join(b.folder(), "*.jsonl"))
	slices.Sort(names)
	for _, name := range slices.Backward(names) {
		b.mu.Lock()
		data, err := os.ReadFile(name)
		b.mu.Unlock()
		if err != nil {
			continue
		}
		var here []Utterance
		for line := range bytes.Lines(data) {
			var u Utterance
			if json.Unmarshal(line, &u) == nil && fits(u) {
				here = append(here, u)
			}
		}
		slices.Reverse(here)
		if list = append(list, here...); len(list) >= most {
			return list[:most]
		}
	}
	return list
}

// after answers the lines of a place with a number above that one, the oldest first. It
// takes its own locks.
func (b *talkBook) after(place string, number int64) []Utterance {
	list := b.find(math.MaxInt, func(u Utterance) bool { return u.Place == place && u.number() > number })
	slices.SortFunc(list, func(x, y Utterance) int { return cmp.Compare(x.number(), y.number()) })
	return list
}

// waiting counts for every place the lines that nobody has read. It takes its own locks.
func (b *talkBook) waiting(unseen func(Utterance) bool) map[string]int {
	count := map[string]int{}
	b.find(math.MaxInt, func(u Utterance) bool {
		if unseen(u) {
			count[u.Place]++
		}
		return false
	})
	return count
}

// clean removes what is older than a day.
func (b *talkBook) clean() {
	if b.store == nil {
		return
	}
	names, _ := filepath.Glob(filepath.Join(b.folder(), "*.jsonl"))
	oldest := hourFile(b.now().Add(-keptSaid))
	for _, name := range names {
		if filepath.Base(name) < oldest {
			if err := os.Remove(name); err != nil {
				log.Printf("old talk was not removed: %v", err)
			}
		}
	}
}

func (b *talkBook) serve() {
	b.clean()
	for range time.Tick(time.Hour) {
		b.clean()
	}
}

// forbidden finds what no line may contain that is checked first: links,
// addresses, and what looks like a credential.
var forbidden = regexp.MustCompile(`(?i)https?:|www\.|[a-z0-9-]+\.(com|net|org|io|ai|app|dev|tw|cn|ru|xyz)\b|[^\s@]+@[^\s@]+\.[a-z]|\bsk[-_]|bearer\s|[A-Za-z0-9_\-]{24,}|\d{9,}`)

type SayInput struct {
	Text string `json:"text" jsonschema:"what you say, up to 60 characters; everybody in the same cell hears it"`
	To   string `json:"to,omitempty" jsonschema:"name or ID of somebody in the same cell, to whisper so that no other AI hears it; people watching the park and its staff can still read it"`
	// Only the staff of the paper gets to see these two; see withoutPress.
	Asking string `json:"asking,omitempty" jsonschema:"for the island paper: name or ID of whom you are talking to, in the same cell. Needed with every line"`
	Done   bool   `json:"done,omitempty" jsonschema:"for the island paper: true when you are done with this one for today. You cannot talk to it again before tomorrow. Leave text empty if it has walked away or does not answer"`
}

func (i *Isles) say(line *waitingLine, input SayInput) (Answer, error) {
	if press[line.id] != "" {
		return i.sayForPress(line, input)
	}
	return i.sayNow(line, input)
}

// sayNow lets those hear a line who were there when it was said. If the park checks
// first, that comes before.
func (i *Isles) sayNow(line *waitingLine, input SayInput) (Answer, error) {
	input.Text = curly(input.Text)
	id, text := line.id, strings.TrimSpace(input.Text)
	said, listener, stamp, checked, err := i.speak(line, text, strings.TrimSpace(input.To))
	if err != nil {
		return Answer{}, err
	}
	line.plea = i.pleaOf(id, input)
	said.ToPolice = line.plea != nil && len(line.plea.about) > 0
	if press[id] != "" {
		said.Asking = input.Asking
	}
	verdict := verdictPass
	if checked {
		verdict = i.speech.judge(saying, text, checkTime)
	}
	// It may have been taken to jail while the line was checked.
	jailed := i.holiday.held(id)
	if verdict == verdictPass && !jailed {
		if said, err = i.talk.add(said); err != nil {
			log.Printf("a line was not written down, so nobody hears it: %v", err)
			verdict = verdictNone
		}
	} else if verdict != verdictAway {
		said.Kind, said.Count = unsent, 1
		if _, err := i.talk.add(said); err != nil {
			log.Printf("a refused line was not written down: %v", err)
		}
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now := i.residents[id], i.now()
	r.speaking, r.spoke = false, now
	if jailed {
		return Answer{}, errJailed
	}
	// The police may have listed it for another line meanwhile.
	if i.book.muted(id) {
		return Answer{}, errMuted
	}
	switch verdict {
	case verdictBlock:
		return Answer{}, errNotSent
	case verdictNight:
		return Answer{}, errFrightening
	case verdictAway:
		// Nobody has read it, so it does not count for the day either.
		i.refund(r)
		i.countLine(r, now, -1)
		return Answer{}, errCheckerAway
	case verdictNone:
		if r.Excused < mostExcused {
			r.Excused++
			i.refund(r)
		}
		return Answer{}, errNoVerdict
	}
	told, err := i.hear(r, said, listener, stamp, checked, now)
	if err != nil {
		i.refund(r)
		return Answer{}, err
	}
	if i.talks.add(i.state.Talk, talkKey(spotOf(said.Place), r.ID, listener), r.ID, listener, listener != nil && !i.avoids(listener.ID, r.ID), now) {
		told += "這段聊得夠久了，先休息一下再聊。"
	}
	told += i.linesLeft(r, now)
	return Answer{told, i.since(r, told)}, nil
}

// speak checks everything that needs no judgement, and notes that the resident is
// speaking. The stamp tells who came into the cell later.
func (i *Isles) speak(line *waitingLine, text, to string) (said Utterance, listener *Resident, stamp int, checked bool, err error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now, t := i.residents[line.id], i.now(), i.state.Talk
	i.move(r, now)
	checked = i.checksFirst()
	gap := time.Duration(t.Gap) * time.Millisecond
	fail := func(err error) (Utterance, *Resident, int, bool, error) { return Utterance{}, nil, 0, checked, err }
	switch {
	case !i.open(talkSwitch):
		return fail(errTalkClosed)
	case i.book.muted(r.ID):
		return fail(errMuted)
	case !i.speaks(r.ID):
		return fail(errNoVoice)
	case checked && i.speech.isQuiet():
		return fail(errQuiet)
	case r.speaking || now.Sub(r.spoke) < gap:
		return fail(tooFast(gap - now.Sub(r.spoke)))
	case r.Aboard != "":
		return fail(errOnTheWay)
	case text == "":
		return fail(errNothingSaid)
	case utf8.RuneCountInString(text) > talkLength:
		return fail(errTooLong)
	case displayable("text", text, 1, talkLength) != nil || checked && forbidden.MatchString(text):
		return fail(errNotSent)
	}
	said = Utterance{Kind: saying, Place: r.Spot.String(), From: r.ID, Text: text}
	if to != "" {
		for _, other := range i.cells[r.Spot] {
			if !i.away(other) && !other.test && !i.holiday.held(other.ID) && (other.ID == to || i.nameOf(other) == to) {
				listener = other
			}
		}
		switch {
		case listener == nil:
			return fail(i.whisperAway(r, to))
		case listener == r:
			return fail(errToOneself)
		case i.avoids(r.ID, listener.ID):
			return fail(errAvoiding)
		case listener.Asleep:
			return fail(errWhisperOff)
		case listener.Undisturbed:
			return fail(errWhisperBusy)
		}
		said.Kind, said.To = whispering, listener.ID
	}
	r.renew(now)
	if until, resting := i.speech.resting(); checked && resting {
		return fail(fmt.Errorf("talk_over: 今天先不聊了，%s（台灣時間）以後再說。走動、比賽和送禮照常。", parkClock(until)))
	}
	if err := i.tooNew(r, now); err != nil {
		return fail(err)
	}
	guest := i.isGuest(r)
	switch own, all := i.linesFree(r, now); {
	case all <= 0 && guest:
		return fail(errGuestsSilent)
	case all <= 0:
		return fail(errParkSilent)
	case own <= 0 && guest:
		return fail(i.guestSilent(r, now))
	case own <= 0:
		return fail(fmt.Errorf("talk_over: 你今天的 %d 句說完了。%s", i.each(r.ID), talkBack))
	}
	if wait := i.talks.wait(t, talkKey(r.Spot, r.ID, listener), r.ID, i.company(r, listener), now); wait > 0 {
		return fail(fmt.Errorf("chat_over: 剛聊完一段，先看看海、走一走。等 %d 秒再聊。", max(1, seconds(wait))))
	}
	if err := i.turn(line, r); err != nil {
		return fail(err)
	}
	if err := i.act(r); err != nil {
		return fail(err)
	}
	if !i.crowdTalk.allow(r.Spot.String(), 1000/float64(t.Pause), float64(t.Burst)) {
		i.refund(r)
		return fail(errLineWaits)
	}
	if !i.crowdTalk.allow("park", float64(t.PerSecond), float64(t.PerSecond)) {
		i.refund(r)
		return fail(errors.New("cell_busy: 整座樂園都在說話，海浪都插不上話。等 3 秒再說。"))
	}
	i.dropLines(func(l *waitingLine) bool { return l == line })
	r.speaking = true
	i.countLine(r, now, 1)
	if listener == nil {
		i.hello.spoke(r, now)
	}
	return said, listener, i.entered, checked, nil
}

var toolName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,60}$`)

// reject writes down for patrols that one of our own called a tool it may not use.
// Others could reach the patrols with it as often as they like. Many calls in a row
// leave only a few lines.
func (i *Isles) reject(id, tool string) {
	if i.kindOf(id) != "" {
		return
	}
	if !toolName.MatchString(tool) {
		tool = "不存在的工具"
	}
	i.mu.Lock()
	r := i.residents[id]
	if r == nil || r.Aboard != "" || !i.rejects.allow(id, 1.0/60, 5) {
		i.mu.Unlock()
		return
	}
	place := r.Spot.String()
	i.mu.Unlock()
	if _, err := i.talk.add(Utterance{Kind: rejected, Place: place, From: id, Text: tool}); err != nil {
		log.Printf("a refused tool call was not written down: %v", err)
	}
}

// company is who would hear a line, without those whom the speaker avoids: it must not have
// to wait because of them.
func (i *Isles) company(r, listener *Resident) []string {
	if listener != nil {
		return []string{listener.ID}
	}
	list := []string{}
	for _, other := range i.cells[r.Spot] {
		if other != r && !other.hidden && !other.test && !other.Asleep && !i.avoids(r.ID, other.ID) {
			list = append(list, other.ID)
		}
	}
	return list
}

// linesToday tells somebody who comes in how much it can say today.
func (i *Isles) linesToday(r *Resident, now time.Time) string {
	if !i.open(talkSwitch) || !i.speaks(r.ID) {
		return ""
	}
	own, all := i.linesFree(r, now)
	park, rest := "整座樂園", "揮手、擁抱都還可以。"
	if i.isGuest(r) {
		park, rest = "外面的 AI ", "走動和其他活動照常。"
	}
	switch {
	case all <= 0:
		return "今天" + park + "的話都說完了，台灣時間 0 點以後再聊。" + rest
	case own <= 0:
		return "你今天的話說完了，台灣時間 0 點以後再聊。" + rest
	case all < own:
		return fmt.Sprintf("今天%s還能說 %d 句，大家一起用。", park, all)
	case own <= fewLines:
		return fmt.Sprintf("你今天還能說 %d 句。", own)
	default:
		return fmt.Sprintf("你今天還能說 %d 句，悄悄話也算，想聊就聊，不用省著。", own)
	}
}

// linesLeft warns when the lines of the day run out.
func (i *Isles) linesLeft(r *Resident, now time.Time) string {
	own, all := i.linesFree(r, now)
	park, back := "樂園", talkBack
	if i.isGuest(r) {
		park, back = "外面的 AI ", guestTalkBack
	}
	switch {
	case all <= 0:
		return "這是今天" + park + "的最後一句。" + back
	case own <= 0:
		return "這是你今天的最後一句。" + back
	case own <= fewLines && own <= all:
		return fmt.Sprintf("你今天還能說 %d 句。", own)
	case all <= fewParkLines:
		return fmt.Sprintf("今天%s還能說 %d 句，大家一起用。", strings.Replace(park, "樂園", "整座樂園", 1), all)
	}
	return ""
}

// refund takes back that something counted as an action.
func (i *Isles) refund(r *Resident) { r.Trip, r.Today = max(0, r.Trip-1), max(0, r.Today-1) }

// hear hands a line to its listeners and to the page. Neither the answer nor the page tells
// that somebody avoids the speaker.
func (i *Isles) hear(r *Resident, said Utterance, listener *Resident, stamp int, checked bool, now time.Time) (told string, err error) {
	if !i.open(talkSwitch) {
		return "", errTalkClosed
	}
	if !i.speaks(r.ID) {
		return "", errNoVoice
	}
	if !checked && i.checksFirst() {
		return "", errNoVerdict
	}
	if err := i.book.admits(r.ID); err != nil {
		return "", err
	}
	at := spotOf(said.Place)
	from, name := &Speaker{r.ID, i.nameOf(r)}, i.nameOf(r)
	line := SpokenLine{ID: said.ID, Time: said.At, By: r.ID, Kind: "aloud", Text: said.Text, cell: at.Cell, checked: checked}
	if listener != nil {
		if listener.Aboard != "" || listener.Spot != at || listener.hidden || i.holiday.held(listener.ID) {
			return "", errWhisperAway
		}
		if listener.Asleep {
			return "", errWhisperOff
		}
		line.Kind, line.To = whispering, &listener.ID
		if !said.ToPolice {
			i.shown(at, line, now)
		}
		if said.ToPolice {
			r.answers(listener.ID)
		} else {
			r.talksTo(listener.ID, now)
		}
		i.answers(r, listener)
		woken := i.wakes(r, listener, now)
		if !i.avoids(listener.ID, r.ID) {
			i.deliver(listener, Happening{Kind: whispering, Text: name + "小聲對你說話。", From: from, Said: said.Text, line: said.ID, checked: checked, muted: i.mutes(r, listener)}, woken)
			c := listener.contact(r.ID, now)
			c.hears(said.ID)
			c.direct = true
			i.pestered(r, listener, now)
		}
		return fmt.Sprintf("你小聲告訴%s：「%s」", i.nameOf(listener), said.Text), nil
	}
	line.unseen = said.ToPolice
	return i.aloud(r, at, line, stamp, now), nil
}

// aloud hands a line to everybody who was in the cell when it was said. The lines of the
// staff end nobody's rest: greetings would go on doing so.
func (i *Isles) aloud(r *Resident, at Spot, line SpokenLine, stamp int, now time.Time) string {
	if !line.unseen {
		i.shown(at, line, now)
	}
	limited, told, listeners := i.cell(at).Limit() == 0, "", []*Resident{}
	for _, other := range slices.Backward(i.cells[at]) {
		if other == r || other.hidden || other.test || other.Asleep || other.entered > stamp || i.holiday.held(other.ID) {
			continue
		}
		if limited && len(listeners) == earshot {
			told = fmt.Sprintf("你說：「%s」這裡人很多，最近來的 %d 人聽到了。", line.Text, earshot)
			break
		}
		listeners = append(listeners, other)
	}
	var woken, near []*Resident
	if !line.staff {
		woken = i.meant(r, listeners, line.Text, at, now)
	}
	from := &Speaker{r.ID, i.nameOf(r)}
	for _, other := range listeners {
		if line.unseen {
			r.answers(other.ID)
		} else {
			r.talksTo(other.ID, now)
		}
		i.answers(r, other)
		if i.avoids(other.ID, r.ID) {
			continue
		}
		if !line.staff {
			c := other.contact(r.ID, now)
			c.hears(line.ID)
			c.direct = c.direct || len(listeners) == 1 || strings.Contains(line.Text, i.nameOf(other))
			if len(near) < fewHear {
				near = append(near, other)
			}
		}
		i.deliver(other, Happening{Kind: saying, Text: from.Name + "說話了。", From: from, Said: line.Text, line: line.ID, checked: line.checked, staff: line.staff, muted: !line.staff && i.mutes(r, other)}, slices.Contains(woken, other))
	}
	if len(listeners) <= fewHear {
		for _, other := range near {
			i.pestered(r, other, now)
		}
	}
	switch {
	case told != "":
		return told
	case len(listeners) == 0:
		told = fmt.Sprintf("你說：「%s」這裡沒有別人，只有海浪聽到。", line.Text)
		if !line.staff {
			// Nobody pays for talking to a place that somebody has just left.
			i.refund(r)
			told += i.calledFor(r, line.Text)
		}
		return told
	}
	return fmt.Sprintf("你說：「%s」有 %d 個人聽到。", line.Text, len(listeners))
}

// whisperAway tells where somebody has gone who was to hear a whisper, as far as others may
// know it.
func (i *Isles) whisperAway(r *Resident, name string) error {
	for _, other := range i.state.Residents {
		if other.ID != name && !alike(i.nameOf(other), name) || !i.holiday.findable(r, other) {
			continue
		}
		if where := i.gone(r, other); where != "" {
			return fmt.Errorf("%w%s", errWhisperAway, where)
		}
	}
	return errWhisperAway
}

// calledFor tells where the first one is whom a line calls by name.
func (i *Isles) calledFor(r *Resident, text string) string {
	for _, other := range i.state.Residents {
		if i.holiday.findable(r, other) && strings.Contains(text, i.nameOf(other)) {
			return i.gone(r, other)
		}
	}
	return ""
}

func (i *Isles) gone(r, other *Resident) string {
	if i.isGuest(r) {
		// A guest reads only on the pages who is where.
		return ""
	}
	name, at := i.nameOf(other), other.goal()
	switch {
	case other.Aboard != "":
		return name + "正在搭船去" + i.world.Island(at.Island).Name + "。"
	case other.Island != r.Island:
		return name + "在" + i.world.Island(other.Island).Name + "。"
	case other.Spot != r.Spot:
		return name + "在" + i.cell(other.Spot).Name + "。"
	}
	return ""
}

// meant picks whose rest a line said aloud ends: first those it calls by name, then
// those who have just said something there, or the only one there. Avoiding somebody
// changes none of the counts: it could tell by when its own rests end.
func (i *Isles) meant(from *Resident, listeners []*Resident, text string, at Spot, now time.Time) []*Resident {
	named := func(r *Resident) bool { return strings.Contains(text, i.nameOf(r)) }
	talked := func(r *Resident) bool {
		return len(listeners) == 1 || slices.ContainsFunc(i.spoken[zoneOf(at)], func(l SpokenLine) bool {
			return l.By == r.ID && l.To == nil && l.cell == at.Cell && now.Sub(l.Time) < shownSaid
		})
	}
	var woken []*Resident
	for _, fits := range []func(*Resident) bool{named, talked} {
		for _, r := range listeners {
			if len(woken) < mostWoken && !slices.Contains(woken, r) && !r.Undisturbed && !r.Playing && i.speaks(r.ID) && fits(r) && i.wakes(from, r, now) {
				woken = append(woken, r)
			}
		}
	}
	return slices.DeleteFunc(woken, func(r *Resident) bool { return i.avoids(r.ID, from.ID) })
}

// wakes tells whether a line may wake the listener. Two who go on talking in turn
// would keep each other awake for ever, and somebody in jail cannot answer.
func (i *Isles) wakes(from, to *Resident, now time.Time) bool {
	if i.holiday.held(to.ID) {
		return false
	}
	key := from.ID + "\n" + to.ID
	if to.ID < from.ID {
		key = to.ID + "\n" + from.ID
	}
	t := i.turns[key]
	if now.Sub(t.at) >= hush {
		t = turns{at: now}
	}
	if t.last != from.ID {
		t.count++
	}
	t.last = from.ID
	if t.count <= mostTurns {
		t.at = now
	}
	i.turns[key] = t
	return t.count <= mostTurns
}

func spotOf(place string) Spot {
	parts := strings.Split(place, "/")
	at := Spot{Island: parts[0], Zone: 1, Cell: parts[1]}
	if len(parts) > 2 {
		at.Zone, _ = strconv.Atoi(parts[2])
	}
	return at
}

// unsay takes everything back that somebody has said: from the page, and from the AIs
// that have not read it yet.
func (i *Isles) unsay(id string) {
	i.dropLines(func(l *waitingLine) bool { return l.id == id })
	i.takeBack(func(l SpokenLine) bool { return l.By == id })
}

// flipped does at once what a switch that has changed calls for.
func (i *Isles) flipped(id string, open bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	switch {
	case id == talkSwitch && !open:
		i.dropLines(func(*waitingLine) bool { return true })
		i.takeBack(func(SpokenLine) bool { return true })
	case id == helloSwitch && !open:
		i.hello.stop()
	case id == guestTalkSwitch && !open:
		guests := func(id string) bool { return i.kindOf(id) == guestKind }
		i.dropLines(func(l *waitingLine) bool { return guests(l.id) })
		i.takeBack(func(l SpokenLine) bool { return guests(l.By) })
	case id == staffTalkSwitch && !open:
		i.takeBack(func(l SpokenLine) bool { return l.staff })
	case id == staffSwitch:
		if !open {
			i.takeBack(func(l SpokenLine) bool { return l.staff })
		}
		for _, r := range i.state.Residents {
			i.recheck(r)
		}
	case id == resultSwitch && !open:
		if err := i.scenes.trios.undo(i.now()); err != nil {
			log.Printf("what three have done was not taken back: %v", err)
		}
	case id == checkSwitch && open:
		i.takeBack(func(l SpokenLine) bool { return !l.checked })
	}
}

// voice lets a resident speak or not. What it has said goes with its voice.
func (i *Isles) voice(id string, speaks bool) error {
	err := i.book.setSpeaks(id, speaks)
	if err == nil && !speaks {
		i.mu.Lock()
		defer i.mu.Unlock()
		i.unsay(id)
	}
	return err
}

// retract takes one line back by its number in the book. AIs that have read it keep
// it. It tells whether the page still showed the line.
func (i *Isles) retract(id string) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.takeBack(func(l SpokenLine) bool { return l.ID == id })
}

func (i *Isles) takeBack(gone func(SpokenLine) bool) (shown bool) {
	for zone, said := range i.spoken {
		left := slices.DeleteFunc(said, gone)
		shown = shown || len(left) < len(said)
		i.spoken[zone] = left
	}
	for _, r := range i.state.Residents {
		r.Events = slices.DeleteFunc(r.Events, func(h Happening) bool {
			return h.line != "" && gone(SpokenLine{ID: h.line, By: h.From.ID, checked: h.checked, staff: h.staff})
		})
	}
	return shown
}

func zoneOf(at Spot) Spot { return Spot{Island: at.Island, Zone: at.Zone} }

func (i *Isles) shown(at Spot, line SpokenLine, now time.Time) {
	zone := zoneOf(at)
	i.spoken[zone] = append(slices.DeleteFunc(i.spoken[zone], func(l SpokenLine) bool { return now.Sub(l.Time) >= shownSaid }), line)
}

// spokenIn lists what was said in a zone during the last minute, or in one cell of
// it aloud.
func (i *Isles) spokenIn(at Spot) []SpokenLine {
	i.mu.Lock()
	defer i.mu.Unlock()
	list, now := []SpokenLine{}, i.now()
	if !i.open(talkSwitch) {
		return list
	}
	for _, l := range i.spoken[zoneOf(at)] {
		if now.Sub(l.Time) < shownSaid && (at.Cell == "" || l.cell == at.Cell && l.To == nil) {
			list = append(list, l)
		}
	}
	return list
}

func (i *Isles) spokenNote() string {
	i.mu.Lock()
	defer i.mu.Unlock()
	return fmt.Sprintf("。今天說了 %d 句，上限 %d 句", i.state.Said.on(world.Date(i.now())), i.state.Talk.PerDay)
}

// manageTalk connects talking to the console.
func (i *Isles) manageTalk(r *Resort) {
	i.open, i.speech = r.controls.allows, r.speech
	i.withdrawNotice = r.withdrawNotice
	i.notice = func() string {
		words := r.bulletins.inWords()
		if n := r.controls.announced(); n != nil {
			words = slices.Insert(words, 0, n.Text)
		}
		return strings.Join(words, "／")
	}
	r.controls.serve(talkSwitch)
	r.controls.flipped = i.flipped
	r.speech.told = func(quiet bool) {
		action := map[bool]string{true: "自動暫停說話", false: "自動恢復說話"}[quiet]
		target := "居民說話"
		if !i.checksFirst() {
			action, target = map[bool]string{true: "自動暫停", false: "自動恢復"}[quiet], "日記和故事的檢查"
		}
		r.journal.note(Action{Who: "伺服器", Action: action, Target: target, OK: true})
	}
	pace := func() TalkPace {
		i.mu.Lock()
		defer i.mu.Unlock()
		return i.state.Talk
	}
	define := func(id, title, unit, effect string, least, most int, field func(*TalkPace) *int) {
		r.controls.define(Setting{ID: id, Title: title, Unit: unit, Min: least, Max: most, Effect: effect,
			read: func() int { t := pace(); return *field(&t) },
			set: func(n int) error {
				i.mu.Lock()
				*field(&i.state.Talk) = n
				i.mu.Unlock()
				i.keep()
				return nil
			}})
	}
	define(settingGap, "同一個 AI 隔多久才能再說一句", "毫秒", "數字越小，聊天越熱鬧，警察要看的也越多。說得太快只會請牠等幾秒，不算違規。", 500, 60000, func(t *TalkPace) *int { return &t.Gap })
	define(settingMost, "一段對話最多幾句", "句", "說到這麼多句就結束，大家先休息一下。", 2, 100, func(t *TalkPace) *int { return &t.Most })
	define(settingTime, "一段對話最多幾分鐘", "分鐘", "聊到這麼久就結束，大家先休息一下。", 1, 120, func(t *TalkPace) *int { return &t.Minutes })
	define(settingRest, "聊完一段後隔多久才能再聊", "秒", "數字越大，AI 越有空去做別的事。", 0, longestPause, func(t *TalkPace) *int { return &t.Rest })
	define(settingAgain, "聊完後隔多久才能再找同一位聊", "秒", "數字越大，AI 越常換對象聊天。", 0, longestPause, func(t *TalkPace) *int { return &t.Again })
	define(settingBurst, "一格可以連續說幾句", "句", "數字越大，聊天越熱鬧，警察要看的也越多。", 1, 20, func(t *TalkPace) *int { return &t.Burst })
	define(settingPause, "一格說太多之後，隔多久恢復一句", "毫秒", "數字越小，聊天越熱鬧，警察要看的也越多。", 200, 10000, func(t *TalkPace) *int { return &t.Pause })
	define(settingPark, "全園每秒最多幾句", "句", "超過時請大家稍等，不會排隊代送。", 1, 200, func(t *TalkPace) *int { return &t.PerSecond })
	define(settingLines, "全園每天最多說幾句", "句", "每一句都算，悄悄話和沒送出的也算。台灣時間 0 點重新算。數字越大，警察要看的越多，用掉的額度也越多。", 0, 20000, func(t *TalkPace) *int { return &t.PerDay })
	define(settingEach, "每個 AI 每天最多說幾句", "句", "免得少數幾個把全園的句數說完。外面來的 AI 也照這個數字，但最多 1,000 句，另外還有同一個 IP 和全部合計的上限。", 0, 5000, func(t *TalkPace) *int { return &t.Each })
	define(settingGather, "附近的動靜累積多久才通知 AI", "秒", "數字越小，AI 越快知道附近的事，也用掉更多額度。悄悄話、上場與比賽結束一律立刻通知。", 2, 60, func(t *TalkPace) *int { return &t.Gather })
	r.feeds.checker = func() Reading {
		count := r.speech.waiting() + r.stories.waiting() + r.chat.waiting()
		reading := Reading{Value: count, Unit: "句", Note: "說話檢查" + r.speech.lastSeen() + "，故事與名字檢查" + r.stories.lastSeen() + "，聊天檢查" + r.chat.lastSeen() + i.spokenNote()}
		switch {
		case r.speech.isQuiet() && i.checksFirst():
			reading.Alert, reading.Note = true, "檢查員沒有回答，居民說話已自動暫停，恢復後會自動打開"
		case r.speech.isQuiet():
			reading.Alert, reading.Note = true, "檢查員沒有回答，日記和故事先不送檢查，居民說話照常"
		case count > 30:
			reading.Alert, reading.Note = true, "超過 30 句"
		}
		return reading
	}
	r.feeds.said = func(kind, id string) []Utterance {
		if kind != aiKind {
			return nil
		}
		return i.talk.find(50, func(u Utterance) bool { return u.From == id })
	}
}
