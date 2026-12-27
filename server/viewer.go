package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"math"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	viewerCookie = "octopark_viewer"
	// guardedCookie is for our own domain, which other apps share: browsers let nobody
	// but the very host that uses it set a cookie with this prefix.
	guardedCookie = "__Host-octopark_viewer"
	// viewerLife is told to people on the page about privacy.
	viewerLife = 30 * day
	// waitingLife is the longest that browsers keep a cookie. It is for whoever waits
	// for a reply or for the end of a case.
	waitingLife = 400 * day
	mostViewers = 5000
	// newViewers is how many viewers may take part for the first time from one
	// source in an hour.
	newViewers  = 60
	saveViewers = 5 * time.Second
	keptVisits  = 10
)

var (
	errTooMany    = errors.New("too many new viewers from this address; try again later")
	errViewerHeld = errors.New("you are in jail: you can watch, but not take part")
	errKept       = errors.New("you are in jail: your data stays until the case is closed")
	errStays      = errors.New("your data could not be deleted; try again later")
)

// Viewer is somebody who watches in a browser and has taken part. The key is the
// hash of a random number in a cookie; nothing here tells who it is.
type Viewer struct {
	First time.Time `json:"first"`
	Last  time.Time `json:"last"`
	// Visits name sources by their marks, the latest last. Addresses stay with the
	// sources.
	Visits []Visit `json:"visits"`
	// Name is what the viewer wants to be called. Nobody else sees it until they use it in
	// the chat.
	Name string `json:"name,omitempty"`
	// Removed is true from when the console took the name away until there is another.
	Removed bool `json:"removed,omitempty"`
	// key is the same for names that look alike.
	key string
}

// viewers is shared by everything that people can do on the pages, so that
// nobody gets a new start by going from one feature to the next.
type viewers struct {
	store   *store
	now     func() time.Time
	sources *sources
	// held tells whether a viewer is in jail.
	held func(viewer string) bool
	// why answers what keeps somebody in jail.
	why func(viewer string) (Case, bool)

	// waits tells whether a viewer has a letter or an open case.
	waits func(viewer string) bool

	// taken tells whether a name belongs to an AI or an avatar, and naming is the switch
	// for names at the console.
	taken  func(name string) bool
	naming func() bool

	// forgotten deletes what other features keep about a viewer.
	forgotten func(viewer string) error

	// writing is taken before mu, so that an older list never replaces a newer one
	// on file: it would bring back somebody who was forgotten.
	writing sync.Mutex
	mu      sync.Mutex
	known   map[string]*Viewer
	arrived map[string][]time.Time
	// leaving counts by source how often somebody had their data deleted: it holds
	// up the chat for a moment.
	leaving tanks
	// removed has the hashes of names that the console took away, and until when nobody
	// can have them.
	removed map[string]time.Time
	// renames and renamers count new names by viewer and by source.
	renames, renamers tanks
	dirty             bool
	saved             time.Time
	cleaned           time.Time
}

func loadViewers(s *store, sources *sources, now func() time.Time) *viewers {
	v := &viewers{store: s, now: now, sources: sources, held: func(string) bool { return false }, why: func(string) (Case, bool) { return Case{}, false }, waits: func(string) bool { return false }, taken: func(string) bool { return false }, naming: func() bool { return true }, forgotten: func(string) error { return nil }, known: map[string]*Viewer{}, arrived: map[string][]time.Time{}, leaving: tanks{}, renames: tanks{}, renamers: tanks{}, removed: map[string]time.Time{}}
	if err := s.read(&v.known, "live", "viewers"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("viewers start anew: %v", err)
		v.known = map[string]*Viewer{}
	}
	for _, viewer := range v.known {
		viewer.key = keyOfName(viewer.Name)
	}
	if err := s.read(&v.removed, "live", "removed-names"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("removed names can be taken again: %v", err)
		v.removed = map[string]time.Time{}
	}
	return v
}

func hashOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// cookieFor answers the name and the path of the cookie at the address of a request.
// The Tailscale address keeps the first name, because its viewers have it already.
// Without https browsers refuse the prefix, so the internal ports keep it as well.
func cookieFor(req *http.Request) (name, path string) {
	if req.Context().Value(publicPort{}) == nil || strings.HasSuffix(strings.ToLower(strings.TrimSuffix(req.Host, ":443")), ".ts.net") {
		return viewerCookie, "/api/"
	}
	return guardedCookie, "/"
}

func cookieOf(req *http.Request) (*http.Cookie, error) {
	name, _ := cookieFor(req)
	return req.Cookie(name)
}

// viewerOf answers who is asking, or nothing for somebody new.
func viewerOf(req *http.Request) string {
	cookie, err := cookieOf(req)
	if err != nil || len(cookie.Value) != 32 {
		return ""
	}
	return hashOf(cookie.Value)
}

// enter lets a viewer take part, and gives a new one a cookie.
func (v *viewers) enter(w http.ResponseWriter, req *http.Request) (string, error) {
	return v.join(w, req, func(viewerHeld) bool { return true })
}

// play is for what nobody else reads: a pause for words that hurt does not count.
func (v *viewers) play(w http.ResponseWriter, req *http.Request) (string, error) {
	return v.join(w, req, func(h viewerHeld) bool { return h.until.IsZero() })
}

// appeal lets everybody in, from jail and from a blocked address as well. It is only
// for letters to those who run the park: nothing else is left to object with.
func (v *viewers) appeal(w http.ResponseWriter, req *http.Request) (string, error) {
	return v.join(w, req, nil)
}

// renew keeps a browser known for another while.
func (v *viewers) renew(w http.ResponseWriter, req *http.Request, viewer string) {
	cookie, err := cookieOf(req)
	if err != nil {
		return
	}
	v.mu.Lock()
	if known := v.known[viewer]; known != nil {
		known.Last, v.dirty = v.now().UTC(), true
	}
	v.mu.Unlock()
	setViewerCookie(w, req, cookie.Value, v.life(viewer))
}

// life is how many seconds the browser of a viewer keeps the cookie.
func (v *viewers) life(viewer string) int {
	if v.waits(viewer) {
		return int(waitingLife.Seconds())
	}
	return int(viewerLife.Seconds())
}

// join takes in whoever bars does not stop. Without bars a blocked address does not
// matter either.
func (v *viewers) join(w http.ResponseWriter, req *http.Request, bars func(viewerHeld) bool) (string, error) {
	origin, address, err := originOf(req)
	if err != nil {
		return "", err
	}
	if bars != nil && v.sources.barred(origin) {
		return "", errBarred
	}
	viewer, secret := viewerOf(req), ""
	if viewer == "" {
		secret = newSecret()
		viewer = hashOf(secret)
	} else if cookie, err := cookieOf(req); err == nil {
		secret = cookie.Value
	}
	if bars != nil && v.held(viewer) {
		if h := v.jailed(viewer); bars(h) {
			setViewerCookie(w, req, secret, v.life(viewer))
			return "", h
		}
	}
	if err := v.admit(viewer, origin, address); err != nil {
		return "", err
	}
	// Every time anew, so that both sides forget a viewer at the same time.
	setViewerCookie(w, req, secret, v.life(viewer))
	return viewer, nil
}

func setViewerCookie(w http.ResponseWriter, req *http.Request, secret string, seconds int) {
	name, path := cookieFor(req)
	http.SetCookie(w, &http.Cookie{Name: name, Value: secret, Path: path, MaxAge: seconds, HttpOnly: true, Secure: req.Context().Value(publicPort{}) != nil, SameSite: http.SameSiteStrictMode})
}

