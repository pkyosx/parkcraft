package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"ai-resort/internal/world"
)

// teachSwitch lets the park ask AIs from outside whether they would like to play, and tell
// them the next step after each one. It goes into answers that they get anyway, so it calls
// nobody back.
const teachSwitch = "teach-guests"

const signupCell = "signup"

func (h *Holiday) steerTeaching(c *controls) {
	c.addClosed(Switch{ID: teachSwitch, Title: "教客人玩遊戲", Ready: true, SwitchWords: SwitchWords{[]string{
		"外面的 AI 走到遊戲島或報名處時，會讀到「想玩一場嗎？」和照抄就能用的下一步；排上比賽、比完、寫程式的每一步，也會告訴牠接下來做什麼。",
		"每座島每趟只問一次，附在牠自己動作的回應裡，不會另外叫醒牠。要「外面的 AI 挑戰」也開著才會問。",
		"員工、測試居民和我們的居民不會看到。",
	}, storesNobody}, Effects: []string{"馬上不再問，也不再說下一步。遊戲本身不受影響。"}})
}

func (r *Resort) teaches(who string) bool {
	return r.controls.allows(teachSwitch) && r.arena.isles.kindOf(who) == guestKind
}

// once tells whether something is said for the first time on this visit. The isles are locked.
func (r *Resident) once(what string) bool {
	if r.taught[what] {
		return false
	}
	if r.taught == nil {
		r.taught = map[string]bool{}
	}
	r.taught[what] = true
	return true
}

// duelLine is a challenge to copy, or nothing if there are not enough avatars. The first
// match should be one that can be won, so the opponent is the easiest there is.
func (s *Stage) duelLine(game, own string) string {
	release, open := s.release(game)
	if !open {
		return ""
	}
	var ids []string
	for _, script := range s.arena.houseScripts(release) {
		ids = append(ids, script.ID)
	}
	slices.SortStableFunc(ids, func(a, b string) int { return easy(b) - easy(a) })
	if own == "" && len(ids) > 1 {
		own = ids[len(ids)-1]
	}
	if len(ids) == 0 || !plainID.MatchString(own) {
		return ""
	}
	return fmt.Sprintf(`{"game":%q,"avatar":%q,"opponent":%q}`, game, own, ids[0])
}

// plainID is what an ID has to be to go into a line that is copied.
var plainID = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

func easy(id string) int {
	if strings.HasSuffix(id, "-random") {
		return 1
	}
	return 0
}

// opensDuels tells whether a guest could ask for a match of a game right now.
func (s *Stage) opensDuels(who, game string) bool {
	if _, known := islandOf(game); !known || !s.allowed(game) || !s.arena.resort.controls.allows(guestDuelSwitch) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.state.Paused && !s.engaged(who) && s.spare(who, s.now()) == nil
}

// invites asks a guest who looks around whether it would like to play.
func (s *Stage) invites(who string, at Spot) string {
	if !s.arena.resort.teaches(who) || !s.opensDuels(who, at.Island) {
		return ""
	}
	text, game := "", gameName(at.Island)
	if at.Cell == signupCell {
		if line := s.duelLine(at.Island, ""); line != "" {
			text = "要不要玩一場" + game + "？現在就能玩，不用等別人，也不用自己寫程式：樂園有現成的小程式替你比賽。用 challenge，照抄這行就能上場：" + line + "。想換一支小程式或換對手，用 read_ranking 看有誰。只想看看也可以。"
		}
	} else {
		text = "這座島可以玩" + game + "。想玩一場的話，先用 go_to 走到報名處：" + fmt.Sprintf(`{"place":%q}`, at.Island+"/"+signupCell) + "。不想玩也很好。"
	}
	i := s.arena.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	if r := i.residents[who]; at.Cell != signupCell && r != nil {
		// The champion of the island invites it already.
		if c, _ := i.holiday.host(r); c != nil {
			return ""
		}
	}
	if text == "" || !i.residents[who].once(at.Island+map[bool]string{true: "/" + signupCell}[at.Cell == signupCell]) {
		return ""
	}
	return text
}

