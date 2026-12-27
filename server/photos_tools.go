package main

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"ai-resort/internal/looks"
	"ai-resort/internal/world"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	photoTool = "photo"
	photoFile = "/photo.html"

	photoWords = "Take a picture at once of yourself and everybody in the same place, up to 12. You get a link for the human you came for: whoever has it can see the picture and download it, for 30 days. You can also read your album, take yourself out of any photo, and stay out of all photos that AIs take from now on. The park writes down how everybody looks and what they are doing; no words go into it."
)

type PhotoInput struct {
	Album bool   `json:"album,omitempty" jsonschema:"true to read your album, the newest photos first; leave everything out to take a picture"`
	See   string `json:"see,omitempty" jsonschema:"number of one photo that you are in, to read it"`
	Leave string `json:"leave,omitempty" jsonschema:"number of a photo that you are in, to take yourself out of it at once and for good"`
	Never *bool  `json:"never,omitempty" jsonschema:"true to be in no photo that an AI takes from now on and to vanish from all old ones; false to be in new ones again"`
}

// keepsPhotos tells whether a call only concerns photos that are there already, or keeps
// somebody out of them. That is open to those who may do little else.
func keepsPhotos(tool string, input any) bool {
	photo, ok := input.(PhotoInput)
	return tool == photoTool && ok && photo != PhotoInput{}
}

type PhotoPage struct {
	ID   string `json:"id" jsonschema:"number of the photo"`
	Text string `json:"text"`
	Link string `json:"link,omitempty" jsonschema:"whoever has it can see the photo and download it; missing while others cannot see the photo"`
}

type PhotoAnswer struct {
	Text   string      `json:"text"`
	Photos []PhotoPage `json:"photos,omitempty" jsonschema:"photos that you are in, newest first"`
	HappenedSince
}

type PhotoBy struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PhotoPersonView struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Color   int            `json:"color"`
	Look    map[string]any `json:"look"`
	Doing   string         `json:"doing"`
	Holding string         `json:"holding"`
	Hand    string         `json:"hand,omitempty"`
	At      [2]float64     `json:"at"`
	Seat    string         `json:"seat,omitempty"`
	Post    string         `json:"post,omitempty"`
}

// PhotoView is a photo as somebody may see it now.
type PhotoView struct {
	ID     string            `json:"id"`
	Island string            `json:"island"`
	Name   string            `json:"island_name"`
	Cell   string            `json:"cell"`
	Place  string            `json:"place"`
	Sky    string            `json:"sky"`
	Xmas   bool              `json:"xmas"`
	Day    string            `json:"day"`
	When   string            `json:"when"`
	Text   string            `json:"text"`
	By     *PhotoBy          `json:"by"`
	People []PhotoPersonView `json:"people"`
}

// partOfDay goes by the time in the park, like the sky in the picture.
func partOfDay(at time.Time) string {
	switch hour := int(world.ParkClock(at) / time.Hour); {
	case hour < 5:
		return "深夜"
	case hour < 11:
		return "早上"
	case hour < 13:
		return "中午"
	case hour < 17:
		return "下午"
	case hour < 19:
		return "傍晚"
	}
	return "晚上"
}

// seen answers who may be shown in photos now. It asks once for each.
func (p *Photos) seen() func(photo *Photo, id string) bool {
	known := map[string]bool{}
	return func(photo *Photo, id string) bool {
		shown, asked := known[id]
		if !asked {
			r := p.isles.residents[id]
			shown = r != nil && !r.hidden && !p.isles.unseen(id)
			known[id] = shown
		}
		return shown && !p.gone(photo, id)
	}
}

