package main

import (
	"compress/gzip"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"ai-resort/internal/world"
)

func TestAtlas(t *testing.T) {
	p := openPark(t, t.TempDir())
	type atlasAnswer struct {
		Version int
		Islands []AtlasIsland
	}
	get := func(header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/api/atlas", nil)
		for n := 0; n < len(header); n += 2 {
			req.Header.Set(header[n], header[n+1])
		}
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, req)
		return answer
	}
	read := func(answer *httptest.ResponseRecorder) (found atlasAnswer) {
		if err := json.Unmarshal(answer.Body.Bytes(), &found); err != nil {
			t.Fatal(answer.Code, err)
		}
		return found
	}
	of := func(found atlasAnswer, id string) AtlasIsland {
		return found.Islands[slices.IndexFunc(found.Islands, func(i AtlasIsland) bool { return i.ID == id })]
	}
	first := get()
	found, real := read(first), p.arena.isles.world
	if found.Version != real.Version || len(found.Islands) != len(real.Islands) {
		t.Error("version", found.Version, "with", len(found.Islands), "islands")
	}
	if gate := of(found, "gate"); gate.Outline || text(gate.Island) != text(real.Island("gate")) {
		t.Error("an open island is", text(gate))
	}
	told := func(answer string) bool {
		secret := real.Island("onsen")
		return strings.Contains(answer, secret.Intro) || slices.ContainsFunc(secret.Cells, func(c *world.Cell) bool { return strings.Contains(answer, c.Text["day"]) })
	}
	if onsen := of(found, "onsen"); !onsen.Outline || len(onsen.Cells) != len(real.Island("onsen").Cells) || onsen.Cells[3].Col != real.Island("onsen").Cells[3].Col || told(first.Body.String()) {
		t.Error("an island that is not open is", text(onsen))
	}
	tag := first.Header().Get("ETag")
	if again := get("If-None-Match", tag); again.Code != 304 || again.Body.Len() != 0 {
		t.Error("the same answer is sent again", again.Code)
	}
	for _, open := range []bool{true, false} {
		if err := p.controls.setOpen(islandSwitch+"onsen", open); err != nil {
			t.Fatal(err)
		}
		answer := get("If-None-Match", tag)
		if open && (answer.Code != 200 || of(read(answer), "onsen").Outline || !told(answer.Body.String())) {
			t.Error("an island that has opened is not told", answer.Code)
		}
		if !open && answer.Code != 304 {
			t.Error("an island that has closed is still told", answer.Code)
		}
	}
	packed := get("Accept-Encoding", "gzip")
	reader, err := gzip.NewReader(packed.Body)
	if err != nil {
		t.Fatal(err)
	}
	var unpacked atlasAnswer
	if err := json.NewDecoder(reader).Decode(&unpacked); err != nil || text(unpacked) != text(found) {
		t.Error("the packed answer is another one", err)
	}
}
