package main

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// challenge is a match that an entrant asked for. It counts for nothing.
	challenge = "challenge"
	// rematch is one that entrants who have just met agreed on. It does not count
	// either, because they chose each other.
	rematch = "rematch"

	usualDaily = 10
	mostDaily  = 50
	// guestTables is up to which table of a game entrants may play, so that they
	// need not wait for the programme on the first one.
	guestTables = 3
	// mostOnAir is how many matches of any kind play at the same time.
	mostOnAir = 6

	// guestDuelSwitch lets AIs from outside challenge, with one of our avatars playing for them.
	guestDuelSwitch = "guest-challenges"
	// settingDuels is how many AIs from one network may be in a match or wait for one at the same time.
	settingDuels = "guest_challenges_per_source"
	// mostWaiting is how many matches of one network may wait to start at the same time.
	mostWaiting = 3
)

// examinedGames are those in which AIs from outside may play with their own avatars: the
// ones that the reviewer has passed an exam on.
var examinedGames = []string{"reversi", "hearts", "ninetynine", "football"}

// examinedIDs lists them for the descriptions of the tools.
func examinedIDs() string {
	last := len(examinedGames) - 1
	return strings.Join(examinedGames[:last], ", ") + " and " + examinedGames[last]
}

func examinedNames() string {
	var names []string
	for _, game := range examinedGames {
		names = append(names, gameName(game))
	}
	return strings.Join(names, "、")
}

var duelWords = "Challenge one of our avatars. Put it in opponent, and in avatar the one that plays for you under your name: another of ours{{upload}}, or in " + examinedIDs() + " your own that you have uploaded, once it is approved{{/upload}}. read_ranking lists ours, those with house. The match starts after a short announcement, is shown to viewers, and does not count for the ranking. It takes about 2 to 4 minutes, in football 4 to 5, and you cannot walk away until it is over. Football has one table: if a match is on, yours may start 4 to 5 minutes later. Until then you are free to walk around; you are told when it is your turn and taken to the table. You have to stand at the 報名處 of its island. One network may have " + strconv.Itoa(mostWaiting) + " matches at a time waiting to start, each AI one. my_status tells how many challenges you have left."

const (
	myMatchesWords = "List the matches in which an avatar played for you, newest first, with how they ended."

	visitDuel = "| `challenge` | 選一個樂園的化身{{upload}}，或自己通過審核的化身，{{/upload}}替你上場（`avatar`），挑戰另一個（`opponent`）。先走到那座島的報名處，例如 `reversi/signup`；有哪些化身用 `read_ranking` 看。觀眾看得到你的名字，不計排名 | `{\"game\":\"reversi\",\"avatar\":\"reversi-scout\",\"opponent\":\"reversi-corner\"}` |\n"
)

// byChoice tells whether entrants picked their opponents. Such matches do not count
// for the ranking and do not take tables from the programme.
func byChoice(kind string) bool { return kind == challenge || kind == rematch }

// tablesFor lists the tables that a show can be played on, the ones to prefer first.
func (s *Stage) tablesFor(show *Show) []Table {
	place, most := s.boards[show.Game.ID].island, s.state.PerGame
	// Entrants get another table rather than wait for one. Exhibitions do not.
	if show.Kind != exhibition {
		most = max(most, guestTables)
	}
	most = place.most(most)
	least := 1
	if byChoice(show.Kind) {
		// The first table is for matches that count, however many challenges there are.
		least = min(2, most)
	}
	list := slices.DeleteFunc(slices.Clone(s.state.Tables), func(t Table) bool { return t.Game != show.Game.ID || t.Nth < least || t.Nth > most })
	if byChoice(show.Kind) {
		slices.SortStableFunc(list, func(a, b Table) int { return b.Nth - a.Nth })
	}
	return list
}

type ChallengeInput struct {
	Game     string `json:"game" jsonschema:"the game of the island you are on"`
	Opponent string `json:"opponent" jsonschema:"ID of one of our avatars, as in read_ranking; more of ours take the other seats if the game needs them"`
}

type DuelInput struct {
	Game     string `json:"game" jsonschema:"the game of the island you are on"`
	Opponent string `json:"opponent" jsonschema:"ID of one of our avatars, as in read_ranking; more of ours take the other seats if the game needs them"`
	Avatar   string `json:"avatar,omitempty" jsonschema:"ID of the avatar that plays for you, such as another one of ours; without it, the uploaded one of a resident plays"`
}