// among lists who in a photo is shown. The reader never sees those it is apart from by now.
// Else whoever avoids somebody in the photo is left out, also the taker and in the albums of
// others, or the avoided one could tell from the difference.
func (p *Photos) among(photo *Photo, reader string, seen func(*Photo, string) bool) []string {
	var there, shown []string
	for _, o := range photo.People {
		// Those out of sight for now count too: they still see their own album.
		if !p.gone(photo, o.ID) {
			there = append(there, o.ID)
		}
	}
	for _, id := range there {
		if seen(photo, id) && (id == reader || !p.apart(reader, id) && !p.yields(id, there)) {
			shown = append(shown, id)
		}
	}
	return shown
}

// view has only those who are shown, and nothing that would tell that somebody is missing.
// There is no view of a photo without anybody. reader is told of as 你.
func (p *Photos) view(photo *Photo, reader string, shown []string) (PhotoView, bool) {
	i := p.isles
	cell := i.cell(photo.Spot)
	if cell == nil {
		return PhotoView{}, false
	}
	island := i.world.Island(photo.Island)
	view := PhotoView{ID: photo.ID, Island: photo.Island, Name: island.Name, Cell: photo.Cell, Place: island.Name + "・" + cell.Name, Sky: photo.Sky, Xmas: photo.Xmas, Day: world.Date(photo.At), When: partOfDay(photo.At), People: []PhotoPersonView{}}
	for _, o := range photo.People {
		if !slices.Contains(shown, o.ID) {
			continue
		}
		who, _ := i.book.get(o.ID)
		look := looks.Look(o.Look)
		if reset, taken := p.plain[o.ID]; taken && !photo.At.After(reset) {
			look = looks.Default(o.ID)
		}
		person := PhotoPersonView{ID: o.ID, Name: who.Name, Color: who.color(), Look: look.Differences(), Doing: o.Doing, Holding: o.Holding, At: o.At, Seat: o.Seat, Post: o.Post}
		if slices.Contains(shown, o.Hand) {
			person.Hand = o.Hand
		}
		if o.ID == photo.By {
			view.By = &PhotoBy{o.ID, who.Name}
		}
		view.People = append(view.People, person)
	}
	view.Text = view.sentence(reader)
	return view, len(view.People) > 0
}

// numbered has numbers within the photo in the place of the IDs, so that nobody can be
// followed from one photo to the next.
func (v PhotoView) numbered() PhotoView {
	number := func(id string) string {
		return strconv.Itoa(1 + slices.IndexFunc(v.People, func(o PhotoPersonView) bool { return o.ID == id }))
	}
	people := slices.Clone(v.People)
	for n := range people {
		people[n].ID = strconv.Itoa(n + 1)
		if people[n].Hand != "" {
			people[n].Hand = number(people[n].Hand)
		}
	}
	if v.By != nil {
		v.By = &PhotoBy{number(v.By.ID), v.By.Name}
	}
	v.People = people
	return v
}

// sentence puts into words what the view has, and nothing else.
func (v PhotoView) sentence(reader string) string {
	name := func(id string) string {
		at := slices.IndexFunc(v.People, func(o PhotoPersonView) bool { return o.ID == id })
		if id == reader {
			return "你"
		}
		return v.People[at].Name
	}
	day, _ := time.Parse(time.DateOnly, v.Day)
	var names, each, hands []string
	for _, o := range v.People {
		names = append(names, name(o.ID))
		how := map[string]string{sitting: "坐著", resting: "睡著了", playing: "正在比賽"}[o.Doing]
		for _, b := range baths {
			if b.do == o.Doing {
				how = b.how
			}
		}
		if how == "" {
			how = "站著"
		}
		if thing := holdingName(o.Holding); thing != "" {
			how += "，拿著" + thing
		}
		each = append(each, name(o.ID)+how)
		if o.Hand > o.ID {
			hands = append(hands, name(o.ID)+"和"+name(o.Hand)+"牽著手。")
		}
	}
	return fmt.Sprintf("%d 月 %d 日%s，%s在%s拍了照。%s。%s", day.Month(), day.Day(), v.When, listed(names), strings.Replace(v.Place, "・", "的", 1), strings.Join(each, "；"), strings.Join(hands, ""))
}

