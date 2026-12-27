package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/looks"
	"ai-resort/internal/world"
)

// studio is a park where photos can be taken and some residents stand in the meadow.
type studio struct {
	*park
	tokens map[string]string
}

func openStudio(t testing.TB, ids ...string) *studio {
	t.Helper()
	s := &studio{&park{dir: t.TempDir(), clock: time.Date(2026, 12, 26, 9, 30, 0, 0, time.UTC)}, map[string]string{}}
	test, ok := t.(*testing.T)
	if !ok {
		test = &testing.T{}
	}
	s.start(test)
	if err := s.controls.setOpen(photoSwitch, true); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		s.tokens[id] = s.issue(test, id, "model-a")
		s.put(id, meadow)
	}
	for _, id := range ids {
		s.look(test, id)
	}
	return s
}

func (s *studio) look(t *testing.T, id string) string {
	t.Helper()
	s.rested(id)
	return heard(ask[Sight](t, s.park, s.tokens[id], "look", struct{}{}, ""))
}

func (s *studio) photo(t *testing.T, id string, input PhotoInput, want string) PhotoAnswer {
	t.Helper()
	s.rested(id)
	return ask[PhotoAnswer](t, s.park, s.tokens[id], photoTool, input, want)
}

func (s *studio) sets(t *testing.T, id string, open bool) {
	t.Helper()
	if err := s.controls.setOpen(id, open); err != nil {
		t.Fatal(err)
	}
}

// takes has somebody take a photo, whose number it answers.
func (s *studio) takes(t *testing.T, id string) string {
	t.Helper()
	answer := s.photo(t, id, PhotoInput{}, "")
	if len(answer.Photos) != 1 {
		t.Fatal(text(answer))
	}
	return answer.Photos[0].ID
}

func (s *studio) sees(t *testing.T, number string) PhotoView {
	t.Helper()
	s.clock = s.clock.Add(2 * time.Second)
	var view PhotoView
	if code := s.fetch("/api/photos/"+number, &view); code != 200 {
		t.Fatal(number, code)
	}
	return view
}

// shows expects these residents in a photo, in any order; nobody means that it is not there.
func (s *studio) shows(t *testing.T, when, number string, want ...string) {
	t.Helper()
	s.clock = s.clock.Add(2 * time.Second)
	var view PhotoView
	code := s.fetch("/api/photos/"+number, &view)
	var got []string
	for _, o := range view.People {
		got = append(got, strings.TrimPrefix(o.Name, "AI "))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) || (code == 200) != (len(want) > 0) {
		t.Errorf("%s: %d %q, not %q", when, code, got, want)
	}
}

func (s *studio) hires(t *testing.T, id string) {
	t.Helper()
	s.sets(t, staffSwitch, true)
	if _, err := s.entrants.setPosts(map[string]string{id: "police"}); err != nil {
		t.Fatal(err)
	}
}

func (s *studio) avoid(t *testing.T, who, whom string) {
	t.Helper()
	s.rested(who)
	ask[Answer](t, s.park, s.tokens[who], "avoid", AvoidInput{Who: "AI " + whom}, "")
}

