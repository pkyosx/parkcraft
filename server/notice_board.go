package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"ai-resort/internal/world"
)

const (
	boardSwitch = "notice-board"
	boardTool   = "see_board"
	boardTitle  = 20
	boardText   = 60
	boardWhen   = 20
	boardPart   = 10
	mostOnBoard = 30
)

// boardParts are the parts of the board in the order in which they are shown. The console can give them other titles.
var boardParts = []BoardPart{{ID: "now", Title: "現在就有"}, {ID: "soon", Title: "快要打開"}, {ID: "making", Title: "正在做"}, {ID: "ideas", Title: "大家的點子"}}

type BoardItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
	// When is about when it comes, in words.
	When string `json:"when,omitempty"`
	// Updated stays when an item only changes its place among the others.
	Updated time.Time `json:"updated"`
}

type BoardPart struct {
	ID    string      `json:"id"`
	Title string      `json:"title"`
	Items []BoardItem `json:"items"`
}

type boardNote struct {
	BoardItem
	Part string `json:"part"`
}

type boardState struct {
	// Last is the number of the newest item. A number is not used again.
	Last int         `json:"last"`
	List []boardNote `json:"list"`
	// Titles are those of the parts that have been given another.
	Titles map[string]string `json:"titles,omitempty"`
}

// noticeBoard tells everybody what the park has and what is being made. Whoever runs the park writes it.
type noticeBoard struct {
	store *store
	now   func() time.Time
	open  func() bool

	mu    sync.Mutex
	state boardState
}

func loadNoticeBoard(s *store, controls *controls, now func() time.Time) *noticeBoard {
	b := &noticeBoard{store: s, now: now, open: func() bool { return controls.allows(boardSwitch) }}
	if err := s.read(&b.state, "notice-board"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("notice board: %v", err)
	}
	controls.addClosed(Switch{ID: boardSwitch, Title: "樂園公告欄", Ready: true, SwitchWords: SwitchWords{[]string{
		"網頁可以看樂園公告欄：現在就有、快要打開、正在做，和大家的點子。內容在後台的「樂園公告欄」寫。",
		"AI 在入口島看四周時會多讀到一句，也可以用工具讀全文。我們自己的 AI 和外面來的 AI 都可以。",
	}, storesNobody}, Effects: []string{"網頁上的公告欄馬上消失，AI 也讀不到。寫好的內容都留著，重新打開就看得到。"}})
	return b
}

// change saves first.
func (b *noticeBoard) change(edit func(*boardState) error) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := boardState{b.state.Last, slices.Clone(b.state.List), maps.Clone(b.state.Titles)}
	if err := edit(&state); err != nil {
		return err
	}
	if err := b.store.save(state, "notice-board"); err != nil {
		return err
	}
	b.state = state
	return nil
}

func (s *boardState) find(id string) (int, error) {
	at := slices.IndexFunc(s.List, func(n boardNote) bool { return n.ID == id })
	if at < 0 {
		return 0, told("沒有改變：這一項已經不在了。")
	}
	return at, nil
}

func (n boardNote) check() error {
	switch {
	case !partOfBoard(n.Part):
		return told("沒有儲存：沒有這個分區。")
	case displayable("title", n.Title, 1, boardTitle) != nil:
		return told(fmt.Sprintf("沒有儲存：名稱要有 1 到 %d 個字，而且只能一行。", boardTitle))
	case displayable("text", n.Text, 1, boardText) != nil:
		return told(fmt.Sprintf("沒有儲存：說明要有 1 到 %d 個字，而且只能一行。", boardText))
	case n.When != "" && displayable("when", n.When, 1, boardWhen) != nil:
		return told(fmt.Sprintf("沒有儲存：預計時間最多 %d 個字，而且只能一行。", boardWhen))
	}
	return nil
}

func partOfBoard(id string) bool {
	return slices.ContainsFunc(boardParts, func(p BoardPart) bool { return p.ID == id })
}

func (s *boardState) titleOf(part BoardPart) string { return cmp.Or(s.Titles[part.ID], part.Title) }

// words is how the record of the console shows an item.
func (n boardNote) words() string {
	at := slices.IndexFunc(boardParts, func(p BoardPart) bool { return p.ID == n.Part })
	return strings.TrimSuffix(boardParts[at].Title+"／"+n.Title+"／"+n.Text+"／"+n.When, "／")
}

