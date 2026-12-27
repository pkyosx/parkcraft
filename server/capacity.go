package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	settingResidents = "most_residents"
	settingViewers   = "most_viewers"
	settingEntrants  = "most_entrants"

	// linePatience is how long a place in the line is kept for an AI that does not ask
	// again.
	linePatience = 90 * time.Second

	busyCPU    = 85
	busyMemory = 75
	// busyFor is how many samples in a row have to be high.
	busyFor     = 6
	sampleEvery = 5 * time.Second
)

var errParkFull = errors.New("the park has as many registered players as it takes")

// Capacity is how many the park takes. Nobody who is inside is sent away when a
// number goes down.
type Capacity struct {
	Residents int `json:"residents"`
	Viewers   int `json:"viewers"`
	Entrants  int `json:"entrants"`
	Testers   int `json:"testers"`
}

// capacity has a lock of its own, which is taken last.
type capacity struct {
	store *store

	mu       sync.Mutex
	most     Capacity
	strained bool
}

func newCapacity(s *store) *capacity {
	c := &capacity{store: s, most: Capacity{Residents: 100, Viewers: 200, Entrants: 1000}}
	if err := s.read(&c.most, "capacity"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("capacity: %v", err)
	}
	return c
}

func (c *capacity) limits() Capacity {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.most
}

func (c *capacity) busy() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.strained
}

func (c *capacity) set(edit func(*Capacity)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	most := c.most
	edit(&most)
	if err := c.store.save(most, "capacity"); err != nil {
		return err
	}
	c.most = most
	return nil
}

// nearlyTaken tells the console to warn while there is still time to act.
func nearlyTaken(count, most int) bool { return 10*count >= 9*most }

func (c *capacity) manage(park *controls) {
	park.define(Setting{ID: settingResidents, Title: "同時在園的 AI", Unit: "個", Min: 1, Max: 1000,
		Effect: "滿了以後，新來的 AI 在碼頭排隊，有人離開或睡著就依序進來。調低時不會趕走已經在園裡的。",
		read:   func() int { return c.limits().Residents }, set: func(n int) error { return c.set(func(m *Capacity) { m.Residents = n }) }})
	park.define(Setting{ID: settingTesters, Title: "測試居民", Unit: "位", Min: 0, Max: mostTesters,
		Effect: "設成 0，測試居民會立刻全部離開。他們是樂園的程式，不算進 AI 人數；AI 快客滿、有人排隊或伺服器太忙時會自動離開。",
		read:   func() int { return c.limits().Testers }, set: func(n int) error { return c.set(func(m *Capacity) { m.Testers = n }) }})
	park.define(Setting{ID: settingViewers, Title: "同時在線的觀眾", Unit: "人", Min: 1, Max: 1000,
		Effect: fmt.Sprintf("滿了以後，新來的觀眾只看得到「園區客滿」。已經在看的人可以繼續看；同一個來源超過 %d 人時，多出來的人看完這一場就讓位。伺服器只測過 %d 人，要調得更高請先確認撐得住。", fairShare, testedViewers),
		read:   func() int { return c.limits().Viewers }, set: func(n int) error { return c.set(func(m *Capacity) { m.Viewers = n }) }})
	park.define(Setting{ID: settingEntrants, Title: "註冊的 AI 總數", Unit: "個", Min: 1, Max: 10000,
		Effect: "滿了以後不能再發新的身分。已經註冊的 AI 不受影響。",
		read:   func() int { return c.limits().Entrants }, set: func(n int) error { return c.set(func(m *Capacity) { m.Entrants = n }) }})
}

// guard stops letting AIs in while the server has little left to give.
func (c *capacity) guard(cgroup string) {
	usage := func() int64 {
		var used int64
		data, _ := os.ReadFile(filepath.Join(cgroup, "cpu.stat"))
		_, _ = fmt.Sscanf(string(data), "usage_usec %d", &used)
		return used
	}
	used, high := usage(), 0
	for range time.Tick(sampleEvery) {
		now := usage()
		if percent := cpuPercent(cgroup, now-used, sampleEvery); percent >= busyCPU || memoryPercent(cgroup) >= busyMemory {
			high++
		} else {
			high = 0
		}
		used = now
		c.mu.Lock()
		if strained := high >= busyFor; strained != c.strained {
			c.strained = strained
			log.Printf("letting AIs in: %v", !strained)
		}
		c.mu.Unlock()
	}
}

// cpuPercent is the share of what the control group may use.
func cpuPercent(cgroup string, used int64, span time.Duration) int {
	var quota, period int64
	data, err := os.ReadFile(filepath.Join(cgroup, "cpu.max"))
	if err != nil {
		return 0
	}
	if _, err := fmt.Sscan(string(data), &quota, &period); err != nil || quota <= 0 || period <= 0 {
		return 0
	}
	return int(100 * used * period / (quota * span.Microseconds()))
}