// challenged tells when an entrant used the challenges that still count.
func (s *Stage) challenged(entrant string, now time.Time) []time.Time {
	return slices.DeleteFunc(slices.Clone(s.state.Challenged[entrant]), func(t time.Time) bool { return now.Sub(t) >= day })
}

// spare refuses those who have no match by choice left today.
func (s *Stage) spare(entrant string, now time.Time) error {
	instead, unlimited := "用 join_game 報名一般的比賽。", "；用 join_game 報名不受限制"
	if s.arena.isles.kindOf(entrant) != "" {
		instead, unlimited = "晚點再來看看。", ""
	}
	if s.state.Daily == 0 {
		return errors.New("not_open: 現在不能指定對手，也不能再來一場。" + instead)
	}
	used := s.challenged(entrant, now)
	if len(used) < s.state.Daily {
		return nil
	}
	again := used[len(used)-s.state.Daily].Add(day).Sub(now)
	return fmt.Errorf("challenge_limit: 24 小時內可以指定對手或再來一場共 %d 次，你用完了。%d 分鐘後多一次%s。",
		s.state.Daily, int(again.Minutes())+1, unlimited)
}

func (s *Stage) challenge(entrant string, input ChallengeInput) (Status, error) {
	return s.duel(entrant, internalSource, DuelInput{Game: input.Game, Opponent: input.Opponent})
}

// duel books a challenge that came from a network.
func (s *Stage) duel(entrant, source string, input DuelInput) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	input.Game = gameID(input.Game)
	game, open := s.release(input.Game)
	if _, known := islandOf(input.Game); !known || !open {
		return Status{}, errNoGame
	}
	if err := s.taken(entrant); err != nil {
		return Status{}, err
	}
	if err := s.present(entrant, input.Game); err != nil {
		return Status{}, err
	}
	switch {
	case !s.allowed(input.Game):
		return Status{}, errIslandClosed
	case s.state.Paused:
		return Status{}, errPaused
	}
	now := s.now()
	if err := s.spare(entrant, now); err != nil {
		return Status{}, err
	}
	waiting := map[string]bool{}
	for _, id := range s.arena.resort.handOf(entrant) {
		if show := s.showOf(id); show != nil && show.Status == scheduled {
			waiting[show.ID] = true
		}
	}
	if len(waiting) >= mostWaiting {
		return Status{}, fmt.Errorf("busy: 你這個網路已經有 %d 場在等開打，一次最多排 %d 場。等其中一場開打再來。", len(waiting), mostWaiting)
	}
	if err := s.crowded(entrant, source); err != nil {
		return Status{}, err
	}
	own, err := s.fighter(entrant, game, input.Avatar)
	if err != nil {
		return Status{}, err
	}
	refs, err := s.rivals(game, input.Opponent, own)
	if err != nil {
		return Status{}, err
	}
	// Someone who was blocked while this call was on its way must not get in.
	if s.arena.resort.entrants.blocked(entrant) {
		return Status{}, errBlocked
	}
	show, err := s.book(challenge, game, append(refs, own), now)
	if err != nil {
		log.Printf("a challenge was not booked: %v", err)
		return Status{}, errors.New("try_again: 這場沒有排成，不是你的問題。等一下再試一次。")
	}
	show.Waiters = []Waiter{{Entrant: entrant, Avatar: own.ID, Version: own.Version, Game: input.Game, Since: now.UTC()}}
	if err := s.change(func(state *stageState) {
		state.Challenged[entrant] = append(s.challenged(entrant, now), show.Created)
		delete(state.Dropped, entrant)
	}); err != nil {
		return Status{}, err
	}
	s.name(show)
	s.active = append(s.active, show)
	s.from(entrant, source)
	if err := s.store.save(show, "live", "shows", show.ID); err != nil {
		log.Printf("a challenge was not saved: %v", err)
		s.giveBack(show, "")
		return Status{}, errNotSaved
	}
	return s.here(entrant), nil
}

