package main

import (
	"crypto/hmac"
	crand "crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// Authenticator apps take these for granted.
	codeEvery  = 30
	codeDigits = 6

	codesFile = "desk-codes"
	// trustLife is how long a browser needs no code after it gave one.
	trustLife   = 7 * day
	trustCookie = "__Host-octopark_known"
	// drawnLife is how long a new secret waits for its first code.
	drawnLife = 15 * time.Minute
)

var codeText = base32.StdEncoding.WithPadding(base32.NoPadding)

// deskCode is the authenticator app of one owner.
type deskCode struct {
	Secret []byte `json:"secret"`
	// Step is that of the last code. Each works once.
	Step int64     `json:"step"`
	Set  time.Time `json:"set"`
}

// knownBrowser has given a code. It is kept under the hash of its cookie.
type knownBrowser struct {
	Who     string    `json:"who"`
	Expires time.Time `json:"expires"`
	// It ends with the password and the entrance it was made with.
	Password string `json:"password_sha256"`
	Entrance string `json:"entrance_sha256"`
}

type codeBook struct {
	Codes    map[string]deskCode     `json:"codes"`
	Browsers map[string]knownBrowser `json:"browsers"`
}

func (b codeBook) clone() codeBook { return codeBook{copied(b.Codes), copied(b.Browsers)} }

type drawnCode struct {
	secret []byte
	at     time.Time
}

func (c *admin) loadCodes() {
	if err := c.resort.store.read(&c.codes, codesFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("the phone codes were not read, so nobody can log in from outside: %v", err)
	}
	c.codes = c.codes.clone()
}

// keepCodes saves before anything counts. The lock is held.
func (c *admin) keepCodes(book codeBook) error {
	now := c.resort.now()
	maps.DeleteFunc(book.Browsers, func(_ string, b knownBrowser) bool { return !now.Before(b.Expires) })
	if err := c.resort.store.save(book, codesFile); err != nil {
		return err
	}
	c.codes = book
	return nil
}