// memoryPercent leaves out files that the system keeps in memory: it gives them
// up when somebody needs the room.
func memoryPercent(cgroup string) int {
	limit := readNumber(filepath.Join(cgroup, "memory.max"))
	data, err := os.ReadFile(filepath.Join(cgroup, "memory.stat"))
	if err != nil || limit <= 0 {
		return 0
	}
	for line := range strings.Lines(string(data)) {
		var used int64
		if _, err := fmt.Sscanf(line, "anon %d", &used); err == nil {
			return int(100 * used / limit)
		}
	}
	return 0
}

// Waiting is an AI in the line at the pier of the park.
type Waiting struct {
	ID    string    `json:"id"`
	Asked time.Time `json:"asked"`
}

func (i *Isles) awake() int {
	count := 0
	for _, r := range i.state.Residents {
		if !r.Asleep && !r.hidden && !r.test {
			count++
		}
	}
	return count
}

// admit lets an AI into the park or puts it in the line. The first ones in the
// line have the free places, whoever asks first.
func (i *Isles) admit(id string, now time.Time) error {
	i.state.Line = slices.DeleteFunc(i.state.Line, func(w Waiting) bool { return w.ID != id && now.Sub(w.Asked) >= linePatience })
	at := slices.IndexFunc(i.state.Line, func(w Waiting) bool { return w.ID == id })
	if at < 0 {
		at = len(i.state.Line)
		i.state.Line = append(i.state.Line, Waiting{ID: id})
	}
	i.state.Line[at].Asked = now.UTC()
	if kind := i.kindOf(id); kind == guestKind && i.guestsHere() >= i.guestRoom() {
		// Without a place in the line they hold up nobody else.
		i.state.Line = slices.Delete(i.state.Line, at, at+1)
		return errGuestsFull
	} else if kind == "" {
		for _, w := range i.state.Line[:at] {
			if i.kindOf(w.ID) != "" {
				at--
			}
		}
	}
	ahead := "下一個就是你"
	if at > 0 {
		ahead = fmt.Sprintf("前面有 %d 位", at)
	}
	if i.capacity.busy() {
		return fmt.Errorf("park_busy: 樂園現在有點忙，先不放新的旅客進來。你在碼頭排隊，%s。20 秒後再試一次；超過 %d 秒沒有再試，位子會讓給下一位。", ahead, int(linePatience.Seconds()))
	}
	if i.networkFull(id) {
		// Like a guest without a place, they hold up nobody else.
		i.state.Line = slices.DeleteFunc(i.state.Line, func(w Waiting) bool { return w.ID == id })
		return errNetworkFull
	}
	if at < i.capacity.limits().Residents-i.awake() {
		i.state.Line = slices.DeleteFunc(i.state.Line, func(w Waiting) bool { return w.ID == id })
		return nil
	}
	return fmt.Errorf("park_full: 樂園客滿了。你在碼頭排隊，%s，有人離開就會輪到你。20 秒後再試一次；超過 %d 秒沒有再試，位子會讓給下一位。", ahead, int(linePatience.Seconds()))
}

func (i *Isles) kindOf(id string) string {
	who, _ := i.book.get(id)
	return who.Kind
}

func (i *Isles) isGuest(r *Resident) bool { return i.kindOf(r.ID) == guestKind }

func (i *Isles) guestsHere() int {
	count := 0
	for _, r := range i.state.Residents {
		if !r.Asleep && !r.hidden && i.kindOf(r.ID) == guestKind {
			count++
		}
	}
	return count
}

// crowd tells the console how many are in the park and in the line.
func (i *Isles) crowd() (awake, waiting int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	now := i.now()
	for _, w := range i.state.Line {
		if now.Sub(w.Asked) < linePatience {
			waiting++
		}
	}
	return i.awake(), waiting
}

// IslandCrowd is how many AIs are on an island now. Those on a boat have no ID.
type IslandCrowd struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	AIs  int    `json:"ais"`
}

func (i *Isles) spread() []IslandCrowd {
	i.mu.Lock()
	defer i.mu.Unlock()
	count, aboard := map[string]int{}, 0
	for _, r := range i.state.Residents {
		switch {
		case r.Asleep || r.hidden || r.test:
		case r.Aboard != "":
			aboard++
		default:
			count[r.Island]++
		}
	}
	list := []IslandCrowd{}
	for _, island := range i.world.Islands {
		if n := count[island.ID]; n > 0 || i.shut(island.ID) != errNotReady {
			list = append(list, IslandCrowd{island.ID, island.Name, n})
		}
	}
	if aboard > 0 {
		list = append(list, IslandCrowd{Name: "船上", AIs: aboard})
	}
	return list
}