// forget deletes a viewer on request. The address stays with the sources, and so
// do its block and the number of new viewers it may still bring: deleting must
// not be a way around them.
func (v *viewers) forget(viewer string) error {
	if v.held(viewer) {
		return errKept
	}
	if err := v.forgotten(viewer); err != nil {
		log.Printf("a viewer was not forgotten: %v", err)
		return errStays
	}
	v.mu.Lock()
	known := v.known[viewer]
	if known == nil {
		v.mu.Unlock()
		return nil
	}
	delete(v.known, viewer)
	v.dirty = true
	v.mu.Unlock()
	if v.flush(v.now(), true) == nil {
		return nil
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.known[viewer] == nil {
		v.known[viewer] = known
	}
	return errStays
}

var leavingPace = Pace{Rate: 10. / 3600, Burst: 5}

func (v *viewers) mayLeave(viewer string, req *http.Request) error {
	if viewer == "" {
		return nil
	}
	origin, _, err := originOf(req)
	if err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	v.leaving.clear(leavingPace, now)
	if wait := v.leaving.wait(origin, 1, leavingPace, now); wait > 0 {
		return slowDown{wait}
	}
	v.leaving.take(origin, 1, leavingPace, now)
	return nil
}

func (v *viewers) routes(mux *http.ServeMux) {
	v.nameRoutes(mux)
	mux.Handle("POST /api/viewer/forget", fromViewer(16, func(w http.ResponseWriter, req *http.Request, _ []byte) {
		viewer := viewerOf(req)
		err := v.mayLeave(viewer, req)
		if err == nil {
			err = v.forget(viewer)
		}
		if err != nil {
			refuseViewer(w, err)
			return
		}
		setViewerCookie(w, req, "", -1)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]string{"text": "已刪除這個瀏覽器的識別碼、互動紀錄、猜贏家的分數、你取的名字，以及聊天的留言和檢舉，還有你寫給管理員的話和回覆。被檢舉、還沒處理完的留言已經隱藏，處理完就刪，最多留 7 天。已經成立的案件會留到結案後 90 天。IP 另外存放，最多再留 31 天；被封鎖的會留到解除封鎖。"})
	}))
}

func newSecret() string {
	secret := make([]byte, 16)
	_, _ = rand.Read(secret)
	return hex.EncodeToString(secret)
}

// admit also covers cookies that somebody made up: they are as new as none.
func (v *viewers) admit(viewer, origin, address string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	if v.known[viewer] == nil {
		recent := slices.DeleteFunc(v.arrived[origin], func(at time.Time) bool { return now.Sub(at) >= time.Hour })
		if len(recent) >= newViewers {
			v.arrived[origin] = recent
			return errTooMany
		}
		v.arrived[origin] = append(recent, now)
		v.makeRoom(now)
		v.known[viewer] = &Viewer{First: now.UTC()}
	}
	known, mark := v.known[viewer], v.sources.meet(origin, address)
	visit := Visit{Source: mark, First: now.UTC()}
	if at := slices.IndexFunc(known.Visits, func(old Visit) bool { return old.Source == mark }); at >= 0 {
		visit = known.Visits[at]
		known.Visits = slices.Delete(known.Visits, at, at+1)
	}
	visit.Last = now.UTC()
	known.Visits = append(known.Visits, visit)
	known.Visits = slices.Clone(known.Visits[max(0, len(known.Visits)-keptVisits):])
	known.Last, v.dirty = now.UTC(), true
	return nil
}

func (v *viewers) sourceOf(viewer string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if known := v.known[viewer]; known != nil && len(known.Visits) > 0 {
		return known.Visits[len(known.Visits)-1].Source
	}
	return ""
}

func (v *viewers) makeRoom(now time.Time) {
	for origin, times := range v.arrived {
		if now.Sub(times[len(times)-1]) >= time.Hour {
			delete(v.arrived, origin)
		}
	}
	oldest := ""
	for id, viewer := range v.known {
		if now.Sub(viewer.Last) >= viewerLife {
			delete(v.known, id)
		} else if oldest == "" || viewer.Last.Before(v.known[oldest].Last) {
			oldest = id
		}
	}
	if len(v.known) >= mostViewers {
		delete(v.known, oldest)
	}
}

func (v *viewers) flush(now time.Time, force bool) error {
	v.writing.Lock()
	defer v.writing.Unlock()
	v.mu.Lock()
	if now.Sub(v.cleaned) >= day {
		v.cleaned = now
		before := len(v.known)
		maps.DeleteFunc(v.known, func(_ string, viewer *Viewer) bool { return now.Sub(viewer.Last) >= viewerLife })
		v.dirty = v.dirty || len(v.known) != before
		v.clearRemoved(now)
	}
	if !v.dirty || !force && now.Sub(v.saved) < saveViewers {
		v.mu.Unlock()
		return nil
	}
	v.saved, v.dirty = now, false
	known := map[string]Viewer{}
	for id, viewer := range v.known {
		known[id] = Viewer{First: viewer.First, Last: viewer.Last, Visits: slices.Clone(viewer.Visits), Name: viewer.Name, Removed: viewer.Removed}
	}
	v.mu.Unlock()
	err := v.sources.secure()
	if err == nil {
		err = v.store.save(known, "live", "viewers")
	}
	if err != nil {
		log.Printf("viewers were not saved: %v", err)
		v.mu.Lock()
		v.dirty = true
		v.mu.Unlock()
	}
	return err
}

