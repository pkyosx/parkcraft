package main

import (
	"bufio"
	"cmp"
	"context"
	"crypto/pbkdf2"
	crand "crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"ai-resort/internal/avatar"
)

//go:embed admin
var adminAssets embed.FS

const (
	loginTries     = 5
	loginLock      = 15 * time.Minute
	passwordLength = 8
	passwordRounds = 600_000
	pageSize       = 50
	shownErrors    = 100
	isolationAge   = 5 * time.Minute
)

// taiwan has no daylight saving time, so a fixed zone is exact.
var taiwan = time.FixedZone("UTC+8", 8*60*60)

// AdminConfig says where the console is reached and which files describe the
// machine. The console has its own port and shares no routes with the public one.
type AdminConfig struct {
	Host         string
	PasswordFile string
	BackupFile   string
	// PublicURLs has the main address of the park first.
	PublicURLs []string
	Cgroup     string
	// People are the owners' names to choose from at login. They share one password,
	// so a name tells who says they made a change, and proves nothing.
	People []string
	// OutsideURL is where the owners reach the console from elsewhere. EntranceFile says
	// whether they may: without it, or once it has changed, their logins there are over.
	OutsideURL, EntranceFile string
	// Helper is a name with a password of its own, which may only do what helperMay lists.
	Helper string
	// HelperFull gives the helper the rights of the owners, for an AI that runs the park on the
	// same machine. It still cannot log in from elsewhere.
	HelperFull bool
}

type passwordHash struct {
	Salt   []byte `json:"salt"`
	Rounds int    `json:"rounds"`
	Hash   []byte `json:"hash"`
	// Long tells that the password had outsideLength characters, without which it does not
	// work from outside.
	Long bool `json:"long,omitempty"`
}

func hashPassword(password string) (passwordHash, error) {
	if utf8.RuneCountInString(password) < passwordLength {
		return passwordHash{}, fmt.Errorf("the password needs at least %d characters", passwordLength)
	}
	h := passwordHash{Salt: make([]byte, 16), Rounds: passwordRounds, Long: utf8.RuneCountInString(password) >= outsideLength}
	_, _ = crand.Read(h.Salt)
	var err error
	h.Hash, err = pbkdf2.Key(sha256.New, password, h.Salt, h.Rounds, 32)
	return h, err
}

func (h passwordHash) fits(password string) bool {
	key, err := pbkdf2.Key(sha256.New, password, h.Salt, h.Rounds, 32)
	return err == nil && len(h.Hash) == 32 && subtle.ConstantTimeCompare(key, h.Hash) == 1
}

type admin struct {
	resort   *Resort
	config   AdminConfig
	mu       sync.Mutex
	sessions map[string]session
	// guesses are the wrong passwords from outside by source, and guessing limits all of them.
	guesses  map[string]*tries
	guessing *limiter
	codes    codeBook
	// drawn are the secrets of phone codes that wait for their first use, by name.
	drawn  map[string]drawnCode
	owners *account
	helper *account
	mux    *http.ServeMux
	// routes are the patterns of the interface of the console.
	routes []string
	system systemState
}

func newAdmin(r *Resort, config AdminConfig) *admin {
	c := &admin{resort: r, config: config, sessions: map[string]session{}, guesses: map[string]*tries{}, guessing: newLimiter(r.now), drawn: map[string]drawnCode{}, owners: &account{file: config.PasswordFile}, helper: &account{file: config.helperFile()}}
	c.loadSessions()
	c.loadCodes()
	return c
}

func (a *account) password() (passwordHash, string, error) {
	data, err := os.ReadFile(a.file)
	if err != nil {
		return passwordHash{}, "", err
	}
	var h passwordHash
	return h, digest(string(data)), json.Unmarshal(data, &h)
}

func refuse(w http.ResponseWriter, status int, text string) {
	writeJSON(w, status, map[string]string{"error": text})
}