// codeAt is what an authenticator app shows in a step of time, by RFC 6238.
func codeAt(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	_ = binary.Write(mac, binary.BigEndian, step)
	sum := mac.Sum(nil)
	at := sum[len(sum)-1] & 15
	number := binary.BigEndian.Uint32(sum[at:at+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", codeDigits, number%1_000_000)
}

// stepOf answers the step of a code after the last one used. It may be half a minute old
// or early, for clocks that are off.
func stepOf(secret []byte, code string, now time.Time, last int64) (int64, bool) {
	code = strings.NewReplacer(" ", "", "-", "").Replace(code)
	current := now.Unix() / codeEvery
	for step := max(last+1, current-1); step <= current+1; step++ {
		if subtle.ConstantTimeCompare([]byte(codeAt(secret, step)), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

func codeAddress(who string, secret []byte) string {
	return "otpauth://totp/" + url.PathEscape("ParkCraft:"+who) + "?" + url.Values{"secret": {codeText.EncodeToString(secret)}, "issuer": {"ParkCraft"}, "algorithm": {"SHA1"}, "digits": {fmt.Sprint(codeDigits)}, "period": {fmt.Sprint(codeEvery)}}.Encode()
}

// known answers the key of the browser of a request, if it has given a code for this name
// lately. The lock is held.
func (c *admin) known(req *http.Request, who, password string) (string, bool) {
	cookie, err := req.Cookie(trustCookie)
	if err != nil {
		return "", false
	}
	key := digest(cookie.Value)
	b, known := c.codes.Browsers[key]
	return key, known && b.Who == who && b.Password == password && b.Entrance == callerOf(req).entrance && c.resort.now().Before(b.Expires)
}

// spend uses up a code and remembers the browser that gave it. The lock is held.
func (c *admin) spend(w http.ResponseWriter, who, password string, from deskCaller, step int64) error {
	book, cookie := c.codes.clone(), crand.Text()+crand.Text()
	mine := book.Codes[who]
	mine.Step = step
	book.Codes[who] = mine
	book.Browsers[digest(cookie)] = knownBrowser{who, c.resort.now().Add(trustLife).UTC(), password, from.entrance}
	if err := c.keepCodes(book); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: trustCookie, Value: cookie, Path: "/", MaxAge: int(trustLife.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	return nil
}

// codeRoutes let an owner set up the authenticator app for the own name. That works on
// this machine only: from outside, whoever has the password could do it first.
func (c *admin) codeRoutes(serve func(string, http.HandlerFunc)) {
	here := func(next func(http.ResponseWriter, *http.Request, session)) http.HandlerFunc {
		return c.signedIn(func(w http.ResponseWriter, req *http.Request, s session) {
			if callerOf(req).outside() {
				refuse(w, http.StatusForbidden, "手機驗證碼只能在主力機的後台設定")
				return
			}
			next(w, req, s)
		})
	}
	serve("GET /admin/api/desk-code", here(func(w http.ResponseWriter, _ *http.Request, s session) {
		hash, _, err := c.owners.password()
		c.mu.Lock()
		defer c.mu.Unlock()
		mine, set := c.codes.Codes[s.Who]
		writeJSON(w, http.StatusOK, map[string]any{"who": s.Who, "set": set, "since": mine.Set, "long_password": err == nil && hash.Long, "address": c.config.OutsideURL, "open": c.entrance() != ""})
	}))
	serve("POST /admin/api/desk-code/draw", here(func(w http.ResponseWriter, _ *http.Request, s session) {
		secret := make([]byte, 20)
		_, _ = crand.Read(secret)
		c.mu.Lock()
		defer c.mu.Unlock()
		c.drawn[s.Who] = drawnCode{secret, c.resort.now()}
		writeJSON(w, http.StatusOK, map[string]string{"secret": codeText.EncodeToString(secret), "address": codeAddress(s.Who, secret)})
	}))
	serve("POST /admin/api/desk-code/set", here(func(w http.ResponseWriter, req *http.Request, s session) {
		var input struct {
			Password string `json:"password"`
			Code     string `json:"code"`
		}
		if json.NewDecoder(req.Body).Decode(&input) != nil {
			refuse(w, http.StatusBadRequest, "格式錯誤")
			return
		}
		action := Action{Who: s.Who, Action: "設定手機驗證碼", Target: s.Who}
		status, problem := c.setCode(s.Who, input.Password, input.Code)
		action.OK, action.Detail = problem == "", problem
		c.resort.journal.note(action)
		if problem != "" {
			refuse(w, status, problem)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}))
}

// setCode takes the secret that was drawn last, once the app has shown a code for it.
// Every login of that name from outside ends.
func (c *admin) setCode(who, password, code string) (status int, problem string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now, drawn := c.resort.now(), c.drawn[who]
	if drawn.secret == nil || now.Sub(drawn.at) >= drawnLife {
		return http.StatusConflict, "沒有設定：QR code 過期了，請重新產生"
	}
	hash, _, err := c.owners.password()
	step, fits := stepOf(drawn.secret, code, now, 0)
	if err != nil || !hash.fits(password) || !fits {
		return http.StatusConflict, "沒有設定：密碼或驗證碼不正確"
	}
	book := c.codes.clone()
	book.Codes[who] = deskCode{drawn.secret, step, now.UTC()}
	maps.DeleteFunc(book.Browsers, func(_ string, b knownBrowser) bool { return b.Who == who })
	if err := c.keepCodes(book); err != nil {
		log.Printf("a phone code was not saved: %v", err)
		return http.StatusInternalServerError, "沒有設定：無法存檔"
	}
	delete(c.drawn, who)
	maps.DeleteFunc(c.sessions, func(_ string, s session) bool { return s.Who == who && s.Entrance != "" })
	c.saveSessions()
	return http.StatusOK, ""
}
