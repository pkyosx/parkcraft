package main

import (
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"
)

// longestAsk is how long a keeper may wait for work in one request.
const longestAsk = 20 * time.Second

// hushRole is for an emergency: it closes guestTalkSwitch and can do nothing else, not
// even open it again.
const hushRole = "hush"

var errNoLease = errors.New("this work was not handed out, is late or is already done")

// keeperRoles are the programs that work for the park from outside. Each has a
// credential of its own, which opens only its own paths.
var keeperRoles = map[string]struct{ part, program string }{
	"script": {"keepers", "script"}, "check": {"keepers", "check"}, "story": {"keepers", "story"}, "chat": {"keepers", "chat"},
	"review": {"keepers", "review"}, "verdict": {"keepers", "verdict"}, scanRole: {"keepers", scanRole},
	prosecutePost: {"keepers", prosecutePost}, trialPost: {"keepers", trialPost}, finalPost: {"keepers", finalPost}, releaseRole: {"keepers", releaseRole}, watchRole: {"keepers", watchRole}, hushRole: {"keepers", hushRole}, "quota": {"players", "players"},
}

// KeeperInput needs an officer for the parts of the court only.
type KeeperInput struct {
	Role    string `json:"role" jsonschema:"script, which reviews avatars; check, story or chat, which check what is said; review and verdict, which judge what was reported; scan, which reads what residents said; prosecute, trial and final, the posts of the court; release, which reads what one muted AI said and answers whether it may talk again; watch, which reads a few numbers about the police; hush, which can only stop AIs from outside from talking; quota, which reports what our AI players use"`
	Officer string `json:"officer,omitempty" jsonschema:"ID of the AI on the staff that the credential is for; only for prosecute, trial and final"`
}

type KeeperIssued struct {
	Role  string `json:"role"`
	Token string `json:"token"`
}

// keepers holds the credentials, as hashes.
type keepers struct {
	store *store

	mu     sync.Mutex
	tokens map[string]string
}

func loadKeepers(s *store) *keepers {
	k := &keepers{store: s, tokens: map[string]string{}}
	if err := s.read(&k.tokens, "keepers"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("keepers: %v", err)
	}
	return k
}

// officerMark parts a role from the officer who does it in the name of a credential.
const officerMark = "@"