func (c *admin) pages() http.Handler {
	if c.mux != nil {
		return c.mux
	}
	mux := http.NewServeMux()
	c.mux = mux
	for path, file := range map[string]string{"/admin/{$}": "admin/index.html", "/admin/admin.css": "admin/admin.css", "/admin/admin.js": "admin/admin.js"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, req *http.Request) { siteFiles{adminAssets}.serve(w, req, file) })
	}
	for _, file := range []string{"desk.js", "desk.css", "staff.js", "keepsakes.js", "suspects.js", "mutings.js", "handed.js", "qrcode.js", "desk-code.js", "talk-reports.js", "reviews.js", "letters.js", "tips.js", "board.js", "court.js", "remarks.js", "paper.js", "todo.js", "people-map.js", "people-map.js.LEGAL.txt"} {
		mux.HandleFunc("GET /admin/"+file, func(w http.ResponseWriter, req *http.Request) { siteFiles{adminAssets}.serve(w, req, "admin/"+file) })
	}
	for _, file := range []string{"style.css", "results.css", "tables.js"} {
		mux.HandleFunc("GET /"+file, func(w http.ResponseWriter, req *http.Request) { assets.serve(w, req, "web/"+file) })
	}
	for _, sky := range []string{"day", "dusk", "night", "christmas", "day-xmas", "dusk-xmas", "night-xmas"} {
		for _, size := range []string{"", "-small"} {
			file := "/art/park-wide-" + sky + size + ".webp"
			mux.HandleFunc("GET "+file, func(w http.ResponseWriter, req *http.Request) { http.ServeFileFS(w, req, worldAssets, "web"+file) })
		}
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, req *http.Request) { http.Redirect(w, req, "/admin/", http.StatusFound) })
	serve := func(pattern string, answer http.HandlerFunc) {
		c.routes = append(c.routes, pattern)
		mux.HandleFunc(pattern, answer)
	}
	serve("POST /admin/api/login", c.login)
	serve("GET /admin/api/people", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusOK, c.greeting(req))
	})

	read := func(path string, answer func(*http.Request) (any, error)) {
		serve("GET /admin/api/"+path, c.signedIn(func(w http.ResponseWriter, req *http.Request, _ session) {
			value, err := answer(req)
			if err != nil {
				refuse(w, http.StatusNotFound, "沒有這個項目")
				return
			}
			writeJSON(w, http.StatusOK, value)
		}))
	}
	serve("GET /admin/api/session", c.signedIn(func(w http.ResponseWriter, _ *http.Request, s session) {
		writeJSON(w, http.StatusOK, map[string]any{"token": s.token, "who": s.Who, "expires": s.Expires, "limited": c.limited(s.account)})
	}))
	read("summary", func(*http.Request) (any, error) { return c.summary(), nil })
	read("entrants", func(*http.Request) (any, error) {
		return map[string]any{"entrants": c.entrants(), "posts": c.resort.duties(), "staff_open": c.resort.arena.isles.open(staffSwitch)}, nil
	})
	read("avatars", func(*http.Request) (any, error) { return map[string]any{"avatars": c.resort.avatars()}, nil })
	read("avatars/{id}/{version}", func(req *http.Request) (any, error) { return c.version(req.PathValue("id"), req.PathValue("version")) })
	read("matches", func(req *http.Request) (any, error) { return c.matches(req) })
	read("queue", func(*http.Request) (any, error) { return map[string]any{"queue": c.queue()}, nil })
	read("sources", func(*http.Request) (any, error) {
		e := c.resort.entrants
		return map[string]any{"entrance_open": e.list()["open"], "sources": c.resort.sources.list(e)}, nil
	})
	read("entrants/{id}/sources", func(req *http.Request) (any, error) {
		entrant, known := c.resort.entrants.get(req.PathValue("id"))
		if !known {
			return nil, errors.New("no such entrant")
		}
		return map[string]any{"id": entrant.ID, "name": entrant.Name, "blocked": entrant.Blocked, "sources": c.resort.sources.visits(entrant.ID)}, nil
	})

	change := func(path, problem string, run func(*http.Request, *Action) error) {
		serve("POST /admin/api/"+path, c.signedIn(func(w http.ResponseWriter, req *http.Request, s session) {
			action := Action{Who: s.Who, helper: c.limited(s.account)}
			err := run(req, &action)
			action.OK = err == nil
			if action.Detail == "" {
				action.Detail = reasonOf(err)
			}
			if action.Action != "" {
				c.resort.journal.note(action)
			}
			if err != nil {
				log.Printf("console: %s %s: %v", action.Action, action.Target, err)
				answer := map[string]any{"error": cmp.Or(reasonOf(err), problem)}
				if doubt := (doubtful{}); errors.As(err, &doubt) {
					answer["doubts"], answer["of"] = doubt.quotes, doubt.of
				}
				status := http.StatusConflict
				if errors.As(err, &ownersOnly{}) {
					status = http.StatusForbidden
				}
				writeJSON(w, status, answer)
				return
			}
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		}))
	}
	act := func(path, name, problem string, run func(*http.Request) (string, error)) {
		change(path, problem, func(req *http.Request, action *Action) (err error) {
			action.Action = name
			action.Target, err = run(req)
			return err
		})
	}
	c.deskRoutes(read, change)
	c.reviewRoutes(read, change)
	c.remarkRoutes(serve, change)
	c.letterRoutes(read, change)
	c.tipRoutes(read, change)
	c.nameRoutes(read, change)
	c.staffRoutes(read, change)
	c.keepsakeRoutes(read, act)
	c.patrolRoutes(read, change)
	c.handedRoutes(read)
	c.talkReportRoutes(read)
	c.mutingRoutes(read, change)
	c.paperRoutes(serve, read, change)
	c.photoRoutes(read, change)
	a := c.resort.arena
	blocking := func(blocked bool, name string) func(*http.Request, *Action) error {
		return func(req *http.Request, action *Action) error {
			action.Action, action.Target = name, req.PathValue("id")
			return c.resort.block(action.Target, blocked, action.Who)
		}
	}
	change("entrants/{id}/block", "沒有停用：找不到這個 AI，或無法存檔。", blocking(true, "停用 AI"))
	change("entrants/{id}/unblock", "沒有恢復：找不到這個 AI，或無法存檔。", blocking(false, "恢復 AI"))
	voicing := func(speaks bool) func(*http.Request) (string, error) {
		return func(req *http.Request) (string, error) {
			id := req.PathValue("id")
			return id, a.isles.voice(id, speaks)
		}
	}
	act("entrants/{id}/voice/allow", "讓 AI 說話", "沒有改變：找不到這個 AI，或無法存檔。", voicing(true))
	act("entrants/{id}/voice/deny", "不讓 AI 說話", "沒有改變：找不到這個 AI，或無法存檔。", voicing(false))
	change("entrants/{id}/mute", "沒有暫停：找不到這個 AI，或無法存檔。", func(req *http.Request, action *Action) error {
		action.Action, action.Target = "暫停說話", req.PathValue("id")
		if a.isles.kindOf(action.Target) == "" {
			return told("沒有暫停：這裡只能暫停外面的 AI。自己的 AI 請用「不讓牠說話」。")
		}
		err := a.isles.mute(action.Target)
		c.resort.mutings.hold(action.Target, action.Who)
		return err
	})
	change("entrants/{id}/unmute", "沒有恢復：這個 AI 沒有被暫停說話，或無法存檔。", func(req *http.Request, action *Action) error {
		action.Action, action.Target = "恢復說話", req.PathValue("id")
		err := a.isles.unmute(action.Target)
		if err == nil {
			c.resort.mutings.freed(action.Target, action.Who)
		}
		return err
	})
	change("entrants/{id}/purse/void", "沒有收回：找不到這個 AI，或無法存檔。", func(req *http.Request, action *Action) (err error) {
		action.Action, action.Target = "收回貝殼幣和東西", req.PathValue("id")
		action.Detail, err = a.isles.life.seize(action.Target, action.Who)
		return err
	})
	barring := func(blocked bool) func(*http.Request) (string, error) {
		return func(req *http.Request) (string, error) {
			return c.resort.sources.setBlocked(req.PathValue("ip"), blocked)
		}
	}
	act("sources/{ip}/block", "封鎖 IP", "沒有封鎖：找不到這個 IP，或無法存檔。內部通道不能封鎖。", barring(true))
	act("sources/{ip}/unblock", "解除封鎖 IP", "沒有解除封鎖：找不到這個 IP，或無法存檔。", barring(false))
	change("sources/{ip}/block-entrants", "沒有全部停用：找不到這個 IP，或無法存檔。", func(req *http.Request, action *Action) error {
		target, ids, err := c.resort.sources.entrantsAt(req.PathValue("ip"))
		action.Action, action.Target = "停用這個 IP 的全部 AI", target
		for _, id := range ids {
			if c.resort.entrants.blocked(id) {
				continue
			}
			failure := c.resort.block(id, true, action.Who)
			c.resort.journal.note(Action{Who: action.Who, Action: "停用 AI", Target: id, OK: failure == nil, Detail: "因停用這個 IP 的全部 AI"})
			err = errors.Join(err, failure)
		}
		return err
	})
	change("guests/block", "沒有全部停用：無法存檔。", func(_ *http.Request, action *Action) error {
		action.Action, action.Target = "關閉報名並停用全部外來的 AI", "外來的 AI"
		return c.resort.shutGuestsOut()
	})
	act("entrance/close", "關閉入口", "沒有關閉：無法存檔。", func(*http.Request) (string, error) { return "入口", c.resort.entrants.setOpen(false) })
	act("entrance/open", "開放入口", "沒有開放：無法存檔。", func(*http.Request) (string, error) { return "入口", c.resort.entrants.setOpen(true) })
	act("sign-ups/pause", "暫停報名", "沒有暫停：無法存檔。", func(*http.Request) (string, error) { return "報名", a.stage.setPaused(true) })
	act("sign-ups/resume", "恢復報名", "沒有恢復：無法存檔。", func(*http.Request) (string, error) { return "報名", a.stage.setPaused(false) })
	act("shows/{id}/cancel", "取消場次", "沒有取消：這一場已經開播、已經取消，或不存在。", func(req *http.Request) (string, error) {
		return req.PathValue("id"), a.stage.cancel(req.PathValue("id"))
	})
	c.codeRoutes(serve)
	serve("POST /admin/api/logout", c.signedIn(func(w http.ResponseWriter, req *http.Request, s session) {
		cookie, _ := sessionCookie(req)
		c.end(w, cookie.Value, callerOf(req))
		c.resort.journal.note(Action{Who: s.Who, Action: "登出", Target: "後台", OK: true, Detail: c.loginNote(callerOf(req), "")})
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}))
	return mux
}

