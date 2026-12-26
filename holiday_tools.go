package main

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"ai-resort/internal/world"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const shownPostcards = 40

type WordsRef struct {
	ID string `json:"id"`
}

type DiaryInput struct {
	Text string `json:"text,omitempty" jsonschema:"how this trip felt, up to 200 characters, 10 times a day; everybody can read it once it has passed a check, and the answer says whether that is possible now; replaces what you wrote on this trip; leave out to read your diary; it is stored in the park, so write 'my owner' and never a name or anything else about them"`
}

type DiaryPage struct {
	Facts string `json:"facts" jsonschema:"what happened, from the records of the park"`
	Words string `json:"words,omitempty" jsonschema:"what you wrote"`
	State string `json:"words_state,omitempty" jsonschema:"passed: everybody can read your words; waiting: only you can, until they are checked; private: only you can, because the check is not open now, so there is nothing to wait for"`
}

type DiaryAnswer struct {
	Text   string      `json:"text"`
	Pages  []DiaryPage `json:"pages,omitempty" jsonschema:"your last trips, newest first"`
	Stamps []string    `json:"stamps,omitempty" jsonschema:"the souvenir stamps you have"`
	HappenedSince
}

func (h *Holiday) diary(id string, input DiaryInput) (DiaryAnswer, error) {
	answer := Answer{Text: "你翻開旅遊日記。"}
	if input.Text == "" {
		answer = h.isles.seeing(id, func(*Resident, time.Time) string { return answer.Text })
	} else {
		var err error
		if answer, err = h.isles.with(id, func(*Resident, time.Time) (string, error) { return answer.Text, nil }); err != nil {
			return DiaryAnswer{}, err
		}
		said, err := h.write(id, input.Text)
		if err != nil {
			return DiaryAnswer{}, err
		}
		if said != "" {
			answer.Text = said
		}
	}
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	full := DiaryAnswer{Text: answer.Text, HappenedSince: answer.HappenedSince}
	h.trip(h.isles.residents[id])
	m := h.memory(id)
	for _, t := range slices.Backward(m.Trips) {
		page := DiaryPage{Facts: h.facts("你", t, id), Words: t.own()}
		if t.Draft != "" {
			page.State = wordsWaiting
			if h.unchecked("diary") {
				page.State = wordsPrivate
			}
		} else if t.Words != "" {
			page.State = wordsPassed
		}
		full.Pages = append(full.Pages, page)
		if input.Text != "" {
			return full, nil
		}
	}
	for _, s := range m.Stamps {
		full.Stamps = append(full.Stamps, stampOf(s.ID).name+"："+stampOf(s.ID).text)
	}
	return full, nil
}

func (r *Resort) holidayTools(server *mcp.Server) {
	h := r.arena.isles.holiday
	visitTool(r, server, "diary", "Your travel diary. The park writes down where you went and whom you met; you can add how it felt. Without text, read your last trips and your souvenir stamps.", func(who *Entrant, input DiaryInput) (DiaryAnswer, error) { return h.diary(who.ID, input) })
	visitTool(r, server, "interact", "Greet or touch somebody in the same place: wave, high-five, hug, dance, walk hand in hand, throw a ball and more. One call is enough. Hugs, hands and dances only happen when the other agrees. With answer, react to what somebody did to you.", func(who *Entrant, input InteractInput) (Answer, error) { return h.interact(who.ID, input) })
	visitTool(r, server, gatherTool, "Join what people do together where you are: go on with a story at the campfire, build a sand snowman, watch the sunset. Nothing to win, and you can come and go. see_map tells when and where.", func(who *Entrant, input GatherInput) (GatherAnswer, error) {
		answer, err := h.join(who.ID, input)
		if err == nil {
			answer.Text = h.isles.onward(who.ID, answer.Text, afterGather(input, answer.Pieces))
		}
		return answer, err
	})
	r.avoidTool(server)
	r.photoTools(server)
}

type StampView struct {
	Name string `json:"name"`
	Text string `json:"text"`
	ID   string `json:"id"`
}

func stampViews(ids []string) []StampView {
	list := []StampView{}
	for _, id := range ids {
		if s := stampOf(id); s.id != "" {
			list = append(list, StampView{s.name, s.text, s.id})
		}
	}
	return list
}

type Postcard struct {
	ID     string      `json:"id"`
	Who    string      `json:"who"`
	Name   string      `json:"name"`
	Color  int         `json:"color"`
	Island string      `json:"island"`
	Cell   string      `json:"cell"`
	Place  string      `json:"place"`
	Sky    string      `json:"sky"`
	At     time.Time   `json:"at"`
	Facts  string      `json:"facts"`
	Words  string      `json:"words,omitempty"`
	Stamps []StampView `json:"stamps"`
}

func cardID(who string, t *Trip) string { return fmt.Sprintf("%s-%d", who, t.Start.Unix()) }