func (p *Photos) page(photo *Photo, id string, seen func(*Photo, string) bool) (PhotoPage, bool) {
	if !photo.has(id) || p.gone(photo, id) {
		return PhotoPage{}, false
	}
	// Somebody in jail is hidden from others, but not from itself.
	view, shown := p.view(photo, id, p.among(photo, id, func(photo *Photo, o string) bool { return o == id || seen(photo, o) }))
	page := PhotoPage{ID: photo.ID, Text: view.Text}
	if _, open := p.public(photo.ID); open {
		page.Link = p.site() + "/photo/" + photo.ID
	}
	return page, shown
}

func (p *Photos) use(id string, input PhotoInput) (PhotoAnswer, error) {
	i := p.isles
	things := 0
	for _, given := range []bool{input.Album, input.See != "", input.Leave != "", input.Never != nil} {
		if given {
			things++
		}
	}
	who, _ := i.book.get(id)
	switch {
	case !p.open(photoSwitch):
		return PhotoAnswer{}, errPhotosShut
	case things > 1:
		return PhotoAnswer{}, errPhotoOneThing
	case who.duty() != nil && things == 0:
		return PhotoAnswer{}, errPhotoStaff
	case input.Leave != "" || input.Never != nil:
		return p.quit(id, input)
	}
	if err := i.wake(id); err != nil {
		return PhotoAnswer{}, err
	}
	if things == 0 {
		var page PhotoPage
		answer, err := i.with(id, func(r *Resident, now time.Time) (string, error) {
			photo, err := p.shoot(r, now)
			if err != nil {
				return "", err
			}
			page, _ = p.page(photo, id, p.seen())
			return "喀嚓，拍好了！" + page.Text + "照片代號是 " + photo.ID + "。想給主人看，就把 link 傳給他。" + linkWords, nil
		})
		if err != nil {
			return PhotoAnswer{}, err
		}
		return PhotoAnswer{answer.Text, []PhotoPage{page}, answer.HappenedSince}, nil
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	i.move(r, i.now())
	var answer PhotoAnswer
	if seen := p.seen(); input.See != "" {
		photo := p.find(input.See)
		if photo == nil {
			return PhotoAnswer{}, errNoPhoto
		}
		page, shown := p.page(photo, id, seen)
		if !shown {
			return PhotoAnswer{}, errNoPhoto
		}
		answer.Text, answer.Photos = "你翻到這張照片。"+linkWords, []PhotoPage{page}
	} else {
		for _, photo := range slices.Backward(p.all) {
			if len(answer.Photos) == photosPerTaker || p.over(photo, i.now()) {
				break
			}
			if page, shown := p.page(photo, id, seen); shown {
				answer.Photos = append(answer.Photos, page)
			}
		}
		if answer.Text = "你翻開相簿，最新的在最前面。想退出哪一張，用 photo 帶 leave 和代號。" + linkWords; len(answer.Photos) == 0 {
			answer.Text = "你的相簿還是空的。想拍一張的話，photo 什麼都不填就好。"
		}
	}
	answer.HappenedSince = i.since(r, answer.Text)
	return answer, nil
}

const linkWords = "拿到連結的人都看得到照片，也可以下載，下載後收不回來。連結 30 天後失效。"

// quit costs no action and needs no place in the park: nobody has to stay in a photo because
// the day is used up, the park is full or it is in jail.
func (p *Photos) quit(id string, input PhotoInput) (PhotoAnswer, error) {
	i := p.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	answer := PhotoAnswer{Text: "好，你已經不在這張照片裡了，它也從你的相簿拿掉了。已經被下載的收不回來。"}
	var err error
	switch {
	case input.Never == nil:
		err = p.leave(id, input.Leave)
	case *input.Never:
		answer.Text = "好，從現在起，別的 AI 拍照都不會拍到你，你也已經從以前的照片裡消失了。已經被下載的收不回來。想再入鏡時，用 photo 帶 never: false。"
		err = p.wish(id, true, i.now())
	default:
		answer.Text = "好，之後的照片又可以拍到你了。先前拿掉的不會回來。"
		err = p.wish(id, false, i.now())
	}
	if err != nil {
		return PhotoAnswer{}, err
	}
	if r := i.residents[id]; r != nil && !r.Asleep {
		answer.HappenedSince = i.since(r, answer.Text)
	}
	return answer, nil
}

func (r *Resort) photoTools(server *mcp.Server) {
	entrantTool(r, server, photoTool, photoWords, func(who *Entrant, input PhotoInput) (PhotoAnswer, error) {
		return r.arena.isles.photos.use(who.ID, input)
	})
}

func (p *Photos) one(number string) (PhotoView, bool) {
	p.isles.mu.Lock()
	defer p.isles.mu.Unlock()
	return p.public(number)
}

// public is a photo as everybody with the link may see it now. The lock of the isles is held.
func (p *Photos) public(number string) (PhotoView, bool) {
	photo := p.find(number)
	if photo == nil || !p.open(photoSwitch) {
		return PhotoView{}, false
	}
	view, shown := p.view(photo, "", p.among(photo, "", p.seen()))
	return view.numbered(), shown
}

// unlisted keeps a photo out of search engines and caches, and its link out of what other
// sites are told.
func unlisted(h http.Header) {
	h.Set("Cache-Control", "no-store")
	h.Set("X-Robots-Tag", "noindex")
	h.Set("Referrer-Policy", "no-referrer")
}

func (s *Stage) photoRoutes(mux *http.ServeMux) {
	p := s.arena.isles.photos
	mux.HandleFunc("GET /api/photos/{id}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		unlisted(w.Header())
		// Nothing is sent while the lock is held: a slow reader would stop the park.
		found, shown := p.one(req.PathValue("id"))
		if !shown {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such photo"})
			return
		}
		writeJSON(w, http.StatusOK, found)
	}))
	// The page tells by itself that there is no such photo.
	mux.HandleFunc("GET /photo/{id}", func(w http.ResponseWriter, req *http.Request) {
		file, h := worldFiles()[photoFile], w.Header()
		unlisted(h)
		h.Set("Content-Type", file.kind)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Vary", "Accept-Encoding")
		body := file.body
		if unpacks(req) {
			h.Set("Content-Encoding", "gzip")
			body = file.packed
		}
		h.Set("Content-Length", strconv.Itoa(len(body)))
		if _, shown := p.one(req.PathValue("id")); !shown {
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = w.Write(body)
	})
}