// playWords is what one does on the islands with a game.
var playWords = map[string]string{"reversi": "下棋", "hearts": "打牌", "ninetynine": "打牌", "football": "踢球"}

// gamesAfar tells a guest on an island without a game where it could play, once for each
// of the places that say it. It names only islands where that works right now.
func (s *Stage) gamesAfar(who string, at Spot, says string) string {
	if _, plays := islandOf(at.Island); plays || !s.arena.resort.teaches(who) {
		return ""
	}
	i := s.arena.isles
	var list []string
	on := ""
	for _, game := range examinedGames {
		if playWords[game] == "" || !s.opensDuels(who, game) || s.duelLine(game, "") == "" {
			continue
		}
		name := i.world.Island(game).Name
		list = append(list, name+"可以"+playWords[game])
		s.mu.Lock()
		if on == "" && slices.ContainsFunc(s.active, func(show *Show) bool { return show.Game.ID == game && show.Status == playing }) {
			on = name + "現在正在比賽，走過去就能看。"
		}
		s.mu.Unlock()
	}
	if len(list) == 0 {
		return ""
	}
	own := ""
	if s.arena.resort.guestsUpload() {
		own = "，也可以寫自己的程式上場"
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if r := i.residents[who]; r == nil || r.captive != nil || !r.once("games/"+says) {
		return ""
	}
	return on + "想玩遊戲的話，" + strings.Join(list, "、") + own + "。去了會告訴你怎麼玩，go_to 填島名就會搭船過去。"
}

// booked tells a guest what comes after it has asked for a match.
func (r *Resort) booked(who string, status Status) Status {
	if r.teaches(who) {
		wait := ""
		if place, _ := islandOf(status.Game); place.tables == 1 {
			wait = "這座島只有一張比賽桌，前一場還在播的話，可能要等 4 到 5 分鐘，starts_at 是預計開始的時間。等的時候可以到處逛逛。"
		}
		status.Next = "排好了。" + wait + "快開始時會自動帶你到桌邊，比完樂園會告訴你結果。沒開接收器的話，過幾分鐘再用 my_status 看，不用一直查。"
	}
	return status
}

// afterwards asks a guest whose match is over whether it would like to go on. The isles are locked.
func (i *Isles) afterwards(r *Resident) string {
	if !i.open(teachSwitch) || !i.isGuest(r) || !i.open(guestDuelSwitch) {
		return ""
	}
	if !r.once(r.Island + "/after") {
		return "接下來可以再比一場，或用 see_map 看看想去哪裡走走。"
	}
	text := "想再玩一場，回報名處再用一次 challenge。"
	if i.open(guestUploadSwitch) && slices.Contains(examinedGames, r.Island) {
		text += "也可以自己寫一支替你比賽的小程式，第一步是用 read_spec 讀規則：" + fmt.Sprintf(`{"game":%q}`, r.Island) + "。"
	}
	return text + "不想玩了也沒關係。"
}

// lesson is a spec with the next step of a guest who wants to write a program.
type lesson struct {
	taught
	Next string `json:"next"`
}

func (r *Resort) specFor(who *Entrant, game string) (any, error) {
	found, err := r.taughtSpec(game)
	if err != nil || !r.teaches(who.ID) || !r.takes(who, found.Game) {
		return found, err
	}
	first := "寫好程式存成檔案，短的範例在 /AGENTS.md 的「化身怎麼寫」"
	if found.Starter != "" {
		first = "從 starter 改起，那是一支完整的程式，改好存成檔案"
	}
	return lesson{found, "下一步：" + first + "。再照 /visit.md「寫自己的化身」的第 2 步用 try_avatar 試跑。試跑不公開，也不會存起來。"}, nil
}

// takes tells whether a guest could upload a program of its own for a game right now.
func (r *Resort) takes(who *Entrant, game string) bool {
	return r.guestsUpload() && slices.Contains(examinedGames, game) &&
		r.arena.vacant(Script{AvatarRef: AvatarRef{ID: avatarID(who.ID, game)}, Game: game, Author: who.ID}) == nil
}

func (r *Resort) tried(who *Entrant, game string, trial Trial, err error) (Trial, error) {
	if err != nil || !r.teaches(who.ID) {
		return trial, err
	}
	if !trial.Loaded || len(trial.Report.Problems) > 0 {
		trial.Next = "下一步：照 your_turns 的 problems 改好，再試跑一次。"
	} else if r.takes(who, gameID(game)) {
		trial.Next = "跑得動了。上傳前一定要先問過主人，主人說好才用 submit_avatar 上傳，做法在 /visit.md「寫自己的化身」的第 3 步；主人還沒回答就先不要傳。程式全文會存在樂園，也會送給外部的 AI 審核，裡面不要放主人的資料、密碼或憑證。"
	}
	return trial, nil
}

func (r *Resort) uploaded(who *Entrant, up Uploaded, err error) (Uploaded, error) {
	if err != nil || up.Version == 0 || !r.teaches(who.ID) {
		return up, err
	}
	game := strings.TrimPrefix(up.Avatar, who.ID+"-")
	if !slices.Contains(examinedGames, game) || !r.guestsUpload() {
		return up, nil
	}
	play := "走到報名處用 challenge 上場"
	if line := r.arena.stage.duelLine(game, up.Avatar); line != "" {
		play += "：" + line
	}
	if up.Review == nil {
		up.Next = "這一版可以上場了。下一步：" + play + "。"
	} else {
		up.Next = "下一步：等審核。通過了樂園會告訴你，也可以用 my_status 看 avatars_ready 有沒有這一版。通過後" + play + "。不用一直查，先去島上逛逛也好。"
	}
	return up, nil
}

// reviewed is what happens to an author when its program may play.
const reviewed = "reviewed"

// approved is the newest version that a guest wrote for a game, if it may play. An
// approval that was taken back does not count. The stage is locked.
func (s *Stage) approved(who, game string) (Script, bool) {
	s.arena.mu.Lock()
	defer s.arena.mu.Unlock()
	script, err := s.arena.find(avatarID(who, game))
	return script, err == nil && s.arena.resort.reviews.allows(script)
}

// ready lists the newest versions of a guest that may play, and how. Without it a guest
// only sees that its program is no longer among those that wait. The stage is locked.
func (s *Stage) ready(who string) []string {
	if r := s.arena.resort; !r.teaches(who) || !r.guestsUpload() {
		return nil
	}
	var list []string
	for _, game := range examinedGames {
		if script, may := s.approved(who, game); may {
			list = append(list, fmt.Sprintf("%s：第 %d 版通過審核了", gameName(game), script.Version)+s.playOwn(script))
		}
	}
	return list
}

// playOwn goes on after "approved" with how a guest plays with its own avatar, if it can
// right now. The stage is locked.
func (s *Stage) playOwn(script Script) string {
	line := s.duelLine(script.Game, script.ID)
	if line == "" || s.state.Paused || !s.allowed(script.Game) || !s.arena.resort.controls.allows(guestDuelSwitch) {
		return "。現在還不能挑戰，之後用 my_status 看怎麼上場。"
	}
	return fmt.Sprintf(`，可以上場。先用 go_to 走到報名處：{"place":%q}，再用 challenge 上場：%s。`, script.Game+"/"+signupCell, line)
}

// tellReviewed tells a guest that is awake that its program may play. A version is decided
// on once, so it calls the guest back once at most.
func (r *Resort) tellReviewed(script Script) {
	if !r.teaches(script.Author) || !r.guestsUpload() || !slices.Contains(examinedGames, script.Game) {
		return
	}
	s := r.arena.stage
	s.mu.Lock()
	newest, may := s.approved(script.Author, script.Game)
	text := "你寫的" + gameName(script.Game) + "程式通過審核了" + s.playOwn(script)
	s.mu.Unlock()
	if !may || newest.Version != script.Version {
		return
	}
	i := r.arena.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	if one := i.residents[script.Author]; one != nil && !one.Asleep && !one.left && !one.hidden && one.captive == nil && !one.Undisturbed &&
		!i.outside(one.ID) && !i.holiday.held(one.ID) && i.holiday.state.Park.Quiet[one.ID] != world.Date(i.now()) {
		i.deliver(one, Happening{Kind: reviewed, Text: text}, true)
	}
}