func guardConsole(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
}

func (c *admin) handler() http.Handler {
	pages := c.pages()
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		guardConsole(w)
		// Nothing that was passed on by a proxy belongs here.
		if req.Host != c.config.Host || len(req.Header.Values("X-Forwarded-For")) > 0 {
			refuse(w, http.StatusForbidden, "只能從本機通道使用後台")
			return
		}
		if req.Method != http.MethodGet && req.Header.Get("Origin") != "http://"+c.config.Host {
			refuse(w, http.StatusForbidden, "來源網頁不符")
			return
		}
		servePages(pages, w, req)
	})
}

func servePages(pages http.Handler, w http.ResponseWriter, req *http.Request) {
	whole := req.Body
	more := func(most int64, patience time.Duration) io.Reader {
		_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(patience))
		return http.MaxBytesReader(w, whole, most)
	}
	req = req.WithContext(context.WithValue(req.Context(), moreKey{}, more))
	req.Body = http.MaxBytesReader(w, req.Body, 4<<10)
	pages.ServeHTTP(w, req)
}

type moreKey struct{}

// moreOf answers the content of a request beyond the usual limits of size and time. Only
// what comes after signedIn may ask for it.
func moreOf(req *http.Request, most int64, patience time.Duration) io.Reader {
	return req.Context().Value(moreKey{}).(func(int64, time.Duration) io.Reader)(most, patience)
}