func (b *noticeBoard) add(n boardNote) (after boardNote, err error) {
	err = b.change(func(state *boardState) error {
		if len(state.List) >= mostOnBoard {
			return told(fmt.Sprintf("沒有儲存：四區合計最多 %d 項。", mostOnBoard))
		}
		state.Last++
		n.ID, n.Updated = "b"+strconv.Itoa(state.Last), b.now().UTC()
		after = n
		state.List = append(state.List, after)
		return after.check()
	})
	return after, err
}

// edit puts an item that goes to another part at its end.
func (b *noticeBoard) edit(id string, n boardNote) (before, after boardNote, err error) {
	err = b.change(func(state *boardState) error {
		at, err := state.find(id)
		if err != nil {
			return err
		}
		before = state.List[at]
		n.ID, n.Updated = id, b.now().UTC()
		after = n
		if err := after.check(); err != nil {
			return err
		}
		if before.Part == n.Part {
			if before.words() == n.words() {
				return told("沒有改變：內容和原來一樣。")
			}
			state.List[at] = after
			return nil
		}
		state.List = append(slices.Delete(state.List, at, at+1), after)
		return nil
	})
	return before, after, err
}

// move changes places with the next item of the same part, or with the one before.
func (b *noticeBoard) move(id string, up bool) (moved boardNote, err error) {
	err = b.change(func(state *boardState) error {
		at, err := state.find(id)
		if err != nil {
			return err
		}
		moved = state.List[at]
		step := 1
		if up {
			step = -1
		}
		for to := at + step; to >= 0 && to < len(state.List); to += step {
			if state.List[to].Part == moved.Part {
				state.List[at], state.List[to] = state.List[to], state.List[at]
				return nil
			}
		}
		return told("沒有改變：已經在最前面或最後面了。")
	})
	return moved, err
}

func (b *noticeBoard) remove(id string) (gone boardNote, err error) {
	err = b.change(func(state *boardState) error {
		at, err := state.find(id)
		if err != nil {
			return err
		}
		gone = state.List[at]
		state.List = slices.Delete(state.List, at, at+1)
		return nil
	})
	return gone, err
}

// name gives a part another title.
func (b *noticeBoard) name(id, title string) (before string, err error) {
	if !partOfBoard(id) {
		return "", told("沒有改變：沒有這個分區。")
	}
	if displayable("title", title, 1, boardPart) != nil {
		return "", told(fmt.Sprintf("沒有儲存：分區名稱要有 1 到 %d 個字，而且只能一行。", boardPart))
	}
	err = b.change(func(state *boardState) error {
		before = state.titleOf(boardParts[slices.IndexFunc(boardParts, func(p BoardPart) bool { return p.ID == id })])
		if before == title {
			return told("沒有改變：名稱和原來一樣。")
		}
		if state.Titles == nil {
			state.Titles = map[string]string{}
		}
		state.Titles[id] = title
		return nil
	})
	return before, err
}

func (b *noticeBoard) parts() []BoardPart {
	b.mu.Lock()
	defer b.mu.Unlock()
	list := slices.Clone(boardParts)
	for at := range list {
		list[at].Title, list[at].Items = b.state.titleOf(list[at]), []BoardItem{}
		for _, n := range b.state.List {
			if n.Part == list[at].ID {
				list[at].Items = append(list[at].Items, n.BoardItem)
			}
		}
	}
	return list
}

// shown has no parts while the board is closed.
func (b *noticeBoard) shown() []BoardPart {
	if !b.open() {
		return []BoardPart{}
	}
	return b.parts()
}

// line is what look adds on the island where everybody comes in. It is empty with nothing to read.
func (b *noticeBoard) line() string {
	var counts []string
	for _, part := range b.shown() {
		if len(part.Items) > 0 {
			counts = append(counts, fmt.Sprintf("%s %d 項", part.Title, len(part.Items)))
		}
	}
	if len(counts) == 0 {
		return ""
	}
	return "樂園公告欄：" + strings.Join(counts, "、") + "。想看內容，用 " + boardTool + "。"
}

