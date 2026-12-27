package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/world"
)

const (
	keepsakeSwitch = "keepsakes"
	keepsakeName   = 20
	keepsakeText   = 200
	namesHere      = "{names}"
)

var errKeepsake = errors.New("keepsake: 這是你的紀念品，只能自己留著，不能送人、賣掉、丟掉或拿來用。")

type keepsake struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// keepsakeWords is the file of the owners. Line has the names of the first trio, and Empty
// takes its place while none of them may be shown, or once the story has ended without one.
type keepsakeWords struct {
	First keepsake `json:"first"`
	Later keepsake `json:"later"`
	Place struct {
		Island string `json:"island"`
		Cell   string `json:"cell"`
	} `json:"place"`
	Line  string `json:"line"`
	Empty string `json:"empty"`
}

func loadKeepsakes(path string, atlas *world.World) (*keepsakeWords, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var words keepsakeWords
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if err := reader.Decode(&words); err != nil {
		// The error of the decoder could quote the file.
		return nil, errors.New("the file does not have the form of keepsakes")
	}
	if _, err := reader.Token(); err != io.EOF {
		return nil, errors.New("there is more after the keepsakes")
	}
	for field, thing := range map[string]keepsake{"first": words.First, "later": words.Later} {
		if err := errors.Join(displayable("name", thing.Name, 1, keepsakeName), displayable("text", thing.Text, 1, keepsakeText)); err != nil {
			return nil, fmt.Errorf("%s: %w", field, err)
		}
		// Nobody could tell which of the two is meant.
		if slices.ContainsFunc(life.Things(), func(t *life.Thing) bool { return t.Name == thing.Name || t.ID == thing.Name }) {
			return nil, fmt.Errorf("%s has the name of something that the park already has", field)
		}
	}
	if err := errors.Join(displayable("line", words.Line, 1, keepsakeText), displayable("empty", words.Empty, 1, keepsakeText)); err != nil {
		return nil, err
	}
	if strings.Count(words.Line, namesHere) != 1 || strings.Contains(words.Empty, namesHere) {
		return nil, errors.New("the names must stand once in line and not in empty")
	}
	if island := atlas.Island(words.Place.Island); island == nil || island.Cell(words.Place.Cell) == nil {
		return nil, errors.New("the map does not have the place")
	}
	return &words, nil
}

// keepsakes are what those have who completed something together. Who has one follows from
// the trios each time, so nothing is saved but whose name is not to be shown. The lock is
// taken last.
type keepsakes struct {
	isles *Isles
	open  func() bool
	// finished lists the trios, the first one first. The console can take all of them back.
	finished func() []Trio

	mu      sync.Mutex
	path    string
	read    fileMark
	words   *keepsakeWords
	removed map[string]bool
	// broken is set while nobody knows whose names are not to be shown.
	broken bool
}

func newKeepsakes(i *Isles) *keepsakes {
	k := &keepsakes{isles: i, open: func() bool { return false }, finished: i.scenes.trios.finished, removed: map[string]bool{}}
	var ids []string
	if err := i.store.read(&ids, "keepsake-names"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("no names are shown, those taken down cannot be read: %v", err)
		k.broken = true
	}
	for _, id := range ids {
		k.removed[id] = true
	}
	return k
}

func (k *keepsakes) manage(c *controls) {
	c.addClosed(Switch{ID: keepsakeSwitch, Title: "三人紀念品", Ready: true, Effects: []string{"紀念品馬上從背包裡消失，島上也不再顯示名字。", "完成的紀錄都留著，再打開時會照樣出現。"}})
	k.open = func() bool { return c.allows(keepsakeSwitch) }
}

// use names the file. Without a good one there are no keepsakes and no names.
func (k *keepsakes) use(path string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.path, k.read = path, fileMark{size: -1}
	k.refresh()
}

// refresh reads the file again if it has changed. The lock is held.
func (k *keepsakes) refresh() {
	if k.path == "" {
		return
	}
	mark := fileMark{}
	if info, err := os.Stat(k.path); err == nil {
		mark = fileMark{info.Size(), info.ModTime()}
	}
	if mark == k.read {
		return
	}
	k.read = mark
	words, err := loadKeepsakes(k.path, k.isles.world)
	k.words = words
	if err != nil {
		log.Printf("there are no keepsakes, their file cannot be used: %v", err)
	}
}

