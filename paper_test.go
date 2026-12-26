package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

var (
	someVideo  = "\x00\x00\x00\x18ftypisom\x00\x00\x02\x00isommp41" + strings.Repeat("video", 400)
	somePoster = "\x89PNG\r\n\x1a\n" + strings.Repeat("poster", 200)
)

type pressRoom struct {
	*console
	police *watch
}

// openPress has the residents that the papers here are about.
func openPress(t *testing.T) *pressRoom {
	t.Helper()
	p := openPark(t, t.TempDir())
	for id, name := range map[string]string{"islander-2": "堆積木的海獺", "islander-3": "怕高的海鷗", "islander-6": "怕癢的海龜", "islander-7": "愛笑的白鯨"} {
		if _, err := p.entrants.issue(IssueInput{ID: id, Name: name, Model: "model-a", Effort: "low"}); err != nil {
			t.Fatal(err)
		}
	}
	c := &pressRoom{consoleOf(t, p), &watch{p, p.keeper(t, scanRole)}}
	c.signIn(t)
	return c
}

func sample(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/paper/" + file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// sample is an issue whose quotes have just been said and read by the police.
func (c *pressRoom) sample(t *testing.T) Paper {
	t.Helper()
	paper, err := readPaper([]byte(sample(t, "sample.json")))
	if err != nil {
		t.Fatal(err)
	}
	for n := range paper.Lead.Quotes {
		q := &paper.Lead.Quotes[n]
		c.police.say(t, q.SpeakerID, patrolPlace, q.Text)
		q.At = c.park.clock
	}
	c.police.patrolled(t)
	return paper
}

// story is a paper with one quote of the turtle, who has just said it.
func (c *pressRoom) story(t *testing.T, id string) (paper map[string]any, line string) {
	t.Helper()
	said := "今天贏了" + strings.TrimLeft(id, "0123456789-") + "！"
	line = c.police.say(t, "islander-6", patrolPlace, said)[0]
	at := c.park.clock
	c.police.patrolled(t)
	data := fmt.Sprintf(`{"lead":{"id":%q,"title":"海龜贏了","screen_title":"海龜贏了","video":null,"news_point":"海龜今天贏了","reporter_id":"reporter-1","reporter_name":"記者甲",
		"islands":["reversi"],"matches":["s1"],"people":["islander-6","islander-7"],"body":[[{"text":"白鯨輸了。海龜說："},{"quote":1}],[{"text":"大家回家。"}]],
		"quotes":[{"n":1,"speaker_id":"islander-6","speaker_name":"怕癢的海龜","text":%q,"at":%q,"island":"reversi","source":"public_talk"}]},
		"editor":{"id":"editor-1","name":"主編乙","comment":"有轉折。"},"others":[]}`, id, said, at.Format(time.RFC3339))
	if err := json.Unmarshal([]byte(data), &paper); err != nil {
		t.Fatal(err)
	}
	return paper, line
}

func (c *pressRoom) seen(t *testing.T, issue int) (found AdminPaper) {
	t.Helper()
	c.get(t, fmt.Sprintf("paper/%d", issue), &found)
	return found
}

func (c *pressRoom) print(t *testing.T, issue int) {
	t.Helper()
	c.act(t, fmt.Sprintf("paper/%d/publish", issue), fmt.Sprintf(`{"hash":%q,"agreed":"c-123"}`, c.seen(t, issue).Hash), 200)
}

func (c *pressRoom) open(path string) *httptest.ResponseRecorder {
	answer := httptest.NewRecorder()
	c.park.handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
	return answer
}

func (c *pressRoom) status(t *testing.T, issue int) string {
	t.Helper()
	var shown ShownPaper
	c.fetch(fmt.Sprintf("/api/paper/%d", issue), &shown)
	return shown.Status
}

func (c *pressRoom) stored(t *testing.T) []string {
	t.Helper()
	files, err := os.ReadDir(c.papers.folder())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	names := []string{}
	for _, file := range files {
		names = append(names, file.Name())
	}
	return names
}

func TestPaperSample(t *testing.T) {
	c := openPress(t)
	paper := c.sample(t)
	if paper.readable()+"\n" != sample(t, "sample.md") {
		t.Error("the text for readers:", paper.readable())
	}
	c.act(t, "paper", text(paper), 200)
	x := c.seen(t, 1)
	if x.Fault != "" || x.Text != paper.readable() || x.Paper.Status != paperDraft || len(x.Doubts) != 0 || x.Review.QuotesCheckedAt == nil {
		t.Error(text(x))
	}
	changed := strings.Replace(text(paper), "先不要呼吸，它會倒。", "先不要呼吸，它會到。", 1)
	if said := c.act(t, "paper", changed, 409); said != "沒有收下：第 1 句引用現在不能用。" {
		t.Error("one other character:", said)
	}
	c.print(t, 1)
	if x := c.seen(t, 1); *x.Review.SafetyCheckedBy != paperReviewer || x.Paper.Status != paperPublished {
		t.Error(text(x))
	}
	c.patrols.mu.Lock()
	c.patrols.suspects = append(c.patrols.suspects, Suspect{ID: "v1", Who: "islander-3", At: c.park.clock, Records: []Utterance{{ID: c.papers.issues[0].Lines[2][0]}}})
	c.patrols.mu.Unlock()
	if got := c.status(t, 1); got != paperWithdrawn {
		t.Error("with a suspect line:", got)
	}
	if said := c.act(t, "paper", text(paper), 409); said != "沒有收下：第 2 句引用現在不能用。" {
		t.Error("handed in again:", said)
	}
}

func TestPaperDoubts(t *testing.T) {
	c := openPress(t)
	paper, _ := c.story(t, "2026-12-24-one")
	paper["lead"].(map[string]any)["body"].([]any)[0].([]any)[0].(map[string]any)["text"] = "海龜贏了，白鯨在旁邊聽到："
	draft := text(paper)
	answer := c.send("POST", "paper", draft, nil)
	var asks struct {
		Doubts []PaperDoubt
		Of     string
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &asks); err != nil || answer.Code != 409 || asks.Of != sumOf(draft) || !slices.Equal(asks.Doubts, []PaperDoubt{{1, "愛笑的白鯨", "怕癢的海龜"}}) {
		t.Error("the speaker in doubt:", answer.Code, answer.Body)
	}
	for _, wrong := range []string{"confirm=2", "confirm=1&confirm=2", "confirm=1&confirm=1", "confirm=x"} {
		c.act(t, "paper?of="+asks.Of+"&"+wrong, draft, 409)
	}
	c.act(t, "paper?confirm=1", draft, 409)
	confirmed := "paper?confirm=1&of=" + asks.Of
	if said := c.act(t, confirmed, draft+" ", 409); !strings.Contains(said, "請確認") {
		t.Error("a confirmation for another draft:", said)
	}
	c.act(t, confirmed, draft, 200)
	if last := c.recorded(t, "").Log[0]; !strings.Contains(last.Detail, "第 1 句") || !strings.Contains(last.Detail, "人工確認") {
		t.Error("the record:", text(last))
	}
	if x := c.seen(t, 1); len(x.Doubts) != 1 || x.Fault != "" {
		t.Error(text(x))
	}
}

func TestPaperRefuses(t *testing.T) {
	c := openPress(t)
	c.issue(t, "stranger", "model-a")
	c.imprison(t, "stranger")
	if _, err := c.entrants.issue(IssueInput{ID: "tester-1", Name: "測試的水母", Model: "model-a", Effort: "low", Kind: testerKind}); err != nil {
		t.Fatal(err)
	}
	good, _ := c.story(t, "2026-12-24-one")
	raw := text(good)
	lead := func(x map[string]any) map[string]any { return x["lead"].(map[string]any) }
	quote := func(x map[string]any) map[string]any { return lead(x)["quotes"].([]any)[0].(map[string]any) }
	piece := func(x map[string]any, i int) map[string]any {
		return lead(x)["body"].([]any)[0].([]any)[i].(map[string]any)
	}
	for name, item := range map[string]struct {
		edit func(x map[string]any)
		want string
	}{
		"somebody who is not listed":  {func(x map[string]any) { piece(x, 0)["text"] = "怕高的海鷗來了，海龜說：" }, "文章裡有怕高的海鷗"},
		"not listed, in the comment":  {func(x map[string]any) { x["editor"].(map[string]any)["comment"] = "怕高的海鷗也在。" }, "文章裡有怕高的海鷗"},
		"a day that is still to come": {func(x map[string]any) { lead(x)["id"] = "2099-01-01-one" }, "lead.id"},
		"a day that does not exist":   {func(x map[string]any) { lead(x)["id"] = "2026-02-30-one" }, "lead.id"},
		"an unknown field":            {func(x map[string]any) { quote(x)["lines"] = []string{"m1"} }, "lines"},
		"no news point":               {func(x map[string]any) { lead(x)["news_point"] = "" }, "news_point"},
		"a long title for the screen": {func(x map[string]any) { lead(x)["screen_title"] = strings.Repeat("長", 11) }, "screen_title"},
		"an address":                  {func(x map[string]any) { lead(x)["title"] = "看 evil.example/x" }, "title"},
		"an address in wide letters":  {func(x map[string]any) { lead(x)["title"] = "看ｅｖｉｌ．ｓｈｏｐ" }, "title"},
		"markup":                      {func(x map[string]any) { x["editor"].(map[string]any)["comment"] = "<b>好" }, "editor.comment"},
		"two lines":                   {func(x map[string]any) { lead(x)["news_point"] = "兩\n行" }, "news_point"},
		"something invisible":         {func(x map[string]any) { piece(x, 0)["text"] = "海龜\u200b說：" }, "body 第 1 段"},
		"a quote in the narration":    {func(x map[string]any) { piece(x, 0)["text"] = "海龜說：「好」，又說：" }, "body 第 1 段"},
		"a quote in the title":        {func(x map[string]any) { lead(x)["title"] = "「我贏了」" }, "title"},
		"a video from elsewhere": {func(x map[string]any) {
			lead(x)["video"] = map[string]any{"url": "/x", "poster": "/y"}
		}, "video"},
		"an unknown island":        {func(x map[string]any) { quote(x)["island"] = "moon" }, "第 1 句"},
		"a quote that is not said": {func(x map[string]any) { quote(x)["text"] = "我輸了" }, "第 1 句引用現在不能用"},
		"another time":             {func(x map[string]any) { quote(x)["at"] = "2020-01-01T00:00:00Z" }, "第 1 句引用現在不能用"},
		"another name":             {func(x map[string]any) { quote(x)["speaker_name"] = "膽小的海龜" }, "第 1 句"},
		"a speaker not in people":  {func(x map[string]any) { lead(x)["people"] = []string{"islander-7"} }, "第 1 句"},
		"a quote that is not used": {func(x map[string]any) {
			lead(x)["body"] = []any{[]any{map[string]any{"text": "海龜贏了。"}}}
		}, "第 1 句"},
		"a quote that is not there": {func(x map[string]any) { piece(x, 1)["quote"] = 2 }, "第 2 句"},
		"somebody else named last":  {func(x map[string]any) { piece(x, 0)["text"] = "海龜贏了，白鯨說：" }, "請確認說話的人：第 1 句"},
		"only somebody else named":  {func(x map[string]any) { piece(x, 0)["text"] = "白鯨說：" }, "同一段沒有提到"},
		"nobody named":              {func(x map[string]any) { piece(x, 0)["text"] = "接著聽到：" }, "第 1 句"},
		"named in another paragraph": {func(x map[string]any) {
			lead(x)["body"] = []any{[]any{map[string]any{"text": "海龜來了。"}}, []any{map[string]any{"quote": 1}}}
		}, "第 1 句"},
		"somebody in jail": {func(x map[string]any) { lead(x)["people"] = []string{"islander-6", "stranger"} }, "people 第 2 位"},
		"a test resident":  {func(x map[string]any) { lead(x)["people"] = []string{"islander-6", "tester-1"} }, "people 第 2 位"},
		"nobody we know":   {func(x map[string]any) { lead(x)["people"] = []string{"islander-6", "nobody"} }, "people 第 2 位"},
	} {
		var x map[string]any
		if err := json.Unmarshal([]byte(raw), &x); err != nil {
			t.Fatal(err)
		}
		item.edit(x)
		said := c.act(t, "paper", text(x), 409)
		if !strings.HasPrefix(said, "沒有收下") || !strings.Contains(said, item.want) {
			t.Errorf("%s: %s", name, said)
		}
		if strings.Contains(said, "獄") || strings.Contains(said, "警察") {
			t.Errorf("%s tells why: %s", name, said)
		}
	}
	for name, body := range map[string]string{"no JSON": "x", "something after it": raw + "{}", "too long": `{"lead":{"title":"` + strings.Repeat("a", paperSize) + `"}}`} {
		if said := c.act(t, "paper", body, 409); !strings.HasPrefix(said, "沒有收下") {
			t.Errorf("%s: %s", name, said)
		}
	}
	if len(c.papers.issues) != 0 {
		t.Error("a refused draft was kept")
	}
	if said := c.act(t, "paper?confirm=1", raw, 409); !strings.Contains(said, "不要附確認") {
		t.Error("a confirmation that nobody asked for:", said)
	}
	c.act(t, "paper", raw, 200)
}

func TestLastNamed(t *testing.T) {
	names := map[string][]string{"怕癢的海龜": {"a"}, "慢慢的海龜": {"b"}, "海龜": {"a", "b"}, "愛笑的白鯨": {"c"}, "白鯨": {"c"}, "白鯨寶寶": {"d"}}
	for words, want := range map[string]string{"": "", "沒有人": "", "海龜說": "", "白鯨和怕癢的海龜說": "a", "怕癢的海龜和白鯨說": "c", "白鯨寶寶說": "d", "白鯨寶寶看著白鯨": "c"} {
		if got := lastNamed(words, names); got != want {
			t.Errorf("%s: %q, not %q", words, got, want)
		}
	}
}

func TestPaperPublish(t *testing.T) {
	c := openPress(t)
	paper, _ := c.story(t, "2026-12-24-one")
	// What the server fills in is not taken from the draft.
	paper["issue"], paper["date"], paper["status"], paper["published_at"] = 7, "1999-01-01", "published", "1999-01-01T00:00:00Z"
	paper["review"] = map[string]any{"safety_checked_by": "me"}
	c.act(t, "paper", text(paper), 200)
	x := c.seen(t, 1)
	if x.Paper.Status != paperDraft || x.Paper.Date != x.Paper.Lead.ID[:len(time.DateOnly)] || x.Paper.PublishedAt != nil || x.Review.SafetyCheckedBy != nil || x.Review.QuotesCheckedAt == nil {
		t.Fatal(text(x))
	}
	draft, unknown := c.open("/api/paper/1"), c.open("/api/paper/99")
	if draft.Code != 404 || unknown.Code != 404 || draft.Body.String() != unknown.Body.String() || text(draft.Header()) != text(unknown.Header()) {
		t.Error("a draft can be told from an unknown number:", draft, unknown)
	}
	for _, body := range []string{"", `{}`, fmt.Sprintf(`{"hash":%q,"agreed":"c-123"}`, sumOf("x")), fmt.Sprintf(`{"hash":%q}`, x.Hash), fmt.Sprintf(`{"hash":%q,"agreed":"有 空白"}`, x.Hash)} {
		c.act(t, "paper/1/publish", body, 409)
	}
	paper["lead"].(map[string]any)["news_point"] = "海龜終於贏了"
	c.act(t, "paper", text(paper), 200)
	if said := c.act(t, "paper/1/publish", fmt.Sprintf(`{"hash":%q,"agreed":"c-123"}`, x.Hash), 409); !strings.Contains(said, "不一樣") {
		t.Error("the hash of an earlier draft:", said)
	}
	var front struct {
		Latest *ShownPaper
		Issues []PaperRow
		Begun  bool
	}
	if c.fetch("/api/paper", &front); front.Begun || front.Latest != nil || len(front.Issues) != 0 {
		t.Error("a draft shows before the first issue:", text(front))
	}
	c.print(t, 1)
	if last := c.recorded(t, "").Log[0]; last.Action.Action != "放上小報" || !strings.Contains(last.Detail, "c-123") || last.After != c.seen(t, 1).Hash {
		t.Error("the record:", text(last))
	}
	c.act(t, "paper", text(paper), 409)
	var park struct{ Paper bool }
	if c.fetch("/api/islands", &park); !park.Paper {
		t.Error("the map does not tell that there is a paper")
	}

	second, _ := c.story(t, "2026-12-23-two")
	c.act(t, "paper", text(second), 200)
	// A draft that nobody has read gives its number to the next one.
	third, _ := c.story(t, "2026-12-24-three")
	c.act(t, "paper", text(third), 200)
	c.print(t, 2)
	if c.fetch("/api/paper", &front); !front.Begun || front.Latest == nil || front.Latest.Issue != 2 || len(front.Issues) != 2 || front.Issues[0].ID != "2026-12-24-three" || front.Issues[1].Issue != 1 {
		t.Error(text(front))
	}

	c.act(t, "paper/2/withdraw", "", 200)
	c.act(t, "paper/2/withdraw", "", 409)
	answer := c.open("/api/paper/2").Body.String()
	if want := fmt.Sprintf(`{"issue":2,"date":%q,"status":"withdrawn"}`, front.Latest.Date); strings.TrimSpace(answer) != want {
		t.Error("a withdrawn issue answers", answer)
	}
	if c.fetch("/api/paper", &front); front.Latest.Issue != 1 || len(front.Issues) != 1 {
		t.Error("a withdrawn issue is still listed:", text(front))
	}
	c.act(t, "paper/1/withdraw", "", 200)
	front.Latest = nil
	if c.fetch("/api/paper", &front); !front.Begun || front.Latest != nil || len(front.Issues) != 0 {
		t.Error("after every issue was withdrawn:", text(front))
	}
	if c.fetch("/api/islands", &park); park.Paper {
		t.Error("the map tells of a paper that was withdrawn")
	}
	// A correction does not make readers forget that the issue was withdrawn.
	third["lead"].(map[string]any)["title"] = "海龜又贏了"
	c.act(t, "paper", text(third), 200)
	if got := c.status(t, 2); got != paperWithdrawn {
		t.Error("while it is corrected:", got)
	}
	c.again(t)
	c.print(t, 2)
	if x := c.seen(t, 2); x.Paper.CorrectedAt == nil || x.WithdrawnAt != nil || c.status(t, 2) != paperPublished {
		t.Error("published again:", text(x))
	}
}

func TestPaperPublicFields(t *testing.T) {
	c := openPress(t)
	paper := c.sample(t)
	c.act(t, "paper", text(paper), 200)
	c.act(t, "paper/1/media", someVideo, 200)
	c.act(t, "paper/1/media", somePoster, 200)
	c.print(t, 1)
	for _, path := range []string{"/api/paper", "/api/paper/1"} {
		answer := c.open(path)
		if answer.Code != 200 || answer.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(path, answer.Code, answer.Header())
		}
		body := answer.Body.String()
		for _, secret := range []string{"review", "speaker_id", "people", `"at"`, "source", "public_talk", "reporter_id", "reporter-", "editor-1", "islander", c.papers.issues[0].Lines[1][0], "sha256", "hash", "agreed", "c-123", "patrol", c.papers.issues[0].Video.File, c.seen(t, 1).Hash} {
			if strings.Contains(body, secret) {
				t.Errorf("%s has %q", path, secret)
			}
		}
		t.Log(path, body)
	}
}