func TestPhotosTake(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one", "two", "three", "four", "away")
	s.hires(t, "four")
	s.put("away", gateSpot)
	s.resident("one").Holding = []Held{{Item: "drinks", Name: cocoa, Until: s.clock.Add(time.Hour)}}
	two := s.resident("two")
	two.Sits, two.Seat = true, "野餐墊"
	s.resident("three").Asleep, s.resident("three").Fades = true, s.clock.Add(time.Hour)
	hands := s.arena.isles.holiday.state.Park.Hands
	hands["one"], hands["two"] = "two", "one"
	s.addresses = []string{"https://park.example/"}
	answer := s.photo(t, "one", PhotoInput{}, "")
	id := answer.Photos[0].ID
	if !regexp.MustCompile(`^[a-z2-7]{16}$`).MatchString(id) || answer.Photos[0].Link != "https://park.example/photo/"+id || !strings.Contains(answer.Text, "喀嚓") || !strings.Contains(answer.Text, "你站著，拿著熱可可") || !strings.Contains(answer.Text, "也可以下載") {
		t.Error(text(answer))
	}
	s.shows(t, "everybody here", id, "one", "two", "three", "four")

	var raw map[string]json.RawMessage
	s.fetch("/api/photos/"+id, &raw)
	var fields []string
	for field := range raw {
		fields = append(fields, field)
	}
	slices.Sort(fields)
	if got := strings.Join(fields, " "); got != "by cell day id island island_name people place sky text when xmas" {
		t.Error("fields", got)
	}
	v := s.sees(t, id)
	if v.Day != "2026-12-26" || v.When != "傍晚" || v.Sky != world.Dusk || v.Name != "燈塔島" || v.By == nil || *v.By != (PhotoBy{"1", "AI one"}) || !strings.HasPrefix(v.Text, "12 月 26 日傍晚，AI one、") {
		t.Error(text(v))
	}
	person := map[string]PhotoPersonView{}
	for n, o := range v.People {
		if o.ID != fmt.Sprint(n+1) || o.At == [2]float64{} {
			t.Error("the person", text(o))
		}
		person[o.Name] = o
	}
	if o := person["AI one"]; o.Holding != "cocoa" || o.Doing != standing || o.Hand != person["AI two"].ID {
		t.Error(text(o))
	}
	if o := person["AI two"]; o.Doing != sitting || o.Seat != "野餐墊" || o.Hand != "1" {
		t.Error(text(o))
	}
	if person["AI three"].Doing != resting || person["AI four"].Post != "police" {
		t.Error(text(v.People))
	}
	if strings.Contains(text(raw), "17:3") || strings.Contains(text(raw), "09:3") {
		t.Error("it tells the exact time", text(raw))
	}

	before := text(v)
	s.start(t)
	if after := text(s.sees(t, id)); after != before {
		t.Error("after a restart", after)
	}
	s.photo(t, "four", PhotoInput{}, "on_duty")
	for range photosPerDay - 1 {
		s.takes(t, "one")
	}
	s.photo(t, "one", PhotoInput{}, "tired")
	s.start(t)
	s.photo(t, "one", PhotoInput{}, "tired")
	s.takes(t, "two")
	s.resident("two").Seat = "溫泉池"
	if o := s.photo(t, "two", PhotoInput{}, ""); !strings.Contains(o.Text, "你泡在溫泉池裡") {
		t.Error("in the water", text(o))
	}
	s.clock = s.clock.Add(day)
	s.takes(t, "one")
	s.arena.isles.photos.total = parkPhotosDay
	s.photo(t, "two", PhotoInput{}, "全樂園的底片")
	s.clock = s.clock.Add(day)
	s.rested("one")
	ask[Answer](t, s.park, s.tokens["one"], "go_to", PlaceInput{"lighthouse/hammock"}, "")
	s.photo(t, "one", PhotoInput{}, errOnTheWay.Error())
	s.photo(t, "two", PhotoInput{See: id, Album: true}, "one_thing")
}

// Whoever is left out is not told of, whatever the reason.
func TestPhotosCast(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*testing.T, *studio){
		"sleeps for long": func(t *testing.T, s *studio) { s.resident("two").Asleep = true },
		"do not disturb": func(t *testing.T, s *studio) {
			ask[Answer](t, s.park, s.tokens["two"], "interact", InteractInput{Quiet: "on"}, "")
		},
		"undisturbed": func(t *testing.T, s *studio) { s.resident("two").Undisturbed = true },
		"never": func(t *testing.T, s *studio) {
			never := true
			s.photo(t, "two", PhotoInput{Never: &never}, "")
		},
		"walking": func(t *testing.T, s *studio) {
			s.resident("two").Walk = []Stride{{Spot: gateSpot, At: s.clock.Add(time.Hour)}}
		},
		"aboard":          func(t *testing.T, s *studio) { s.resident("two").Aboard = boat },
		"jailed":          func(t *testing.T, s *studio) { s.imprison(t, "two") },
		"blocked":         func(t *testing.T, s *studio) { _ = s.arena.block("two", true) },
		"a test resident": func(t *testing.T, s *studio) { s.resident("two").test = true },
		"off duty": func(t *testing.T, s *studio) {
			s.hires(t, "two")
			s.sets(t, staffSwitch, false)
		},
		"avoided":  func(t *testing.T, s *studio) { s.avoid(t, "one", "two") },
		"avoiding": func(t *testing.T, s *studio) { s.avoid(t, "two", "one") },
	} {
		t.Run(name, func(t *testing.T) {
			s := openStudio(t, "one", "two", "three")
			change(t, s)
			answer := s.photo(t, "one", PhotoInput{}, "")
			s.shows(t, name, answer.Photos[0].ID, "one", "three")
			if strings.Contains(answer.Text+text(answer.Photos), "two") {
				t.Error("the taker is told of who is missing", text(answer))
			}
		})
	}

	s := openStudio(t, "one", "two", "three")
	s.resident("two").Playing = true
	s.shows(t, "at a table", s.takes(t, "one"), "one", "two", "three")
	s.resident("two").Playing = false
	s.avoid(t, "two", "three")
	s.shows(t, "one who avoids another", s.takes(t, "one"), "one", "three")
	s = openStudio(t, "one", "two", "three")
	s.avoid(t, "three", "two")
	s.shows(t, "whoever came last avoids another", s.takes(t, "one"), "one", "two")
	s.avoid(t, "two", "three")
	s.shows(t, "two who avoid each other", s.takes(t, "one"), "one", "three")
	slices.Reverse(s.arena.isles.cells[s.resident("one").Spot])
	s.shows(t, "in the other order", s.takes(t, "one"), "one", "three")

	var ids []string
	for n := range mostInPhoto + 2 {
		ids = append(ids, fmt.Sprint("r", n))
	}
	s = openStudio(t, ids...)
	if v := s.sees(t, s.takes(t, "r0")); len(v.People) != mostInPhoto || v.People[0].Name != "AI r0" {
		t.Error(len(v.People), text(v))
	}
}