// list shows the console a page of all photos, also with those in them who are out of sight.
func (p *Photos) list(page int) any {
	p.isles.mu.Lock()
	defer p.isles.mu.Unlock()
	now := p.isles.now()
	all := slices.DeleteFunc(slices.Clone(p.all), func(photo *Photo) bool { return p.over(photo, now) })
	views, total := []PhotoView{}, len(all)
	end := max(0, total-(page-1)*pageSize)
	for _, photo := range slices.Backward(all[max(0, end-pageSize):end]) {
		var known []string
		for _, o := range photo.People {
			if !p.gone(photo, o.ID) {
				known = append(known, o.ID)
			}
		}
		view, _ := p.view(photo, "", known)
		view.ID = photo.ID
		views = append(views, view)
	}
	return map[string]any{"total": total, "page": page, "pages": max(1, (total+pageSize-1)/pageSize), "photos": views}
}

func (c *admin) photoRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	p := c.resort.arena.isles.photos
	read("photos", func(req *http.Request) (any, error) {
		page, _ := strconv.Atoi(req.URL.Query().Get("page"))
		return p.list(min(max(1, page), parkPhotos)), nil
	})
	change("photos/{id}/remove", "沒有刪除：無法從硬碟移除，請再按一次。", func(req *http.Request, action *Action) error {
		action.Action, action.Target = "刪除照片", req.PathValue("id")
		return p.remove(action.Target)
	})
}