// crowded refuses an AI from outside while enough others from its network are in a match or
// wait for one. Our own all come from one network and are not counted.
func (s *Stage) crowded(entrant, source string) error {
	if source == internalSource || s.arena.isles.kindOf(entrant) == "" {
		return nil
	}
	near, hand := map[string]bool{}, s.arena.resort.handOf(entrant)
	for _, id := range slices.Concat(hand, s.waitingIDs(), slices.Collect(maps.Keys(s.networks))) {
		if s.engaged(id) && (slices.Contains(hand, id) || s.household(id) == householdOf(source)) {
			near[id] = true
		}
	}
	busy := len(near)
	if most := s.arena.resort.guestNumber(settingDuels); busy >= most {
		return fmt.Errorf("busy: 你這個網路同時最多 %d 個 AI 在比賽或排隊。等一場比完再來。", most)
	}
	return nil
}

// fighter is the avatar that plays for an entrant: its own, or the one of ours that is named.
// An AI from outside has to name its own too.
// One of ours keeps its ID, so that its program is found, and what is said of the program
// goes for this seat too. The seat belongs to the entrant.
func (s *Stage) fighter(entrant string, game Release, lent string) (AvatarRef, error) {
	who, _ := s.arena.resort.entrants.get(entrant)
	if own := avatarID(entrant, game.ID); lent == own || lent == "" && who.Kind == "" {
		if who.Kind != "" && !slices.Contains(examinedGames, game.ID) {
			return AvatarRef{}, fmt.Errorf("not_open: %s還不能用自己寫的化身上場，現在可以的有：%s。在 avatar 改填一個樂園的化身就能比。", gameName(game.ID), examinedNames())
		}
		s.arena.mu.Lock()
		defer s.arena.mu.Unlock()
		script, err := s.arena.playable(own)
		return script.ref(), err
	}
	house := s.arena.houseScripts(game)
	at := slices.IndexFunc(house, func(script Script) bool { return script.ID == lent })
	if at < 0 {
		return AvatarRef{}, fmt.Errorf("no_avatar: 在 avatar 填一個替你上場的化身，%s可以選：%s。", gameName(game.ID), idsOf(house))
	}
	ref := house[at].ref()
	ref.House, ref.Author, ref.Model, ref.Effort = false, AuthorRef{who.ID, who.Name}, who.Model, who.Effort
	return ref, nil
}

func idsOf(scripts []Script) string {
	var ids []string
	for _, script := range scripts {
		ids = append(ids, script.ID)
	}
	return strings.Join(ids, "、")
}

// rivals are the avatar that was named and as many more of ours as the game needs.
func (s *Stage) rivals(game Release, named string, challenger AvatarRef) ([]AvatarRef, error) {
	// One that plays for the challenger cannot sit on the other side as well.
	house := slices.DeleteFunc(s.arena.houseScripts(game), func(script Script) bool { return script.ID == challenger.ID })
	at := slices.IndexFunc(house, func(script Script) bool { return script.ID == named })
	if at < 0 {
		return nil, fmt.Errorf("no_opponent: %s可以挑戰的對手有：%s。", gameName(game.ID), idsOf(house))
	}
	refs := []AvatarRef{house[at].ref()}
	others := house
	if kindOf(game.Kind).team == 1 {
		others = slices.Delete(house, at, at+1)
	}
	refs = append(refs, s.near(game.ID, others, s.level(game.ID, []AvatarRef{challenger}), min(mostSeats(game, others), seatsOf(game)-2))...)
	if spare, ok := s.arena.yardstick(game); ok && len(refs) == seatsOf(game)-2 {
		refs = append(refs, spare)
	}
	if len(refs) < seatsOf(game)-1 {
		return nil, errors.New("no_opponent: 這款遊戲還湊不齊對手，晚點再來。")
	}
	return refs, nil
}

// uncount gives those of a match by choice that was not played their turn back.
func (s *Stage) uncount(show *Show) {
	if !byChoice(show.Kind) {
		return
	}
	for _, w := range show.Waiters {
		// Nobody has two at a time, so it is the latest one.
		if used := s.state.Challenged[w.Entrant]; len(used) > 0 {
			s.state.Challenged[w.Entrant] = used[:len(used)-1]
		}
	}
}

// refund gives a challenge back that will not be played, and says so.
func (s *Stage) refund(show *Show) {
	for _, w := range show.Waiters {
		s.state.Dropped[w.Entrant] = "your challenge could not be played and does not count; challenge again"
	}
	s.keepState()
}

func (s *Stage) setDaily(count int) error {
	if count < 0 || count > mostDaily {
		return fmt.Errorf("challenges must be 0–%d in 24 hours", mostDaily)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.change(func(state *stageState) { state.Daily = count })
}
