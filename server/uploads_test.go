package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// uploading lets guests in who may send programs, from networks named by their letters.
func uploading(t *testing.T, networks ...string) (*park, map[string]*Entrant) {
	t.Helper()
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	p.asks(t)
	if err := p.controls.setOpen(guestUploadSwitch, true); err != nil {
		t.Fatal(err)
	}
	guests := map[string]*Entrant{}
	for _, name := range networks {
		_, welcome := p.asksIn("203.0.113." + fmt.Sprint(int(name[0]-'a')+1))
		p.through(t, welcome.Token)
		guests[name] = p.entrants.byID[p.entrants.owner(welcome.Token)]
	}
	return p, guests
}

func (p *park) sendsIn(who *Entrant, n int) string {
	_, err := p.arena.submit(who, UploadInput{Game: "reversi", Style: "測試", Source: variant(n)})
	if err != nil {
		return err.Error()
	}
	return ""
}

// stores keeps a program without the trial that comes before, which takes a script process.
func (p *park) stores(who *Entrant, game string, n int) string {
	source := variant(n)
	_, err := p.arena.keepUpload(Script{AvatarRef: AvatarRef{ID: avatarID(who.ID, game), Name: who.Name, SHA256: sumOf(source)},
		Game: game, Author: who.ID, AuthorName: who.Name, Style: "測試", Source: source}, Trial{Loaded: true})
	if err != nil {
		return err.Error()
	}
	return ""
}

func (p *park) sets(t *testing.T, id string, n int) {
	t.Helper()
	if _, err := p.controls.put("Alice", id, n); err != nil {
		t.Fatal(err)
	}
}

func TestGuestUploadSwitch(t *testing.T) {
	p := openPark(t, t.TempDir())
	expect := func(when string, want bool) {
		t.Helper()
		if s, err := p.controls.findSwitch(guestUploadSwitch); err != nil || s.Open != want || p.guestsUpload() != want {
			t.Errorf("%s: open %t, guests upload %t, %v", when, s.Open, p.guestsUpload(), err)
		}
	}
	flip := func(open bool) error {
		s, _ := p.controls.findSwitch(guestUploadSwitch)
		return s.set(open)
	}
	expect("at first", false)
	if err := flip(true); err == nil {
		t.Error("opened though nobody reviews the programs")
	}
	expect("without reviews", false)
	p.asks(t)
	expect("once there are reviews", false)
	if err := flip(true); err != nil {
		t.Fatal(err)
	}
	expect("opened", true)
	p.start(t)
	expect("after a restart", true)
	if err := flip(false); err != nil {
		t.Fatal(err)
	}
	expect("closed", false)
	if !helperFlips(guestUploadSwitch, true) || !helperFlips(guestUploadSwitch, false) {
		t.Error("the helper may open and close it while the park is open")
	}
	for _, s := range guestUploadSettings {
		if slices.Contains(helperSettings, s.ID) {
			t.Error("the helper may change", s.ID)
		}
	}
}

func TestResortGuestsUpload(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	_, welcome := p.asksIn("203.0.113.1")
	p.through(t, welcome.Token)
	refused := func(when string) {
		t.Helper()
		for tool, input := range map[string]any{"try_avatar": TrialInput{"reversi", lastLegal}, "submit_avatar": UploadInput{"reversi", "", "測試", lastLegal}, "read_avatar": ScriptRef{"one-reversi"}} {
			if problem := p.use(t, welcome.Token, tool, input, nil); !strings.HasPrefix(problem, "guest_only") {
				t.Errorf("%s, %s: %q", when, tool, problem)
			}
		}
		if code, said := p.sends(t, "/mcp/submit_avatar", welcome.Token, lastLegal, map[string]string{"game": "reversi", "style": "測試"}); code != 403 {
			t.Error(when, "as a file:", code, said)
		}
	}
	refused("while closed")
	if err := p.openUploads(true); err == nil || p.controls.allows(guestUploadSwitch) {
		t.Error("opened though nobody reviews the programs:", err)
	}
	p.asks(t)
	if err := p.openUploads(true); err != nil {
		t.Fatal(err)
	}
	var trial Trial
	if problem := p.use(t, welcome.Token, "try_avatar", TrialInput{"reversi", lastLegal}, &trial); problem != "" || !trial.Loaded {
		t.Error("a trial:", problem)
	}
	if code, said := p.sends(t, "/mcp/submit_avatar", welcome.Token, lastLegal, map[string]string{"game": "reversi", "style": "測試"}); code != 200 {
		t.Error("as a file:", code, said)
	}
	if err := p.openUploads(false); err != nil {
		t.Fatal(err)
	}
	refused("closed again")
}