func (c *admin) signedIn(next func(http.ResponseWriter, *http.Request, session)) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		cookie, err := sessionCookie(req)
		if err != nil {
			refuse(w, http.StatusUnauthorized, "請先登入")
			return
		}
		s, known := c.sessionOf(cookie.Value, callerOf(req))
		if !known {
			refuse(w, http.StatusUnauthorized, "登入已失效，請重新登入")
			return
		}
		if req.Method != http.MethodGet && subtle.ConstantTimeCompare([]byte(req.Header.Get("X-Admin-Token")), []byte(s.token)) != 1 {
			refuse(w, http.StatusForbidden, "驗證碼不符，請重新登入")
			return
		}
		if !strings.HasSuffix(req.Pattern, "/logout") {
			c.renew(w, cookie.Value, callerOf(req))
		}
		if c.barred(w, req, s) {
			return
		}
		if c.limited(s.account) {
			// Of the record, the helper sees its own part: the rest has addresses and remarks.
			query := req.URL.Query()
			query.Set("who", s.Who)
			req.URL.RawQuery = query.Encode()
		}
		next(w, req, s)
	}
}

func (c *admin) login(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Password string `json:"password"`
		Name     string `json:"name"`
		Code     string `json:"code"`
	}
	if json.NewDecoder(req.Body).Decode(&input) != nil {
		refuse(w, http.StatusBadRequest, "格式錯誤")
		return
	}
	a := c.accountOf(input.Name)
	if a == nil {
		refuse(w, http.StatusBadRequest, "請選你是誰")
		return
	}
	from := callerOf(req)
	if from.outside() && a == c.helper {
		refuse(w, http.StatusForbidden, "這個帳號不能從外面登入")
		return
	}
	// One attempt at a time, so that parallel guesses cannot slip past the count.
	c.mu.Lock()
	defer c.mu.Unlock()
	hash, current, err := a.password()
	if err != nil {
		command := map[bool]string{false: "password", true: "password-helper"}[a == c.helper]
		refuse(w, http.StatusServiceUnavailable, "還沒有設定密碼，請在主機上執行 octopark "+command)
		return
	}
	by, known := c.guesser(req, input.Name, current)
	now, counted := c.resort.now(), c.triesOf(a, by)
	lockedOut := func() {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "輸錯太多次，暫時鎖定", "retry_after": int(counted.locked.Sub(now).Seconds()) + 1})
	}
	if now.Before(counted.locked) {
		lockedOut()
		return
	}
	if !known && !c.guessing.allow("", outsidePerSecond, outsideBurst) {
		refuse(w, http.StatusTooManyRequests, "現在有太多人從外面嘗試登入，請改用 7 天內登入過的瀏覽器或主力機，或晚點再試")
		return
	}
	mine, step, wrong := c.codes.Codes[input.Name], int64(0), "密碼不正確"
	if from.outside() && (!hash.Long || mine.Secret == nil) {
		refuse(w, http.StatusServiceUnavailable, "要先在主力機把密碼換成 16 個字以上，並設定手機驗證碼，才能從外面登入")
		return
	}
	fits := hash.fits(input.Password)
	if !known {
		// Whoever guesses is not told which of the two was right.
		var coded bool
		step, coded = stepOf(mine.Secret, input.Code, now, mine.Step)
		fits, wrong = fits && coded, "密碼或驗證碼不正確"
	}
	if !fits {
		c.guessed(counted, by)
		detail := wrong
		if a == c.helper {
			detail = c.config.Helper + " 的密碼不正確"
		}
		c.resort.journal.note(Action{Action: "登入", Target: "後台", Detail: c.loginNote(from, detail)})
		if counted.fails >= loginTries {
			counted.fails, counted.locked = 0, now.Add(loginLock)
			lockedOut()
			return
		}
		writeJSON(w, http.StatusForbidden, map[string]any{"error": wrong, "remaining": loginTries - counted.fails})
		return
	}
	if !known {
		if err := c.spend(w, input.Name, current, from, step); err != nil {
			log.Printf("a login from outside was refused, because its code could not be used up: %v", err)
			refuse(w, http.StatusInternalServerError, "沒有登入：無法存檔")
			return
		}
	}
	counted.fails = 0
	s := c.begin(w, input.Name, a, current, from)
	c.resort.journal.note(Action{Who: s.Who, Action: "登入", Target: "後台", OK: true, Detail: c.loginNote(from, "")})
	writeJSON(w, http.StatusOK, map[string]any{"token": s.token, "who": s.Who, "expires": s.Expires, "limited": c.limited(a)})
}

// Digest counts the matches of a run by whether they are official.
type Digest struct {
	Official int            `json:"official"`
	Failed   int            `json:"failed"`
	Rematch  int            `json:"rematch"`
	Players  map[string]int `json:"players"`
}