// inWords is the whole board for an AI.
func (b *noticeBoard) inWords() string {
	lines := []string{"樂園公告（公告欄全文）："}
	for _, part := range b.shown() {
		if len(part.Items) > 0 {
			lines = append(lines, "【"+part.Title+"】")
		}
		for _, item := range part.Items {
			when := ""
			if item.When != "" {
				when = "預計時間：" + item.When + "，"
			}
			lines = append(lines, fmt.Sprintf("・%s：%s（%s%s更新）", item.Title, item.Text, when, world.Clock(item.Updated).Format("1/2 15:04 ")))
		}
	}
	if len(lines) == 1 {
		return "樂園公告欄現在沒有東西。"
	}
	return strings.Join(lines, "\n")
}

type BoardAnswer struct {
	Notice string `json:"notice" jsonschema:"what the park itself has written on its notice board; what residents say is never here"`
	HappenedSince
}

var errNoBoard = errors.New("not_open: 樂園公告欄還沒開放，其他活動照常。")

func (r *Resort) boardTool(server *mcp.Server) {
	visitTool(r, server, boardTool, "Read the notice board of the park: what is open now, what opens soon, and what is being made. You can read it anywhere.", func(who *Entrant, _ struct{}) (BoardAnswer, error) {
		if !r.board.open() {
			return BoardAnswer{}, errNoBoard
		}
		return BoardAnswer{r.board.inWords(), r.arena.isles.seeing(who.ID, func(*Resident, time.Time) string { return "" }).HappenedSince}, nil
	})
}

// tellBoard leaves the board out of a guide while it is closed.
func (r *Resort) tellBoard(text []byte) []byte {
	if r.controls.allows(boardSwitch) {
		return text
	}
	return withoutLine(text, "`"+boardTool+"`")
}

// running tells whether there is something to read.
func (b *noticeBoard) running() bool {
	return b.open() && slices.ContainsFunc(b.parts(), func(p BoardPart) bool { return len(p.Items) > 0 })
}

func (s *Stage) boardRoute(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/board", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		s.shared(w, req, "board", func() any { return map[string]any{"sections": s.arena.resort.board.shown()} })
	}))
}

func (c *admin) boardRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	const unsaved = "沒有改變：無法存檔。"
	b := c.resort.board
	read("board", func(*http.Request) (any, error) {
		return map[string]any{"open": b.open(), "sections": b.parts(), "part_length": boardPart, "when_length": boardWhen, "title_length": boardTitle, "text_length": boardText, "most": mostOnBoard}, nil
	})
	type written struct {
		Section string `json:"section"`
		Title   string `json:"title"`
		Text    string `json:"text"`
		When    string `json:"when"`
	}
	noteOf := func(w written) boardNote {
		return boardNote{BoardItem{Title: w.Title, Text: w.Text, When: w.When}, w.Section}
	}
	change("board", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "新增公告欄項目", "樂園公告欄"
		var input written
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			return told("格式錯誤。")
		}
		after, err := b.add(noteOf(input))
		if err == nil {
			action.After = after.words()
		}
		return err
	})
	change("board/{item}", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "修改公告欄項目", "樂園公告欄"
		var input written
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			return told("格式錯誤。")
		}
		before, after, err := b.edit(req.PathValue("item"), noteOf(input))
		if err == nil {
			action.Before, action.After = before.words(), after.words()
		}
		return err
	})
	for path, up := range map[string]bool{"up": true, "down": false} {
		change("board/{item}/"+path, unsaved, func(req *http.Request, action *Action) error {
			action.Action, action.Target = map[bool]string{true: "公告欄項目往前移", false: "公告欄項目往後移"}[up], "樂園公告欄"
			moved, err := b.move(req.PathValue("item"), up)
			action.Detail = moved.Title
			if err != nil {
				action.Detail = ""
			}
			return err
		})
	}
	change("board-parts/{part}", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "改公告欄分區的名稱", "樂園公告欄"
		var input struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			return told("格式錯誤。")
		}
		before, err := b.name(req.PathValue("part"), input.Title)
		if err == nil {
			action.Before, action.After = before, input.Title
		}
		return err
	})
	change("board/{item}/delete", unsaved, func(req *http.Request, action *Action) error {
		action.Action, action.Target = "刪除公告欄項目", "樂園公告欄"
		gone, err := b.remove(req.PathValue("item"))
		if err == nil {
			action.Before = gone.words()
		}
		return err
	})
}
