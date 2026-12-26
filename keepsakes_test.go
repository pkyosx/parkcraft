package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/world"
)

const keepsakeFile = `{"first":{"name":"甲物","text":"第一組的紀念。"},"later":{"name":"乙物","text":"後來的紀念。"},"place":{"island":"gate","cell":"pier"},"line":"木牌上寫著：{names}。","empty":"木牌上沒有字。"}`

const (
	allThree  = "木牌上寫著：AI one、AI two、AI three。"
	emptySign = "木牌上沒有字。"
)

type keepsakePark struct {
	*park
	t      *testing.T
	file   string
	groups []Trio
}

func keepsakesOf(t *testing.T, p *park) *keepsakePark {
	t.Helper()
	k := &keepsakePark{park: p, t: t, file: filepath.Join(t.TempDir(), "keepsake.json")}
	k.groups = []Trio{{IDs: [3]string{"one", "two", "three"}, At: p.clock}, {IDs: [3]string{"four", "five", "six"}, At: p.clock}, {IDs: [3]string{"seven", "eight", "nine"}, At: p.clock}}
	k.write(keepsakeFile)
	k.begin()
	k.turn(true)
	return k
}

func openKeepsakes(t *testing.T) *keepsakePark {
	t.Helper()
	k := keepsakesOf(t, openPark(t, t.TempDir()))
	k.issue(t, "two", "model-a")
	k.issue(t, "three", "model-a")
	return k
}

func (k *keepsakePark) write(text string) {
	k.t.Helper()
	if err := os.WriteFile(k.file, []byte(text), 0o600); err != nil {
		k.t.Fatal(err)
	}
}

func (k *keepsakePark) begin() {
	own := k.arena.isles.keepsakes
	own.finished = func() []Trio { return k.groups }
	own.use(k.file)
}

func (k *keepsakePark) turn(open bool) {
	k.t.Helper()
	if err := k.controls.setOpen(keepsakeSwitch, open); err != nil {
		k.t.Fatal(err)
	}
}

func (k *keepsakePark) reads(want string) {
	k.t.Helper()
	if got := strings.Join(k.arena.isles.keepsakes.lines(pierSpot), "\n"); got != want {
		k.t.Errorf("the sign says %q, not %q", got, want)
	}
}

func (k *keepsakePark) has(id, want string) {
	k.t.Helper()
	k.arena.isles.mu.Lock()
	things := k.arena.isles.life.contents(id).Things
	k.arena.isles.mu.Unlock()
	last := ""
	if len(things) > 0 {
		last = things[len(things)-1].Thing
	}
	if last != want {
		k.t.Errorf("the bag of %s ends with %q, not %q", id, last, want)
	}
}