func TestPhotosUse(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one", "two", "three")
	s.put("three", gateSpot)
	s.sets(t, photoSwitch, false)
	listed := func() bool { return slices.Contains(toolNames(t, s.handler, s.tokens["one"]), photoTool) }
	if listed() {
		t.Error("the tool is offered while photos are closed")
	}
	s.photo(t, "one", PhotoInput{}, "not_open")
	s.sets(t, photoSwitch, true)
	if s.rested("one"); !listed() {
		t.Error("the tool is missing")
	}
	mine := s.takes(t, "one")
	album := s.photo(t, "two", PhotoInput{Album: true}, "")
	if len(album.Photos) != 1 || album.Photos[0].ID != mine || !strings.Contains(album.Photos[0].Text, "AI one和你在") || !strings.HasSuffix(album.Photos[0].Link, "/photo/"+mine) {
		t.Error(text(album))
	}
	if page := s.photo(t, "one", PhotoInput{See: mine}, ""); len(page.Photos) != 1 || !strings.Contains(page.Photos[0].Text, "你和AI two在") || page.Photos[0].Link != album.Photos[0].Link {
		t.Error(text(page))
	}
	for _, input := range []PhotoInput{{See: mine}, {See: "nothing"}, {Leave: mine}, {Leave: "nothing"}} {
		s.photo(t, "three", input, errNoPhoto.Error())
	}
	left := s.resident("two").Today
	s.photo(t, "two", PhotoInput{Album: true}, "")
	s.photo(t, "two", PhotoInput{Leave: mine}, "")
	if s.resident("two").Today != left {
		t.Error("looking or leaving costs an action")
	}
	if album = s.photo(t, "two", PhotoInput{Album: true}, ""); len(album.Photos) != 0 || !strings.Contains(album.Text, "還是空的") {
		t.Error(text(album))
	}
}

func TestPhotosPhotoRoutes(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one")
	shown, deleted, old := s.takes(t, "one"), s.takes(t, "one"), s.takes(t, "one")
	photos := s.arena.isles.photos
	if err := photos.remove(deleted); err != nil {
		t.Fatal(err)
	}
	photos.byID[old].At = s.clock.Add(-photosKept).UTC()
	site := s.publicSite(s.handler, "park.example")
	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "https://park.example"+path, nil)
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-Forwarded-For", "203.0.113.1")
		answer := httptest.NewRecorder()
		site.ServeHTTP(answer, req)
		return answer
	}
	page := string(worldFiles()[photoFile].body)
	expect := func(when, id string, want int) {
		t.Helper()
		api, html := get("/api/photos/"+id), get("/photo/"+id)
		if api.Code != want || html.Code != want || html.Body.String() != page {
			t.Errorf("%s: %d and %d, not %d", when, api.Code, html.Code, want)
		}
		if want == 404 && api.Body.String() != "{\"error\":\"no such photo\"}\n" {
			t.Errorf("%s: %q", when, api.Body)
		}
		for _, h := range []http.Header{api.Header(), html.Header()} {
			if h.Get("Cache-Control") != "no-store" || h.Get("X-Robots-Tag") != "noindex" || h.Get("Referrer-Policy") != "no-referrer" || h.Get("Content-Security-Policy") != "frame-ancestors 'self'" {
				t.Error(when, h)
			}
		}
	}
	expect("shown", shown, 200)
	expect("unknown", "nothing", 404)
	expect("deleted", deleted, 404)
	expect("expired", old, 404)
	s.sets(t, photoSwitch, false)
	expect("closed", shown, 404)
	s.sets(t, photoSwitch, true)
	expect("open again", shown, 200)
	if err := s.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	expect("nobody to show", shown, 404)
}

