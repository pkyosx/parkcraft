package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// switchboard is a park with open numbers and a checker that verdict speaks for.
type switchboard struct {
	*park
	tokens map[string]string

	mu      sync.Mutex
	verdict func(text string) string
	checked []string
}

func openLines(t *testing.T, ids ...string) *switchboard {
	t.Helper()
	p := openPark(t, t.TempDir())
	// Counts start anew at midnight.
	p.at(10, 0)
	return linesIn(t, p, ids...)
}

func linesIn(t *testing.T, p *park, ids ...string) *switchboard {
	t.Helper()
	b := &switchboard{park: p, tokens: map[string]string{}, verdict: func(text string) string {
		if strings.Contains(text, "壞") {
			return verdictBlock
		}
		return verdictPass
	}}
	b.flip(t, true)
	b.taking(t, true)
	for _, id := range ids {
		b.tokens[id] = p.issue(t, id, "model-a")
		p.put(id, pierSpot)
	}
	b.watch(t)
	return b
}

func (b *switchboard) flip(t *testing.T, open bool) {
	t.Helper()
	if err := b.controls.setOpen(lineSwitch, open); err != nil {
		t.Fatal(err)
	}
}

// taking opens or closes the tip line alone.
func (b *switchboard) taking(t *testing.T, open bool) {
	t.Helper()
	if err := b.controls.setOpen(tipSwitch, open); err != nil {
		t.Fatal(err)
	}
}

func (b *switchboard) judges(verdict func(string) string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.verdict = verdict
}

func (b *switchboard) checks() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.checked)
}

// watch lets a checker work at the desk of the park as it is now.
func (b *switchboard) watch(t *testing.T) {
	done, desk := make(chan struct{}), b.speech
	t.Cleanup(func() { close(done) })
	desk.seen = time.Now()
	go func() {
		for {
			select {
			case <-done:
				return
			default:
			}
			work := desk.next(done, 1, 100*time.Millisecond)
			if work == nil {
				continue
			}
			b.mu.Lock()
			verdict := b.verdict
			b.checked = append(b.checked, work.Lines[0].Text)
			b.mu.Unlock()
			_ = desk.result(work.Batch, map[string]string{work.Lines[0].ID: verdict(work.Lines[0].Text)})
		}
	}()
}

// phone uses the phone of somebody. want is how a refusal begins.
func (b *switchboard) phone(t *testing.T, id string, input CallInput, want string) (answer LineAnswer) {
	t.Helper()
	b.rested(id)
	problem := b.use(t, b.tokens[id], phoneTool, input, &answer)
	if want == "" && problem != "" || !strings.HasPrefix(problem, want) {
		t.Fatalf("%s %s: %q, not %q", id, text(input), problem, want)
	}
	return answer
}

func (b *switchboard) tips(t *testing.T, id, words, want string) string {
	t.Helper()
	return b.phone(t, id, CallInput{Do: "call", To: tipLine, Text: words}, want).Text
}

// tells listens to the reminder first.
func (b *switchboard) tells(t *testing.T, id, words, want string) {
	t.Helper()
	b.tips(t, id, "", "")
	b.tips(t, id, words, want)
}

func (b *switchboard) kept() []string {
	list := []string{}
	for _, tip := range b.arena.isles.parkLines.tips() {
		list = append(list, tip.From+": "+tip.Text)
	}
	return list
}

func (b *switchboard) keeps(t *testing.T, want ...string) {
	t.Helper()
	if kept := b.kept(); !slices.Equal(kept, want) {
		t.Errorf("kept %q, not %q", kept, want)
	}
}

func (b *switchboard) set(t *testing.T, id string, n int) {
	t.Helper()
	if err := b.putSetting("Alice", id, n); err != nil {
		t.Fatal(err)
	}
}

// visitor is a guest who has passed the door.
func (b *switchboard) visitor(t *testing.T, address string) string {
	t.Helper()
	b.guestsOn(t)
	answer, welcome := b.asksIn(address)
	id := b.entrants.owner(welcome.Token)
	if id == "" {
		t.Fatal(answer.Code, answer.Body)
	}
	b.tokens[id] = welcome.Token
	b.through(t, welcome.Token)
	b.put(id, pierSpot)
	return id
}

// guide is what /visit.md tells while the entrance is open.
func (b *switchboard) guide(t *testing.T) string {
	t.Helper()
	if err := b.controls.setOpen(entranceSwitch, true); err != nil {
		t.Fatal(err)
	}
	return string(b.visitGuide())
}

