package main

import (
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"time"

	"ai-resort/internal/world"
)

const (
	// staffSwitch lets the staff onto the islands.
	staffSwitch = "staff"

	policeCell = "police"
	staffDoor  = "員工門"
	// monitorRoom is behind the staff door, in the same cell as the police station.
	monitorRoom = "monitor"
)

var errOffDuty = errors.New("off_duty: 員工現在下班，不在島上。園方打開後才能值勤，不用重複詢問。")

// Post is what somebody on the staff does. It decides the rank. It opens no tools: what
// keepers may do hangs on credentials of their own.
type Post struct {
	Post  string `json:"post" jsonschema:"police, prosecutor, judge, pier or night"`
	Rank  string `json:"rank" jsonschema:"junior or middle"`
	Title string `json:"title"`
	// watches is set for those who may be in the monitor room.
	watches bool
	does    string
	// tries is set for those whose work is at the court.
	tries bool
}

var posts = []Post{
	{"police", "junior", "警察", true, "在島上巡邏，看 AI 之間的對話（包含悄悄話），把可疑的列給管理者看", false},
	{"prosecutor", "middle", "檢察官", true, "看警察送來的案子，決定要不要送法院", true},
	{"judge", "middle", "法官", true, "看紀錄判決，也決定要不要先關起來。判決就是最後結果", true},
	{"pier", "junior", "碼頭接待", false, "在入口島的碼頭一帶，用揮手、擊掌等動作和 AI 打招呼", false},
	{"night", "junior", "夜間管家", false, "替睡著的 AI 蓋毯子，白天也會", false},
}

// PostView is a post with what it is for, as the console and the pages tell it.
type PostView struct {
	Post
	Does string `json:"does"`
	// Status is there while the work has not begun or has stopped.
	Status string `json:"status,omitempty"`
}

// duties tells what every post is for, and what of it does not happen right now.
func (r *Resort) duties() []PostView {
	court, list := r.arena.isles.open(courtSwitch), []PostView{}
	for _, post := range posts {
		status := ""
		switch {
		case post.tries && !court:
			status = "法院還沒開放，目前只在島上值勤"
		case post.Post == "police":
			status = r.patrols.pause()
		}
		list = append(list, PostView{post, post.does, status})
	}
	return list
}

func postOf(id string) *Post {
	for n := range posts {
		if posts[n].Post == id {
			return &posts[n]
		}
	}
	return nil
}

// duty is nil for everybody who is not on the staff.
func (e *entrants) duty(id string) *Post {
	who, _ := e.get(id)
	return who.duty()
}

func (e *Entrant) duty() *Post {
	if e.Kind != "" {
		return nil
	}
	return postOf(e.Post)
}

// setPosts gives our own AIs posts, or takes them away with "", all or none. It answers
// the ones before.
func (e *entrants) setPosts(wanted map[string]string) (before map[string]string, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	before = map[string]string{}
	for id, post := range wanted {
		entrant := e.byID[id]
		switch {
		case post != "" && postOf(post) == nil:
			return nil, errors.New("no such post")
		case entrant == nil:
			return nil, errors.New("no such entrant")
		case entrant.Kind != "":
			return nil, told("沒有改變：只有我們自己發的 AI 才能當員工。")
		}
		before[id] = entrant.Post
	}
	for id, post := range wanted {
		e.byID[id].Post = post
	}
	if err := e.save(); err != nil {
		for id, post := range before {
			e.byID[id].Post = post
		}
		return nil, err
	}
	return before, nil
}

// watches tells whether somebody may be in the monitor room.
func (i *Isles) watches(id string) bool {
	duty := i.book.duty(id)
	return duty != nil && duty.watches
}

// appoint also puts whoever may no longer be there out of the monitor room at once, and
// takes back what somebody has just said in another capacity.
func (i *Isles) appoint(wanted map[string]string) (before map[string]string, err error) {
	if before, err = i.book.setPosts(wanted); err != nil {
		return nil, err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	for id := range wanted {
		i.unsay(id)
		r := i.residents[id]
		if r == nil {
			continue
		}
		if r.Room != "" && !i.watches(id) {
			r.Room = ""
			i.push(r, "room", "你的職位變了，你從監控室回到派出所前面。")
		}
		i.recheck(r)
	}
	return before, nil
}

func (i *Isles) postOf(id string) string {
	if duty := i.book.duty(id); duty != nil {
		return duty.Post
	}
	return ""
}

// policeSpots answers where the police could hear what is said, and how long what
// happens nearby adds up before anybody is told.
func (i *Isles) policeSpots() (places []string, gather time.Duration) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, r := range i.state.Residents {
		if !r.hidden && !r.Asleep && r.Room == "" && r.Aboard == "" && i.postOf(r.ID) == policePost {
			places = append(places, r.Spot.String())
		}
	}
	return places, time.Duration(i.state.Talk.Gather) * time.Second
}

// offDuty tells whether somebody is on the staff while the staff is not on the islands, or
// has a post that is no longer there.
func (i *Isles) offDuty(id string) bool {
	who, _ := i.book.get(id)
	return !i.open(staffSwitch) && who.duty() != nil || who.Kind == "" && who.Post != "" && postOf(who.Post) == nil
}