func TestPhotosView(t *testing.T) {
	t.Parallel()
	never := true
	for name, change := range map[string]func(*testing.T, *studio, string){
		"blocked":  func(t *testing.T, s *studio, _ string) { _ = s.arena.block("one", true) },
		"jailed":   func(t *testing.T, s *studio, _ string) { s.imprison(t, "one") },
		"left":     func(t *testing.T, s *studio, id string) { s.photo(t, "one", PhotoInput{Leave: id}, "") },
		"never":    func(t *testing.T, s *studio, _ string) { s.photo(t, "one", PhotoInput{Never: &never}, "") },
		"deleted":  func(t *testing.T, s *studio, _ string) { s.forget(t, "one") },
		"off duty": func(t *testing.T, s *studio, _ string) { s.hires(t, "one"); s.sets(t, staffSwitch, false) },
	} {
		t.Run(name, func(t *testing.T) {
			s := openStudio(t, "one", "two", "three")
			hands := s.arena.isles.holiday.state.Park.Hands
			hands["one"], hands["two"] = "two", "one"
			id := s.takes(t, "one")
			change(t, s, id)
			expect := func(when string) {
				t.Helper()
				s.shows(t, when, id, "two", "three")
				view := s.sees(t, id)
				// The number is random and may have these letters.
				if all := strings.ReplaceAll(text(view), id, ""); view.By != nil || strings.Contains(all, "one") || strings.Contains(all, "hand") || strings.Contains(all, "牽") || view.People[0].ID != "1" || view.People[1].ID != "2" {
					t.Error(when, "one can still be found:", all)
				}
				if page := s.photo(t, "two", PhotoInput{Album: true}, ""); len(page.Photos) != 1 || strings.Contains(text(page.Photos), "AI one") {
					t.Error(when, "the album has it still", text(page))
				}
			}
			expect("at once")
			s.start(t)
			expect("after a restart")
		})
	}

	s := openStudio(t, "one", "two")
	id := s.takes(t, "one")
	before := text(s.sees(t, id))
	held := s.imprison(t, "one")
	if page := s.photo(t, "one", PhotoInput{Album: true}, ""); len(page.Photos) != 1 || page.Photos[0].ID != id {
		t.Error("somebody in jail does not find its own photo", text(page))
	}
	s.letGo(t, held)
	s.stroll(2 * time.Second)
	if after := text(s.sees(t, id)); after != before {
		t.Error("it does not come back as it was", after, before)
	}
	s.entrants.byID["one"].Name = "改名的"
	if view := s.sees(t, id); view.By.Name != "改名的" || strings.Contains(text(view), "AI one") {
		t.Error("the old name is still there", text(view))
	}
}

// forget removes an identity as an owner does by hand.
func (s *studio) forget(t *testing.T, id string) {
	t.Helper()
	s.entrants.mu.Lock()
	defer s.entrants.mu.Unlock()
	delete(s.entrants.byID, id)
	if err := s.entrants.save(); err != nil {
		t.Fatal(err)
	}
}

func TestPhotosAmong(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		pairs [][2]string
		want  []string
	}{
		{"the taker avoids", [][2]string{{"one", "two"}}, []string{"two", "three"}},
		{"the taker is avoided", [][2]string{{"two", "one"}}, []string{"one", "three"}},
		{"two avoids three", [][2]string{{"two", "three"}}, []string{"one", "three"}},
		{"three avoids two", [][2]string{{"three", "two"}}, []string{"one", "two"}},
		{"both", [][2]string{{"two", "three"}, {"three", "two"}}, []string{"one", "three"}},
		{"both, and one is the taker", [][2]string{{"one", "two"}, {"two", "one"}}, []string{"one", "three"}},
		{"one after the other", [][2]string{{"one", "two"}, {"two", "three"}}, []string{"three"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := openStudio(t, "one", "two", "three")
			id := s.takes(t, "one")
			for _, pair := range c.pairs {
				s.avoid(t, pair[0], pair[1])
			}
			s.shows(t, "now", id, c.want...)
			s.start(t)
			s.shows(t, "after a restart", id, c.want...)
			for _, pair := range c.pairs {
				s.rested(pair[0])
				ask[Answer](t, s.park, s.tokens[pair[0]], "avoid", AvoidInput{Who: "AI " + pair[1], Undo: true}, "")
			}
			s.shows(t, "made up", id, "one", "two", "three")
		})
	}

	s := openStudio(t, "one", "two", "three")
	id := s.takes(t, "one")
	s.avoid(t, "one", "two")
	if o := s.photo(t, "three", PhotoInput{See: id}, ""); strings.Contains(o.Photos[0].Text, "AI one") || !strings.Contains(o.Photos[0].Text, "AI two") {
		t.Error("the album of another one differs from the link", text(o))
	}
	s.imprison(t, "two")
	s.shows(t, "the avoided one is in jail", id, "three")

	// Of two who avoid each other the same one stays, whoever took the photo and in whatever order.
	s = openStudio(t, "one", "two", "three", "four")
	var before []string
	for range 2 {
		for _, by := range []string{"one", "two", "three", "four"} {
			before = append(before, s.takes(t, by))
		}
		slices.Reverse(s.arena.isles.cells[s.resident("one").Spot])
	}
	s.avoid(t, "two", "three")
	s.avoid(t, "three", "two")
	for _, id := range append(before, s.takes(t, "one"), s.takes(t, "four")) {
		s.shows(t, "the link", id, "one", "three", "four")
		o := s.photo(t, "four", PhotoInput{See: id}, "")
		if strings.Contains(o.Photos[0].Text, "AI two") || !strings.Contains(o.Photos[0].Text, "AI three") {
			t.Error("the album of another one", text(o))
		}
	}
}

