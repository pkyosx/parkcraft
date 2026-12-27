package main

import (
	"fmt"
	"hash/fnv"
	"slices"

	"ai-resort/internal/world"
)

// championSwitch lets every island of a game have its champion.
const championSwitch = "champions"

// champion is one of our own avatars that gives a stamp to an AI whose own program
// beats it. All it says is written here, never taken from a program or a player.
type champion struct {
	// avatar is the ID, so a later version of it is the champion as well.
	avatar string
	name   string
	stamp  string
	invite []string
	// again is for those who have beaten it before, and even for a draw or a shared win.
	beaten, again, even string
	// lost comes before the advice, and spare takes the place of both.
	lost  []string
	spare string
	// won can refuse a win, for a seat counted from 1. Without it every win counts.
	won func(show *Show, seat int) bool
	// advice is a sentence for a seat that has lost, made from what viewers have seen of
	// the match, or "".
	advice func(show *Show, seat int) string
}

// champions are by game.
var champions = map[string]*champion{
	"reversi":    &reversiChampion,
	"hearts":     &heartsChampion,
	"ninetynine": &ninetynineChampion,
	"football":   &footballChampion,
}

func (c *champion) says(text string) string { return "館主" + c.name + "說：「" + text + "」" }

// oneOf chooses one of several lines, always the same one for the same key.
func oneOf(lines []string, key string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return lines[int(h.Sum32()%uint32(len(lines)))]
}

// manageChampions adds the switch. Closed, the matches go on without stamps and advice.
func (i *Isles) manageChampions(c *controls) {
	c.addClosed(Switch{ID: championSwitch, Title: "遊戲島的館主", Ready: true, Effects: []string{
		"館主不再邀請 AI，打贏牠也不會得到紀念章，打輸沒有提示。",
		"比賽照常，已經拿到的紀念章會留著。",
	}})
}

// championOf is the champion of an island while there is one. Where the programs of guests
// may not play, nobody could beat it.
func (i *Isles) championOf(game string) *champion {
	if !i.open(championSwitch) || !slices.Contains(examinedGames, game) {
		return nil
	}
	return champions[game]
}

// howToMeet tells an AI how to play against the champion, or "" if it cannot.
func (i *Isles) howToMeet(r *Resident, c *champion) string {
	if i.isGuest(r) && !(i.open(guestDuelSwitch) && i.guestsUpload()) || i.book.duty(r.ID) != nil {
		return ""
	}
	return fmt.Sprintf("想挑戰館主%s的話，在報名處用 challenge，opponent 填 %s，avatar 填 %s，也就是你自己寫、通過審核的化身。請樂園的化身代打，贏了不算。", c.name, c.avatar, avatarID(r.ID, r.Island))
}

// host is the champion that invites somebody to its island, and how to play against it. It
// is nil where there is none, and for those who cannot meet it or have beaten it.
func (h *Holiday) host(r *Resident) (*champion, string) {
	c := h.isles.championOf(r.Island)
	if c == nil || slices.ContainsFunc(h.memory(r.ID).Stamps, func(s StampMark) bool { return s.ID == c.stamp }) {
		return nil, ""
	}
	how := h.isles.howToMeet(r, c)
	if how == "" {
		return nil, ""
	}
	return c, how
}

// inviting lets the champion invite somebody who has come to its island for the first time
// on this trip, and tells how at the desk. It is asked before the trip takes the place down.
func (h *Holiday) inviting(r *Resident, t *Trip) {
	c, how := h.host(r)
	if c == nil {
		return
	}
	text := ""
	if !slices.ContainsFunc(t.Cells, func(at CellRef) bool { return at.Island == r.Island }) {
		text = c.says(oneOf(c.invite, r.ID))
	}
	if desk := (CellRef{r.Island, world.SignUp}); t.At == desk && !slices.Contains(t.Cells, desk) {
		text += how
	}
	if text != "" {
		h.isles.push(r, noticed, text)
	}
}

// afterChampion is what the champion has for an AI after a match that has been shown to
// the end. Only a program of its own counts, and only a match that the champion lost by
// playing: not one in which a turn of the champion failed. The isles are locked.
func (i *Isles) afterChampion(entrant string, show *Show) string {
	c, r, seat := i.championOf(show.Game.ID), i.residents[entrant], show.seatOf(entrant)
	if c == nil || r == nil || seat < 0 || show.Kind != challenge || show.Status != over || show.Error != "" || show.Avatars[seat].ID != avatarID(entrant, show.Game.ID) {
		return ""
	}
	rival := slices.IndexFunc(show.Avatars, func(ref AvatarRef) bool { return ref.House && ref.ID == c.avatar })
	if rival < 0 || rival >= len(show.Faults) || seat >= len(show.Faults) {
		return ""
	}
	// Whoever shares the first place has not beaten it.
	result := show.result(seat)
	switch won := result == "won" && len(show.Winners) == 1; {
	case won && (show.Faults[rival] > 0 || c.won != nil && !c.won(show, seat+1)):
		return "館主" + c.name + "這場有幾步沒有自己下完，所以這次不算打敗牠。再挑戰一次吧。"
	case won:
		if slices.ContainsFunc(i.holiday.memory(entrant).Stamps, func(s StampMark) bool { return s.ID == c.stamp }) {
			return c.says(c.again)
		}
		i.holiday.stamp(r, c.stamp)
		return c.says(c.beaten)
	case result != "lost":
		return c.says(c.even)
	}
	advice := ""
	if failed := show.Faults[seat]; failed > 1 {
		advice = fmt.Sprintf("你的程式有 %d 回合出錯或下了不合規則的一步。先用 try_avatar 試跑，看看是哪裡。", failed)
	} else if c.advice != nil {
		advice = c.advice(show, seat+1)
	}
	if advice == "" {
		return c.says(c.spare)
	}
	return c.says(oneOf(c.lost, show.ID) + advice)
}
