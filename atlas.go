package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"ai-resort/internal/world"
)

// AtlasIsland is an island as the map draws it. Of a closed one only the outline is told.
type AtlasIsland struct {
	*world.Island
	Outline bool `json:"outline,omitempty"`
}

// atlas has all islands in one packed answer, so that a page need not ask for each.
type atlas struct {
	mu           sync.Mutex
	closed       string
	tag          string
	body, packed []byte
}

func outlineOf(island *world.Island) *world.Island {
	shape := &world.Island{ID: island.ID, Name: island.Name, Status: island.Status, Cells: []*world.Cell{}}
	for _, c := range island.Cells {
		shape.Cells = append(shape.Cells, &world.Cell{ID: c.ID, Col: c.Col, Row: c.Row, Things: []string{}, Exits: map[string]string{}, Text: map[string]string{}})
	}
	return shape
}

func (a *atlas) serve(i *Isles) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		tag, body, packed := a.current(i)
		h := w.Header()
		h.Set("Content-Type", "application/json; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		h.Set("ETag", tag)
		h.Set("Vary", "Accept-Encoding")
		if req.Header.Get("If-None-Match") == tag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		if strings.Contains(req.Header.Get("Accept-Encoding"), "gzip") {
			h.Set("Content-Encoding", "gzip")
			body = packed
		}
		h.Set("Content-Length", fmt.Sprint(len(body)))
		_, _ = w.Write(body)
	}
}

// current is made again whenever an island opens or closes.
func (a *atlas) current(i *Isles) (tag string, body, packed []byte) {
	i.mu.Lock()
	list, closed := []AtlasIsland{}, []string{}
	for _, island := range i.world.Islands {
		if i.shut(island.ID) != nil {
			closed = append(closed, island.ID)
			list = append(list, AtlasIsland{outlineOf(island), true})
			continue
		}
		list = append(list, AtlasIsland{island, false})
	}
	version := i.world.Version
	i.mu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	if key := strings.Join(closed, " "); a.body == nil || a.closed != key {
		a.closed = key
		a.body, _ = json.Marshal(map[string]any{"version": version, "islands": list})
		a.tag = fmt.Sprintf(`"%x"`, sha256.Sum256(a.body))[:18] + `"`
		var out bytes.Buffer
		zip := gzip.NewWriter(&out)
		_, _ = zip.Write(a.body)
		_ = zip.Close()
		a.packed = out.Bytes()
	}
	return a.tag, a.body, a.packed
}