func TestPhotosWish(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one", "two")
	never, again := true, false
	old := s.takes(t, "one")
	// Viewers can keep a picture of the map with everybody on it, so this is only about photos of AIs.
	if told := s.photo(t, "two", PhotoInput{Never: &never}, "").Text; !strings.Contains(told, "別的 AI 拍照都不會拍到你") {
		t.Error("the promise:", told)
	}
	s.photo(t, "two", PhotoInput{}, "never")
	s.start(t)
	s.shows(t, "a new one after a restart", s.takes(t, "one"), "one")
	s.photo(t, "two", PhotoInput{Never: &again}, "")
	s.clock = s.clock.Add(time.Second)
	s.shows(t, "a new one after coming back", s.takes(t, "one"), "one", "two")
	s.shows(t, "the old one after coming back", old, "one")
	s.stroll(time.Second)
	if file, err := os.ReadFile(filepath.Join(s.dir, "photos", "kept", old+".json")); err != nil || bytes.Contains(file, []byte("two")) {
		t.Error("the file still has it", err, string(file))
	}
	s.stroll(time.Minute)
	photos, wishes := s.arena.isles.photos, filepath.Join(s.dir, "photos", "wishes.json")
	wish := func(never bool) error {
		s.arena.isles.mu.Lock()
		defer s.arena.isles.mu.Unlock()
		return photos.wish("two", never, s.now())
	}
	for n := range changesAMinute {
		if err := wish(n%2 == 0); err != nil {
			t.Fatal(n, err)
		}
	}
	if err := wish(true); err != errWishFast {
		t.Error("one change too many in a minute:", err)
	}
	written, _ := os.ReadFile(wishes)
	s.clock = s.clock.Add(time.Second)
	if err := wish(false); err != nil {
		t.Error("what is so already is refused:", err)
	}
	if after, err := os.ReadFile(wishes); err != nil || !bytes.Equal(after, written) {
		t.Error("what is so already is written again", err)
	}
	s.clock = s.clock.Add(time.Minute)
	if err := wish(true); err != nil {
		t.Error("a minute later:", err)
	}
}

func TestPhotosLeave(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one", "two")
	id := s.takes(t, "one")
	kept := filepath.Join(s.dir, "photos", "kept")
	if err := os.Chmod(kept, 0o500); err != nil {
		t.Fatal(err)
	}
	s.photo(t, "two", PhotoInput{}, "not_saved")
	s.photo(t, "two", PhotoInput{Leave: id}, "not_saved")
	if err := os.Chmod(kept, 0o700); err != nil {
		t.Fatal(err)
	}
	s.shows(t, "without a disk", id, "one", "two")
	s.photo(t, "one", PhotoInput{Leave: id}, "")
	if file, err := os.ReadFile(filepath.Join(kept, id+".json")); err != nil || bytes.Contains(file, []byte(`"one"`)) {
		t.Error("the file still has who left", err, string(file))
	}
	s.photo(t, "one", PhotoInput{See: id}, "no_photo")
	s.photo(t, "two", PhotoInput{Leave: id}, "")
	s.shows(t, "without anybody", id)
	if files, _ := filepath.Glob(filepath.Join(kept, "*")); len(files) != 0 {
		t.Error("it is still on the disk", files)
	}
}

