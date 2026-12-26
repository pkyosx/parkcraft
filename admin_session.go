package main

import (
	crand "crypto/rand"
	"errors"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"time"
)

const (
	// ownerLife begins again while the console is used, the others do not.
	ownerLife   = 7 * day
	helperLife  = 8 * time.Hour
	outsideLife = 8 * time.Hour
	// renewEvery spares the disk, because an open console asks every few seconds.
	renewEvery  = time.Hour
	adminCookie = "octopark_admin"
	// outsideCookie has a name that no other site below the same domain can set.
	outsideCookie = "__Host-octopark_admin"
	sessionsFile  = "admin-sessions"
)

// session is a login. It is kept under the hash of its cookie, so the file lets nobody in.
type session struct {
	Who     string    `json:"who"`
	Expires time.Time `json:"expires"`
	// Password is the hash of the password file the login was checked against. A new
	// password ends it.
	Password string `json:"password_sha256"`
	// Entrance is that of the caller, empty for a login on this machine. A login holds only
	// where it was made, and one from outside is never saved.
	Entrance string `json:"-"`

	account *account
	token   string
}

// tokenOf is what the page has to send with every change. It comes from the cookie, which
// the page cannot read, so it needs no place on the disk.
func tokenOf(cookie string) string { return digest("console token " + cookie) }

func (c *admin) loadSessions() {
	if err := c.resort.store.read(&c.sessions, sessionsFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("the logins were not read, so everybody has to log in again: %v", err)
	}
	if c.sessions == nil {
		c.sessions = map[string]session{}
	}
	for key, s := range c.sessions {
		if s.account = c.accountOf(s.Who); s.account == nil {
			delete(c.sessions, key)
			continue
		}
		c.sessions[key] = s
	}
}

// saveSessions leaves out what is over. The lock is held.
func (c *admin) saveSessions() {
	now := c.resort.now()
	maps.DeleteFunc(c.sessions, func(_ string, s session) bool { return !now.Before(s.Expires) })
	kept := maps.Clone(c.sessions)
	maps.DeleteFunc(kept, func(_ string, s session) bool { return s.Entrance != "" })
	if err := c.resort.store.save(kept, sessionsFile); err != nil {
		log.Printf("the logins were not saved: %v", err)
	}
}

func (c *admin) lifeOf(a *account, from deskCaller) time.Duration {
	switch {
	case from.outside():
		return outsideLife
	case a == c.helper:
		return helperLife
	}
	return ownerLife
}

func sessionCookie(req *http.Request) (*http.Cookie, error) {
	if callerOf(req).outside() {
		return req.Cookie(outsideCookie)
	}
	return req.Cookie(adminCookie)
}

func setSessionCookie(w http.ResponseWriter, value string, life time.Duration, from deskCaller) {
	name, path := adminCookie, "/admin"
	if from.outside() {
		name, path = outsideCookie, "/"
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: path, MaxAge: int(life.Seconds()), HttpOnly: true, Secure: from.outside(), SameSite: http.SameSiteStrictMode})
}

// begin logs somebody in. The lock is held.
func (c *admin) begin(w http.ResponseWriter, who string, a *account, password string, from deskCaller) session {
	cookie, life := crand.Text()+crand.Text(), c.lifeOf(a, from)
	s := session{Who: who, Expires: c.resort.now().Add(life).UTC(), Password: password, Entrance: from.entrance, account: a, token: tokenOf(cookie)}
	c.sessions[digest(cookie)] = s
	c.saveSessions()
	setSessionCookie(w, cookie, life, from)
	return s
}

// sessionOf finds the login of a cookie, and ends it if it is over.
func (c *admin) sessionOf(cookie string, from deskCaller) (session, bool) {
	key := digest(cookie)
	c.mu.Lock()
	defer c.mu.Unlock()
	s, known := c.sessions[key]
	if !known || s.Entrance != from.entrance {
		return session{}, false
	}
	if _, current, err := s.account.password(); err != nil || s.Password != current || !c.resort.now().Before(s.Expires) {
		delete(c.sessions, key)
		c.saveSessions()
		return session{}, false
	}
	s.token = tokenOf(cookie)
	return s, true
}

// renew has the login of an owner who uses the console last longer.
func (c *admin) renew(w http.ResponseWriter, cookie string, from deskCaller) {
	key, now := digest(cookie), c.resort.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	s, known := c.sessions[key]
	if !known || from.outside() || s.account == c.helper || s.Expires.Sub(now) > ownerLife-renewEvery {
		return
	}
	s.Expires = now.Add(ownerLife).UTC()
	c.sessions[key] = s
	c.saveSessions()
	setSessionCookie(w, cookie, ownerLife, from)
}

func (c *admin) end(w http.ResponseWriter, cookie string, from deskCaller) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.sessions, digest(cookie))
	c.saveSessions()
	setSessionCookie(w, "", -time.Second, from)
}
