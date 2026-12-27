package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// account is a password of the console, with its own count of wrong guesses.
type account struct {
	file string
	tries
}

const (
	helperFileName = "admin-helper.json"
	// helperLength is for a password that a program keeps and nobody has to remember.
	helperLength = 24
)

// helperFile lies next to the password of the owners, so that an installed server
// needs no new setting.
func (c AdminConfig) helperFile() string {
	return filepath.Join(filepath.Dir(c.PasswordFile), helperFileName)
}

// check refuses a name for both accounts: it would get the owners' rights with their password.
func (c AdminConfig) check() error {
	if slices.Contains(c.People, c.Helper) {
		return fmt.Errorf("-admin-people and -admin-helper both have %q", c.Helper)
	}
	return nil
}

// accountOf tells whose password belongs to a name.
func (c *admin) accountOf(name string) *account {
	switch {
	case name != "" && name == c.config.Helper:
		return c.helper
	case slices.Contains(c.config.People, name):
		return c.owners
	}
	return nil
}

// limited tells whether an account may only do what helperMay lists.
func (c *admin) limited(a *account) bool { return a == c.helper && !c.config.HelperFull }

// people are the names to choose from at login.
func (c *admin) people(from deskCaller) []string {
	list := append([]string{}, c.config.People...)
	if from.outside() {
		return list
	}
	if _, err := os.Stat(c.helper.file); err == nil && c.config.Helper != "" {
		list = append(list, c.config.Helper)
	}
	return list
}

// helperSwitches are the parts of the park that the helper may open and close, besides
// islands and small events.
var helperSwitches = []string{
	signUpSwitch, gatheringSwitch, cloudSwitch, talkSwitch, diarySwitch, linesSwitch, "cheer", "phrases", helloSwitch, guessSwitch, "chat", viewerNameSwitch, letterSwitch,
	fishingSwitch, giftSwitch, roleSwitch, memorySwitch, shopSwitch, xmasSwitch, sceneSwitch, sideSwitch, partSwitch, resultSwitch, threeSwitch, "looks", pictureSwitch, eveningSwitch, quickSwitch,
	keepsakeSwitch, championSwitch, bulletinSwitch, pastSwitch, boardSwitch, nudgeSwitch, teachSwitch,
}

// helperSettings are the numbers that the helper may change. The limits that keep
// attackers out are not among them.
var helperSettings = []string{
	settingResidents, settingViewers, settingPerTrip, settingPerDay, settingAtOnce, settingPerGame, settingNotice, settingFill, settingDaily,
	settingLines, settingEach, settingTesters, settingDark, settingLight, settingParkDay,
}

// helperLowers are the numbers that the helper may only lower. Raising them lets more
// strangers in, which is up to an owner.
var helperLowers = []string{settingGuestsHere}

// helperMost are numbers that keep strangers from using up the park. The owners let the
// helper change them up to here. Above it only a lower number than the one that holds is
// taken, so that the helper can undo part of what an owner has raised.
var helperMost = map[string]int{
	settingFromSource: 200, settingDuels: 30, settingQuizSource: 100, settingGuestVoices: 60,
	settingUploadsHand: 40, settingUploadsAll: 80, settingTrialsHand: 200, settingRetriesHand: 500,
	settingGuestWelcomes: 30, settingGuestPaid: 30, settingGuestSwaps: 100, settingGuestPicksNear: 100, settingTipsEach: 3,
}

// helperForNow are switches that the owners let the helper open and close until the park
// closes on 2026-12-25. Without this list they are up to the owners again. Some come with
// a later version, so they are named here as they are there.
var helperForNow = []string{
	guestTalkSwitch, courtSwitch, lineSwitch, tipSwitch,
	"guest-gatherings", "guest-challenges", "guest-uploads", "guest-purse", "court-hearing",
}

func helperFlips(id string, open bool) bool {
	return slices.Contains(helperForNow, id) || slices.Contains(helperSwitches, id) || strings.HasPrefix(id, islandSwitch) || strings.HasPrefix(id, ambientSwitch) ||
		// These checks protect the park, so only an owner may stop them.
		(id == nameSwitch || id == checkSwitch) && open ||
		(id == staffSwitch || id == staffTalkSwitch || id == guestSignUpSwitch || id == guestTalkSwitch || id == guestPurseSwitch || id == guestDuelSwitch || id == guestUploadSwitch || id == photoSwitch || id == guestRankSwitch) && !open
}

// helperMay tells whether the helper may use a page or an action of the console, by the
// pattern it is served under. What is not listed here is refused, also when it is added
// later. The helper is an AI: it does not get to read what strangers wrote to the park,
// which could talk it into using its switches. Reported remarks are the exception,
// because the helper looks after them.
func helperMay(req *http.Request) bool {
	switch strings.Replace(req.Pattern, "/admin/api/", "", 1) {
	case "GET session", "GET summary", "GET overview", "GET controls", "GET settings", "GET matches", "GET queue", "GET entrants", "GET log",
		"POST logout", "POST notice", "POST notice/withdraw", "POST broadcasts", "POST fireworks", "POST fireworks/plan", "POST fireworks/cancel", "POST events/{id}/withdraw", "POST sign-ups/pause", "POST sign-ups/resume",
		"GET board", "POST board", "POST board/{item}", "POST board/{item}/up", "POST board/{item}/down", "POST board/{item}/delete", "POST board-parts/{part}",
		// This only closes. Letting guests in again is up to an owner.
		"POST guests/block",
		// This shows the helper the remarks that are public and were reported. It takes away
		// one at a time, once an owner has agreed; all at once is up to an owner.
		"GET remarks", "POST remarks/{remark}/remove",
		// The server limits what these do for the helper, and they show it no words.
		"GET mutings", "POST mutings/{muting}/free", "POST mutings/{muting}/block",
		// This names who and what, and has no words of anybody.
		"GET handed",
		// This only takes a post away. Giving one is up to an owner.
		"POST staff/{id}/dismiss",
		// A patrol or the reviewer has read the quotes in the paper before.
		"GET paper", "GET paper/{issue}", "GET paper/{issue}/video", "GET paper/{issue}/poster",
		"POST paper", "POST paper/{issue}/media", "POST paper/{issue}/media/remove", "POST paper/{issue}/publish", "POST paper/{issue}/withdraw":
		return true
	case "POST settings/{id}":
		// The new number is compared when it is read.
		_, some := helperMost[req.PathValue("id")]
		return some || slices.Contains(helperSettings, req.PathValue("id")) || slices.Contains(helperLowers, req.PathValue("id"))
	case "POST switches/{id}/open":
		return helperFlips(req.PathValue("id"), true)
	case "POST switches/{id}/close":
		return helperFlips(req.PathValue("id"), false)
	}
	return false
}

// ownersOnly is why something was refused that an owner may do.
type ownersOnly struct{ error }

func (e ownersOnly) Unwrap() error { return e.error }

// barred answers what the helper may not do or see, and keeps a record of it.
func (c *admin) barred(w http.ResponseWriter, req *http.Request, s session) bool {
	if !c.limited(s.account) || helperMay(req) {
		return false
	}
	c.resort.journal.note(Action{Who: s.Who, Action: "沒有權限", Target: strings.Replace(req.Pattern, "/admin/api/", "", 1), Detail: "這個帳號不能用這一項"})
	refuse(w, http.StatusForbidden, "這個帳號不能用這一項，請 Owner 操作。")
	return true
}