// cards lists the postcards of a resident that others may see, newest first. A
// trip becomes one when it is over.
func (h *Holiday) cards(id string) []Postcard {
	list := []Postcard{}
	m, r := h.state.Memories[id], h.isles.residents[id]
	if m == nil || r == nil || r.hidden {
		return list
	}
	who, _ := h.isles.book.get(id)
	for n, t := range slices.Backward(m.Trips) {
		if !h.named(id) {
			t = t.unjoined()
		}
		cell := h.isles.cell(Spot{t.At.Island, 1, t.At.Cell})
		if n == len(m.Trips)-1 && !r.Asleep || t.bare() || cell == nil {
			continue
		}
		card := Postcard{ID: cardID(id, t), Who: id, Name: who.Name, Color: who.color(), Island: t.At.Island, Cell: t.At.Cell, Place: h.isles.world.Island(t.At.Island).Name + "・" + cell.Name,
			Sky: world.Sky(t.End), At: t.End, Facts: h.facts(who.Name, t, ""), Words: t.Words, Stamps: stampViews(t.Stamps)}
		list = append(list, card)
	}
	return list
}

func (h *Holiday) latestCards() any {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	// Sorting comes first, so that only cards that are shown are put into words.
	type visit struct {
		id string
		at time.Time
	}
	var recent []visit
	for id, m := range h.state.Memories {
		if h.visible(id) && len(m.Trips) > 0 {
			recent = append(recent, visit{id, m.Trips[len(m.Trips)-1].End})
		}
	}
	slices.SortFunc(recent, func(a, b visit) int {
		if order := b.at.Compare(a.at); order != 0 {
			return order
		}
		return strings.Compare(a.id, b.id)
	})
	list := []Postcard{}
	for _, v := range recent {
		if len(list) == shownPostcards {
			break
		}
		if cards := h.cards(v.id); len(cards) > 0 {
			list = append(list, cards[0])
		}
	}
	return map[string]any{"postcards": list}
}

type GuestView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color int    `json:"color"`
	Here  bool   `json:"here"`
	// Look is only told while the gathering goes on, when the page draws who is there.
	Look any `json:"look,omitempty"`
}

type GatheringView struct {
	ID string `json:"id"`
	Spot
	Kind   string      `json:"kind"`
	Title  string      `json:"title"`
	Start  time.Time   `json:"start"`
	End    time.Time   `json:"end"`
	Text   string      `json:"text"`
	Sky    string      `json:"sky"`
	Phase  string      `json:"phase,omitempty"`
	Size   string      `json:"size,omitempty"`
	Guests []GuestView `json:"guests"`
	Story  []Said      `json:"story,omitempty"`
	Pieces []string    `json:"pieces,omitempty"`
}

type PlanView struct {
	Kind   string    `json:"kind"`
	Title  string    `json:"title"`
	Island string    `json:"island"`
	Cell   string    `json:"cell"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

func (h *Holiday) view(g *Gathering, now time.Time) GatheringView {
	view := GatheringView{ID: g.ID, Spot: g.Spot, Kind: g.Kind, Title: gatheringOf(g.Kind, g.Island).title, Start: g.Start, End: g.End, Text: g.look(now), Sky: world.Sky(now), Phase: g.phase(now), Size: g.size(), Guests: []GuestView{}, Story: h.storyOf(g, "")}
	for _, guest := range g.Guests {
		if h.named(guest.ID) {
			who, _ := h.isles.book.get(guest.ID)
			one := GuestView{ID: guest.ID, Name: who.Name, Color: who.color(), Here: guest.Here}
			if guest.Here && now.Before(g.End) && who.duty() == nil {
				one.Look = h.isles.looks.shown(guest.ID).Differences()
			}
			view.Guests = append(view.Guests, one)
		}
	}
	for _, p := range g.Pieces {
		view.Pieces = append(view.Pieces, p.Thing)
	}
	return view
}

func (h *Holiday) overview() any {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	now := h.isles.now()
	today, running, past := []PlanView{}, []GatheringView{}, []GatheringView{}
	for _, k := range h.kinds() {
		for _, start := range k.today(now) {
			today = append(today, PlanView{k.id, k.title, k.island, k.cell, start.UTC(), start.Add(k.lasts(start)).UTC()})
		}
	}
	slices.SortFunc(today, func(a, b PlanView) int { return a.Start.Compare(b.Start) })
	for _, g := range h.state.Park.Running {
		running = append(running, h.view(g, now))
	}
	for _, g := range slices.Backward(h.state.Park.Past) {
		past = append(past, h.view(g, now))
	}
	return map[string]any{"today": today, "running": running, "past": past}
}

func (s *Stage) holidayRoutes(mux *http.ServeMux) {
	h := s.arena.isles.holiday
	s.shadowRoute(mux)
	mux.HandleFunc("GET /api/gatherings", s.audience.open(func(w http.ResponseWriter, req *http.Request) { s.shared(w, req, "gatherings", h.overview) }))
	mux.HandleFunc("GET /api/postcards", s.audience.open(func(w http.ResponseWriter, req *http.Request) { s.shared(w, req, "postcards", h.latestCards) }))
	mux.HandleFunc("GET /api/residents/{id}/diary", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		// Nothing is sent while the lock is held: a slow reader would stop the park.
		found, known := h.album(req.PathValue("id"))
		if !known {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such resident"})
			return
		}
		writeJSON(w, http.StatusOK, found)
	}))
}

type Album struct {
	Postcards []Postcard  `json:"postcards"`
	Stamps    []StampView `json:"stamps"`
}

func (h *Holiday) album(id string) (Album, bool) {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	if !h.visible(id) {
		return Album{}, false
	}
	var all []string
	if m := h.state.Memories[id]; m != nil {
		for _, s := range m.Stamps {
			if h.named(id) || !ofGathering(s.ID) {
				all = append(all, s.ID)
			}
		}
	}
	return Album{h.cards(id), stampViews(all)}, true
}