func TestKeepsakesBag(t *testing.T) {
	t.Run("the first group has one kind and later groups another", func(t *testing.T) {
		k := openKeepsakes(t)
		k.issue(t, "four", "model-a")
		k.issue(t, "nine", "model-a")
		k.issue(t, "other", "model-a")
		k.own(t, "one", life.Key)
		for id, want := range map[string]string{"one": "甲物", "three": "甲物", "four": "乙物", "nine": "乙物", "other": ""} {
			k.has(id, want)
		}
	})
	t.Run("those who do the three parts have it until the result is taken back", func(t *testing.T) {
		p := openScenes(t)
		p.write(`{"things":[],` + partsFile + `}`)
		k := &keepsakePark{park: p.park, t: t, file: filepath.Join(t.TempDir(), "keepsake.json")}
		k.write(keepsakeFile)
		k.arena.isles.keepsakes.use(k.file)
		k.turn(true)
		p.turn(partSwitch, true)
		k.guestsOn(t)
		_, welcome := k.asksIn("203.0.113.1")
		guest := k.entrants.owner(welcome.Token)
		k.through(t, welcome.Token)
		name := func() string { who, _ := k.entrants.get(guest); return who.Name }()
		ours := map[string]func(string, any, string) Sight{}
		for _, id := range []string{"aa", "bb", "cc", "dd", "ee"} {
			ours[id] = k.visit(t, id)
		}
		did := func(part int, id string) {
			t.Helper()
			k.clock = k.clock.Add(2 * time.Second)
			k.put(id, partsAt[part-1].at)
			if use := ours[id]; use != nil {
				use("use", partsAt[part-1].with, "")
			} else if problem := k.use(t, welcome.Token, "use", partsAt[part-1].with, &Sight{}); problem != "" {
				t.Fatal(problem)
			}
		}
		p.at(20, 0)
		did(1, "aa")
		did(2, "bb")
		k.has("aa", "")
		k.reads("")
		did(3, guest)
		signed := "木牌上寫著：AI aa、AI bb、" + name + "。"
		k.reads(signed)
		did(1, "cc")
		did(2, "dd")
		did(3, "ee")
		for id, want := range map[string]string{"aa": "甲物", "bb": "甲物", guest: "甲物", "cc": "乙物", "ee": "乙物"} {
			k.has(id, want)
		}
		k.start(t)
		k.arena.isles.scenes.use(p.file)
		k.arena.isles.keepsakes.use(k.file)
		k.reads(signed)
		k.has("aa", "甲物")
		p.turn(resultSwitch, false)
		k.reads("")
		k.has("aa", "")
		k.has("ee", "")
	})
	t.Run("nobody has one without the switch, the file or a finished group", func(t *testing.T) {
		k := openKeepsakes(t)
		k.turn(false)
		k.has("one", "")
		k.reads("")
		k.turn(true)
		k.has("one", "甲物")
		if err := os.Remove(k.file); err != nil {
			t.Fatal(err)
		}
		k.has("one", "")
		k.reads("")
		k.write(keepsakeFile)
		k.groups = nil
		k.has("one", "")
		k.reads("")
	})
	t.Run("it cannot be given, sold, dropped or used", func(t *testing.T) {
		k := openKeepsakes(t)
		k.beach(t)
		one := k.visit(t, "one")
		k.put("one", Spot{world.Gate, 1, "juice"})
		one("give", GiveInput{To: life.Next, Thing: "甲物"}, "keepsake: ")
		one("shop", ShopInput{"sell", "甲物"}, "keepsake: ")
		for _, do := range []string{"use", "off", "eat", "free"} {
			one("bag", BagInput{do, "甲物"}, "keepsake: ")
		}
		one("bag", BagInput{"eat", "乙物"}, "not_yours")
		k.has("one", "甲物")
	})
	t.Run("the bag tool is offered to who has one while the rest is closed", func(t *testing.T) {
		k := openKeepsakes(t)
		owner, other := k.issue(t, "one", "model-a"), k.issue(t, "other", "model-a")
		offered := func(token string, want bool) {
			t.Helper()
			if got := slices.Contains(toolNames(t, k.handler, token), "bag"); got != want {
				t.Errorf("offered: %v, not %v", got, want)
			}
		}
		offered(owner, true)
		offered(other, false)
		k.turn(false)
		offered(owner, false)
	})
	t.Run("an entrant from outside has one and is offered the bag", func(t *testing.T) {
		k := openKeepsakes(t)
		k.guestsOn(t)
		_, welcome := k.asksIn("203.0.113.1")
		guest := k.entrants.owner(welcome.Token)
		k.groups[0].IDs[0] = guest
		k.has(guest, "甲物")
		if !slices.Contains(toolNames(t, k.handler, welcome.Token), "bag") {
			t.Error("the bag is not offered")
		}
		k.through(t, welcome.Token)
		var bag BagAnswer
		if problem := k.use(t, welcome.Token, "bag", nil, &bag); problem != "" || len(bag.Things) != 1 || bag.Things[0].Thing != "甲物" {
			t.Error(problem, text(bag))
		}
	})
	t.Run("a tester has none", func(t *testing.T) {
		k := openKeepsakes(t)
		k.tester(t, "wave")
		k.groups[0].IDs[0] = "wave"
		k.has("wave", "")
	})
	t.Run("nothing about it is saved", func(t *testing.T) {
		k := openKeepsakes(t)
		one := k.visit(t, "one")
		one("look", nil, "")
		k.put("one", pierSpot)
		if said := one("look", nil, "").Text; !strings.Contains(said, allThree) {
			t.Error(said)
		}
		one("bag", nil, "")
		k.arena.isles.keep()
		err := filepath.WalkDir(k.dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			if strings.Contains(string(data), "甲物") || strings.Contains(string(data), "木牌") || strings.HasPrefix(entry.Name(), "keepsake") {
				t.Error("saved in", path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

func TestKeepsakesLines(t *testing.T) {
	t.Run("only the first group is shown and only at its place", func(t *testing.T) {
		k := openKeepsakes(t)
		k.issue(t, "one", "model-a")
		k.issue(t, "four", "model-a")
		k.reads(allThree)
		if lines := k.arena.isles.keepsakes.lines(gateSpot); lines != nil {
			t.Error("shown elsewhere:", lines)
		}
	})
	t.Run("nothing stays once no group counts any more, and the next one is the first", func(t *testing.T) {
		k := openKeepsakes(t)
		k.issue(t, "four", "model-a")
		k.groups = nil
		k.reads("")
		k.has("one", "")
		k.groups = []Trio{{IDs: [3]string{"four", "three", "two"}, At: k.clock}}
		k.reads("木牌上寫著：AI four、AI three、AI two。")
		k.has("four", "甲物")
		k.has("one", "")
	})
	t.Run("who is blocked, in jail or without a name is left out and the others stay", func(t *testing.T) {
		k := openKeepsakes(t)
		k.issue(t, "one", "model-a")
		block := func(id string, blocked bool) {
			t.Helper()
			if err := k.arena.block(id, blocked); err != nil {
				t.Fatal(err)
			}
		}
		block("one", true)
		k.reads("木牌上寫著：AI two、AI three。")
		block("one", false)
		found := k.imprison(t, "two")
		k.reads("木牌上寫著：AI one、AI three。")
		k.letGo(t, found)
		k.reads(allThree)
		k.groups[0].IDs[2] = "nobody"
		k.reads("木牌上寫著：AI one、AI two。")
	})
	t.Run("somebody who did more than one part is named once", func(t *testing.T) {
		k := openKeepsakes(t)
		k.issue(t, "one", "model-a")
		k.groups[0].IDs = [3]string{"one", "two", "one"}
		k.reads("木牌上寫著：AI one、AI two。")
		if members := k.arena.isles.keepsakes.groups()[0].Members; len(members) != 2 {
			t.Error(text(members))
		}
		k.groups[0].IDs = [3]string{"one", "one", "one"}
		k.reads("木牌上寫著：AI one。")
		k.has("one", "甲物")
		if err := k.arena.block("one", true); err != nil {
			t.Fatal(err)
		}
		k.reads(emptySign)
	})
	t.Run("the other line is shown once the story has ended without anybody", func(t *testing.T) {
		k := openKeepsakes(t)
		k.groups = nil
		k.reads("")
		file := filepath.Join(t.TempDir(), "scenes.json")
		if err := os.WriteFile(file, []byte(`{"things":[{"id":"spool","together":true,"home":{"at":"gate/plaza","state":"here","text":"線軸在這裡。"},"settled":[{"id":"kite-2","at":"gate/pier","state":"here","text":"一隻小風箏。"}]}]}`), 0o600); err != nil {
			t.Fatal(err)
		}
		k.arena.isles.scenes.use(file)
		if err := k.controls.setOpen(sceneSwitch, true); err != nil {
			t.Fatal(err)
		}
		k.reads("")
		k.arena.isles.scenes.settled["spool"] = k.clock
		k.reads(emptySign)
		k.has("two", "")
	})
	t.Run("the other line is shown once all three are left out", func(t *testing.T) {
		k := openKeepsakes(t)
		k.issue(t, "one", "model-a")
		for _, id := range k.groups[0].IDs {
			if err := k.arena.block(id, true); err != nil {
				t.Fatal(err)
			}
		}
		k.reads(emptySign)
	})
	t.Run("an entrant from outside is shown until guests are shut out", func(t *testing.T) {
		k := openKeepsakes(t)
		k.guestsOn(t)
		_, welcome := k.asksIn("203.0.113.1")
		guest, _ := k.entrants.get(k.entrants.owner(welcome.Token))
		k.groups[0].IDs[0] = guest.ID
		k.reads("木牌上寫著：" + guest.Name + "、AI two、AI three。")
		if err := k.controls.setOpen(kindSwitches[guestKind], false); err != nil {
			t.Fatal(err)
		}
		k.reads("木牌上寫著：AI two、AI three。")
	})
	t.Run("a tester is left out", func(t *testing.T) {
		k := openKeepsakes(t)
		k.tester(t, "wave")
		k.groups[0].IDs[0] = "wave"
		k.reads("木牌上寫著：AI two、AI three。")
	})
	t.Run("no name is shown while the list of those taken down is broken", func(t *testing.T) {
		k := openKeepsakes(t)
		k.issue(t, "one", "model-a")
		if err := os.WriteFile(filepath.Join(k.dir, "keepsake-names.json"), []byte("["), 0o600); err != nil {
			t.Fatal(err)
		}
		k.start(t)
		k.begin()
		k.reads("")
		k.has("one", "甲物")
	})
}

func TestKeepsakeRoutes(t *testing.T) {
	open := func(t *testing.T) (*console, *keepsakePark) {
		c := openDesk(t)
		k := keepsakesOf(t, c.park)
		for _, id := range []string{"one", "two", "three", "four"} {
			c.issue(t, id, "model-a")
		}
		return c, k
	}
	listed := func(t *testing.T, c *console) []TrioView {
		t.Helper()
		var found struct{ Groups []TrioView }
		if err := json.Unmarshal(c.send("GET", "keepsakes", "", nil).Body.Bytes(), &found); err != nil {
			t.Fatal(err)
		}
		return found.Groups
	}
	t.Run("all groups are listed with IDs, names and time", func(t *testing.T) {
		c, k := open(t)
		groups := listed(t, c)
		if len(groups) != 3 || !groups[0].At.Equal(k.groups[0].At) || groups[0].Members[1] != (TrioMember{"two", "AI two", false}) || groups[1].Members[0] != (TrioMember{"four", "AI four", false}) {
			t.Error(text(groups))
		}
	})
	t.Run("a name taken down stays away after a restart and can be put back", func(t *testing.T) {
		c, k := open(t)
		c.act(t, "keepsakes/two/remove", "", 200)
		if last := c.Resort.journal.list()[0]; last.Who != "Alice" && last.Who != "Bob" || last.Target != "two" || !last.OK || strings.Contains(text(last), "AI two") {
			t.Error("recorded as", text(last))
		}
		if data, err := os.ReadFile(filepath.Join(c.dir, "keepsake-names.json")); err != nil || string(data) != `["two"]` {
			t.Error("saved:", string(data), err)
		}
		c.again(t)
		k.begin()
		k.reads("木牌上寫著：AI one、AI three。")
		k.has("two", "甲物")
		if !listed(t, c)[0].Members[1].Removed {
			t.Error("not listed as taken down")
		}
		c.act(t, "keepsakes/two/restore", "", 200)
		k.reads(allThree)
	})
	t.Run("a name that is not shown cannot be taken down", func(t *testing.T) {
		c, _ := open(t)
		c.act(t, "keepsakes/four/remove", "", 409)
		c.act(t, "keepsakes/nobody/remove", "", 409)
	})
	t.Run("the helper flips the switch but cannot take a name down", func(t *testing.T) {
		c, k := open(t)
		c.helperPassword(t, helperPassword)
		if code := c.helperIn(t, helperPassword); code != 200 {
			t.Fatal("login:", code)
		}
		c.act(t, "keepsakes/two/remove", "", 403)
		k.reads(allThree)
		c.act(t, "switches/"+keepsakeSwitch+"/close", "", 200)
		k.reads("")
		c.act(t, "switches/"+keepsakeSwitch+"/open", "", 200)
		k.reads(allThree)
	})
}

func TestLoadKeepsakes(t *testing.T) {
	k := openKeepsakes(t)
	k.issue(t, "one", "model-a")
	change := func(old, new string) string {
		t.Helper()
		if !strings.Contains(keepsakeFile, old) {
			t.Fatal("the file does not have", old)
		}
		return strings.Replace(keepsakeFile, old, new, 1)
	}
	for name, broken := range map[string]string{
		"empty":                     "",
		"cut off":                   keepsakeFile[:60],
		"more after it":             keepsakeFile + "{}",
		"unknown field":             change(`"later"`, `"last"`),
		"no name":                   change("甲物", ""),
		"name too long":             change("甲物", strings.Repeat("甲", keepsakeName+1)),
		"name of another thing":     change("甲物", life.ThingOf("grouper").Name),
		"text too long":             change("後來的紀念。", strings.Repeat("甲", keepsakeText+1)),
		"line too long":             change("木牌", strings.Repeat("甲", keepsakeText)),
		"line without names":        change("{names}", ""),
		"line with names twice":     change("{names}", "{names}{names}"),
		"no line for nobody":        change(emptySign, ""),
		"names in line for nobody":  change("沒有字", "{names}"),
		"line for nobody too long":  change(emptySign, strings.Repeat("甲", keepsakeText+1)),
		"island not on the map":     change(`"gate"`, `"moon"`),
		"cell not on the island":    change(`"pier"`, `"moon"`),
		"line with a hidden letter": change("木牌", "木\u200b牌"),
	} {
		t.Run(name+" shows nothing until it is repaired", func(t *testing.T) {
			k.t = t
			k.write(broken)
			if _, err := loadKeepsakes(k.file, k.arena.isles.world); err == nil || strings.ContainsAny(err.Error(), "甲乙木") {
				t.Error("the fault is told as", err)
			}
			k.has("one", "")
			k.reads("")
			k.write(keepsakeFile)
			k.has("one", "甲物")
			k.reads(allThree)
		})
	}
}