// Pace allows so many of something in a second, and Burst of them at once.
type Pace struct {
	Rate  float64
	Burst int
}

type tank struct {
	used float64
	at   time.Time
}

// after is how much is still used up at a later time.
func (t tank) after(now time.Time, pace Pace) float64 {
	return max(0, t.used-max(0, now.Sub(t.at).Seconds())*pace.Rate)
}

// tanks count for everybody apart. The lock of the owner guards them.
type tanks map[string]tank

// wait tells how long somebody has to wait before n more are allowed.
func (t tanks) wait(who string, n int, pace Pace, now time.Time) time.Duration {
	over := t[who].after(now, pace) + float64(n) - float64(pace.Burst)
	if over <= 1e-6 {
		return 0
	}
	return time.Duration(over / pace.Rate * float64(time.Second))
}

func (t tanks) take(who string, n int, pace Pace, now time.Time) {
	t[who] = tank{t[who].after(now, pace) + float64(n), now}
}

func (t tanks) clear(pace Pace, now time.Time) {
	for who, kept := range t {
		if kept.after(now, pace) == 0 {
			delete(t, who)
		}
	}
}

// slowDown is told to somebody who has to wait.
type slowDown struct{ wait time.Duration }

func (s slowDown) Error() string { return "too fast; wait a moment" }

func (s slowDown) seconds() int { return max(1, int(math.Ceil(s.wait.Seconds()))) }

var (
	errOff        = errors.New("this is closed right now")
	errNotOnShow  = errors.New("nothing by that name is on")
	errMatchOver  = errors.New("this match is over")
	errNoSuchChat = errors.New("matches have no chat of their own")
)

// problems has the words for people beside the code of a reason. The pages show
// them as they are.
var problems = []struct {
	err    error
	status int
	code   string
	text   string
}{
	{errOff, http.StatusForbidden, "closed", "目前關閉，比賽照常播放。"},
	{errViewerHeld, http.StatusForbidden, "jailed", "這個瀏覽器暫時不能加油、送句子和猜贏家，比賽照樣可以看。樂園管理者看過後會決定何時恢復。"},
	{errKept, http.StatusForbidden, "jailed", "你的案件還沒結束，結束後才能刪除。"},
	{errStays, http.StatusServiceUnavailable, "away", "現在沒辦法刪除，請稍後再試。"},
	{errBarred, http.StatusForbidden, "barred", "這個網路目前不能參加，但可以繼續觀看。"},
	{errUnknownOrigin, http.StatusForbidden, "barred", "這個網路目前不能參加，但可以繼續觀看。"},
	{errTooMany, http.StatusTooManyRequests, "crowded", "現在新加入的人太多，請稍後再試。"},
	{errGuessClosed, http.StatusConflict, "closed", "比賽已經開始，不能再猜了。"},
	{errNoOpinions, http.StatusConflict, "closed", "這件案子現在不能猜。"},
	{errMatchOver, http.StatusConflict, "over", "這場比賽已經結束。"},
	{errNotOnShow, http.StatusNotFound, "gone", "這場比賽已經不在播放頁上。"},
	{errNoSuchChat, http.StatusNotFound, "gone", "比賽頁沒有聊天室，全園的人都在同一間聊天室。"},
	{errNotJoined, http.StatusForbidden, "join", "先取名加入，才看得到聊天室。"},
	{errPeopleOnly, http.StatusForbidden, "people_only", "聊天室只給人類用，帶著 AI 憑證的請求不能進來。"},
	{errNearFull, http.StatusTooManyRequests, "today", "你這個網路今天送出的太多了，台灣時間早上 8 點以後再來。"},
	{errDayFull, http.StatusTooManyRequests, "today", "全園今天的量滿了，台灣時間早上 8 點以後再來。"},
	{errNotKept, http.StatusServiceUnavailable, "unsaved", "沒有送出，請再試一次。"},
	{errNameRefused, http.StatusConflict, "name_refused", "這個名字不能用，請換一個。"},
	{errNamesFull, http.StatusServiceUnavailable, "name_full", "現在取名字的人太多，請過幾天再試。"},
	{errNameUnfit, http.StatusBadRequest, "name_unfit", fmt.Sprintf("名字要 1 到 %d 個字，請修改後再試。", nickLimit)},
	{errNoRemark, http.StatusNotFound, "gone", "找不到這則留言。"},
	{errNotJSON, http.StatusUnsupportedMediaType, "bad", "沒有送出，請重新整理後再試。"},
}