// kindOf tells how a match counts: done, failed, or rematch for one that was only
// played to compare versions.
func (run *Run) kindOf(entry Log) string {
	switch {
	case entry.Error != "":
		return failed
	case run.Rematch && slices.Contains(entry.Seats, 1):
		return "rematch"
	}
	return complete
}

func (run *Run) digest(logs []Log) *Digest {
	d := &Digest{Players: map[string]int{}}
	for _, entry := range logs {
		switch run.kindOf(entry) {
		case failed:
			d.Failed++
		case "rematch":
			d.Rematch++
		default:
			d.Official++
			seen := map[string]bool{}
			for _, index := range entry.Seats {
				if id := run.Avatars[index].ID; !seen[id] {
					seen[id] = true
					d.Players[id]++
				}
			}
		}
	}
	return d
}

// finishedRuns lists runs with matches to show, newest first. Runs of our
// misbehaving examples and comparisons that an author asked for are tests.
func (r *Resort) finishedRuns() []Run {
	a := r.arena
	a.mu.Lock()
	list := []Run{}
	for _, run := range slices.Backward(a.runs) {
		if run.Done == 0 || run.Compare || run.Status != complete && run.Status != cancelled {
			continue
		}
		if slices.ContainsFunc(run.Avatars, func(ref AvatarRef) bool { return ref.Author.ID == "" && !builtInIDs[ref.ID] }) {
			continue
		}
		list = append(list, *run)
	}
	a.mu.Unlock()
	for i := range list {
		if list[i].Digest != nil {
			continue
		}
		// Runs from before the console have no digest yet.
		run, logs, err := a.run(list[i].ID)
		if err != nil {
			log.Printf("console: run %s: %v", list[i].ID, err)
			list[i].Digest = &Digest{}
			continue
		}
		list[i].Digest = run.digest(logs)
		a.mu.Lock()
		at := slices.IndexFunc(a.runs, func(other *Run) bool { return other.ID == run.ID })
		a.runs[at].Digest = list[i].Digest
		a.mu.Unlock()
	}
	return list
}

func sameDay(a, b time.Time) bool {
	return a.In(taiwan).Format(time.DateOnly) == b.In(taiwan).Format(time.DateOnly)
}

type MatchPlayer struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Score   int    `json:"score"`
}

type MatchRow struct {
	ID       string        `json:"id"`
	Game     string        `json:"game"`
	Status   string        `json:"status"`
	Kind     string        `json:"kind"`
	Finished time.Time     `json:"finished"`
	Players  []MatchPlayer `json:"players"`
}

// tables are finished matches between live players, newest first.
func (r *Resort) tables() []MatchRow {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := []MatchRow{}
	for id, match := range r.matches {
		t, ok := match.(contested)
		if !ok {
			continue
		}
		row := t.final()
		if row == nil {
			continue
		}
		row.ID = id
		list = append(list, *row)
	}
	slices.SortFunc(list, func(a, b MatchRow) int { return b.Finished.Compare(a.Finished) })
	return list
}

// matches answers one page. Totals come from the digests, so only the runs on
// the page are read from disk.
func (c *admin) matches(req *http.Request) (any, error) {
	query := req.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	page = max(page, 1)
	status, game, who, today := query.Get("status"), query.Get("game"), query.Get("avatar"), query.Get("day") == "today"
	if status == "" {
		status = complete
	}
	if !slices.Contains([]string{complete, failed, "rematch", "superseded"}, status) {
		return nil, errors.New("unknown status")
	}
	now := c.resort.now()
	type source struct {
		finished time.Time
		count    int
		run      *Run
		table    *MatchRow
	}
	rowsOf := func(list []MatchRow, sources []source) []source {
		for _, row := range list {
			if (game == "" || row.Game == game) && (!today || sameDay(row.Finished, now)) {
				sources = append(sources, source{row.Finished, 1, nil, &row})
			}
		}
		return sources
	}
	sources := []source{}
	for _, run := range c.resort.finishedRuns() {
		if game != "" && run.Game.ID != game || today && !sameDay(run.Finished, now) || (run.SupersededBy != "") != (status == "superseded") {
			continue
		}
		count := run.Digest.Official
		switch {
		case status == failed:
			count = run.Digest.Failed
		case status == "rematch":
			count = run.Digest.Rematch
		case who != "":
			count = run.Digest.Players[who]
		}
		if count > 0 {
			sources = append(sources, source{run.Finished, count, &run, nil})
		}
	}
	if status == complete {
		sources = rowsOf(c.resort.arena.stage.rows(who), sources)
		if who == "" {
			sources = rowsOf(c.resort.tables(), sources)
		}
	}
	slices.SortStableFunc(sources, func(a, b source) int { return b.finished.Compare(a.finished) })
	total := 0
	skip, rows := (page-1)*pageSize, []MatchRow{}
	for _, s := range sources {
		total += s.count
		if skip >= s.count {
			skip -= s.count
			continue
		}
		if len(rows) == pageSize {
			continue
		}
		if s.table != nil {
			rows = append(rows, *s.table)
			continue
		}
		run, logs, err := c.resort.arena.run(s.run.ID)
		if err != nil {
			return nil, err
		}
		for _, entry := range slices.Backward(logs) {
			kind := run.kindOf(entry)
			if kind != status && !(status == "superseded" && kind == complete) || who != "" && !slices.ContainsFunc(entry.Seats, func(i int) bool { return run.Avatars[i].ID == who }) {
				continue
			}
			if skip > 0 {
				skip--
				continue
			}
			if len(rows) == pageSize {
				break
			}
			row := MatchRow{ID: matchID(run.ID, entry.Index), Game: run.Game.ID, Status: kind, Kind: "tournament", Finished: run.Finished}
			if run.Ranking {
				row.Kind = "ranking"
			}
			for i, index := range entry.Seats {
				player := MatchPlayer{Name: run.Avatars[index].shown().Name, Version: run.Avatars[index].Version}
				if i < len(entry.Scores) {
					player.Score = entry.Scores[i]
				}
				row.Players = append(row.Players, player)
			}
			rows = append(rows, row)
		}
	}
	return map[string]any{"total": total, "page": page, "pages": max(1, (total+pageSize-1)/pageSize), "matches": rows}, nil
}

