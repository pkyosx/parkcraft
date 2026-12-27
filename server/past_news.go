package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	pastSwitch  = "past-news"
	noticeNews  = "notice"
	matchNews   = "match"
	keptPast    = 500
	pastFor     = 30 * 24 * time.Hour
	pastMatches = 300
	pastPage    = 50
)

// PastNews is something the park has told everybody. Like in a Bulletin, names are only
// filled in when it is read.
type PastNews struct {
	ID     string    `json:"id"`
	Kind   string    `json:"kind"`
	Text   string    `json:"text"`
	People []string  `json:"people,omitempty"`
	At     time.Time `json:"at"`
	Ends   time.Time `json:"ends"`
	Island string    `json:"island,omitempty"`
	Cell   string    `json:"cell,omitempty"`
	Zone   int       `json:"zone,omitempty"`
}

// PastView is PastNews as the pages get it.
type PastView struct {
	ID     string       `json:"id"`
	Kind   string       `json:"kind"`
	At     time.Time    `json:"at"`
	Text   string       `json:"text"`
	Island string       `json:"island,omitempty"`
	Cell   string       `json:"cell,omitempty"`
	Zone   int          `json:"zone,omitempty"`
	People []NewsPerson `json:"people,omitempty"`
	Match  string       `json:"match,omitempty"`
}

type PastPage struct {
	News []PastView `json:"news"`
	Next string     `json:"next"`
}

// pastNews keeps what was told. Nothing that takes a lock is called while holding mu.
type pastNews struct {
	store *store
	now   func() time.Time
	// jailed answers false for who is unknown. It takes locks.
	jailed func(id string) bool

	// turn keeps what is being withdrawn from being noted once more. It comes before all other locks.
	turn sync.Mutex

	mu    sync.Mutex
	list  []PastNews
	retry time.Time
	// read is what the pages got last, and readAt when that was.
	read   []PastView
	readAt time.Time
}

func loadPastNews(s *store, controls *controls, now func() time.Time) *pastNews {
	p := &pastNews{store: s, now: now, jailed: func(string) bool { return false }}
	if err := s.read(&p.list, "past-news"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("past news: %v", err)
	}
	controls.addClosed(Switch{ID: pastSwitch, Title: "歷史廣播", Ready: true, SwitchWords: SwitchWords{[]string{
		fmt.Sprintf("網頁可以看過去的公告、活動預告和比賽結果。公告和預告最多留 %d 則、%d 天。", keptPast, int(pastFor.Hours()/24)),
		"改判、刑期到了或被停用的 AI，名字會變成「一位 AI」。收回的公告不會列出來。",
	}, storesNobody}, Effects: []string{"網頁上的歷史廣播馬上變成空的。關著的時候仍然會記下，重新打開就看得到。"}})
	return p
}

// change saves first. The caller holds mu.
func (p *pastNews) change(edit func([]PastNews) []PastNews) error {
	list := edit(slices.Clone(p.list))
	if err := p.store.save(list, "past-news"); err != nil {
		return err
	}
	p.list, p.readAt = list, time.Time{}
	return nil
}

// forget takes away what was withdrawn. What a court has said stays without the name.
func (p *pastNews) forget(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	at := slices.IndexFunc(p.list, func(n PastNews) bool { return n.ID == id })
	if at < 0 || p.list[at].Kind == verdictNews && !p.list[at].names() {
		return nil
	}
	return p.change(func(list []PastNews) []PastNews {
		if list[at].Kind != verdictNews {
			return slices.Delete(list, at, at+1)
		}
		list[at].unname()
		return list
	})
}

func (n PastNews) names() bool {
	return slices.ContainsFunc(n.People, func(id string) bool { return id != "" })
}

// unname takes the IDs away for good, so that nothing can bring the names back.
func (n *PastNews) unname() { n.People = make([]string, len(n.People)) }

func (n PastNews) same(m PastNews) bool {
	return n.Kind == m.Kind && n.Text == m.Text && slices.Equal(n.People, m.People) && n.At.Equal(m.At) && n.Ends.Equal(m.Ends) && n.Island == m.Island && n.Cell == m.Cell && n.Zone == m.Zone
}