func TestPaperFalls(t *testing.T) {
	for name, falls := range map[string]func(t *testing.T, c *pressRoom, line string){
		"the line is removed":                  func(t *testing.T, c *pressRoom, line string) { c.act(t, "lines/"+line+"/retract", "", 200) },
		"the speaker is jailed":                func(t *testing.T, c *pressRoom, _ string) { c.imprison(t, "islander-6") },
		"somebody who says nothing is blocked": func(t *testing.T, c *pressRoom, _ string) { c.act(t, "entrants/islander-7/block", "", 200) },
	} {
		t.Run(name, func(t *testing.T) {
			c := openPress(t)
			paper, line := c.story(t, "2026-12-24-one")
			c.act(t, "paper", text(paper), 200)
			c.act(t, "paper/1/media", someVideo, 200)
			c.act(t, "paper/1/media", somePoster, 200)
			c.print(t, 1)
			for _, part := range []string{"", "/video", "/poster"} {
				if code := c.open("/api/paper/1" + part).Code; code != 200 {
					t.Fatal(part, code)
				}
			}
			if latest := c.papers.latest(); latest == nil || latest.Issue != 1 || latest.Lead == nil {
				t.Error("the latest issue:", text(latest))
			}
			falls(t, c, line)
			if latest := c.papers.latest(); latest != nil {
				t.Error("the latest issue is still there:", text(latest))
			}
			for _, part := range []string{"/video", "/poster"} {
				if code := c.open("/api/paper/1" + part).Code; code != 404 {
					t.Error(part, "is still there:", code)
				}
			}
			if got := c.status(t, 1); got != paperWithdrawn {
				t.Error("the text is still there:", got)
			}
			log := c.recorded(t, "").Log
			if at := slices.IndexFunc(log, func(a struct {
				Action
				Name string
			}) bool {
				return a.Action.Action == "自動撤下小報"
			}); at < 0 || log[at].Who != "伺服器" {
				t.Error("no record:", text(log))
			}
			c.act(t, "paper/1/publish", fmt.Sprintf(`{"hash":%q,"agreed":"c-123"}`, c.seen(t, 1).Hash), 409)
			if name != "the speaker is jailed" {
				return
			}
			c.letGo(t, "k1")
			c.again(t)
			if got := c.status(t, 1); got != paperWithdrawn {
				t.Error("it came back by itself:", got)
			}
			c.print(t, 1)
			if got := c.status(t, 1); got != paperPublished {
				t.Error("a person cannot publish it again:", got)
			}
		})
	}
}

