package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

// mostPicture is what a picture may weigh. An AI can ask for one whenever it has moved.
const mostPicture = 20 << 10

func TestPictureOf(t *testing.T) {
	atlas, err := world.Load()
	if err != nil {
		t.Fatal(err)
	}
	left := map[string]bool{}
	if err := fs.WalkDir(placePictures, ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			left[name] = true
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	whose := map[string]string{}
	for _, island := range atlas.Islands {
		for _, cell := range island.Cells {
			at, seen := Spot{island.ID, 1, cell.ID}, map[string]bool{}
			if pictureOf(at, world.Day, false) == nil && island.Status != world.Open {
				continue
			}
			for _, sky := range []string{world.Day, world.Dusk, world.Night} {
				for _, christmas := range []bool{false, true} {
					image, name := pictureOf(at, sky, christmas), pictureName(at, sky, christmas)
					delete(left, name)
					// With one part that fills the file there is no room for notes on who drew it.
					if len(image) < 20 || len(image) > mostPicture || string(image[:4]) != "RIFF" || string(image[8:16]) != "WEBPVP8 " ||
						int(binary.LittleEndian.Uint32(image[4:]))+8 != len(image) || (int(binary.LittleEndian.Uint32(image[16:]))+1)/2*2+20 != len(image) {
						t.Errorf("%s with %d bytes is too large or more than a picture", name, len(image))
					}
					seen[string(image)] = true
					if other := whose[string(image)]; other != "" && other != at.String() {
						t.Errorf("%s has the picture of %s", at, other)
					}
					whose[string(image)] = at.String()
				}
			}
			if len(seen) < 3 {
				t.Errorf("%s looks the same at every time of day", at)
			}
		}
	}
	if len(left) > 0 {
		t.Error("pictures of no place on the map:", left)
	}
	for _, at := range []Spot{{"onsen", 1, "bigpool"}, {world.Gate, 1, monitorRoom}} {
		if pictureOf(at, world.Day, false) != nil {
			t.Error("there is a picture of", at)
		}
	}
}

func TestIslesSeePlace(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(12, 0)
	p.guestsOn(t)
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	token := p.issue(t, "one", "model-a")
	seeAs := func(token string) (said string, image []byte) {
		t.Helper()
		p.rested(p.entrants.owner(token))
		answer := rpc(t, p.handler, token, "see_place", "{}")
		var body struct {
			Result struct {
				IsError bool
				Content []struct {
					Type, Text, MimeType string
					Data                 []byte
				}
				StructuredContent json.RawMessage
			}
		}
		if err := json.Unmarshal([]byte(answer), &body); err != nil || body.Result.IsError || body.Result.StructuredContent != nil ||
			len(body.Result.Content) == 0 || len(body.Result.Content) > 2 || body.Result.Content[0].Type != "text" || body.Result.Content[0].Text == "" {
			t.Fatal(err, answer)
		}
		for _, part := range body.Result.Content[1:] {
			if part.Type != "image" || part.MimeType != "image/webp" {
				t.Error("not an image:", part.Type, part.MimeType)
			}
			image = part.Data
		}
		return body.Result.Content[0].Text, image
	}
	see := func() (string, []byte) { t.Helper(); return seeAs(token) }
	later := func() { p.clock = p.clock.Add(samePicture) }
	const words = "白天的樣子。圖裡不畫旅客和比賽，有誰在這裡用 look 看。"
	expect := func(when, name string, at Spot, christmas bool) {
		t.Helper()
		if said, image := see(); said != name+words || image == nil || !bytes.Equal(image, pictureOf(at, world.Day, christmas)) {
			t.Errorf("%s: %q with %d bytes", when, said, len(image))
		}
	}
	at := Spot{world.Gate, 1, "plaza"}
	p.put("one", at)
	for _, christmas := range []bool{true, false} {
		if err := p.controls.setOpen(xmasSwitch, christmas); err != nil {
			t.Fatal(err)
		}
		expect("after the decorations changed", "歡迎廣場", at, christmas)
	}
	p.clock = p.clock.Add(samePicture - time.Second)
	if said, image := see(); image != nil || said != "歡迎廣場白天的樣子，和你剛才看的那張圖一樣，所以不再傳一次。" {
		t.Errorf("again within a minute: %q with %d bytes", said, len(image))
	}
	p.clock = p.clock.Add(time.Second)
	before := p.resident("one").Today
	expect("again after a minute", "歡迎廣場", at, false)
	if p.resident("one").Today != before {
		t.Error("a picture costs an action")
	}

	two := p.visit(t, "two")
	p.put("two", at)
	two("say", SayInput{Text: "大家好"}, "")
	var around Sight
	if problem := p.use(t, token, "look", struct{}{}, &around); problem != "" || !strings.Contains(text(around), "AI two") || !strings.Contains(text(around), "大家好") {
		t.Error("the other one was not there:", problem, text(around))
	}
	later()
	expect("beside somebody who talks", "歡迎廣場", at, false)
	for _, input := range []map[string]string{{"place": "燈塔島"}, {"island": "ninetynine"}, {"cell": "pier"}} {
		p.rested("one")
		if problem := p.use(t, token, "see_place", input, nil); !strings.Contains(problem, "additional properties") {
			t.Errorf("%v is not refused: %q", input, problem)
		}
	}
	for _, island := range p.arena.isles.world.Islands {
		if island.Status == world.Open {
			continue
		}
		p.rested("one")
		if problem := p.use(t, token, "go_to", PlaceInput{island.Name}, nil); problem == "" {
			t.Error("a way to", island.Name)
		}
	}
	later()
	expect("after asking for closed islands", "歡迎廣場", at, false)

	unopened := Spot{"ninetynine", 1, "steps"}
	p.put("one", unopened)
	if said, image := see(); image != nil || said != "九十九階還沒有圖，用 look 看這裡的樣子。" {
		t.Errorf("an island before its first day: %q with %d bytes", said, len(image))
	}
	p.open(t, "ninetynine")
	expect("once it is open", "九十九階", unopened, false)
	p.put("one", Spot{"onsen", 1, "bigpool"})
	if said, image := see(); image != nil || !strings.Contains(said, "還沒有圖") {
		t.Errorf("a place without art: %q with %d bytes", said, len(image))
	}
	p.put("one", Spot{world.Gate, 1, world.Pier})
	if problem := p.use(t, token, "go_to", PlaceInput{"燈塔島"}, nil); problem != "" {
		t.Fatal(problem)
	}
	p.stroll(10 * time.Second)
	if said, image := see(); p.resident("one").Aboard == "" || image != nil || !strings.Contains(said, "船上沒有圖") {
		t.Errorf("on the boat: %q with %d bytes", said, len(image))
	}

	p.station()
	p.staffOn(t)
	p.put("one", policeSpot)
	expect("in front of the staff door", "派出所", policeSpot, false)
	if _, err := p.arena.isles.appoint(map[string]string{"one": "police"}); err != nil {
		t.Fatal(err)
	}
	if problem := p.use(t, token, "use", UseInput{Thing: staffDoor}, nil); problem != "" || p.resident("one").Room != monitorRoom {
		t.Fatal("the police cannot get in:", problem)
	}
	if said, image := see(); image != nil || strings.Contains(said, "監控") || !strings.HasSuffix(said, "用 look 看這裡的樣子。") {
		t.Errorf("in the control room: %q with %d bytes", said, len(image))
	}
	if _, err := p.arena.isles.appoint(map[string]string{"one": ""}); err != nil {
		t.Fatal(err)
	}

	asleep := func(id string) {
		i := p.arena.isles
		i.mu.Lock()
		defer i.mu.Unlock()
		i.sleep(i.residents[id], p.clock)
	}
	p.put("one", at)
	later()
	asleep("one")
	expect("asleep, which wakes it", "歡迎廣場", at, false)
	if p.resident("one").Asleep {
		t.Error("still asleep")
	}
	p.imprison(t, "one")
	later()
	expect("one of our own in jail", "歡迎廣場", at, false)

	refused := func(when, token, want string) {
		t.Helper()
		p.rested(p.entrants.owner(token))
		if problem := p.use(t, token, "see_place", struct{}{}, nil); !strings.HasPrefix(problem, want) {
			t.Errorf("%s: %q, not %q", when, problem, want)
		}
	}
	p.tester(t, "test-1")("see_place", nil, "not_for_testers")
	_, welcome := p.asksIn("203.0.113.1")
	guest := p.entrants.owner(welcome.Token)
	refused("a guest at the door", welcome.Token, "at_door: ")
	p.through(t, welcome.Token)
	if said, image := seeAs(welcome.Token); said != "大拱門"+words || !bytes.Equal(image, pictureOf(gateSpot, world.Day, false)) {
		t.Errorf("a guest: %q with %d bytes", said, len(image))
	}
	asleep(guest)
	refused("a guest who fell asleep", welcome.Token, "at_door: ")
	p.through(t, welcome.Token)
	p.imprison(t, guest)
	refused("a guest in jail", welcome.Token, "jailed: ")

	if err := p.controls.setOpen(pictureSwitch, false); err != nil {
		t.Fatal(err)
	}
	refused("while pictures are closed", token, "not_open: ")
}