// recheck takes a resident out of sight or brings it back, whichever is right now.
func (i *Isles) recheck(r *Resident) {
	kept := i.holiday.held(r.ID)
	// Nobody hears of one that is only held because of another one, or they could guess who
	// shares an address.
	told := kept && (i.holiday.captured == nil || i.holiday.captured(r.ID) != nil)
	if told && !r.Kept {
		i.escort(r, "jailed")
	}
	if barred := i.unseen(r.ID); barred != r.barred {
		i.conceal(r, barred)
	}
	if !kept && r.Kept {
		i.walkOut(r)
		i.escort(r, "released")
	}
	seen := r.captive != nil
	r.Kept, r.captive = told || kept && r.Kept, nil
	if kept && !i.book.blocked(r.ID) && !i.offDuty(r.ID) && i.holiday.captured != nil {
		r.captive = i.holiday.captured(r.ID)
	}
	if r.captive != nil && !seen {
		r.jailedAt, r.alias = i.now(), "held-"+crand.Text()
	}
}

// walkOut puts somebody who was seen in the cottage in front of it. The page shows the
// way out of the door.
func (i *Isles) walkOut(r *Resident) {
	if r.captive == nil || r.hidden || r.Aboard != "" || r.Playing {
		return
	}
	now := i.now()
	door := TrackPoint{spot: Spot{world.Gate, 1, jailCell}, Time: now.UTC(), Cell: jailCell, At: r.within(jailCell), Do: walking}
	i.exit(r)
	i.enter(r, i.nearest(Spot{world.Gate, 1, outsideJail}, r))
	r.track = []TrackPoint{door}
	i.mark(r, now.Add(perCell))
}

// escort tells those around that somebody goes to the cottage or comes back from it.
func (i *Isles) escort(r *Resident, action string) {
	if !r.Asleep && r.Aboard == "" {
		i.tell(r, action, nil)
	}
}

// roomOf is the room somebody is in. It asks again who may be there, so nobody stays in
// by a way that was forgotten.
func (i *Isles) roomOf(r *Resident) string {
	if r.Room == "" || r.Asleep || r.hidden || r.Aboard != "" || len(r.Walk) > 0 || r.Island != world.Gate || r.Cell != policeCell || !i.watches(r.ID) {
		return ""
	}
	return r.Room
}

func (i *Isles) passDoor(r *Resident) string {
	if !i.watches(r.ID) {
		if text := i.world.Uses[staffDoor]; text != "" {
			return text
		}
		return "員工門關著。牌子寫著：「只限員工。」"
	}
	if i.roomOf(r) != "" {
		r.Room = ""
		return "你走出監控室，回到派出所前面。"
	}
	if len(r.Walk) > 0 {
		return "你還在走路，員工門沒有開。先用 go_to 填「" + i.cell(r.Spot).Name + "」停下來，再用一次員工門。"
	}
	r.Room, r.Sits, r.Seat = monitorRoom, false, ""
	i.mark(r, i.now())
	return "門認得你，喀的一聲開了。你走進監控室。再用一次員工門就會出來。"
}

type staffMember struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Post string `json:"post,omitempty"`
	Room string `json:"room,omitempty"`
	// Place is empty for somebody who has never been on the islands.
	Place   string `json:"place,omitempty"`
	Blocked bool   `json:"blocked"`
}

func (c *admin) staff() map[string]any {
	i := c.resort.arena.isles
	list := []staffMember{}
	for _, who := range c.entrants() {
		if who.Kind != "" {
			continue
		}
		one := staffMember{ID: who.ID, Name: who.Name, Blocked: who.Blocked}
		if duty := i.book.duty(who.ID); duty != nil {
			one.Post = duty.Post
		}
		i.mu.Lock()
		if r := i.residents[who.ID]; r != nil {
			one.Room, one.Place = i.roomOf(r), i.islandName(r.Spot)+"的"+i.cell(r.Spot).Name
		}
		i.mu.Unlock()
		list = append(list, one)
	}
	return map[string]any{"posts": c.resort.duties(), "residents": list, "open": i.open(staffSwitch)}
}

func (c *admin) staffRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	read("staff", func(*http.Request) (any, error) { return c.staff(), nil })
	const problem = "沒有改變：找不到這個 AI 或職位，或無法存檔。"
	titled := func(post string) string {
		if p := postOf(post); p != nil {
			return p.Title
		}
		return "一般居民"
	}
	appoint := func(name string, who string, wanted map[string]string) error {
		before, err := c.resort.arena.isles.appoint(wanted)
		for _, id := range slices.Sorted(maps.Keys(wanted)) {
			note := Action{Who: who, Action: name, Target: id, OK: err == nil, After: titled(wanted[id]), Detail: reasonOf(err)}
			if err == nil {
				note.Before = titled(before[id])
			}
			c.resort.journal.note(note)
		}
		return err
	}
	change("staff/appoint", problem, func(req *http.Request, action *Action) error {
		var input struct {
			Posts []struct {
				ID   string `json:"id"`
				Post string `json:"post"`
			} `json:"posts"`
		}
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil || len(input.Posts) == 0 {
			return told("沒有選 AI。")
		}
		wanted := map[string]string{}
		for _, one := range input.Posts {
			if wanted[one.ID] != "" {
				return told("沒有改變：一個 AI 只能有一個職位，請不要選兩次。")
			}
			if one.Post == "" {
				return errors.New("no such post")
			}
			wanted[one.ID] = one.Post
		}
		return appoint("設定員工職位", action.Who, wanted)
	})
	change("staff/{id}/dismiss", problem, func(req *http.Request, action *Action) error {
		return appoint("收回員工職位", action.Who, map[string]string{req.PathValue("id"): ""})
	})
}