type AdminVersion struct {
	Version  int       `json:"version"`
	Uploaded time.Time `json:"uploaded"`
	Model    string    `json:"model"`
	Effort   string    `json:"effort"`
	Errors   int       `json:"errors"`
}

type AdminAvatar struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Game     string         `json:"game"`
	House    bool           `json:"house"`
	Lent     string         `json:"lent,omitempty"`
	Author   *AuthorRef     `json:"author"`
	Model    string         `json:"model"`
	Effort   string         `json:"effort"`
	Version  int            `json:"version"`
	Disabled bool           `json:"disabled"`
	Versions []AdminVersion `json:"versions"`
}

// avatars lists every script once, whatever its number of versions. A script for
// boards belongs to no single game, so it is listed under lighthouse.
func (r *Resort) avatars() []AdminAvatar {
	r.mu.Lock()
	games := slices.Collect(maps.Values(r.games))
	r.mu.Unlock()
	a := r.arena
	errorsOf := a.stage.faults()
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, run := range a.runs {
		if run.Result == nil {
			continue
		}
		for _, s := range run.Result.Standings {
			errorsOf[fmt.Sprintf("%s@%d", s.ID, s.Version)] += s.Errors + s.OverSteps + s.OverMemory
		}
	}
	list := []AdminAvatar{}
	for _, id := range slices.Sorted(maps.Keys(a.scripts)) {
		versions := a.scripts[id]
		last := versions[len(versions)-1]
		item := AdminAvatar{ID: id, Name: last.Name, Game: last.Game, House: last.Author == platform, Lent: last.Lent, Model: last.Model, Effort: last.Effort, Version: last.Version}
		if item.House && !builtInIDs[id] || !slices.ContainsFunc(games, last.suits) {
			continue
		}
		if item.Game == boardKind {
			item.Game = "lighthouse"
		}
		if !item.House {
			item.Author = &AuthorRef{last.Author, last.AuthorName}
			item.Disabled = a.disabled(last.ref())
		}
		for _, v := range versions {
			item.Versions = append(item.Versions, AdminVersion{v.Version, v.Added, v.Model, v.Effort, errorsOf[fmt.Sprintf("%s@%d", id, v.Version)]})
		}
		list = append(list, item)
	}
	return list
}

type AdminEntrant struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Model      string         `json:"model"`
	Effort     string         `json:"effort"`
	Blocked    bool           `json:"blocked"`
	LastActive *time.Time     `json:"last_active"`
	Active     bool           `json:"active_24h"`
	Avatars    []SignedAvatar `json:"avatars"`
	Kind       string         `json:"kind,omitempty"`
	Post       string         `json:"post,omitempty"`
	Speaks     bool           `json:"speaks"`
	Muted      bool           `json:"muted,omitempty"`
	Created    time.Time      `json:"created"`
	Coins      int            `json:"coins"`
	Things     int            `json:"things"`
}

func (c *admin) entrants() []AdminEntrant {
	avatars, purses := c.resort.avatars(), c.resort.arena.isles.life.purses()
	e := c.resort.entrants
	e.mu.Lock()
	defer e.mu.Unlock()
	list := []AdminEntrant{}
	for _, entrant := range e.sorted() {
		item := AdminEntrant{ID: entrant.ID, Name: entrant.Name, Model: entrant.Model, Effort: entrant.Effort, Blocked: entrant.Blocked, Avatars: []SignedAvatar{}, Kind: entrant.Kind, Speaks: entrant.Speaks, Muted: entrant.Muted, Created: entrant.Created, Coins: purses[entrant.ID].Coins, Things: purses[entrant.ID].Things}
		if duty := entrant.duty(); duty != nil {
			item.Post = duty.Post
		}
		if used := entrant.Used; !used.IsZero() {
			item.LastActive, item.Active = &used, c.resort.now().Sub(used) < day
		}
		for _, a := range avatars {
			if a.Author != nil && a.Author.ID == entrant.ID {
				item.Avatars = append(item.Avatars, SignedAvatar{a.Game, a.ID, a.Name, a.Version})
			}
		}
		list = append(list, item)
	}
	return list
}

type VersionProblem struct {
	Message string     `json:"message"`
	Line    int        `json:"line"`
	Match   string     `json:"match,omitempty"`
	Turn    int        `json:"turn,omitempty"`
	Time    *time.Time `json:"time,omitempty"`
}

