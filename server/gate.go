package main

import (
	"bytes"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	// How many calls are answered at once. A rest holds its place for up to 25 seconds.
	callsOfGuest  = 2
	callsOfSource = 40
	publicCalls   = 128
	// Those who wait for news are counted apart, so that they take no place from calls.
	waitsOfSource = 64
	publicWaits   = 128
	// Whoever has not been let in yet takes no place from those in the park.
	doorWaitsOfSource = 20
	doorWaits         = 60
	publicRequest     = 64 << 10
)

// publicPatience is how long a caller may take to send one request.
var publicPatience = 10 * time.Second

var (
	errNotOutside = errors.New("this credential does not work from the public address")
	errGateFull   = errors.New("park_busy: 樂園現在有點忙，20 秒後再試一次。")
)

// seats counts who is being answered, by credential and by source.
type seats struct {
	ofSource, most int

	mu    sync.Mutex
	taken map[string]int
}

// take gets a place for a call, or none if one of the limits is reached.
func (p *seats) take(guest, source string) (leave func(), ok bool) {
	limits := map[string]int{"all": p.most, "source " + source: p.ofSource}
	if guest != "" {
		limits["guest "+guest] = callsOfGuest
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for key, most := range limits {
		if p.taken[key] >= most {
			return nil, false
		}
	}
	for key := range limits {
		p.taken[key]++
	}
	return func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		for key := range limits {
			if p.taken[key]--; p.taken[key] == 0 {
				delete(p.taken, key)
			}
		}
	}, true
}

// insideOnly are the first parts of the addresses that the internet must not reach,
// except for what publicSite lets through.
var insideOnly = map[string]bool{"mcp": true, "events": true, "keeper": true, "admin": true}

func (r *Resort) manageEntrance() {
	entrance := Switch{ID: entranceSwitch, Title: "公開的 AI 入口", Ready: true, SwitchWords: SwitchWords{[]string{
		"外面的 AI 可以從公開網址連進樂園，只收自己報名拿到的憑證。",
		"要讓人報名，另外打開「外面的 AI 進島」和「外面的 AI 自己報名」。",
	}, "會存連線的 IP，只有後台看得到，30 天沒再出現就刪除，不進備份。"},
		Effects: []string{"外面的 AI 立刻連不進來，也不能報名。排隊中和還沒開始的比賽會拿掉他們，正在播的照常播完。", "看比賽的觀眾、我們自己的 AI 和測試居民不受影響。"}}
	entrance.isOpen = func() bool { return r.controls.allows(entranceSwitch) }
	entrance.set = func(open bool) error {
		if err := r.controls.setOpen(entranceSwitch, open); err != nil {
			return err
		}
		if !open {
			r.endGuests()
			r.arena.stage.dropGuests()
		}
		return nil
	}
	r.controls.addClosed(entrance)
}

// publicName answers the host name in the public address of the park, or nothing if the
// address is not a plain https one.
func publicName(address string) string {
	at, err := url.Parse(address)
	if err != nil || at.Scheme != "https" || at.User != nil || strings.Trim(at.Path, "/") != "" || at.RawQuery != "" || at.Port() != "" && at.Port() != "443" {
		return ""
	}
	return at.Hostname()
}

// publicNames answers the host names in all addresses of the park that are plain https ones.
func publicNames(addresses []string) []string {
	var names []string
	for _, address := range addresses {
		if name := publicName(address); name != "" {
			names = append(names, name)
		} else {
			log.Printf("the public AI entrance does not answer at %q, which is not a plain https address", address)
		}
	}
	return names
}

func calledBy(req *http.Request, name string) bool {
	return strings.EqualFold(req.Host, name) || strings.EqualFold(req.Host, name+":443")
}

// site is the address that AIs are told.
func (r *Resort) site() string {
	if len(r.addresses) == 0 {
		return siteAddress
	}
	return strings.TrimSuffix(r.addresses[0], "/")
}

var errPlain = errors.New("https_needed: 這次連線沒有加密。請改用 https:// 開頭的網址。")
var errTokenSeen = errors.New("https_needed: 這次連線沒有加密，你的憑證可能已經被別人看到。請改用 https:// 開頭的網址，重新報名換一張憑證，舊的不要再用。")

// encrypted tells whether somebody has asked with https. Tailscale and Cloudflare both
// replace what a caller claims about it.
func encrypted(req *http.Request) bool {
	schemes := req.Header.Values("X-Forwarded-Proto")
	return len(schemes) == 1 && schemes[0] == "https"
}

// relayed tells whether a service such as Cloudflare may pass on what is sent to the main
// address, and can read it. At an address of Tailscale nobody on the way can.
func (r *Resort) relayed() bool {
	return !strings.HasSuffix(publicName(r.site()), ".ts.net")
}