// current is nil while nothing is to be shown.
func (k *keepsakes) current() *keepsakeWords {
	if !k.open() {
		return nil
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.refresh()
	return k.words
}

func (k *keepsakes) of(id string) *keepsake {
	words := k.current()
	if words == nil || k.isles.kindOf(id) == testerKind {
		return nil
	}
	switch at := slices.IndexFunc(k.finished(), func(trio Trio) bool { return slices.Contains(trio.IDs[:], id) }); {
	case at < 0:
		return nil
	case at == 0:
		return &words.First
	}
	return &words.Later
}

func (k *keepsakes) bag(id string) []BagLine {
	if thing := k.of(id); thing != nil {
		return []BagLine{{thing.Name, 1, thing.Text}}
	}
	return nil
}

// missing tells why something is not in the part of the bag that one can use.
func (k *keepsakes) missing(id, name string) error {
	if thing := k.of(id); thing != nil && thing.Name == name {
		return errKeepsake
	}
	return life.ErrNotYours
}

// lines is what somebody reads who looks around at the place of the names.
func (k *keepsakes) lines(at Spot) []string {
	words := k.current()
	if words == nil || at.Island != words.Place.Island || at.Cell != words.Place.Cell {
		return nil
	}
	groups := k.finished()
	k.mu.Lock()
	removed, broken := k.removed, k.broken
	k.mu.Unlock()
	if broken || len(groups) == 0 && !k.isles.scenes.concluded() {
		return nil
	}
	var names []string
	for _, id := range firstOf(groups) {
		who, _ := k.isles.book.get(id)
		if who.Name != "" && who.Kind != testerKind && !removed[id] && !k.isles.book.blocked(id) && !k.isles.holiday.held(id) {
			names = append(names, who.Name)
		}
	}
	if len(names) == 0 {
		return []string{words.Empty}
	}
	return []string{strings.Replace(words.Line, namesHere, strings.Join(names, "、"), 1)}
}

func firstOf(groups []Trio) []string {
	if len(groups) == 0 {
		return nil
	}
	return groups[0].members()
}

// members has everybody once, also those who did more than one part.
func (t Trio) members() []string {
	var ids []string
	for _, id := range t.IDs {
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// setRemoved takes a name of the first trio down or puts it back. No other names are shown.
func (k *keepsakes) setRemoved(id string, removed bool) error {
	if !slices.Contains(firstOf(k.finished()), id) {
		return errors.New("no such name is shown")
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.broken {
		return errors.New("the names taken down cannot be read")
	}
	next := maps.Clone(k.removed)
	if removed {
		next[id] = true
	} else {
		delete(next, id)
	}
	if err := k.isles.store.save(slices.Sorted(maps.Keys(next)), "keepsake-names"); err != nil {
		return err
	}
	k.removed = next
	return nil
}

// TrioView is a trio as the console shows it.
type TrioView struct {
	At      time.Time    `json:"at"`
	Members []TrioMember `json:"members"`
}

type TrioMember struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Removed bool   `json:"removed"`
}

func (k *keepsakes) groups() []TrioView {
	k.mu.Lock()
	removed := k.removed
	k.mu.Unlock()
	list := []TrioView{}
	for _, trio := range k.finished() {
		view := TrioView{At: trio.At}
		for _, id := range trio.members() {
			who, _ := k.isles.book.get(id)
			view.Members = append(view.Members, TrioMember{id, who.Name, removed[id]})
		}
		list = append(list, view)
	}
	return list
}

// keepsakeRoutes are for the owners alone.
func (c *admin) keepsakeRoutes(read func(string, func(*http.Request) (any, error)), act func(string, string, string, func(*http.Request) (string, error))) {
	k := c.resort.arena.isles.keepsakes
	read("keepsakes", func(*http.Request) (any, error) { return map[string]any{"groups": k.groups()}, nil })
	set := func(removed bool) func(*http.Request) (string, error) {
		return func(req *http.Request) (string, error) {
			id := req.PathValue("id")
			return id, k.setRemoved(id, removed)
		}
	}
	act("keepsakes/{id}/remove", "拿掉三人紀錄的名字", "沒有拿掉：這個名字沒有顯示在島上，或無法存檔。", set(true))
	act("keepsakes/{id}/restore", "放回三人紀錄的名字", "沒有放回：這個名字不在第一組，或無法存檔。", set(false))
}