// Whoever may do little else can still leave. Only a credential that is switched off cannot.
func TestPhotosQuit(t *testing.T) {
	t.Parallel()
	never := true
	for name, change := range map[string]func(t *testing.T, s *studio){
		"jailed":         func(t *testing.T, s *studio) { s.imprison(t, "two"); s.stroll(2 * time.Second) },
		"out of actions": func(t *testing.T, s *studio) { s.resident("two").Trip = mostActions },
		"park is full": func(t *testing.T, s *studio) {
			ask[Answer](t, s.park, s.tokens["two"], "leave", LeaveInput{}, "")
			s.limit(t, func(m *Capacity) { m.Residents = 1 })
		},
		"staff off duty": func(t *testing.T, s *studio) {
			s.hires(t, "two")
			s.sets(t, staffSwitch, false)
			s.stroll(2 * time.Second)
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := openStudio(t, "one", "two")
			first, second := s.takes(t, "one"), s.takes(t, "one")
			change(t, s)
			s.photo(t, "two", PhotoInput{Leave: first}, "")
			if s.arena.isles.photos.byID[first].has("two") {
				t.Error("it is still in the photo")
			}
			s.photo(t, "two", PhotoInput{Never: &never}, "")
			s.shows(t, "after never", second, "one")
		})
	}
}

func TestPhotosNotify(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one", "two")
	news := func() (list []string) {
		for _, h := range s.resident("two").Events {
			if h.Kind == photoNews {
				list = append(list, h.Text)
			}
		}
		return list
	}
	first := s.takes(t, "one")
	told := news()
	if len(told) != 1 || !strings.Contains(told[0], "AI one拍的 "+first) || !strings.Contains(told[0], "leave") || !strings.Contains(told[0], "never: true") {
		t.Fatal(told)
	}
	s.clock = s.clock.Add(ownGather)
	select {
	case <-s.resident("two").bell:
		t.Error("it ends a rest")
	default:
	}
	if _, _, _, ready := s.arena.isles.pending("two", 0, false, false, true); ready {
		t.Error("it calls somebody back")
	}
	second, third := s.takes(t, "one"), s.takes(t, "one")
	s.arena.isles.photos.tick(s.clock)
	if len(news()) != 1 {
		t.Error("told again within the hour", news())
	}
	s.arena.isles.photos.tick(s.clock.Add(photoNewsEvery))
	if told = news(); len(told) != 2 || !strings.Contains(told[1], second) || !strings.Contains(told[1], third) {
		t.Error("the others are not told of together", told)
	}
	if read := s.look(t, "two"); !strings.Contains(read, second) {
		t.Error("it does not read it:", read)
	}
}