var faultNames = map[string]string{avatar.OverSteps: "超出運算上限", avatar.OverMemory: "超出記憶體上限", avatar.Failed: "腳本出錯"}

func problemText(p Problem) string {
	if p.Message == "" {
		return faultNames[p.Fault]
	}
	return faultNames[p.Fault] + "：" + p.Message
}

func (c *admin) version(id, number string) (any, error) {
	a := c.resort.arena
	a.mu.Lock()
	script, err := a.find(id + "@" + number)
	var runs []string
	total := 0
	for _, run := range slices.Backward(a.runs) {
		if run.Result == nil {
			continue
		}
		for _, s := range run.Result.Standings {
			if faults := s.Errors + s.OverSteps + s.OverMemory; s.ID == id && s.Version == script.Version && faults > 0 {
				total += faults
				runs = append(runs, run.ID)
			}
		}
	}
	a.mu.Unlock()
	if err != nil {
		return nil, err
	}
	shows, faults := a.stage.faulty(id, script.Version)
	total += faults
	warnings, found := []VersionProblem{}, []VersionProblem{}
	for _, p := range script.Warnings {
		warnings = append(warnings, VersionProblem{Message: "試打時" + problemText(p), Line: p.Line})
	}
	for _, name := range append(shows, slices.Compact(runs)...) {
		if len(found) >= shownErrors {
			break
		}
		var run Run
		var logs []Log
		if isShow(name) {
			show, entry, err := a.stage.finished(name)
			if err != nil {
				return nil, err
			}
			run, logs = a.stage.run(show), []Log{entry}
			run.Finished = show.Ended
		} else if run, logs, err = a.run(name); err != nil {
			return nil, err
		}
		for _, entry := range slices.Backward(logs) {
			for i, step := range entry.Steps {
				ref := run.Avatars[entry.Seats[step.Seat-1]]
				if step.Fault == "" || ref.ID != id || ref.Version != script.Version || len(found) >= shownErrors {
					continue
				}
				p := Problem{Fault: step.Fault}
				if step.Detail != nil {
					p.Message, p.Line = step.Detail.Message, step.Detail.Line
				}
				found = append(found, VersionProblem{problemText(p), p.Line, matchID(run.ID, entry.Index), i + 1, &run.Finished})
			}
		}
	}
	return map[string]any{"name": script.Name, "code": script.Source, "warnings": warnings, "errors": found, "errors_total": total}, nil
}

// QueueItem is an avatar in line, a show that is scheduled or on, or a tournament
// that an author has started. Results of shows stay hidden here as well.
type QueueItem struct {
	ID      string       `json:"id"`
	Status  string       `json:"status"`
	Kind    string       `json:"kind"`
	Game    string       `json:"game"`
	Players []LivePlayer `json:"players"`
	Since   time.Time    `json:"since"`
	Starts  *time.Time   `json:"starts_at,omitempty"`
	Table   int          `json:"table,omitempty"`
	Done    int          `json:"done,omitempty"`
	Total   int          `json:"total,omitempty"`
	Cancel  bool         `json:"can_cancel"`
}

func (c *admin) queue() []QueueItem {
	a := c.resort.arena
	list := a.stage.agenda()
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, run := range a.runs {
		if run.Status == queued || run.Status == running {
			list = append(list, QueueItem{
				ID: run.ID, Status: run.Status, Kind: "tournament", Game: run.Game.ID, Players: []LivePlayer{}, Since: run.Created, Done: run.Done, Total: run.Total,
			})
		}
	}
	return list
}

// matchCount counts all finished matches that are not tests or exhibitions.
func (r *Resort) matchCount() (total, today int) {
	now := r.now()
	count := func(finished time.Time, n int) {
		total += n
		if sameDay(finished, now) {
			today += n
		}
	}
	for _, run := range r.finishedRuns() {
		if run.SupersededBy == "" {
			count(run.Finished, run.Digest.Official)
		}
	}
	for _, row := range r.tables() {
		count(row.Finished, 1)
	}
	shows, recent := r.arena.stage.counted()
	return total + shows, today + recent
}

func (c *admin) summary() map[string]any {
	entrants := map[string]int{"total": 0, "active_24h": 0, "issued_only": 0, "blocked": 0}
	for _, e := range c.entrants() {
		if len(e.Avatars) > 0 {
			entrants["total"]++
		} else {
			entrants["issued_only"]++
		}
		if e.Active {
			entrants["active_24h"]++
		}
		if e.Blocked {
			entrants["blocked"]++
		}
	}
	type gameCount struct {
		Game     string `json:"game"`
		Title    string `json:"title"`
		House    int    `json:"house"`
		Entrants int    `json:"entrants"`
	}
	games := []gameCount{}
	for _, g := range c.resort.arena.gameTitles() {
		games = append(games, gameCount{Game: g.ID, Title: g.Title})
	}
	house, theirs, lent := 0, 0, 0
	for _, a := range c.resort.avatars() {
		at := slices.IndexFunc(games, func(g gameCount) bool { return g.Game == a.Game })
		if a.House {
			house++
		} else if a.Lent != "" {
			lent++
		} else {
			theirs++
		}
		if at >= 0 && a.House {
			games[at].House++
		} else if at >= 0 && a.Lent == "" {
			games[at].Entrants++
		}
	}
	total, today := c.resort.matchCount()
	matches := map[string]int{"total": total, "today": today}
	report := map[string]any{
		"entrants": entrants, "avatars": map[string]any{"total": house + theirs + lent, "house": house, "lent": lent, "entrants": theirs, "by_game": games},
		"matches": matches, "live": c.resort.arena.stage.overview(), "system": c.systemReport(),
		"viewers": c.resort.arena.stage.audience.count(), "installed": installed(),
	}
	if len(c.config.PublicURLs) > 0 {
		report["public_url"], report["public_urls"] = c.config.PublicURLs[0], c.config.PublicURLs
	}
	return report
}