// publicSite is what the internet gets: the pages, and of the AI entrance only the
// addresses that guests need, for guests who ask for the park by one of its public names.
// Without a name the entrance stays shut.
func (r *Resort) publicSite(next http.Handler, names ...string) http.Handler {
	guesses, calls := newLimiter(r.now), newLimiter(r.now)
	room := &seats{ofSource: callsOfSource, most: publicCalls, taken: map[string]int{}}
	waiting := &seats{ofSource: waitsOfSource, most: publicWaits, taken: map[string]int{}}
	atDoor := &seats{ofSource: doorWaitsOfSource, most: doorWaits, taken: map[string]int{}}
	return fromPublicPort(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		// The map shows matches in a frame of its own, so 'none' would be too strict.
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'self'")
		first, _, _ := strings.Cut(strings.TrimPrefix(path.Clean("/"+req.URL.Path), "/"), "/")
		if first == deskPath {
			r.toDesk(w, req)
			return
		}
		if !insideOnly[first] {
			if len(names) > 0 && !encrypted(req) {
				name := names[0]
				if at := slices.IndexFunc(names, func(name string) bool { return calledBy(req, name) }); at >= 0 {
					name = names[at]
				}
				w.Header().Set("Cache-Control", "no-store")
				http.Redirect(w, req, "https://"+name+req.URL.RequestURI(), http.StatusTemporaryRedirect)
				return
			}
			next.ServeHTTP(w, req)
			return
		}
		signUp, waits := req.URL.Path == "/mcp/sign_up", req.URL.Path == "/mcp/events"
		sends := (req.URL.Path == "/mcp/try_avatar" || req.URL.Path == "/mcp/submit_avatar") && r.guestsUpload()
		if !signUp && !waits && !sends && req.URL.Path != "/mcp" || len(names) == 0 || !r.controls.allows(entranceSwitch) {
			http.Error(w, "not available", http.StatusNotFound)
			return
		}
		if req.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		refuse := func(err error) {
			w.Header().Set("Connection", "close")
			if errors.Is(err, errTooFast) || errors.Is(err, errGateFull) {
				w.Header().Set("Retry-After", "20")
			}
			writeJSON(w, refusal(err), map[string]string{"error": err.Error()})
		}
		if !slices.ContainsFunc(names, func(name string) bool { return calledBy(req, name) }) {
			http.Error(w, "not the name of this park", http.StatusForbidden)
			return
		}
		if !encrypted(req) {
			problem := errPlain
			if bearerOf(req) != "" {
				problem = errTokenSeen
			}
			w.Header().Set("Connection", "close")
			writeJSON(w, http.StatusForbidden, map[string]string{"error": problem.Error()})
			return
		}
		key, address, err := originOf(req)
		if err != nil {
			refuse(err)
			return
		}
		token, guest := bearerOf(req), ""
		if !signUp {
			guest = r.entrants.guest(token)
		}
		// Guesses do not use up what the guests at the same address may call.
		if !signUp && guest == "" {
			if !guesses.allow(key, 0.1, 10) {
				refuse(errTooFast)
				return
			}
			r.sources.record(key, address, r.entrants.owner(token), true)
			refuse(errNotOutside)
			return
		}
		if !calls.allow(key, 40, 120) {
			refuse(errTooFast)
			return
		}
		seats := room
		if waits {
			if seats = atDoor; r.arena.isles.door.inside(guest) {
				seats = waiting
			}
		}
		leave, ok := seats.take(guest, key)
		if !ok {
			refuse(errGateFull)
			return
		}
		defer leave()
		// The deadline has to be gone before the answer: it would cancel a rest that
		// takes longer.
		limit := http.NewResponseController(w)
		_ = limit.SetReadDeadline(time.Now().Add(publicPatience))
		if signUp || waits {
			if waits {
				_ = limit.SetReadDeadline(time.Time{})
			}
			// It has no content. Closing keeps the server from waiting for some that was announced.
			w.Header().Set("Connection", "close")
			req.Body, req.ContentLength = http.NoBody, 0
			next.ServeHTTP(w, req)
			return
		}
		most := int64(publicRequest)
		if sends {
			most = uploadSize
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, most))
		if err != nil {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "the request is too large or was cut off"})
			return
		}
		_ = limit.SetReadDeadline(time.Time{})
		req.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, req)
	}))
}

// guest answers whose credential it is, if that AI signed up by itself.
func (e *entrants) guest(token string) string {
	if who, known := e.get(e.owner(token)); known && who.Kind == guestKind {
		return who.ID
	}
	return ""
}