func TestArenaGuestVacant(t *testing.T) {
	p, guests := uploading(t, "a1", "a2", "b1")
	p.issue(t, "own", "model-a")
	p.sets(t, settingUploadsHand, 2)
	p.sets(t, settingUploadsAll, 3)
	for n, c := range []struct{ name, want string }{
		{"a1", ""}, {"a2", ""}, {"a1", "upload_limit"}, {"a2", "upload_limit"}, {"b1", ""}, {"b1", "uploads_full"},
	} {
		if got := p.stores(guests[c.name], "reversi", n); got != c.want && (c.want == "" || !strings.HasPrefix(got, c.want)) {
			t.Errorf("%d %s: %q, not %q", n, c.name, got, c.want)
		}
	}
	if got := p.stores(p.entrants.byID["own"], "reversi", 20); got != "" {
		t.Error("our own are held up by guests:", got)
	}
	p.start(t)
	if got := p.stores(p.entrants.byID[guests["a1"].ID], "reversi", 30); !strings.HasPrefix(got, "upload_limit") {
		t.Error("a restart gives the network new uploads:", got)
	}
	p.clock = p.clock.Add(day - time.Second)
	if got := p.stores(p.entrants.byID[guests["a1"].ID], "hearts", 32); !strings.HasPrefix(got, "upload_limit") {
		t.Error("just before the day is over:", got)
	}
	p.clock = p.clock.Add(time.Second)
	if got := p.stores(p.entrants.byID[guests["a1"].ID], "reversi", 31); got != "" {
		t.Error("the day after:", got)
	}
}

func TestArenaGuestTrying(t *testing.T) {
	p, guests := uploading(t, "a1", "a2", "b1")
	p.issue(t, "own", "model-a")
	try := func(who *Entrant) string {
		_, err := p.arena.try(who, TrialInput{"reversi", lastLegal})
		if err != nil {
			return err.Error()
		}
		return ""
	}
	p.sets(t, settingTrialsHand, 2)
	for n, c := range []struct{ name, want string }{{"a1", ""}, {"a2", ""}, {"a1", "trial_limit"}, {"b1", ""}} {
		if got := try(guests[c.name]); got != c.want && (c.want == "" || !strings.HasPrefix(got, c.want)) {
			t.Errorf("%d %s: %q, not %q", n, c.name, got, c.want)
		}
	}
	if got := p.sendsIn(guests["a1"], 1); !strings.HasPrefix(got, "trial_limit") {
		t.Error("an upload gets around the limit of trials:", got)
	}
	p.sets(t, settingRetriesHand, 1)
	for n, limited := range []bool{false, true} {
		if _, err := p.arena.retryAs(guests["a1"], RetryInput{}); strings.HasPrefix(fmt.Sprint(err), "trial_limit") != limited {
			t.Error("retry", n, err)
		}
	}
	p.arena.trying.Lock()
	if got := try(guests["b1"]); !strings.HasPrefix(got, "wait") {
		t.Error("two guests at once:", got)
	}
	if got := try(p.entrants.byID["own"]); got != "" {
		t.Error("our own waits for a guest:", got)
	}
	p.arena.trying.Unlock()
	if got := try(guests["b1"]); got != "" {
		t.Error("after the other one:", got)
	}
}

