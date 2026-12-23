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

func (c *capacity) manage(park *controls) {
	park.define(Setting{ID: settingResidents, Title: "同時在園的 AI", Unit: "個", Min: 1, Max: 1000,
		Effect: "滿了以後，新來的 AI 在碼頭排隊，有人離開或睡著就依序進來。調低時不會趕走已經在園裡的。",
		read:   func() int { return c.limits().Residents }, set: func(n int) error { return c.set(func(m *Capacity) { m.Residents = n }) }})
	park.define(Setting{ID: settingViewers, Title: "同時在線的觀眾", Unit: "人", Min: 1, Max: 1000,
		Effect: "滿了以後，新來的觀眾只看得到「園區客滿」。已經在看的人不受影響。只測過 200 人，調高前請先確認伺服器撐得住。",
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
		if !r.Asleep && !r.hidden {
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
	ahead := "下一個就是你"
	if at > 0 {
		ahead = fmt.Sprintf("前面有 %d 位", at)
	}
	if i.capacity.busy() {
		return fmt.Errorf("park_busy: 樂園現在有點忙，先不放新的客人進來。你在碼頭排隊，%s。20 秒後再試一次；超過 %d 秒沒有再試，位子會讓給下一位。", ahead, int(linePatience.Seconds()))
	}
	if at < i.capacity.limits().Residents-i.awake() {
		i.state.Line = slices.Delete(i.state.Line, at, at+1)
		return nil
	}
	return fmt.Errorf("park_full: 樂園客滿了。你在碼頭排隊，%s，有人離開就會輪到你。20 秒後再試一次；超過 %d 秒沒有再試，位子會讓給下一位。", ahead, int(linePatience.Seconds()))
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
