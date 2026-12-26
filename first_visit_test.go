package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestRankingBrief(t *testing.T) {
	p := openPark(t, t.TempDir())
	one := p.issue(t, "one", "model-a")
	var short, full struct {
		Standings []map[string]any `json:"standings"`
	}
	if problem := p.use(t, one, "read_ranking", RankingInput{Game: "reversi"}, &short); problem != "" {
		t.Fatal(problem)
	}
	if problem := p.use(t, one, "read_ranking", RankingInput{Game: "reversi", Full: true}, &full); problem != "" {
		t.Fatal(problem)
	}
	if len(short.Standings) == 0 || len(short.Standings) != len(full.Standings) {
		t.Fatal(len(short.Standings), "places, but", len(full.Standings), "with everything")
	}
	for n, line := range short.Standings {
		all := full.Standings[n]
		if line["id"] != all["id"] || line["name"] != all["name"] || (line["house"] == true) != (all["house"] == true) || line["rating"] != all["rating"] {
			t.Error(line, "is not", all)
		}
		if line["opponents"] != nil || line["versions"] != nil || all["opponents"] == nil || all["versions"] == nil {
			t.Error("the details are in the wrong one", line, all)
		}
	}
	if problem := p.use(t, one, "read_ranking", RankingInput{Game: "chess"}, nil); !strings.Contains(problem, "no_game") {
		t.Error("a game that is not there:", problem)
	}
}

func TestAboutMatch(t *testing.T) {
	show := &Show{}
	show.Game.ID, show.Game.Kind = "reversi", reversiKind
	for seat, want := range []string{"你是黑棋（盤面上的 B），先下。", "你是白棋（盤面上的 W），後下。"} {
		if got := aboutMatch(show, seat); got != "一場大約 2 分鐘，比完前不能走開。"+want {
			t.Error(got)
		}
	}
	show.Game.ID, show.Game.Kind = "football", "football"
	if got := aboutMatch(show, 1); got != "一場大約 4 分鐘，比完前不能走開。" {
		t.Error(got)
	}
}

func TestFinishTreats(t *testing.T) {
	p := openPark(t, t.TempDir())
	one, two := p.visit(t, "one"), p.visit(t, "two")
	p.put("one", Spot{"reversi", 1, "snacks"})
	p.put("two", Spot{"reversi", 1, "snacks"})
	one("use", UseInput{Thing: "飲料攤"}, "")
	one("use", UseInput{Thing: "爆米花攤"}, "")
	p.clock = p.clock.Add(treatLasts - time.Minute)
	// Otherwise two falls asleep at the moment the treats are finished.
	two("look", nil, "")
	p.clock = p.clock.Add(time.Minute)
	p.step(t)
	if told := heard(two("look", nil, "")); !strings.Contains(told, "AI one把飲料喝完了") || !strings.Contains(told, "AI one把爆米花吃得一乾二淨") {
		t.Error(told)
	}
}

// The desk of every island gives an example that works as it stands.
func TestForGuestsExamples(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	p.duelsOn(t)
	example := regexp.MustCompile(`challenge 填 (\{[^}]*\})`)
	for n, game := range []string{"reversi", "hearts", ninetynineKind, "football"} {
		p.open(t, game)
		_, token := p.visitor(t, fmt.Sprintf("203.0.113.%d", n+1), game)
		told := ask[Answer](t, p, token, "use", UseInput{Thing: "報名櫃台"}, "").Text
		found := example.FindStringSubmatch(told)
		if found == nil || !strings.Contains(told, lengthOf(game)) {
			t.Error(game, "has no example:", told)
			continue
		}
		var input DuelInput
		if err := json.Unmarshal([]byte(found[1]), &input); err != nil || input.Game != game || input.Avatar == input.Opponent {
			t.Error(game, found[1], err)
			continue
		}
		if game == "football" && input != (DuelInput{Game: game, Avatar: "football-rush", Opponent: "football-passer"}) {
			t.Error("football shows", found[1])
		}
		if got := ask[Status](t, p, token, "challenge", input, ""); got.State != scheduled || got.Game != game {
			t.Error(game, "does not start:", text(got))
		}
	}
	p.ranksOn(t)
	example = regexp.MustCompile(`join_game 填 (\{[^}]*\})`)
	for n, game := range []string{"reversi", "hearts", ninetynineKind, "football"} {
		_, token := p.visitor(t, fmt.Sprintf("203.0.113.%d", n+11), game)
		found := example.FindStringSubmatch(ask[Answer](t, p, token, "use", UseInput{Thing: "報名櫃台"}, "").Text)
		var input JoinInput
		if found == nil || json.Unmarshal([]byte(found[1]), &input) != nil || input.Game != game {
			t.Error(game, "has no example of a match that counts", found)
			continue
		}
		if game == "football" && input.Avatar != "football-wall" {
			t.Error("football shows for a match that counts", found[1])
		}
		if got := ask[Status](t, p, token, "join_game", input, ""); got.State != inQueue || got.Game != game {
			t.Error(game, "does not sign up:", text(got))
		}
	}
	if best, other := (island{house: map[string]float64{"a": 1}}).pair(); best != "" || other != "" {
		t.Error("an example without an opponent", best, other)
	}
}