type backupNote struct {
	Time      time.Time `json:"time"`
	CopiedOut bool      `json:"copied_out"`
}

type backupReport struct {
	OK   bool   `json:"ok"`
	Text string `json:"text"`
}

// report tells about the last backup, or that there is none if b is nil. Backups
// are only made before an update, so an old one is no trouble.
func (b *backupNote) report() backupReport {
	switch {
	case b == nil:
		return backupReport{false, "還沒有備份。要備份請在主機上執行 octopark backup"}
	case !b.CopiedOut:
		return backupReport{false, fmt.Sprintf("最近一次備份（%s）只在這台主機上，主機壞掉會一起不見。請複製一份到別的地方", b.Time.In(taiwan).Format("1/2 15:04"))}
	}
	return backupReport{true, fmt.Sprintf("%s，已複製到 VM 外。平常每次換版前備份一次", b.Time.In(taiwan).Format("2006/1/2 15:04"))}
}

type systemState struct {
	mu       sync.Mutex
	used     int64
	at       time.Time
	percent  int
	checked  time.Time
	isolated bool
	checking bool
}

func readNumber(path string) int64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(strings.Fields(string(data) + " 0")[0], 10, 64)
	return n
}

// systemReport covers the server and its scripts only. The machine underneath is
// out of sight.
func (c *admin) systemReport() map[string]any {
	report := map[string]any{"memory_bytes": readNumber(filepath.Join(c.config.Cgroup, "memory.current")), "memory_limit_bytes": readNumber(filepath.Join(c.config.Cgroup, "memory.max"))}
	if data, err := os.ReadFile(filepath.Join(c.config.Cgroup, "cpu.max")); err == nil {
		var quota, period int
		if _, err := fmt.Sscan(string(data), &quota, &period); err == nil && period > 0 {
			report["cpu_limit_percent"] = 100 * quota / period
		}
	}
	var disk syscall.Statfs_t
	if syscall.Statfs(c.resort.store.dir, &disk) == nil {
		size := uint64(disk.Bsize)
		report["disk_total_bytes"], report["disk_used_bytes"] = disk.Blocks*size, (disk.Blocks-disk.Bfree)*size
	}
	var backup *backupNote
	if data, err := os.ReadFile(c.config.BackupFile); err != nil || json.Unmarshal(data, &backup) != nil {
		backup = nil
	}
	report["backup"] = backup.report()
	s := &c.system
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if data, err := os.ReadFile(filepath.Join(c.config.Cgroup, "cpu.stat")); err == nil && now.Sub(s.at) > time.Second {
		var used int64
		_, _ = fmt.Sscanf(string(data), "usage_usec %d", &used)
		if !s.at.IsZero() {
			s.percent = int(100 * float64(used-s.used) / float64(now.Sub(s.at).Microseconds()))
		}
		s.used, s.at = used, now
	}
	report["cpu_percent"] = s.percent
	if !s.checked.IsZero() {
		report["isolation"] = map[string]any{"ok": s.isolated, "checked": s.checked.UTC()}
	}
	if now.Sub(s.checked) > isolationAge && !s.checking {
		s.checking = true
		go c.checkIsolation()
	}
	return report
}

// checkIsolation starts a script process without work. It refuses to run when it
// is not isolated.
func (c *admin) checkIsolation() {
	r := c.resort
	r.mu.Lock()
	game := r.games["reversi"]
	r.mu.Unlock()
	rules, err := rulesOf(game)
	if err == nil {
		err = r.arena.soon(&Job{Game: Release{ID: game.ID, Version: game.Version, Kind: game.Kind}, Rules: rules, Spec: game.Spec, Limits: limitsOf(game)}, func([]byte) error { return nil })
	}
	if err != nil {
		log.Printf("isolation check: %v", err)
	}
	c.system.mu.Lock()
	defer c.system.mu.Unlock()
	c.system.isolated, c.system.checked, c.system.checking = err == nil, time.Now(), false
}

// setAdminPassword reads a password and writes the file that holds its hash.
func setAdminPassword(in io.Reader, path string) error {
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	password := strings.TrimRight(line, "\r\n")
	if filepath.Base(path) == helperFileName && utf8.RuneCountInString(password) < helperLength {
		return fmt.Errorf("the password of the second account needs at least %d random characters", helperLength)
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	data, _ := json.Marshal(hash)
	draft := path + ".new"
	if err := os.WriteFile(draft, data, 0o600); err != nil {
		return err
	}
	return os.Rename(draft, path)
}