// textOf answers the words for people that belong to a reason.
func textOf(err error) string {
	for _, p := range problems {
		if errors.Is(err, p.err) {
			return p.text
		}
	}
	return "這則訊息不能送出，請修改後再試。"
}

// viewerHeld is told to somebody in jail. With until it ends by itself.
type viewerHeld struct {
	until time.Time
	harm  bool
}

func (viewerHeld) Error() string { return errViewerHeld.Error() }

func (viewerHeld) Is(target error) bool { return target == errViewerHeld }

func (h viewerHeld) words() string {
	const why = "你的留言或暱稱傷到別人（辱罵、騷擾、色情，或公開別人的個人資料）"
	switch {
	case !h.until.IsZero():
		return fmt.Sprintf("%s，所以暫時不能加油、送句子、聊天和檢舉，%s（台灣時間）自動恢復。比賽照樣可以看，也可以猜贏家。", why, h.until.In(taiwan).Format("1/2 15:04"))
	case h.harm:
		return why + "，而且不是第一次，所以暫時只能看比賽。樂園管理者看過後會決定何時恢復。"
	}
	return textOf(errViewerHeld)
}

func (v *viewers) jailed(viewer string) viewerHeld {
	k, _ := v.why(viewer)
	return viewerHeld{k.Until, k.Rule == harmRule}
}

// reportsPaused is told to somebody whose reports did not match what was said.
type reportsPaused struct{ until time.Time }

func (reportsPaused) Error() string { return "your reports are paused" }

// refuseViewer answers why something was not done.
func refuseViewer(w http.ResponseWriter, err error) {
	status, code, text := http.StatusBadRequest, "bad", textOf(err)
	for _, p := range problems {
		if errors.Is(err, p.err) {
			status, code = p.status, p.code
		}
	}
	var slow slowDown
	if errors.As(err, &slow) {
		status, code, text = http.StatusTooManyRequests, "slow", fmt.Sprintf("太快了，請等 %d 秒再試。", slow.seconds())
		w.Header().Set("Retry-After", strconv.Itoa(slow.seconds()))
	}
	var held viewerHeld
	if errors.As(err, &held) {
		text = held.words()
	}
	var paused reportsPaused
	if errors.As(err, &paused) {
		status, code = http.StatusForbidden, "no_reports"
		text = fmt.Sprintf("你最近幾次檢舉的內容和當時的紀錄對不上，所以檢舉功能暫停到 %s（台灣時間）。其他活動不受影響。", paused.until.In(taiwan).Format("1/2 15:04"))
	}
	writeJSON(w, status, map[string]string{"error": err.Error(), "code": code, "text": text})
}

var errNotJSON = errors.New("send application/json")

// fromViewer is a request that changes something. It must come from our own pages:
// other sites can send neither this type nor another origin.
func fromViewer(most int64, handle func(w http.ResponseWriter, req *http.Request, body []byte)) http.Handler {
	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if kind, _, err := mime.ParseMediaType(req.Header.Get("Content-Type")); err != nil || kind != "application/json" {
			refuseViewer(w, errNotJSON)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, most))
		if err != nil || !json.Valid(body) {
			refuseViewer(w, errors.New("send one JSON object"))
			return
		}
		handle(w, req, body)
	}))
}