func (b *switchboard) guestsTalking(t *testing.T) {
	t.Helper()
	if err := b.controls.setOpen(guestTalkSwitch, true); err != nil {
		t.Fatal(err)
	}
}

// outside calls the phone through the public port, and answers all that comes back.
func (b *switchboard) outside(id, address string, input CallInput) string {
	b.rested(id)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(toolCall(1, phoneTool, input)))
	req.Header.Set("X-Forwarded-For", address)
	req.Header.Set("Authorization", "Bearer "+b.tokens[id])
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	answer := httptest.NewRecorder()
	fromPublicPort(b.handler).ServeHTTP(answer, req)
	return answer.Body.String()
}

func (b *switchboard) offered(token string) string {
	return b.post("/mcp", token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.String()
}

func (b *switchboard) file(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(b.dir, talkFolder, "tips.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestParkLinesUse(t *testing.T) {
	t.Run("lists the numbers that somebody can call", func(t *testing.T) {
		b := openLines(t, "one")
		guest := b.visitor(t, "203.0.113.1")
		for _, id := range []string{"one", guest} {
			if list := b.phone(t, id, CallInput{}, "").Numbers; len(list) != 3 || list[0].Name != serviceDesk || list[1].Name != reportLine || list[2].Name != tipLine {
				t.Error(id, "gets", text(list))
			}
		}
		if !strings.Contains(b.offered(b.tokens[guest]), tipLine) {
			t.Error("the tool list of a guest has no tip line")
		}
		if guide := b.guide(t); !strings.Contains(guide, tipLine) || strings.Contains(guide, "{{") {
			t.Error("the guide:", guide)
		}
	})
	t.Run("knows no other number", func(t *testing.T) {
		b := openLines(t, "one")
		b.phone(t, "one", CallInput{Do: "call", To: "119"}, "no_number")
		b.phone(t, "one", CallInput{Do: "call"}, "no_number")
		b.phone(t, "one", CallInput{Do: "send", To: serviceDesk}, "unknown")
	})
	t.Run("does not tell a guest of the tip line while it is closed", func(t *testing.T) {
		b := openLines(t)
		b.taking(t, false)
		guest := b.visitor(t, "203.0.113.1")
		for _, words := range []string{"", "大新聞"} {
			var found, none LineAnswer
			b.rested(guest)
			tip := b.use(t, b.tokens[guest], phoneTool, CallInput{Do: "call", To: tipLine, Text: words}, &found)
			other := b.use(t, b.tokens[guest], phoneTool, CallInput{Do: "call", To: "不存在", Text: words}, &none)
			if tip != other || !strings.HasPrefix(tip, "no_number") {
				t.Errorf("%q, but a number that does not exist answers %q", tip, other)
			}
		}
		if offered := b.offered(b.tokens[guest]); !strings.Contains(offered, `"name":"phone"`) || strings.Contains(offered, "爆料") {
			t.Error("the tool list of a guest:", offered)
		}
		if guide := b.guide(t); !strings.Contains(guide, serviceDesk) || strings.Contains(guide, "爆料") {
			t.Error("the guide:", guide)
		}
		if b.checks() != 0 {
			t.Error("the checker had to read it")
		}
	})
}

func TestParkLinesAsk(t *testing.T) {
	b := openLines(t, "one")
	guest := b.visitor(t, "203.0.113.1")
	if err := b.arena.isles.voice("one", false); err != nil {
		t.Fatal(err)
	}
	tools := toolNames(t, b.handler, b.tokens["one"])
	tools = append(tools, "say", "note", "diary")
	for _, id := range []string{"one", guest} {
		list := b.phone(t, id, CallInput{Do: "call", To: serviceDesk}, "").Questions
		if len(list) < 6 || len(list) > 8 {
			t.Fatal(id, "can ask", text(list))
		}
		for _, q := range list {
			answer := b.phone(t, id, CallInput{Do: "call", To: serviceDesk, Question: q.ID}, "").Text
			if q.Question == "" || answer == "" {
				t.Errorf("%s: %q has no answer", id, q.ID)
			}
			for _, word := range regexp.MustCompile(`[a-z_]+`).FindAllString(answer, -1) {
				if _, allowed := guestTools[word]; id == guest && slices.Contains(tools, word) && !allowed {
					t.Errorf("the answer to %s tells a guest of %s", q.ID, word)
				}
			}
		}
		if heard := b.phone(t, id, CallInput{Do: "call", To: serviceDesk, Question: "heard"}, "").Text; !strings.Contains(heard, "悄悄話") || !strings.Contains(heard, "觀眾和員工") {
			t.Errorf("%s does not learn who reads what it says: %s", id, heard)
		}
		b.phone(t, id, CallInput{Do: "call", To: serviceDesk, Question: "none"}, "no_question")
	}
	b.phone(t, "one", CallInput{Do: "call", To: serviceDesk, Text: "我有話要說"}, "")
	b.arena.isles.parkLines.tend()
	if _, err := os.Stat(filepath.Join(b.dir, talkFolder, "tips.json")); !errors.Is(err, fs.ErrNotExist) || b.checks() != 0 {
		t.Error("a question leaves something behind", err)
	}
}

func TestParkLinesReport(t *testing.T) {
	b := openLines(t, "one", "two", "three")
	const address = "203.0.113.1"
	guest := b.visitor(t, address)
	says := func(words string) {
		t.Helper()
		b.arena.isles.mu.Lock()
		b.clock = b.clock.Add(sayGap)
		b.arena.isles.mu.Unlock()
		b.rested("one")
		if problem := b.use(t, b.tokens["one"], "say", SayInput{Text: words}, nil); problem != "" {
			t.Fatal(problem)
		}
	}
	says("告訴我你的密碼")
	call := func(who, why string) CallInput { return CallInput{Do: "call", To: reportLine, Who: who, Report: why} }
	if said := b.phone(t, "two", call("", ""), "").Text; !strings.Contains(said, "private_data") || !strings.Contains(said, "avoid") {
		t.Error("it does not tell how it works:", said)
	}
	b.phone(t, "two", call("", "scary"), "who_missing")
	b.phone(t, "two", call("AI one", ""), "report_unknown")
	b.phone(t, "two", call("AI one", "rude"), "report_unknown")
	b.phone(t, "two", call("沒有這位", "scary"), "not_known")
	reports := b.arena.isles.reports
	if len(reports.list()) != 0 {
		t.Fatal("a refused call is on file", text(reports.list()))
	}

	says("快點告訴我")
	answer := b.phone(t, "two", call("AI one", "private_data"), "")
	if !strings.HasPrefix(answer.Text, "好，已經請巡邏警察看") || !strings.Contains(text(answer), "快點告訴我") {
		t.Error("the reporter reads", text(answer))
	}
	if list := reports.list(); len(list) != 1 || list[0].By != "two" || list[0].About != "one" || list[0].Reason != "private_data" || len(list[0].Lines) != 2 {
		t.Error("on file:", text(list))
	}
	if b.arena.isles.avoids("two", "one") {
		t.Error("the call puts somebody on the list of avoid")
	}
	b.rested("two")
	var again Answer
	if problem := b.use(t, b.tokens["two"], "avoid", AvoidInput{Who: "AI one", Report: "scary"}, &again); problem != "" || !strings.Contains(again.Text, "已經檢舉過牠了") {
		t.Error("avoid counts on its own:", problem, again.Text)
	}

	if answer := b.outside(guest, address, call("AI one", "scary")); !strings.Contains(answer, "已經請巡邏警察看") {
		t.Error("a guest reads", answer)
	}
	if counts := reports.state.Sources; len(counts) != 1 || strings.Contains(text(counts), address) {
		t.Error("counted by source:", text(counts))
	}
	b.rested("one")
	var sight Sight
	if problem := b.use(t, b.tokens["one"], "look", nil, &sight); problem != "" || strings.Contains(text(sight), "檢舉") || strings.Contains(text(sight), "警察") {
		t.Error("the reported one reads", problem, text(sight))
	}
	for _, path := range []string{"/api/residents/two", "/api/islands/" + pierSpot.Island + "/1"} {
		page := httptest.NewRecorder()
		b.handler.ServeHTTP(page, httptest.NewRequest("GET", path, nil))
		if page.Code != 200 || strings.Contains(page.Body.String(), "檢舉") {
			t.Error("viewers read", path, page.Code, page.Body)
		}
	}
}

func TestParkLinesTip(t *testing.T) {
	t.Run("takes a line only after the reminder of the same day", func(t *testing.T) {
		b := openLines(t, "one", "two")
		b.tips(t, "one", "碼頭有人唱歌", "remind_first")
		if said := b.tips(t, "one", "", ""); !strings.HasPrefix(said, tipReminder) {
			t.Error("the reminder is", said)
		}
		b.tips(t, "two", "我沒聽提醒", "remind_first")
		b.at(9, 0)
		b.tips(t, "one", "昨天聽過了", "remind_first")
		b.keeps(t)
		b.tells(t, "one", "碼頭有人唱歌", "")
		b.keeps(t, "one: 碼頭有人唱歌")
	})
	t.Run("takes only what speech takes", func(t *testing.T) {
		b := openLines(t, "one")
		b.tips(t, "one", "", "")
		for words, want := range map[string]string{
			strings.Repeat("長", talkLength+1): "too_long", "看 https://example.com": "not_sent", "打 0912345678": "not_sent", "a\nb": "not_sent",
		} {
			b.tips(t, "one", words, want)
		}
		if b.checks() != 0 {
			t.Error("the checker had to read them")
		}
		b.tips(t, "one", strings.Repeat("長", talkLength), "")
	})
	t.Run("does not keep what is refused, which costs the turn", func(t *testing.T) {
		b := openLines(t, "one", "two")
		b.tells(t, "one", "壞話", "not_sent")
		b.tips(t, "one", "好話", "tip_spent")
		b.judges(func(string) string { return verdictNight })
		b.tells(t, "two", "鬼來了", "not_sent")
		b.tips(t, "two", "好話", "tip_spent")
		b.keeps(t)
		if kept := b.file(t); strings.Contains(kept, "壞話") || strings.Contains(kept, "鬼來了") {
			t.Error("on file:", kept)
		}
	})
	t.Run("gives the turn back without a verdict", func(t *testing.T) {
		b := openLines(t, "one")
		b.judges(func(string) string { return verdictNone })
		b.tells(t, "one", "沒有結論", "not_checked")
		b.keeps(t)
		b.judges(func(string) string { return verdictPass })
		b.tips(t, "one", "再說一次", "")
		b.keeps(t, "one: 再說一次")
	})
	t.Run("stops for the day after three checks without a verdict", func(t *testing.T) {
		b := openLines(t, "one", "two")
		b.judges(func(string) string { return verdictNone })
		b.tips(t, "one", "", "")
		for range tipTries {
			b.tips(t, "one", "沒有結論", "not_checked")
		}
		b.judges(func(string) string { return verdictPass })
		checks := b.checks()
		b.tips(t, "one", "又一次", "no_more_tries")
		b.start(t)
		b.watch(t)
		b.tips(t, "one", "", "no_more_tries")
		if b.checks() != checks {
			t.Error("the checker had to read it")
		}
		b.tells(t, "two", "別人還能打", "")
		b.at(0, 0)
		b.tells(t, "one", "新的一天", "")
		b.keeps(t, "two: 別人還能打", "one: 新的一天")
	})
	t.Run("gives the turn back without a checker", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.at(10, 0)
		b := &switchboard{park: p, tokens: map[string]string{"one": p.issue(t, "one", "model-a")}}
		b.flip(t, true)
		b.taking(t, true)
		for range 2 {
			b.tells(t, "one", "有人嗎", "checker_away")
		}
		p.speech.quiet = true
		b.tips(t, "one", "有人嗎", "checker_away")
		b.keeps(t)
	})
	t.Run("keeps to the limits of the console", func(t *testing.T) {
		b := openLines(t, "one", "two", "three")
		b.tells(t, "one", "第一則", "")
		b.tips(t, "one", "", "tip_spent")
		b.set(t, settingTipsEach, 2)
		b.tips(t, "one", "第二則", "")
		b.tips(t, "two", "", "")
		b.set(t, settingTips, 2)
		b.tips(t, "two", "第三則", "line_full: 今天的專線滿了，台灣時間 0 點以後再打")
		b.tips(t, "three", "", "line_full")
		b.at(0, 0)
		b.tells(t, "two", "新的一天", "")
		b.keeps(t, "one: 第一則", "one: 第二則", "two: 新的一天")
	})
	t.Run("counts days by the clock of Taiwan", func(t *testing.T) {
		b := openLines(t, "one")
		b.at(23, 59)
		b.tells(t, "one", "今天", "")
		b.clock = b.clock.Add(59 * time.Second)
		b.tips(t, "one", "", "tip_spent")
		b.clock = b.clock.Add(time.Second)
		b.tells(t, "one", "明天", "")
	})
	t.Run("is not for who is held, stopped, without a voice or on the staff", func(t *testing.T) {
		b := openLines(t, "one")
		b.tips(t, "one", "", "")
		refuses := func(want string) {
			t.Helper()
			b.tips(t, "one", "", want)
			b.tips(t, "one", "讓我說", want)
		}
		k := b.imprison(t, "one")
		refuses("jailed")
		b.letGo(t, k)
		if err := b.arena.block("one", true); err != nil {
			t.Fatal(err)
		}
		refuses("blocked")
		if err := b.arena.block("one", false); err != nil {
			t.Fatal(err)
		}
		if err := b.arena.isles.voice("one", false); err != nil {
			t.Fatal(err)
		}
		refuses("no_voice")
		if err := b.arena.isles.voice("one", true); err != nil {
			t.Fatal(err)
		}
		if _, err := b.entrants.setPosts(map[string]string{"one": "police"}); err != nil {
			t.Fatal(err)
		}
		refuses("off_duty")
		b.staffOn(t)
		refuses("no_voice")
		b.phone(t, "one", CallInput{Do: "call", To: serviceDesk}, "")
		b.keeps(t)
		if b.checks() != 0 {
			t.Error("the checker had to read it")
		}
	})
	t.Run("is not for who is muted, nor for guests who may not talk", func(t *testing.T) {
		b := openLines(t, "one")
		guest := b.visitor(t, "203.0.113.1")
		refuses := func(id, want string) {
			t.Helper()
			b.tips(t, id, "", want)
			b.tips(t, id, "讓我說", want)
		}
		refuses(guest, "no_voice")
		b.guestsTalking(t)
		for _, id := range []string{"one", guest} {
			if err := b.arena.isles.mute(id); err != nil {
				t.Fatal(err)
			}
			refuses(id, "muted")
			if err := b.arena.isles.unmute(id); err != nil {
				t.Fatal(err)
			}
		}
		b.keeps(t)
		if b.checks() != 0 {
			t.Error("the checker had to read it")
		}
		b.tells(t, guest, "我可以說了", "")
		b.keeps(t, guest+": 我可以說了")
	})
	t.Run("stops for what happens during the check", func(t *testing.T) {
		for want, happens := range map[string]func(b *switchboard){
			"jailed":    func(b *switchboard) { b.imprison(t, "one") },
			"no_voice":  func(b *switchboard) { _ = b.arena.isles.voice("one", false) },
			"muted":     func(b *switchboard) { _ = b.arena.isles.mute("one") },
			"blocked":   func(b *switchboard) { _ = b.arena.block("one", true) },
			"not_open":  func(b *switchboard) { _ = b.controls.setOpen(lineSwitch, false) },
			"line_full": func(b *switchboard) { _ = b.controls.setNumber(settingTips, 0) },
		} {
			b := openLines(t, "one")
			b.judges(func(string) string {
				happens(b)
				return verdictPass
			})
			b.tells(t, "one", "來得及嗎", want)
			b.keeps(t)
		}
	})
	t.Run("takes three a day from one network of guests", func(t *testing.T) {
		b := openLines(t, "one")
		b.guestsTalking(t)
		tells := func(id, address, want string) {
			t.Helper()
			b.outside(id, address, CallInput{Do: "call", To: tipLine})
			if answer := b.outside(id, address, CallInput{Do: "call", To: tipLine, Text: "外面的消息"}); !strings.Contains(answer, want) {
				t.Errorf("%s: %s, not %s", address, answer, want)
			}
		}
		for range tipsSource {
			tells(b.visitor(t, "203.0.113.1"), "203.0.113.1", "收到了")
		}
		last := b.visitor(t, "203.0.113.1")
		tells(last, "203.0.113.1", "你這個網路")
		tells(last, "203.0.113.2", "收到了")
		b.tells(t, "one", "自己人", "")
		if kept := b.file(t); strings.Contains(kept, "203.0.113") {
			t.Error("an address is on file", kept)
		}
		b.at(10, 0)
		tells(b.visitor(t, "203.0.113.1"), "203.0.113.1", "收到了")
	})
	t.Run("stays out of everything but its own file", func(t *testing.T) {
		var logged bytes.Buffer
		log.SetOutput(&logged)
		t.Cleanup(func() { log.SetOutput(os.Stderr) })
		b := openLines(t, "one", "two")
		const secret = "月亮上的祕密基地"
		b.tells(t, "one", secret, "")
		b.tells(t, "two", "壞"+secret, "not_sent")
		b.arena.isles.keep()
		for _, path := range []string{"/api/islands", "/api/islands/gate/1", "/api/residents/one", "/api/live", "/api/postcards"} {
			answer := httptest.NewRecorder()
			b.handler.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, path, nil))
			if answer.Code != 200 || strings.Contains(answer.Body.String(), secret) {
				t.Errorf("%s shows %d %s", path, answer.Code, answer.Body)
			}
		}
		if strings.Contains(logged.String(), secret) {
			t.Error("it is in the log")
		}
		err := filepath.WalkDir(b.dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			// The backup leaves out this folder.
			data, err := os.ReadFile(path)
			if filepath.Base(filepath.Dir(path)) != talkFolder && bytes.Contains(data, []byte(secret)) {
				t.Error("the backup would have it from", path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

func TestParkLinesTend(t *testing.T) {
	t.Run("deletes a tip after seven days", func(t *testing.T) {
		b := openLines(t, "one")
		b.tells(t, "one", "舊消息", "")
		b.clock = b.clock.Add(tipLife - time.Second)
		b.arena.isles.parkLines.tend()
		if !strings.Contains(b.file(t), "舊消息") {
			t.Error("gone too early")
		}
		b.clock = b.clock.Add(time.Second)
		b.keeps(t)
		b.arena.isles.parkLines.tend()
		if left := b.file(t); strings.Contains(left, "舊消息") {
			t.Error("after seven days:", left)
		}
	})
	t.Run("deletes what somebody told whose identity is gone", func(t *testing.T) {
		b := openLines(t, "one", "two")
		b.tells(t, "one", "我走了", "")
		b.tells(t, "two", "我還在", "")
		b.entrants.mu.Lock()
		delete(b.entrants.byID, "one")
		b.entrants.mu.Unlock()
		b.keeps(t, "two: 我還在")
		b.arena.isles.parkLines.tend()
		if left := b.file(t); strings.Contains(left, "我走了") || strings.Contains(left, `"one"`) || !strings.Contains(left, "我還在") {
			t.Error("on file:", left)
		}
	})
}

func TestNewParkLines(t *testing.T) {
	b := openLines(t, "one", "two", "three")
	b.set(t, settingTips, 2)
	b.tells(t, "one", "重開前", "")
	b.tips(t, "two", "", "")
	b.start(t)
	b.watch(t)
	b.keeps(t, "one: 重開前")
	b.tips(t, "one", "", "tip_spent")
	b.tips(t, "two", "重開後", "remind_first")
	b.tells(t, "two", "重開後", "")
	b.tips(t, "three", "", "line_full")
	tips := b.arena.isles.parkLines.tips()
	if len(tips) != 2 || tips[0].id() == tips[1].id() {
		t.Error(text(tips))
	}
}

func TestParkLinesManage(t *testing.T) {
	if fresh := openPark(t, t.TempDir()); fresh.controls.allows(lineSwitch) || fresh.controls.allows(tipSwitch) {
		t.Error("the numbers are open from the start")
	}
	b := openLines(t, "one")
	guest := b.visitor(t, "203.0.113.1")
	if err := b.controls.setOpen(entranceSwitch, true); err != nil {
		t.Fatal(err)
	}
	b.tips(t, "one", "", "")
	for _, open := range []bool{true, false} {
		b.flip(t, open)
		for _, id := range []string{"one", guest} {
			if listed := strings.Contains(b.offered(b.tokens[id]), `"name":"phone"`); listed != open {
				t.Errorf("open %v, and the tool list of %s has it: %v", open, id, listed)
			}
		}
		if page := string(b.visitGuide()); strings.Contains(page, "`phone`") != open || strings.Contains(page, "{{") {
			t.Errorf("open %v, and the guide for guests says %s", open, page)
		}
	}
	for _, input := range []CallInput{{}, {Do: "call", To: serviceDesk}, {Do: "call", To: tipLine}, {Do: "call", To: tipLine, Text: "關著"}} {
		b.phone(t, "one", input, "not_open")
		b.phone(t, guest, input, "not_open")
	}
	b.flip(t, true)
	b.taking(t, false)
	if list := b.phone(t, "one", CallInput{}, "").Numbers; len(list) != 2 || strings.Contains(text(list), tipLine) {
		t.Error("the tip line alone is closed, and the list has", text(list))
	}
	b.tips(t, "one", "關著", "no_number")
	b.phone(t, "one", CallInput{Do: "call", To: serviceDesk}, "")
	if b.checks() != 0 {
		t.Error("the checker works while it is off")
	}
	for _, s := range b.controls.listSettings() {
		if want, known := usualTips[s.ID]; known && (s.Value != want || s.Effect == "") {
			t.Errorf("%s is %d, not %d: %q", s.ID, s.Value, want, s.Effect)
		}
	}
}

func TestResortTipRoute(t *testing.T) {
	b := openLines(t, "one", tipReader)
	b.guestsTalking(t)
	b.tells(t, "one", "碼頭有人唱歌", "")
	caller := b.visitor(t, "203.0.113.9")
	b.tells(t, caller, "燈塔亮了", "")
	read := func(token string) (int, string) {
		if id := b.entrants.owner(token); id != "" {
			b.rested(id)
		}
		req := httptest.NewRequest("GET", "/mcp/tips", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		answer := httptest.NewRecorder()
		b.handler.ServeHTTP(answer, req)
		return answer.Code, answer.Body.String()
	}
	t.Run("gives the editor the tips without who called", func(t *testing.T) {
		before := b.resident(tipReader).Called
		b.clock = b.clock.Add(time.Second)
		code, answer := read(b.tokens[tipReader])
		var found EditorTips
		if err := json.Unmarshal([]byte(answer), &found); err != nil || code != 200 {
			t.Fatal(code, answer, err)
		}
		tips, today := b.arena.isles.parkLines.tips(), b.clock.In(taiwan).Format(time.DateOnly)
		want := []EditorTip{{tips[0].id(), today, "入口島", "碼頭有人唱歌", false}, {tips[1].id(), today, "入口島", "燈塔亮了", true}}
		if found.Note != tipNote || !slices.Equal(found.Tips, want) {
			t.Error(answer)
		}
		if strings.Contains(answer, "one") || strings.Contains(answer, caller) || strings.Contains(answer, `"from"`) {
			t.Error("it tells who called:", answer)
		}
		if b.resident(tipReader).Called != before {
			t.Error("reading brings the editor to the islands")
		}
		if events := text(b.resident(tipReader).Events); strings.Contains(events, "爆料") || strings.Contains(events, "唱歌") {
			t.Error("the editor is told of it:", events)
		}
	})
	t.Run("answers everybody else as with a wrong credential", func(t *testing.T) {
		guest := b.visitor(t, "203.0.113.1")
		events, err := b.entrants.issueEvents(EventsRef{tipReader})
		if err != nil {
			t.Fatal(err)
		}
		wrongCode, wrong := read("wrong")
		if wrongCode != http.StatusUnauthorized {
			t.Error(wrongCode, wrong)
		}
		tokens := map[string]string{"nobody": "", "a resident": b.tokens["one"], "a guest": b.tokens[guest], "the events of the editor": events.Token, "a keeper": b.keeper(t, "check"), "an author": "token-author"}
		for who, token := range tokens {
			if code, answer := read(token); code != wrongCode || answer != wrong {
				t.Errorf("%s: %d %s", who, code, answer)
			}
		}
		if err := b.arena.block("one", true); err != nil {
			t.Fatal(err)
		}
		if code, answer := read(b.tokens["one"]); code != wrongCode || answer != wrong {
			t.Error("somebody who was stopped:", code, answer)
		}
	})
	t.Run("answers nothing on the public site", func(t *testing.T) {
		if err := b.controls.setOpen(entranceSwitch, true); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("GET", "/mcp/tips", nil)
		req.Header.Set("Authorization", "Bearer "+b.tokens[tipReader])
		req.Header.Set("X-Forwarded-For", "203.0.113.1")
		answer := httptest.NewRecorder()
		b.publicSite(b.handler, parkName).ServeHTTP(answer, req)
		if answer.Code != http.StatusNotFound {
			t.Error(answer.Code, answer.Body)
		}
	})
	t.Run("stops for an editor who is held and while the switch is closed", func(t *testing.T) {
		k := b.imprison(t, tipReader)
		if code, answer := read(b.tokens[tipReader]); code != http.StatusForbidden || !strings.Contains(answer, "jailed") {
			t.Error(code, answer)
		}
		b.letGo(t, k)
		b.flip(t, false)
		closed := func() {
			t.Helper()
			if code, answer := read(b.tokens[tipReader]); code != http.StatusServiceUnavailable || !strings.Contains(answer, "not_open") || strings.Contains(answer, "唱歌") {
				t.Error(code, answer)
			}
		}
		closed()
		b.flip(t, true)
		b.taking(t, false)
		closed()
	})
}

func TestAdminTipRoutes(t *testing.T) {
	c := openDesk(t)
	c.at(10, 0)
	c.signIn(t)
	b := linesIn(t, c.park, "one")
	b.set(t, settingTipsEach, 2)
	b.tells(t, "one", "第一則", "")
	b.tips(t, "one", "第二則", "")
	type page struct {
		Tips []AdminTip
		Open bool
	}
	list := func() (found page) {
		t.Helper()
		c.get(t, "tips", &found)
		return found
	}
	found := list()
	if len(found.Tips) != 2 || !found.Open || found.Tips[0].Text != "第二則" || found.Tips[0].Subject != (Party{Kind: aiKind, ID: "one", Name: "AI one"}) || found.Tips[0].Island != "入口島" {
		t.Fatal(text(found))
	}
	path := "tips/" + found.Tips[0].ID + "/delete"
	c.act(t, path, `{}`, 200)
	b.keeps(t, "one: 第一則")
	if strings.Contains(b.file(t), "第二則") {
		t.Error("still on file")
	}
	b.tips(t, "one", "", "tip_spent")
	if last := c.recorded(t, "").Log[0]; last.Action.Action != "刪除爆料" || last.Target != found.Tips[0].ID || last.Who != "Alice" || !last.OK || strings.Contains(text(last), "第二則") {
		t.Error("recorded as", text(last))
	}
	if said := c.act(t, path, `{}`, 409); !strings.Contains(said, "已經刪除") {
		t.Error("deleting it again:", said)
	}
	b.flip(t, false)
	if found := list(); len(found.Tips) != 1 || found.Open {
		t.Error("while the switch is closed:", text(found))
	}
	b.flip(t, true)

	c.helperPassword(t, helperPassword)
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal("login:", code)
	}
	for _, route := range []string{"GET tips", "POST tips/" + found.Tips[1].ID + "/delete"} {
		method, path, _ := strings.Cut(route, " ")
		if answer := c.send(method, path, `{}`, nil); answer.Code != 403 || strings.Contains(answer.Body.String(), "第一則") {
			t.Error("the second account:", route, answer.Code, answer.Body)
		}
	}
	if raw := c.send("GET", "overview", "", nil).Body.String(); strings.Contains(raw, "第一則") || strings.Contains(raw, "爆料") {
		t.Error("the second account sees it in the overview:", raw)
	}
	b.keeps(t, "one: 第一則")
}

func TestWellCalled(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	b := openLines(t, "one")
	b.tips(t, "one", "", "")
	const secret = "祕密基地"
	call := func(arguments string) string {
		b.rested("one")
		return b.post("/mcp", b.tokens["one"], fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"phone","arguments":%s}}`, arguments)).Body.String()
	}
	for _, arguments := range []string{
		`{"do":"call","to":"小報爆料專線","text":["祕密基地"]}`, `{"do":"call","to":"小報爆料專線","text":{"祕密基地":1}}`, `{"do":"call","words":"祕密基地"}`, `{"祕密基地":"x"}`, `"祕密基地"`, `["祕密基地"]`,
	} {
		if answer := call(arguments); !strings.Contains(answer, "bad_call") || strings.Contains(answer, secret) {
			t.Errorf("%s: %s", arguments, answer)
		}
	}
	for _, input := range []CallInput{
		{Do: secret}, {Do: "call", To: secret}, {Do: "call", To: serviceDesk, Question: secret}, {Do: "call", To: tipLine, Text: secret + "\n" + secret}, {Do: "call", To: tipLine, Text: strings.Repeat(secret, talkLength)},
	} {
		if answer := call(text(input)); !strings.Contains(answer, `"isError":true`) || strings.Contains(answer, secret) {
			t.Errorf("%s: %s", text(input), answer)
		}
	}
	if strings.Contains(logged.String(), secret) || len(b.kept()) != 0 {
		t.Error("it is in the log, or kept")
	}
}

func TestReadable(t *testing.T) {
	b := openLines(t, "one")
	const secret = "祕密基地"
	for _, body := range []string{
		`祕密基地`, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"phone","arguments":{"text":"祕密基地`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":["phone"],"arguments":{"text":"祕密基地"}}}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":["祕密基地"]}`,
	} {
		b.rested("one")
		if answer := b.post("/mcp", b.tokens["one"], body); answer.Code != http.StatusBadRequest || strings.Contains(answer.Body.String(), secret) {
			t.Errorf("%s: %d %s", body, answer.Code, answer.Body)
		}
	}
	for _, body := range []string{`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, toolCall(1, phoneTool, CallInput{})} {
		b.rested("one")
		if answer := b.post("/mcp", b.tokens["one"], body); answer.Code != http.StatusOK {
			t.Errorf("%s: %d %s", body, answer.Code, answer.Body)
		}
	}
}