func TestPaperTend(t *testing.T) {
	c := openPress(t)
	paper, _ := c.story(t, "2026-12-24-one")
	c.act(t, "paper", text(paper), 200)
	c.print(t, 1)
	c.papers.tend(c.park.clock)
	c.imprison(t, "islander-6")
	c.papers.tend(c.park.clock.Add(paperEvery - time.Second))
	if c.papers.issues[0].Status != paperPublished {
		t.Error("looked too early")
	}
	// A withdrawal counts although it cannot be saved, and is saved later.
	folder := filepath.Join(c.dir, "paper")
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	c.papers.tend(c.park.clock.Add(paperEvery))
	if err := os.Chmod(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if x := c.papers.issues[0]; x.Status != paperWithdrawn || !x.unsaved {
		t.Error("after a minute:", x.Status, x.unsaved)
	}
	c.papers.tend(c.park.clock.Add(2 * paperEvery))
	c.letGo(t, "k1")
	c.again(t)
	if got := c.status(t, 1); got != paperWithdrawn {
		t.Error("after a restart:", got)
	}
}

func TestPaperMedia(t *testing.T) {
	c := openPress(t)
	paper, _ := c.story(t, "2026-12-24-one")
	c.act(t, "paper/1/media", someVideo, 409)
	c.act(t, "paper", text(paper), 200)
	before := c.seen(t, 1).Hash
	refused := func(what, body, want string, change func(*http.Request)) {
		t.Helper()
		answer := c.send("POST", "paper/1/media", body, change)
		if answer.Code != 409 || !strings.Contains(answer.Body.String(), want) {
			t.Error(what, answer.Code, answer.Body)
		}
		if left := c.stored(t); len(left) != 0 {
			t.Error(what, "left", left)
		}
	}
	unannounced := func(req *http.Request) { req.ContentLength = -1 }
	largeVideo, largePoster := someVideo+strings.Repeat("x", videoSize), somePoster+strings.Repeat("x", posterSize)
	refused("a large video", largeVideo, "20 MB", nil)
	refused("a large video of unknown size", largeVideo, "20 MB", unannounced)
	refused("a large poster", largePoster, "2 MB", nil)
	refused("a large poster of unknown size", largePoster, "2 MB", unannounced)
	refused("a page", "<!doctype html><script>", "只收", func(req *http.Request) { req.Header.Set("Content-Type", "video/mp4") })
	refused("nothing", "", "只收", nil)
	refused("a video that is cut off", someVideo, "沒有傳完", func(req *http.Request) {
		req.Body, req.ContentLength = io.NopCloser(io.MultiReader(strings.NewReader(someVideo), iotest.ErrReader(io.ErrUnexpectedEOF))), int64(2*len(someVideo))
	})

	c.act(t, "paper/1/media", someVideo, 200)
	x := c.seen(t, 1)
	if x.Hash == before || x.Video.SHA256 != sumOf(someVideo) {
		t.Error("the hash does not cover the video:", text(x))
	}
	if said := c.act(t, "paper/1/publish", fmt.Sprintf(`{"hash":%q,"agreed":"c-123"}`, x.Hash), 409); !strings.Contains(said, "封面") {
		t.Error("a video without a poster:", said)
	}
	c.act(t, "paper/1/media", somePoster, 200)
	if code := c.open("/api/paper/1/video").Code; code != 404 {
		t.Error("the video of a draft is public:", code)
	}
	if answer := c.send("GET", "paper/1/video", "", nil); answer.Body.String() != someVideo {
		t.Error("the console does not have the video:", answer.Code)
	}
	c.act(t, "paper/1/media", somePoster+"2", 200)
	if left := c.stored(t); len(left) != 2 {
		t.Error("the old poster stays:", left)
	}

	full := filepath.Join(c.papers.folder(), "old.mp4")
	if err := errors.Join(os.WriteFile(full, nil, 0o600), os.Truncate(full, mediaRoom-4000)); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*http.Request){nil, unannounced} {
		if answer := c.send("POST", "paper/1/media", someVideo, change); answer.Code != 409 || !strings.Contains(answer.Body.String(), "300 MB") {
			t.Error("beyond the room for all files:", answer.Code, answer.Body)
		}
	}
	if err := os.WriteFile(filepath.Join(c.papers.folder(), ".draft-1"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.again(t)
	if left := c.stored(t); len(left) != 2 || slices.Contains(left, "old.mp4") || slices.Contains(left, ".draft-1") {
		t.Error("after a restart:", left)
	}

	c.print(t, 1)
	c.act(t, "paper/1/media", someVideo, 409)
	c.act(t, "paper/1/media/remove", "", 409)
	part := func(name, span string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/api/paper/1/"+name, nil)
		if span != "" {
			req.Header.Set("Range", span)
		}
		answer := httptest.NewRecorder()
		c.park.handler.ServeHTTP(answer, req)
		return answer
	}
	for name, kind := range map[string]string{"video": "video/mp4", "poster": "image/png"} {
		h := part(name, "").Header()
		if h.Get("Content-Type") != kind || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Cache-Control") != "no-store" {
			t.Error(name, h)
		}
	}
	if answer := part("video", "bytes=4-7"); answer.Code != 206 || answer.Body.String() != "ftyp" {
		t.Error("a part:", answer.Code, answer.Body)
	}
	// from asks for the video through the public port.
	from := func(address string) int {
		req := httptest.NewRequest("GET", "/api/paper/1/video", nil)
		if address != "" {
			req.Header.Set("X-Forwarded-For", "203.0.113.200, "+address)
		}
		answer := httptest.NewRecorder()
		fromPublicPort(c.park.handler).ServeHTTP(answer, req)
		return answer.Code
	}
	const home, other = "198.51.100.1", "198.51.100.2"
	var leave []func()
	hold := func(source string) {
		t.Helper()
		done, ok := c.papers.videos.take("", source)
		if !ok {
			t.Fatal("no place for", source)
		}
		leave = append(leave, done)
	}
	for range videosOfSource {
		hold(home)
	}
	if from(home) != 503 || from(other) != 200 || part("video", "").Code != 200 || from("") != 403 {
		t.Error("one source has all of its places:", from(home), from(other), part("video", "").Code, from(""))
	}
	for i := range mostVideos - videosOfSource {
		hold(fmt.Sprint("viewer ", i))
	}
	if answer := part("video", ""); answer.Code != 503 || answer.Header().Get("Retry-After") == "" || from(other) != 503 {
		t.Error("too many at once:", answer.Code)
	}
	for _, done := range leave {
		done()
	}
	for range videosOfSource + 1 {
		if code := from(home); code != 200 {
			t.Error("a place is not given back:", code)
		}
	}

	// As after a backup, which has no files.
	if err := os.RemoveAll(c.papers.folder()); err != nil {
		t.Fatal(err)
	}
	var shown ShownPaper
	if c.fetch("/api/paper/1", &shown); shown.Status != paperPublished || shown.Lead.Video != nil || part("poster", "").Code != 404 {
		t.Error("without its files:", text(shown))
	}
	c.act(t, "paper/1/withdraw", "", 200)
	c.act(t, "paper/1/publish", fmt.Sprintf(`{"hash":%q,"agreed":"c-123"}`, c.seen(t, 1).Hash), 409)
	c.act(t, "paper/1/media/remove", "", 200)
	c.print(t, 1)
}

// TestPaperUploadLimits sends over a real connection, where the short time that the
// console gives other requests counts.
func TestPaperUploadLimits(t *testing.T) {
	c := openPress(t)
	paper, _ := c.story(t, "2026-12-24-one")
	c.act(t, "paper", text(paper), 200)
	server := httptest.NewUnstartedServer(c.console.handler)
	server.Config.ReadTimeout = 300 * time.Millisecond
	server.Start()
	defer server.Close()
	send := func(token string) (int, error) {
		in, out := io.Pipe()
		go func() {
			half := len(someVideo) / 2
			_, _ = io.WriteString(out, someVideo[:half])
			time.Sleep(700 * time.Millisecond)
			_, err := io.Copy(out, bytes.NewReader([]byte(someVideo[half:])))
			_ = out.CloseWithError(err)
		}()
		req, _ := http.NewRequest("POST", server.URL+"/admin/api/paper/1/media", in)
		req.Host = consoleHost
		req.Header.Set("Origin", "http://"+consoleHost)
		req.Header.Set("X-Admin-Token", token)
		req.AddCookie(c.cookie)
		answer, err := server.Client().Do(req)
		if err != nil {
			return 0, err
		}
		return answer.StatusCode, answer.Body.Close()
	}
	if code, err := send(c.token); code != 200 {
		t.Error("a slow upload:", code, err)
	}
	if code, _ := send("wrong"); code == 200 {
		t.Error("an upload without the token")
	}
	if x := c.seen(t, 1); x.Video == nil || x.Video.Size != int64(len(someVideo)) {
		t.Error(text(x.Video))
	}
}

func TestPaperHelper(t *testing.T) {
	c := openPress(t)
	c.helperPassword(t, helperPassword)
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal(code)
	}
	paper, _ := c.story(t, "2026-12-24-one")
	c.act(t, "paper", text(paper), 200)
	c.act(t, "paper/1/media", someVideo, 200)
	c.act(t, "paper/1/media", somePoster, 200)
	c.act(t, "paper/1/media/remove", "", 200)
	c.print(t, 1)
	c.act(t, "paper/1/withdraw", "", 200)
	c.get(t, "paper", &struct{}{})
}

func TestPaperUnlisted(t *testing.T) {
	c := openPress(t)
	// One is called just what everybody calls the turtle, and one is part of her name.
	for id, name := range map[string]string{"plain": "海龜", "part": "怕癢", "whale": "白鯨"} {
		if _, err := c.entrants.issue(IssueInput{ID: id, Name: name, Model: "model-a", Effort: "low"}); err != nil {
			t.Fatal(err)
		}
	}
	paper := Paper{Lead: PaperStory{People: []string{"islander-6"}}}
	for words, want := range map[string]string{"海龜說": "", "怕癢的海龜說": "", "怕癢走了": "怕癢", "白鯨說": "白鯨", "愛笑的白鯨說": "愛笑的白鯨"} {
		paper.Others = []PaperOther{{Title: "標題", WhyNot: words}}
		if got := c.unlisted(paper); got != want {
			t.Errorf("%s: %q, not %q", words, got, want)
		}
	}
}