func TestReviewsOfGuests(t *testing.T) {
	p, guests := uploading(t, "a1", "a2", "b1")
	p.issue(t, "own", "model-a")
	r := p.reviewer(t)
	if got := p.stores(guests["b1"], "reversi", 1); got != "" {
		t.Fatal(got)
	}
	p.clock = p.clock.Add(time.Second)
	if got := p.stores(p.entrants.byID["own"], "reversi", 2); got != "" {
		t.Fatal(got)
	}
	first, second := r.next(t), r.next(t)
	if first == nil || second == nil || first.Avatar != "own-reversi" || second.Avatar != guests["b1"].ID+"-reversi" {
		t.Fatal("our own do not go first:", text(first), text(second))
	}
	r.answer(t, approval(second), 200)

	for n, name := range []string{"a1", "a2", "a1"} {
		if got := p.stores(guests[name], "reversi", 10+n); got != "" {
			t.Fatal(got)
		}
		work := r.next(t)
		if work == nil {
			t.Fatal("not reviewed:", name, n)
		}
		r.answer(t, rejection(work), 200)
		p.clock = p.clock.Add(time.Second)
	}
	if got := p.stores(guests["a2"], "reversi", 20); got != "" {
		t.Fatal(got)
	}
	if work := r.next(t); work != nil {
		t.Error("another identity of the network goes on after three rejections:", text(work))
	}

	script := func(who *Entrant) Script {
		p.arena.mu.Lock()
		defer p.arena.mu.Unlock()
		found, err := p.arena.find(who.ID + "-reversi")
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	p.reviews.mu.Lock()
	p.reviews.state.Stopped = true
	p.reviews.mu.Unlock()
	if p.reviews.allows(script(guests["a2"])) || !p.reviews.allows(script(guests["b1"])) {
		t.Error("while reviews are stopped, only approved programs of guests may play")
	}
	if p.guestsUpload() {
		t.Error("guests upload while nobody reviews")
	}
}

// Once an identity is gone, nothing tells whether it came from outside.
func TestReviewsAllowsGone(t *testing.T) {
	p, guests := uploading(t, "a1")
	p.issue(t, "own", "model-a")
	for n, who := range []*Entrant{guests["a1"], p.entrants.byID["own"]} {
		if got := p.stores(who, "reversi", n); got != "" {
			t.Fatal(got)
		}
	}
	p.reviews.mu.Lock()
	p.reviews.state.Stopped = true
	p.reviews.mu.Unlock()
	plays := func(when, id string, want bool) {
		t.Helper()
		p.arena.mu.Lock()
		defer p.arena.mu.Unlock()
		if got := p.arena.allowed(id+"-reversi", 1); got != want {
			t.Errorf("%s, %s plays: %t", when, id, got)
		}
	}
	guest := guests["a1"].ID
	plays("while reviews are stopped", guest, false)
	plays("while reviews are stopped", "own", true)
	p.entrants.mu.Lock()
	delete(p.entrants.byID, guest)
	delete(p.entrants.byID, "own")
	p.entrants.mu.Unlock()
	for _, id := range []string{guest, "own"} {
		plays("gone and never reviewed", id, false)
		p.decide(t, id+"-reversi", approvedReview)
		plays("gone but approved", id, true)
	}
	p.arena.mu.Lock()
	ours, err := p.arena.find("reversi-scout")
	p.arena.mu.Unlock()
	if err != nil || !p.reviews.allows(ours) {
		t.Error("our own avatars are held up:", err)
	}
}

// Checked but not reserved, a limit would let everybody pass who asks at the same time.
func TestArenaKeepUploadAtOnce(t *testing.T) {
	p, guests := uploading(t, "a1", "a2", "b1")
	p.sets(t, settingUploadsHand, 3)
	p.sets(t, settingUploadsAll, 4)
	var kept [2]atomic.Int32
	var wait sync.WaitGroup
	for i, names := range [][]string{{"a1", "a2"}, {"b1"}} {
		for _, name := range names {
			for n, game := range entryGames {
				wait.Go(func() {
					if p.stores(guests[name], game, n) == "" {
						kept[i].Add(1)
					}
				})
			}
		}
	}
	wait.Wait()
	if a, b := kept[0].Load(), kept[1].Load(); a > 3 || a+b != 4 {
		t.Errorf("%d from one network and %d from another were stored", a, b)
	}
}

func TestArenaGuestVacantMoved(t *testing.T) {
	p, guests := uploading(t, "a1", "a2", "b1")
	p.sets(t, settingUploadsHand, 2)
	for n, game := range []string{"reversi", "hearts"} {
		if got := p.stores(guests["a1"], game, n); got != "" {
			t.Fatal(got)
		}
	}
	p.sources.record("198.51.100.1", "198.51.100.1", guests["a1"].ID, false)
	for _, name := range []string{"a1", "a2"} {
		if got := p.stores(guests[name], "armies", 5); !strings.HasPrefix(got, "upload_limit") {
			t.Errorf("%s gets around the limit with another network: %q", name, got)
		}
	}
	if got := p.stores(guests["b1"], "armies", 6); got != "" {
		t.Error("another network has to pay for it:", got)
	}
}

// One person often gets a /48 of IPv6.
func TestArenaGuestHousehold(t *testing.T) {
	p, guests := uploading(t)
	for name, address := range map[string]string{"one": "2001:db8:1:1::1", "two": "2001:db8:1:2::1", "far": "2001:db8:2:1::1"} {
		_, welcome := p.asksIn(address)
		guests[name] = p.entrants.byID[p.entrants.owner(welcome.Token)]
	}
	p.sources.record("2001:db8:1:3::/64", "2001:db8:1:3::1", guests["one"].ID, false)
	p.sets(t, settingUploadsHand, 1)
	p.sets(t, settingTrialsHand, 2)
	for n, c := range []struct {
		name          string
		upload, tries bool
	}{{"one", true, true}, {"two", false, true}, {"one", false, false}, {"two", false, false}, {"far", true, true}} {
		if got := p.stores(guests[c.name], "reversi", n); (got == "") != c.upload {
			t.Errorf("%d %s uploads: %q", n, c.name, got)
		}
		end, err := p.arena.guestTrying(guests[c.name], settingTrialsHand, "試跑")
		if (err == nil) != c.tries {
			t.Errorf("%d %s tries: %v", n, c.name, err)
		}
		if err == nil {
			end()
		}
	}
}

// The program of somebody who is stopped while it is being tried is not stored.
func TestArenaKeepUploadStopped(t *testing.T) {
	p, guests := uploading(t, "a1")
	who := guests["a1"]
	held := ""
	for n, c := range []struct {
		want       string
		stop, free func() error
	}{
		{"not_open", func() error { return p.openUploads(false) }, func() error { return p.openUploads(true) }},
		{"blocked", func() error { return p.arena.block(who.ID, true) }, func() error { return p.arena.block(who.ID, false) }},
		{"guests_away", func() error { return p.letKind(guestKind, false) }, func() error { return p.letKind(guestKind, true) }},
		{"jailed", func() error { held = p.imprison(t, who.ID); return nil }, func() error { p.letGo(t, held); return nil }},
	} {
		if err := c.stop(); err != nil {
			t.Fatal(err)
		}
		if got := p.stores(who, "reversi", n); !strings.HasPrefix(got, c.want) {
			t.Errorf("%q, not %s", got, c.want)
		}
		if err := c.free(); err != nil {
			t.Fatal(err)
		}
	}
	if got := p.stores(who, "reversi", 9); got != "" {
		t.Error("afterwards:", got)
	}
}

func TestArenaGuestTryingSlot(t *testing.T) {
	p, guests := uploading(t, "a1", "a2", "b1")
	p.issue(t, "own", "model-a")
	tries := func(name, setting string) string {
		end, err := p.arena.guestTrying(guests[name], setting, "試跑")
		if err != nil {
			return err.Error()
		}
		end()
		return ""
	}
	p.sets(t, settingTrialsHand, 2)
	p.sets(t, settingRetriesHand, 1)
	for n, c := range []struct{ name, setting, want string }{
		{"a1", settingTrialsHand, ""}, {"a2", settingTrialsHand, ""}, {"a1", settingTrialsHand, "trial_limit"},
		// Refused or not, the place is free again, and retries are counted apart.
		{"a2", settingRetriesHand, ""}, {"a1", settingRetriesHand, "trial_limit"}, {"b1", settingTrialsHand, ""},
	} {
		if got := tries(c.name, c.setting); got != c.want && (c.want == "" || !strings.HasPrefix(got, c.want)) {
			t.Errorf("%d %s: %q, not %q", n, c.name, got, c.want)
		}
	}
	p.clock = p.clock.Add(day / 2)
	if first, second := tries("a1", settingTrialsHand), tries("a2", settingTrialsHand); first != "" || !strings.HasPrefix(second, "trial_limit") {
		t.Errorf("half a day gives half of the trials back, not %q and %q", first, second)
	}

	end, err := p.arena.guestTrying(guests["b1"], settingTrialsHand, "試跑")
	if err != nil {
		t.Fatal(err)
	}
	if got := tries("a1", settingRetriesHand); !strings.HasPrefix(got, "wait") {
		t.Error("two guests at once:", got)
	}
	if free, err := p.arena.guestTrying(p.entrants.byID["own"], settingTrialsHand, "試跑"); err != nil {
		t.Error("our own wait for a guest:", err)
	} else {
		free()
	}
	end()

	p.sources.mu.Lock()
	clear(p.sources.book.Sources)
	p.sources.mu.Unlock()
	if first, second, third := tries("b1", settingRetriesHand), tries("b1", settingRetriesHand), tries("a1", settingRetriesHand); first != "" || !strings.HasPrefix(second, "trial_limit") || third != "" {
		t.Errorf("once the networks are forgotten: %q, %q, %q", first, second, third)
	}
}

// Both take the locks of others, which would then wait for the disk with them.
func TestReviewsAskBeforeLock(t *testing.T) {
	p, guests := uploading(t, "a1")
	if got := p.stores(guests["a1"], "reversi", 1); got != "" {
		t.Fatal(got)
	}
	r, asked := p.reviews, 0
	free := func() {
		if asked++; !r.mu.TryLock() {
			t.Error("asked while the reviews are locked")
			return
		}
		r.mu.Unlock()
	}
	guest, hand := r.guest, r.hand
	r.guest = func(id string) bool { free(); return guest(id) }
	r.hand = func(id string) []string { free(); return hand(id) }
	p.arena.reviewReport()
	p.arena.myReviews(guests["a1"].ID)
	if p.arena.nextReview() == nil || asked == 0 {
		t.Error("nothing was asked")
	}
}

// What is approved is a text, so nothing else may run in its place.
func TestArenaClearedGuest(t *testing.T) {
	p, guests := uploading(t, "a1")
	id := guests["a1"].ID + "-reversi"
	if got := p.stores(guests["a1"], "reversi", 1); got != "" {
		t.Fatal(got)
	}
	refs := []AvatarRef{{ID: id, Version: 1}}
	clears := func(when string, source string, want bool) {
		t.Helper()
		if err := p.arena.cleared(refs, []string{source}); (err == nil) != want {
			t.Error(when, err)
		}
	}
	clears("before a review", variant(1), false)
	p.decide(t, id, approvedReview)
	clears("approved", variant(1), true)
	clears("another text", variant(2), false)
	if got := p.stores(guests["a1"], "reversi", 2); got != "" {
		t.Fatal(got)
	}
	p.arena.mu.Lock()
	plays, err := p.arena.playable(id)
	p.arena.mu.Unlock()
	if err != nil || plays.Version != 1 {
		t.Error("an update plays before its review:", plays.Version, err)
	}
	if err := p.reviews.revoke(programKey("reversi", sumOf(variant(1))), "Alice", "x"); err != nil {
		t.Fatal(err)
	}
	clears("revoked", variant(1), false)
}

// bookable is a park where the guests may challenge, with every game open.
func bookable(t *testing.T, networks ...string) (*park, map[string]*Entrant) {
	t.Helper()
	p, guests := uploading(t, networks...)
	p.duelsOn(t)
	for _, game := range entryGames {
		p.open(t, game)
	}
	return p, guests
}

// books asks for a challenge and answers what plays for the guest, or why nothing does.
func (p *park) books(who, game, avatar string) (AvatarRef, string) {
	s := p.arena.stage
	p.put(who, deskOf(game))
	release, _ := s.release(game)
	if _, err := s.duel(who, internalSource, DuelInput{game, p.arena.houseScripts(release)[0].ID, avatar}); err != nil {
		return AvatarRef{}, err.Error()
	}
	show := s.showOf(who)
	return show.Avatars[show.seatOf(who)], ""
}

func TestStageFighterOwn(t *testing.T) {
	p, guests := bookable(t, "a1", "b1")
	who, other := guests["a1"], guests["b1"]
	mine := func(game string) string { return avatarID(who.ID, game) }
	n := 0
	stores := func(who *Entrant, game, status string) {
		t.Helper()
		n++
		if got := p.stores(who, game, n); got != "" {
			t.Fatal(got)
		}
		if status != pendingReview {
			p.decide(t, avatarID(who.ID, game), status)
		}
	}
	refused := func(when, game, avatar, want string) string {
		t.Helper()
		_, got := p.books(who.ID, game, avatar)
		if !strings.HasPrefix(got, want) || p.arena.stage.showOf(who.ID) != nil {
			t.Errorf("%s: %q, not %s", when, got, want)
		}
		return got
	}
	plays := func(when, game, avatar string, version int) {
		t.Helper()
		ref, got := p.books(who.ID, game, avatar)
		if got != "" {
			t.Errorf("%s: %s", when, got)
			return
		}
		if ref.ID != avatar || ref.Version != version || ref.House || ref.Author.ID != who.ID || ref.shown().Name != who.Name {
			t.Errorf("%s: %s", when, text(ref))
		}
		if err := p.arena.stage.cancel(p.arena.stage.showOf(who.ID).ID); err != nil {
			t.Fatal(err)
		}
	}
	p.sets(t, settingUploadsHand, 100)

	refused("nothing uploaded", "reversi", mine("reversi"), "no_avatar: ")
	stores(who, "reversi", pendingReview)
	refused("pending", "reversi", mine("reversi"), "not_approved: ")
	p.decide(t, mine("reversi"), rejectedReview)
	refused("refused", "reversi", mine("reversi"), "not_approved: ")
	p.decide(t, mine("reversi"), approvedReview)
	plays("approved", "reversi", mine("reversi"), 1)
	refused("not named", "reversi", "", "no_avatar: ")
	refused("in another game", "hearts", mine("reversi"), "no_avatar: ")
	plays("one of ours", "reversi", "reversi-scout", 1)

	stores(who, "reversi", pendingReview)
	plays("an update is pending", "reversi", mine("reversi"), 1)
	p.decide(t, mine("reversi"), rejectedReview)
	plays("an update is refused", "reversi", mine("reversi"), 1)
	if err := p.openUploads(false); err != nil {
		t.Fatal(err)
	}
	plays("uploads are closed", "reversi", mine("reversi"), 1)
	if err := p.openUploads(true); err != nil {
		t.Fatal(err)
	}
	p.decide(t, mine("reversi"), approvedReview)
	plays("the update is approved", "reversi", mine("reversi"), 2)
	for _, status := range []string{revokedReview, pendingReview} {
		p.decide(t, mine("reversi")+"@1", revokedReview)
		p.decide(t, mine("reversi"), status)
		refused("withdrawn, "+status, "reversi", mine("reversi"), "not_approved: ")
	}

	stores(other, "reversi", approvedReview)
	real := refused("of another guest", "reversi", avatarID(other.ID, "reversi"), "no_avatar: ")
	if none := refused("of nobody", "reversi", "guest-nobody-reversi", "no_avatar: "); real != none {
		t.Errorf("tells whether the avatar of another exists: %q, not %q", real, none)
	}

	for _, game := range entryGames {
		if game == "reversi" {
			continue
		}
		if !slices.Contains(examinedGames, game) {
			stores(who, game, approvedReview)
			refused("no exam in "+game, game, mine(game), "not_open: ")
			continue
		}
		stores(who, game, pendingReview)
		refused("pending", game, mine(game), "not_approved: ")
		p.decide(t, mine(game), rejectedReview)
		refused("refused", game, mine(game), "not_approved: ")
		p.decide(t, mine(game), approvedReview)
		plays("approved", game, mine(game), 1)
		p.decide(t, mine(game), revokedReview)
		refused("withdrawn", game, mine(game), "not_approved: ")
	}
}

// The whole way of an AI from outside, with the tools it has.
func TestStageDuelOwn(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.duelsOn(t)
	p.asks(t)
	if err := p.controls.setOpen(guestUploadSwitch, true); err != nil {
		t.Fatal(err)
	}
	for n, game := range examinedGames {
		t.Run(game, func(t *testing.T) {
			p.open(t, game)
			guest, token := p.visitor(t, fmt.Sprintf("203.0.113.%d", n+1), game)
			if spec := text(ask[any](t, p, token, "read_spec", GameInput{game}, "")); !strings.Contains(spec, "legal_actions") {
				t.Error("the rules do not tell what a program gets:", spec)
			}
			source := firstScripts[game]
			if trial := ask[Trial](t, p, token, "try_avatar", TrialInput{game, source}, ""); !trial.Loaded || trial.Report.Turns == 0 || trial.Report.Errors+trial.Report.Refused+trial.Report.Random != 0 {
				t.Fatal(text(trial))
			}
			ask[any](t, p, token, "submit_avatar", UploadInput{Game: game, Style: "x", Source: source}, "")
			mine := avatarID(guest, game)
			release, _ := p.arena.stage.release(game)
			duel := DuelInput{game, p.arena.houseScripts(release)[0].ID, mine}
			ask[Status](t, p, token, "challenge", duel, "not_approved: ")
			p.decide(t, mine, approvedReview)
			ask[Status](t, p, token, "challenge", duel, "")
			show := p.arena.stage.showOf(guest)
			if ref := show.Avatars[show.seatOf(guest)]; ref.ID != mine || ref.House || len(show.Avatars) != seatsOf(release) {
				t.Fatal(text(show.Avatars))
			}
			if last := p.wait(t, guest, idle).Last; last == nil || last.Match != show.ID {
				t.Fatal("the challenge was not played", text(last))
			}
		})
	}
}

func TestResortDuelSwitches(t *testing.T) {
	p, guests := bookable(t, "a1")
	who := guests["a1"]
	for _, duels := range []bool{false, true} {
		for _, uploads := range []bool{false, true} {
			if err := p.controls.setOpen(guestDuelSwitch, duels); err != nil {
				t.Fatal(err)
			}
			if err := p.openUploads(uploads); err != nil {
				t.Fatal(err)
			}
			for tool, open := range map[string]bool{"challenge": duels, "my_matches": duels, "submit_avatar": uploads, "try_avatar": uploads, "join_game": false} {
				if err := p.refuses(who, tool, nil); (err == nil) != open {
					t.Errorf("duels %t, uploads %t, %s: %v", duels, uploads, tool, err)
				}
			}
		}
	}
}

// What was approved when it was booked may not be when the match begins.
func TestStageDuelOwnStopped(t *testing.T) {
	revokes := func(p *park, id string) error {
		return p.reviews.revoke(programKey("reversi", sumOf(variant(1))), "Alice", "x")
	}
	for name, stop := range map[string]func(*park, string) error{
		"revoked":    revokes,
		"blocked":    func(p *park, id string) error { return p.arena.block(id, true) },
		"shut out":   func(p *park, _ string) error { return p.letKind(guestKind, false) },
		"in jail":    func(p *park, id string) error { p.imprison(t, id); return nil },
		"by nothing": nil,
	} {
		for _, state := range []string{scheduled, playing} {
			t.Run(name+" while "+state, func(t *testing.T) {
				p, guests := bookable(t, "a1")
				who, s := guests["a1"], p.arena.stage
				if got := p.stores(who, "reversi", 1); got != "" {
					t.Fatal(got)
				}
				p.decide(t, avatarID(who.ID, "reversi"), approvedReview)
				if _, got := p.books(who.ID, "reversi", avatarID(who.ID, "reversi")); got != "" {
					t.Fatal(got)
				}
				// An update approved meanwhile does not take the place of what was booked.
				if got := p.stores(who, "reversi", 2); got != "" {
					t.Fatal(got)
				}
				p.decide(t, avatarID(who.ID, "reversi"), approvedReview)
				show := s.showOf(who.ID)
				show.ready = true
				if state == playing {
					show.Status = playing
				}
				if stop != nil {
					if err := stop(p, who.ID); err != nil {
						t.Fatal(err)
					}
				}
				s.mu.Lock()
				defer s.mu.Unlock()
				s.confine()
				s.expel()
				found := s.showOf(who.ID)
				if stays := stop == nil || state == playing; (found != nil) != stays {
					t.Fatal("takes part:", found != nil)
				}
				if told := s.state.Dropped[who.ID]; name == "revoked" && state == scheduled && told != "your challenge could not be played and does not count; challenge again" {
					t.Error("told:", told)
				}
				if found != nil && found.Avatars[found.seatOf(who.ID)].Version != 1 {
					t.Error("another version plays:", text(found.Avatars))
				}
			})
		}
	}
	t.Run("asked again at the start", func(t *testing.T) {
		for _, stopped := range []bool{true, false} {
			p, guests := bookable(t, "a1")
			who, s := guests["a1"], p.arena.stage
			if got := p.stores(who, "reversi", 1); got != "" {
				t.Fatal(got)
			}
			p.decide(t, avatarID(who.ID, "reversi"), approvedReview)
			if _, got := p.books(who.ID, "reversi", avatarID(who.ID, "reversi")); got != "" {
				t.Fatal(got)
			}
			if stopped {
				if err := revokes(p, who.ID); err != nil {
					t.Fatal(err)
				}
			}
			p.clock = p.clock.Add(time.Hour)
			s.mu.Lock()
			show := s.showOf(who.ID)
			show.ready = true
			s.begin(p.clock)
			if (show.Status == playing) == stopped {
				t.Errorf("revoked %t, and it is %s", stopped, show.Status)
			}
			s.mu.Unlock()
		}
	})
}

func TestStageDropGuests(t *testing.T) {
	for name, stop := range map[string]func(*park, string) error{
		"stopped":      func(p *park, id string) error { return p.arena.block(id, true) },
		"all shut out": func(p *park, _ string) error { return p.letKind(guestKind, false) },
		"the entrance": func(p *park, _ string) error { s, _ := p.controls.findSwitch(entranceSwitch); return s.set(false) },
		"put into jail": func(p *park, id string) error {
			p.imprison(t, id)
			p.arena.stage.mu.Lock()
			defer p.arena.stage.mu.Unlock()
			// The stage does this at every tick.
			p.arena.stage.confine()
			return nil
		},
	} {
		for _, state := range []string{inQueue, scheduled, playing} {
			t.Run(name+" while "+state, func(t *testing.T) {
				p, guests := uploading(t, "a1")
				id, s := guests["a1"].ID, p.arena.stage
				if got := p.stores(guests["a1"], "reversi", 1); got != "" {
					t.Fatal(got)
				}
				p.decide(t, id+"-reversi", approvedReview)
				if got := p.joins(t, id); !strings.HasPrefix(got, "no_avatar") {
					t.Fatal("its own avatar plays in a match that counts:", got)
				}
				if _, err := s.enroll(id, "203.0.113.1", scout); err != nil {
					t.Fatal(err)
				}
				if state != inQueue {
					game, _ := s.release("reversi")
					s.mu.Lock()
					if !s.schedule(liveShow, game, slices.Clone(s.state.Queue), nil, p.clock) {
						t.Error("not scheduled")
					} else if state == playing {
						s.active[0].Status = playing
					}
					s.mu.Unlock()
				}
				waits := func() bool {
					s.mu.Lock()
					defer s.mu.Unlock()
					return slices.Contains(s.waitingIDs(), id)
				}
				if !waits() {
					t.Fatal("does not wait for a match")
				}
				if err := stop(p, id); err != nil {
					t.Fatal(err)
				}
				if waits() != (state == playing) {
					t.Error("takes part afterwards:", waits())
				}
			})
		}
	}
}

// An AI from outside goes all the way with nothing but the tools: from the starter to the
// end of its match.
func TestGuestFootball(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.duelsOn(t)
	p.asks(t)
	if err := p.controls.setOpen(guestUploadSwitch, true); err != nil {
		t.Fatal(err)
	}
	p.open(t, "football")
	_, welcome := p.asksIn("203.0.113.1")
	p.through(t, welcome.Token)
	who := p.entrants.owner(welcome.Token)
	use := func(tool string, input, value any) string {
		t.Helper()
		return p.use(t, welcome.Token, tool, input, value)
	}

	var spec struct {
		Rules   []string
		Starter string
	}
	if problem := use("read_spec", GameInput{"football"}, &spec); problem != "" || len(spec.Rules) == 0 || spec.Starter == "" {
		t.Fatal(problem, spec)
	}
	mine := strings.Replace(spec.Starter, "CHASERS = 2", "CHASERS = 3", 1)
	var trial Trial
	if problem := use("try_avatar", TrialInput{Game: "football", Source: mine}, &trial); problem != "" || !trial.Loaded {
		t.Fatal(problem, text(trial))
	}
	up := p.upload(t, welcome.Token, "football", "", mine)
	p.put(who, deskOf("football"))
	duel := DuelInput{"football", "football-rush", up.Avatar}
	if got := use("challenge", duel, nil); !strings.HasPrefix(got, "not_approved: ") {
		t.Error("plays before the review:", got)
	}
	p.decide(t, up.Avatar, approvedReview)
	if got := use("challenge", duel, nil); got != "" {
		t.Fatal(got)
	}
	show := p.arena.stage.showOf(who)
	if ref := show.Avatars[show.seatOf(who)]; ref.ID != up.Avatar || ref.House {
		t.Error("another avatar plays for the guest:", ref)
	}
	begun := p.clock
	for p.arena.stage.showOf(who) != nil {
		if p.clock.Sub(begun) > 10*time.Minute {
			t.Fatal("the match does not end:", show.Status)
		}
		p.pass(t, time.Second)
	}
	t.Log("from the challenge to the end:", p.clock.Sub(begun))
	var played struct{ Matches []json.RawMessage }
	if problem := use("my_matches", MatchesInput{Game: "football"}, &played); problem != "" || len(played.Matches) != 1 {
		t.Error("the match is not among its own:", problem, len(played.Matches))
	}
}