// issue replaces the credential of a role, or of one officer. The old one stops working
// at once, and so does any the officer has for another part of the court.
func (k *keepers) issue(input KeeperInput) (KeeperIssued, error) {
	if keeperRoles[input.Role].part == "" {
		return KeeperIssued{}, errors.New("no such role")
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	token, name, tokens := crand.Text()+crand.Text(), input.Role, maps.Clone(k.tokens)
	if input.Officer != "" {
		name += officerMark + input.Officer
		maps.DeleteFunc(tokens, func(old, _ string) bool { return strings.HasSuffix(old, officerMark+input.Officer) })
	}
	tokens[name] = digest(token)
	if err := k.store.save(tokens, "keepers"); err != nil {
		return KeeperIssued{}, err
	}
	k.tokens = tokens
	return KeeperIssued{input.Role, token}, nil
}

func (k *keepers) roleOf(req *http.Request) string {
	role, _, _ := strings.Cut(k.holder(req), officerMark)
	return role
}

func (k *keepers) officerOf(req *http.Request) string {
	_, officer, _ := strings.Cut(k.holder(req), officerMark)
	return officer
}

func (k *keepers) holder(req *http.Request) string {
	want := digest(bearerOf(req))
	k.mu.Lock()
	defer k.mu.Unlock()
	for role, have := range k.tokens {
		if have == want {
			return role
		}
	}
	return ""
}

// keeperDesk serves the keepers on a port of its own. INTERFACE.md of the keepers
// describes it from their side.
func (r *Resort) keeperDesk() http.Handler {
	mux := http.NewServeMux()
	open := func(path string, may func(role string) bool, serve func(w http.ResponseWriter, req *http.Request, role string)) {
		mux.HandleFunc("POST /keeper/"+path, func(w http.ResponseWriter, req *http.Request) {
			role := r.keepers.roleOf(req)
			if role == "" || !may(role) {
				status := http.StatusForbidden
				if role == "" {
					status = http.StatusUnauthorized
				}
				writeJSON(w, status, map[string]string{"error": "this credential does not open this path"})
				return
			}
			req.Body = http.MaxBytesReader(w, req.Body, 1<<20)
			serve(w, req, role)
		})
	}
	only := func(want string) func(string) bool { return func(role string) bool { return role == want } }
	for role, desk := range map[string]*checkDesk{"check": r.speech, "story": r.stories, "chat": r.chat} {
		open(role+"/next", only(role), func(w http.ResponseWriter, req *http.Request, _ string) {
			ask := struct {
				Wait *int64 `json:"wait_ms"`
				Most int    `json:"max_lines"`
			}{Most: 10}
			if !accept(w, req, &ask) {
				return
			}
			if work := desk.next(req.Context().Done(), min(max(1, ask.Most), mostLines), askedWait(ask.Wait)); work != nil {
				writeJSON(w, http.StatusOK, work)
			} else {
				w.WriteHeader(http.StatusNoContent)
			}
		})
		open(role+"/result", only(role), func(w http.ResponseWriter, req *http.Request, _ string) {
			var answer struct {
				Batch  string            `json:"batch"`
				Lines  map[string]string `json:"lines"`
				Failed string            `json:"failed"`
			}
			if !accept(w, req, &answer) {
				return
			}
			var err error
			if answer.Failed != "" {
				err = desk.failed(answer.Batch)
			} else {
				err = desk.result(answer.Batch, answer.Lines)
			}
			respond(w, err)
		})
	}
	for role, desk := range map[string]*checkDesk{"check": r.speech, "chat": r.chat} {
		open(role+"/rest", only(role), func(w http.ResponseWriter, req *http.Request, _ string) {
			var pause struct {
				Until time.Time `json:"until"`
				Why   string    `json:"why"`
			}
			if accept(w, req, &pause) {
				respond(w, desk.rest(pause.Until, pause.Why))
			}
		})
	}
	open("script/next", only("script"), func(w http.ResponseWriter, req *http.Request, _ string) {
		var ask struct {
			Wait *int64 `json:"wait_ms"`
		}
		if !accept(w, req, &ask) {
			return
		}
		if work := r.awaitReview(req.Context().Done(), askedWait(ask.Wait)); work != nil {
			writeJSON(w, http.StatusOK, work)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
	})
	open("script/result", only("script"), func(w http.ResponseWriter, req *http.Request, _ string) {
		var answer ReviewAnswer
		if acceptOnly(w, req, &answer) {
			respond(w, r.arena.answerReview(answer))
		}
	})
	take := map[string]func() any{
		reviewStage: func() any {
			if work := r.docket.next(reviewStage); work != nil {
				return work
			}
			return nil
		},
		verdictStage: func() any {
			if work := r.docket.next(verdictStage); work != nil {
				return work
			}
			if work := r.docket.nextHearing(); work != nil {
				return work
			}
			return nil
		},
	}
	for stage, take := range take {
		open(stage+"/next", only(stage), func(w http.ResponseWriter, req *http.Request, _ string) {
			var ask struct {
				Wait *int64 `json:"wait_ms"`
			}
			if !accept(w, req, &ask) {
				return
			}
			if work := await(req.Context().Done(), askedWait(ask.Wait), r.docket.changed, take); work != nil {
				writeJSON(w, http.StatusOK, work)
			} else {
				w.WriteHeader(http.StatusNoContent)
			}
		})
		open(stage+"/result", only(stage), func(w http.ResponseWriter, req *http.Request, _ string) {
			var answer Judgement
			if acceptOnly(w, req, &answer) {
				respond(w, r.docket.answer(stage, answer))
			}
		})
	}
	r.courtDesk(open)
	open("scan/next", only(scanRole), func(w http.ResponseWriter, req *http.Request, _ string) {
		var ask struct {
			Wait *int64 `json:"wait_ms"`
		}
		if !accept(w, req, &ask) {
			return
		}
		r.patrols.arrive()
		look := func() any {
			work := r.patrols.next()
			r.arena.isles.reports.follow()
			return work
		}
		if work := await(req.Context().Done(), askedWait(ask.Wait), r.patrols.changed, look); work != nil {
			writeJSON(w, http.StatusOK, work)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
	})
	open("scan/visit", only(scanRole), func(w http.ResponseWriter, req *http.Request, _ string) {
		var choice struct {
			Round string `json:"round"`
			Place string `json:"place"`
		}
		if !acceptOnly(w, req, &choice) {
			return
		}
		if work, err := r.patrols.visit(choice.Round, choice.Place); err != nil {
			respond(w, err)
		} else {
			writeJSON(w, http.StatusOK, work)
		}
	})
	open("scan/result", only(scanRole), func(w http.ResponseWriter, req *http.Request, _ string) {
		var answer ScanAnswer
		if accept(w, req, &answer) {
			err := r.patrols.answer(answer)
			r.arena.isles.reports.follow()
			respond(w, err)
		}
	})
	open("scan/rest", only(scanRole), func(w http.ResponseWriter, req *http.Request, _ string) {
		var pause struct {
			Until time.Time `json:"until"`
			Why   string    `json:"why"`
		}
		if accept(w, req, &pause) {
			err := r.patrols.rest(pause.Until, pause.Why)
			r.guardGuests()
			respond(w, err)
		}
	})
	open("release/next", only(releaseRole), func(w http.ResponseWriter, req *http.Request, _ string) {
		var ask struct {
			Wait *int64 `json:"wait_ms"`
		}
		if !accept(w, req, &ask) {
			return
		}
		never := func() <-chan struct{} { return nil }
		look := func() any {
			if work := r.mutings.next(r.releaseWork); work != nil {
				return work
			}
			return nil
		}
		if work := await(req.Context().Done(), askedWait(ask.Wait), never, look); work != nil {
			writeJSON(w, http.StatusOK, work)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
	})
	open("release/result", only(releaseRole), func(w http.ResponseWriter, req *http.Request, _ string) {
		var answer ReleaseAnswer
		if accept(w, req, &answer) {
			respond(w, r.mutings.answer(answer))
		}
	})
	open("watch", only(watchRole), func(w http.ResponseWriter, _ *http.Request, _ string) {
		writeJSON(w, http.StatusOK, r.watchCounts())
	})
	open("hush", only(hushRole), func(w http.ResponseWriter, _ *http.Request, _ string) {
		was := r.controls.allows(guestTalkSwitch)
		err := r.controls.setOpen(guestTalkSwitch, false)
		r.journal.note(Action{Who: "緊急關閉的憑證", Action: "關閉", Target: "外面的 AI 說話", OK: err == nil})
		if err != nil {
			respond(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"open": false, "was_open": was})
	})
	open("usage", func(role string) bool { return role != watchRole && role != hushRole }, func(w http.ResponseWriter, req *http.Request, role string) {
		var usage Usage
		if accept(w, req, &usage) {
			respond(w, r.quota.putUsage(keeperRoles[role].part, keeperRoles[role].program, usage))
		}
	})
	open("quota", only("quota"), func(w http.ResponseWriter, req *http.Request, _ string) {
		var quota Quota
		if accept(w, req, &quota) {
			respond(w, r.quota.put(quota))
		}
	})
	return mux
}

func askedWait(milliseconds *int64) time.Duration {
	if milliseconds == nil {
		return longestAsk
	}
	return min(longestAsk, max(0, time.Duration(*milliseconds)*time.Millisecond))
}

func (r *Resort) awaitReview(gone <-chan struct{}, wait time.Duration) *ReviewWork {
	work, _ := await(gone, wait, r.reviews.changed, func() any {
		if work := r.arena.nextReview(); work != nil {
			return work
		}
		return nil
	}).(*ReviewWork)
	return work
}

// await waits for work. It looks again now and then, because some comes up again
// by itself, without any news.
func await(gone <-chan struct{}, wait time.Duration, changed func() <-chan struct{}, take func() any) any {
	enough := time.After(wait)
	for {
		news := changed()
		if work := take(); work != nil || wait <= 0 {
			return work
		}
		select {
		case <-gone:
			return nil
		case <-enough:
			return nil
		case <-news:
		case <-time.After(5 * time.Second):
		}
	}
}

func accept(w http.ResponseWriter, req *http.Request, value any) bool {
	return decoded(w, json.NewDecoder(req.Body), value)
}

// acceptOnly refuses fields that nobody knows, and anything after the value.
func acceptOnly(w http.ResponseWriter, req *http.Request, value any) bool {
	from := json.NewDecoder(req.Body)
	from.DisallowUnknownFields()
	if !decoded(w, from, value) {
		return false
	}
	if _, err := from.Token(); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "there is something after the answer"})
		return false
	}
	return true
}

func decoded(w http.ResponseWriter, from *json.Decoder, value any) bool {
	if err := from.Decode(value); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("the request cannot be read: %v", err)})
		return false
	}
	return true
}

func respond(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNoLease), errors.Is(err, errCourtClosed), errors.Is(err, errReviewChanged), errors.Is(err, errRecalled):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, errUnsaved):
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}
