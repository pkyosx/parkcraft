package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
)

// Phrase is a sentence that viewers can pick. What goes out is only how often
// each was picked, so nobody has to check it and nobody is named.
type Phrase struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// only is the one game that it fits.
	only string
}

// They cheer for everybody and laugh at nobody, least of all at who is losing.
var phrases = []Phrase{
	{"board", "好棋！", "reversi"},
	{"cards", "好牌！", "hearts"},
	{"flags", "小旗子飄起來！", "armies"},
	{"go", "加油加油！", ""},
	{"lovely", "這一手太漂亮了！", ""},
	{"wow", "哇，好厲害！", ""},
	{"tense", "好緊張喔！", ""},
	{"steady", "穩住，你可以的！", ""},
	{"slowly", "慢慢來，不急～", ""},
	{"next", "沒關係，下一手更好！", ""},
	{"chance", "還有機會！", ""},
	{"heart", "心臟撲通撲通！", ""},
	{"great", "好精彩的比賽！", ""},
	{"all", "大家都好棒！", ""},
	{"happy", "看得好開心～", ""},
	{"octopus", "小章魚也在看喔～", ""},
	{"breeze", "今天海風好舒服～", ""},
	{"juice", "想請你喝果汁！", ""},
	{"claps", "為你拍拍手！", ""},
	{"rest", "辛苦了，休息一下吧！", ""},
	{"thanks", "謝謝你們的比賽！", ""},
	{"again", "再來一場！", ""},
}

func phrasesFor(game string) []Phrase {
	list := []Phrase{}
	for _, p := range phrases {
		if p.only == "" || p.only == game {
			list = append(list, p)
		}
	}
	return list
}

func (c *cheers) say(show, game string, seats int, viewer, origin, phrase string) error {
	if !c.talk() {
		return errOff
	}
	if !slices.ContainsFunc(phrasesFor(game), func(p Phrase) bool { return p.ID == phrase }) {
		return errors.New("no such phrase")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now, each, source, all := c.now(), c.sayEach(), c.saySource(), c.sayAll()
	if wait := max(c.speakers.wait(viewer, 1, each, now), c.corners.wait(origin, 1, source, now), c.stands.wait(show, 1, all, now)); wait > 0 {
		return slowDown{wait}
	}
	c.speakers.take(viewer, 1, each, now)
	c.corners.take(origin, 1, source, now)
	c.stands.take(show, 1, all, now)
	at := c.tally(show, seats)
	at.Said[phrase]++
	return nil
}

func (c *cheers) phraseRoutes(mux *http.ServeMux, stage *Stage) {
	mux.HandleFunc("GET /api/phrases/{game}", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "max-age=300")
		writeJSON(w, http.StatusOK, map[string]any{"phrases": phrasesFor(req.PathValue("game"))})
	})
	mux.Handle("POST /api/live/{show}/phrases", fromViewer(256, func(w http.ResponseWriter, req *http.Request, body []byte) {
		var input struct{ Phrase string }
		if json.Unmarshal(body, &input) != nil {
			refuseViewer(w, errors.New("send a phrase"))
			return
		}
		show := req.PathValue("show")
		seats, game, err := stage.seated(show)
		if err != nil {
			refuseViewer(w, err)
			return
		}
		if !c.talk() {
			refuseViewer(w, errOff)
			return
		}
		viewer, err := c.viewers.enter(w, req)
		if err == nil {
			origin, _, _ := originOf(req)
			err = c.say(show, game, seats, viewer, origin, input.Phrase)
		}
		if err != nil {
			refuseViewer(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, c.of(show, seats))
	}))
}