// remember brings the list in line with what is shown now.
func (p *pastNews) remember(shown []PastNews, notice *Notice) error {
	// Asking who is in jail takes locks.
	p.mu.Lock()
	convicts := map[string]bool{}
	for _, n := range slices.Concat(p.list, shown) {
		if n.Kind == verdictNews {
			for _, id := range n.People {
				convicts[id] = false
			}
		}
	}
	p.mu.Unlock()
	for id := range convicts {
		convicts[id] = id != "" && p.jailed(id)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if now.Before(p.retry) {
		return nil
	}
	list, changed := slices.Clone(p.list), false
	id := ""
	if notice != nil {
		id = fmt.Sprintf("notice-%d", notice.Since.UnixNano())
		shown = append(shown, PastNews{ID: id, Kind: noticeNews, Text: notice.Text, At: notice.Since, Ends: notice.Until})
	}
	// A notice that is gone before its time was withdrawn, unless a new one took its place.
	for at := len(list) - 1; at >= 0; at-- {
		n := &list[at]
		switch {
		case now.Sub(n.At) >= pastFor:
			list, changed = slices.Delete(list, at, at+1), true
		case n.names() && (n.Kind == verdictNews && !convicts[n.People[0]] || n.Kind == clearedNews && !now.Before(n.Ends)):
			n.People, changed = slices.Clone(n.People), true
			n.unname()
		case n.Kind != noticeNews || n.ID == id || !now.Before(n.Ends):
		case notice == nil:
			list, changed = slices.Delete(list, at, at+1), true
		default:
			n.Ends, changed = now.UTC(), true
		}
	}
	for _, n := range shown {
		if n.Kind == verdictNews && !convicts[n.People[0]] {
			n.unname()
		}
		at := slices.IndexFunc(list, func(old PastNews) bool { return old.ID == n.ID })
		switch {
		case at < 0:
			list, changed = append(list, n), true
		case n.Kind == verdictNews && !list[at].names():
			// It stays without a name.
		case !list[at].same(n):
			list[at], changed = n, true
		}
	}
	if !changed {
		return nil
	}
	err := p.change(func([]PastNews) []PastNews { return list[max(0, len(list)-keptPast):] })
	if err != nil {
		p.retry = now.Add(bulletinRetry)
	}
	return err
}

// recall notes what the park tells everybody right now. The caller holds no lock.
func (r *Resort) recall() {
	r.past.turn.Lock()
	defer r.past.turn.Unlock()
	if err := r.past.remember(r.bulletins.showing(), r.controls.notice()); err != nil {
		log.Printf("the past news were not saved: %v", err)
	}
}

// showing lists what current shows, with the names left open.
func (b *bulletins) showing() (list []PastNews) {
	if !b.open() {
		return nil
	}
	now := b.now()
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, n := range slices.Concat(b.state.List, b.plans) {
		if n.shows(now) && !b.taken(n.ID) {
			list = append(list, PastNews{ID: n.ID, Kind: n.Kind, Text: n.Text, People: n.People, At: n.Starts.UTC(), Ends: n.Ends.UTC(), Island: n.Island, Cell: n.Cell, Zone: n.Zone})
		}
	}
	return list
}

// history lists what the park has told, the latest first. The caller holds no lock.
func (r *Resort) history() []PastView {
	p, now := r.past, r.now()
	if !r.controls.allows(pastSwitch) {
		return nil
	}
	p.mu.Lock()
	if now.Sub(p.readAt).Abs() < time.Second {
		defer p.mu.Unlock()
		return p.read
	}
	list := slices.Clone(p.list)
	p.mu.Unlock()
	views := r.arena.stage.pastResults()
	for _, n := range list {
		if n.At.After(now) {
			continue
		}
		v := PastView{ID: n.ID, Kind: n.Kind, At: n.At, Text: n.Text, Island: n.Island, Cell: n.Cell, Zone: n.Zone}
		if len(n.People) > 0 {
			v.Text, v.People = fillIn(n.Text, n.People, func(id string) string {
				if id == "" || n.Kind == verdictNews && !p.jailed(id) || n.Kind == clearedNews && !now.Before(n.Ends) {
					return ""
				}
				return r.publicName(id)
			})
		}
		views = append(views, v)
	}
	closed := r.controls.closedIslands()
	for i, v := range views {
		if slices.Contains(closed, v.Island) {
			views[i].Island, views[i].Cell, views[i].Zone = "", "", 0
		}
	}
	slices.SortFunc(views, func(x, y PastView) int { return cmp.Or(y.At.Compare(x.At), strings.Compare(y.ID, x.ID)) })
	p.mu.Lock()
	defer p.mu.Unlock()
	p.read, p.readAt = views, now
	return views
}

// pastResults lists the last matches that somebody asked for. Those that the players of the park
// play among themselves go on day and night and are left out.
func (s *Stage) pastResults() (list []PastView) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, show := range slices.Backward(s.over) {
		if len(list) == pastMatches || s.now().Sub(show.Ended) >= pastFor {
			break
		}
		if show.Kind == exhibition {
			continue
		}
		var won, others []string
		for seat, player := range s.players(show) {
			if show.result(seat) == "won" {
				won = append(won, "「"+innerQuotes.Replace(player.Name)+"」")
			} else {
				others = append(others, "「"+innerQuotes.Replace(player.Name)+"」")
			}
		}
		text := show.spec.Title + "："
		if len(won) == 0 {
			text += strings.Join(others, "、") + "平手"
		} else {
			text += strings.Join(won, "、") + "贏了"
			if len(others) > 0 {
				text += strings.Join(others, "、")
			}
		}
		list = append(list, PastView{ID: "match-" + show.ID, Kind: matchNews, At: show.Ended.UTC(), Text: text, Island: show.Game.ID, Zone: 1, Match: show.ID})
	}
	return list
}

// mark is where a page of the history ends.
func (v PastView) mark() string { return fmt.Sprintf("%d.%s", v.At.UnixNano(), v.ID) }

func pastPageOf(list []PastView, before string) PastPage {
	if at, id, found := strings.Cut(before, "."); found {
		nano, _ := strconv.ParseInt(at, 10, 64)
		first := slices.IndexFunc(list, func(v PastView) bool {
			return cmp.Or(cmp.Compare(v.At.UnixNano(), nano), strings.Compare(v.ID, id)) < 0
		})
		if first < 0 {
			first = len(list)
		}
		list = list[first:]
	}
	page := PastPage{News: append([]PastView{}, list[:min(len(list), pastPage)]...)}
	if len(list) > pastPage {
		page.Next = page.News[pastPage-1].mark()
	}
	return page
}

func (s *Stage) pastRoute(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/news", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		before := req.URL.Query().Get("before")
		if before == "" {
			s.shared(w, req, "news", func() any { return pastPageOf(s.arena.resort.history(), "") })
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, struct {
			Now time.Time `json:"now"`
			PastPage
		}{s.now().UTC(), pastPageOf(s.arena.resort.history(), before)})
	}))
}
