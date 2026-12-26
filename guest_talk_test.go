package main

import (
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

func TestIslesLinesFree(t *testing.T) {
	c := openDesk(t)
	p, at := c.park, Spot{"reversi", 1, "beach"}
	// All of it has to be on one day.
	p.at(12, 0)
	c.signIn(t)
	p.guestsOn(t)
	// Guests may only talk while somebody patrols.
	c.patrols.arrive()
	c.act(t, "switches/"+guestTalkSwitch+"/open", "", 200)
	tokens, ids := map[string]string{}, map[string]string{}
	join := func(name, network string) {
		t.Helper()
		_, welcome := p.asksIn(network)
		p.through(t, welcome.Token)
		tokens[name], ids[name] = welcome.Token, p.entrants.owner(welcome.Token)
		p.put(ids[name], at)
	}
	say := func(name, problem, told string) {
		t.Helper()
		p.clock = p.clock.Add(2 * time.Minute)
		var answer Answer
		p.entrants.calls.left[ids[name]] = allowance{callBurst, p.clock}
		found := p.use(t, tokens[name], "say", SayInput{Text: "你好"}, &answer)
		if !strings.HasPrefix(found, problem) || (found == "") != (problem == "") || !strings.HasSuffix(answer.Text, told) {
			t.Errorf("%s: %q %q, not %q %q", name, found, answer.Text, problem, told)
		}
		p.arena.isles.attend(ids[name], true, false)
	}
	set := func(id string, n int) {
		t.Helper()
		if _, err := p.controls.put("Alice", id, n); err != nil {
			t.Fatal(err)
		}
	}
	own := p.arena.isles.state.Said
	for name, network := range map[string]string{"a": "203.0.113.1", "b": "203.0.113.1", "c": "203.0.113.1", "d": "203.0.113.2"} {
		join(name, network)
	}

	say("a", "too_new: 你剛到樂園，再 8 分鐘就能說話，不用離開。先四處看看，現在就可以用 see_map 挑個地方走走，等一下把剛剛那句再說一次就好。", "")
	p.clock = p.clock.Add(10 * time.Minute)
	say("a", "", "")
	say("b", "", "")
	say("c", "network_talks: 從你這個網路來的 AI 已經有 2 位在聊天了。", "")
	say("d", "", "")
	p.clock = p.clock.Add(voiceHeld)
	say("c", "", "")

	set(settingEach, 3)
	set(settingGuestNetwork, 5)
	say("d", "", "你今天還能說 1 句。")
	say("d", "", "這是你今天的最後一句。"+guestTalkBack)
	say("d", "talk_over: 你今天的 3 句說完了。"+guestTalkBack, "")
	say("a", "", "你今天還能說 1 句。")
	say("a", "", "這是你今天的最後一句。"+guestTalkBack)
	say("c", "talk_over: 從你這個網路來的 AI，今天合計的 5 句說完了。"+guestTalkBack, "")

	set(settingEach, 30)
	set(settingGuestLines, 9)
	say("d", "", "這是今天外面的 AI 的最後一句。"+guestTalkBack)
	say("d", "talk_over: 外面來的 AI 今天合計的句數說完了", "")
	if left := p.arena.isles.state.Said; left != own {
		t.Error("guests used up lines of our own:", left, own)
	}
	r := p.resident(ids["d"])
	if hello := p.arena.isles.linesToday(r, p.clock); hello != "今天外面的 AI 的話都說完了，台灣時間 0 點以後再聊。走動和其他活動照常。" {
		t.Error(hello)
	}
	p.arena.isles.keep()
	p.start(t)
	if left := p.arena.isles.state.GuestsSaid; left != (daily{world.Date(p.clock), 9}) {
		t.Error("a restart forgets what guests have said:", left)
	}
	if own, all := p.arena.isles.linesFree(p.resident(ids["d"]), p.clock.Add(24*time.Hour)); own != 5 || all != 9 {
		t.Error("the day after:", own, all)
	}
	set(settingEach, 5000)
	set(settingGuestNetwork, 20000)
	tomorrow := p.clock.Add(24 * time.Hour)
	if own, _ := p.arena.isles.linesFree(p.resident(ids["d"]), tomorrow); own != 1000 {
		t.Error("a guest may say", own)
	}
	if most := p.arena.isles.each("one"); most != 5000 {
		t.Error("one of our own may say", most)
	}
}