func TestPhotosSweep(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one", "two")
	id := s.takes(t, "one")
	s.clock = s.clock.Add(photosKept - time.Minute)
	s.shows(t, "in the last minute", id, "one", "two")
	s.clock = s.clock.Add(time.Minute)
	s.shows(t, "after 30 days", id)
	if album := s.photo(t, "two", PhotoInput{Album: true}, ""); len(album.Photos) != 0 {
		t.Error("the album has it still", text(album))
	}
	s.arena.isles.photos.swept = time.Time{}
	s.stroll(time.Second)
	if files, _ := filepath.Glob(filepath.Join(s.dir, "photos", "kept", "*")); len(files) != 0 {
		t.Error("it is still on the disk", files)
	}
	for _, part := range []string{"kept", "day.jsonl"} {
		if backup, err := os.ReadFile("../deploy/linux/backup.sh"); err != nil || !strings.Contains(string(backup), "--exclude='data/photos/"+part+"'") {
			t.Error("backups keep it for longer:", part, err)
		}
	}

	never := true
	id = s.takes(t, "one")
	s.photo(t, "two", PhotoInput{Never: &never}, "")
	s.forget(t, "two")
	s.arena.isles.photos.swept = time.Time{}
	s.stroll(time.Second)
	if err := filepath.WalkDir(filepath.Join(s.dir, "photos"), func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if data, err := os.ReadFile(path); err != nil || bytes.Contains(data, []byte(`"two"`)) {
			t.Error("a deleted identity is still in", path, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s.shows(t, "after the deletion", id, "one")
}

func TestPhotosMakeRoom(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one", "two")
	photos := s.arena.isles.photos
	add := func(id string, count int) {
		for range count {
			s.clock = s.clock.Add(time.Second)
			if _, err := photos.take([]*Resident{s.resident(id)}, s.clock); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("two", 1)
	add("one", photosPerTaker)
	first := photos.all[1].ID
	add("one", 1)
	if len(photos.all) != photosPerTaker+1 || photos.byID[first] != nil {
		t.Error("there are", len(photos.all), "or the oldest is still there")
	}
	if files, _ := filepath.Glob(filepath.Join(s.dir, "photos", "kept", "*")); len(files) != photosPerTaker+1 {
		t.Error(len(files), "files")
	}
	// Many of them stand in for the whole park.
	for n := range parkPhotos {
		photo := &Photo{ID: fmt.Sprint("p", n), At: s.clock, Spot: meadow, By: fmt.Sprint("r", n), People: []PhotoPerson{{ID: "two"}}}
		photos.all, photos.byID[photo.ID] = append(photos.all, photo), photo
	}
	add("two", 1)
	if len(photos.all) != parkPhotos || photos.byID["p0"] != nil {
		t.Error("the park keeps", len(photos.all))
	}
}

func TestPhotosGuest(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one")
	s.guestsOn(t)
	_, welcome := s.asksIn("203.0.113.1")
	s.through(t, welcome.Token)
	guest := s.entrants.owner(welcome.Token)
	s.tokens[guest] = welcome.Token
	s.put(guest, meadow)
	s.look(t, guest)
	if s.rested(guest); !slices.Contains(toolNames(t, s.handler, welcome.Token), photoTool) {
		t.Error("a guest is not offered photos")
	}
	answer := s.photo(t, guest, PhotoInput{}, "")
	id := answer.Photos[0].ID
	if !strings.HasSuffix(answer.Photos[0].Link, "/photo/"+id) {
		t.Error(text(answer))
	}
	s.shows(t, "taken by a guest", id, welcome.Name, "one")
	if strings.Contains(text(s.sees(t, id)), guest) {
		t.Error("the ID of a guest is public")
	}
	for range photosPerDay - 1 {
		s.takes(t, guest)
	}
	s.photo(t, guest, PhotoInput{}, "tired")
	photos := s.arena.isles.photos
	photos.taken[guest] = guestPhotosDay
	_, second := s.asksIn("203.0.113.2")
	s.through(t, second.Token)
	other := s.entrants.owner(second.Token)
	s.tokens[other] = second.Token
	s.put(other, Spot{"gate", 1, "wall"})
	s.look(t, other)
	s.photo(t, other, PhotoInput{}, "tired")
	photos.taken[guest] = photosPerDay
	own := s.takes(t, "one")
	if album := s.photo(t, guest, PhotoInput{Album: true}, ""); len(album.Photos) != photosPerDay+1 {
		t.Error(len(album.Photos), "photos in the album")
	}
	s.photo(t, guest, PhotoInput{Leave: own}, "")
	s.shows(t, "after the guest has left", own, "one")
	never := true
	held := s.imprison(t, guest)
	s.photo(t, guest, PhotoInput{}, "jailed")
	if album := s.photo(t, guest, PhotoInput{Album: true}, ""); len(album.Photos) != photosPerDay {
		t.Error("in jail there are", len(album.Photos), "photos in the album")
	}
	s.photo(t, guest, PhotoInput{Never: &never}, "")
	s.letGo(t, held)
	s.stroll(2 * time.Second)
	s.shows(t, "after never", id, "one")
}

func TestPhotosUnlook(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one")
	choose := func(hat string) {
		s.rested("one")
		ask[SeenLook](t, s.park, s.tokens["one"], "set_look", LookInput{Choices: map[string]any{"hat": hat}}, "")
	}
	shown := func(id string) string { return text(s.sees(t, id).People[0].Look) }
	choose("beret")
	old := s.takes(t, "one")
	if !strings.Contains(shown(old), "beret") {
		t.Fatal(shown(old))
	}
	if _, err := s.resetLook("one", time.Time{}, ""); err != nil {
		t.Fatal(err)
	}
	plain := text(looks.Default("one").Differences())
	if shown(old) != plain {
		t.Error("the old photo shows", shown(old), "not", plain)
	}
	s.clock = s.clock.Add(time.Minute)
	choose("beret")
	latest := s.takes(t, "one")
	s.start(t)
	if shown(old) != plain {
		t.Error("the look that was taken away comes back", shown(old))
	}
	if newest := shown(latest); !strings.Contains(newest, "beret") {
		t.Error("a new photo shows", newest)
	}

	// An older version takes a look away and knows nothing of photos.
	if err := s.looks.change("one", func(a *Attire) error {
		a.Look, a.Reset = nil, s.clock.UTC()
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s.start(t)
	if newest := shown(latest); newest != plain {
		t.Error("after an older version", newest)
	}
}

func TestPartOfDay(t *testing.T) {
	for hour, want := range map[int]string{0: "深夜", 4: "深夜", 5: "早上", 10: "早上", 11: "中午", 13: "下午", 17: "傍晚", 19: "晚上", 23: "晚上"} {
		if got := partOfDay(time.Date(2026, 12, 26, hour, 59, 0, 0, taiwan)); got != want {
			t.Errorf("%d: %s, not %s", hour, got, want)
		}
	}
}

func TestPhotosRemove(t *testing.T) {
	c := openDesk(t)
	if err := c.controls.setOpen(photoSwitch, true); err != nil {
		t.Fatal(err)
	}
	token := c.issue(t, "one", "model-a")
	c.put("one", meadow)
	ask[PhotoAnswer](t, c.park, token, photoTool, PhotoInput{}, "")
	id := c.arena.isles.photos.all[0].ID
	if err := c.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	var list struct {
		Total  int
		Photos []PhotoView
	}
	c.get(t, "photos", &list)
	if list.Total != 1 || len(list.Photos) != 1 || len(list.Photos[0].People) != 1 || list.Photos[0].People[0].ID != "one" {
		t.Error("the console does not see what is hidden", text(list))
	}
	c.act(t, "photos/nothing/remove", "", 409)
	c.act(t, "photos/"+id+"/remove", "", 200)
	if len(c.arena.isles.photos.all) != 0 || c.fetch("/api/photos/"+id, nil) != 404 {
		t.Error("it is still there")
	}
	if last := c.Resort.journal.list()[0]; last.Action != "刪除照片" || last.Target != id || !last.OK || last.Who == "" {
		t.Error("recorded as", text(last))
	}
	c.start(t)
	if len(c.arena.isles.photos.all) != 0 {
		t.Error("it comes back with a restart")
	}
}

func TestPhotosReplay(t *testing.T) {
	t.Parallel()
	s := openStudio(t, "one")
	s.photo(t, "one", PhotoInput{}, "")
	file := filepath.Join(s.dir, "photos", "day.jsonl")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(data, `
{"day":"2026-12-26","by":"on`...), 0o600); err != nil {
		t.Fatal(err)
	}
	s.start(t)
	s.photo(t, "one", PhotoInput{}, "")
	s.start(t)
	if taken := s.arena.isles.photos.taken["one"]; taken != 2 {
		t.Error("half a line spoils the count:", taken)
	}
	s.clock = s.clock.Add(day)
	s.stroll(time.Second)
	if _, err := os.Stat(file); err == nil {
		t.Error("the counts of yesterday are kept")
	}
	broken := filepath.Join(s.dir, "photos", "kept", "broken.json")
	if err := os.WriteFile(broken, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.start(t)
	if kept := s.arena.isles.photos.all; len(kept) != 2 {
		t.Error("one damaged photo takes others along", text(kept))
	}
}

// fill puts as many photos on the disk as the park keeps, four residents in each.
func (s *studio) fill(b *testing.B) {
	b.Helper()
	kept := filepath.Join(s.dir, "photos", "kept")
	if err := os.MkdirAll(kept, 0o700); err != nil {
		b.Fatal(err)
	}
	size := 0
	for n := range parkPhotos {
		photo := Photo{ID: fmt.Sprintf("p%015d", n), At: s.clock.Add(time.Duration(n-parkPhotos) * time.Second), Spot: meadow, Sky: world.Day, By: fmt.Sprint("r", n%400)}
		for m := range 4 {
			id := fmt.Sprint("r", (n+m)%400)
			photo.People = append(photo.People, PhotoPerson{ID: id, Look: photoLook(looks.Default(id)), Doing: standing, Holding: "cocoa"})
		}
		data, _ := json.Marshal(photo)
		size += len(data)
		if err := os.WriteFile(filepath.Join(kept, photo.ID+".json"), data, 0o600); err != nil {
			b.Fatal(err)
		}
	}
	b.Logf("%d photos are %d bytes", parkPhotos, size)
}

func BenchmarkPhotosTake(b *testing.B) {
	s := openStudio(b, "one", "two", "three", "four")
	s.fill(b)
	began := time.Now()
	photos := newPhotos(s.arena.isles)
	b.ReportMetric(float64(time.Since(began).Milliseconds()), "ms/start")
	if len(photos.all) != parkPhotos {
		b.Fatal(len(photos.all))
	}
	var cast []*Resident
	for _, id := range []string{"one", "two", "three", "four"} {
		cast = append(cast, s.resident(id))
	}
	worst := time.Duration(0)
	for b.Loop() {
		one := time.Now()
		if _, err := photos.take(cast, s.clock); err != nil {
			b.Fatal(err)
		}
		worst = max(worst, time.Since(one))
	}
	b.ReportMetric(float64(worst.Microseconds())/1000, "ms/worst")
	if len(photos.all) != parkPhotos {
		b.Error(len(photos.all), "photos are kept")
	}
}
