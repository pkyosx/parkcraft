package main

import (
	"cmp"
	"context"
	"log"
	"maps"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	// All guesses from outside together, but for those of browsers that an owner has used.
	outsidePerSecond = 1.0 / 30
	outsideBurst     = 20
	entranceShortest = 16
	entranceLongest  = 200
	deskPath         = "desk"
	outsideLength    = 16
)

type outsideKey struct{}

// deskCaller is somebody who uses the console from outside.
type deskCaller struct {
	// entrance is the hash of what the entrance file had when the request came.
	entrance string
	source   string
}

// callerOf answers an empty caller for whoever uses the console on this machine.
func callerOf(req *http.Request) deskCaller {
	from, _ := req.Context().Value(outsideKey{}).(deskCaller)
	return from
}

func (c deskCaller) outside() bool { return c.entrance != "" }

// tries counts wrong passwords.
type tries struct {
	fails  int
	last   time.Time
	locked time.Time
}

// guesser names what the wrong passwords of a request are counted by: the browser if an owner
// has given a code there, or else the source. Nobody out there can lock such a browser, not
// even from the network it is in. It is empty on this machine. The lock is held.
func (c *admin) guesser(req *http.Request, who, password string) (by string, known bool) {
	from := callerOf(req)
	if !from.outside() {
		return "", true
	}
	if browser, known := c.known(req, who, password); known {
		return "browser " + browser, true
	}
	return "source " + householdOf(from.source), false
}

// triesOf keeps the guesses from outside apart: nobody out there can lock an owner out. The
// lock is held.
func (c *admin) triesOf(a *account, by string) *tries {
	if by == "" {
		return &a.tries
	}
	if known := c.guesses[by]; known != nil && c.resort.now().Sub(known.last) < loginLock {
		return known
	}
	return &tries{}
}

// guessed counts a wrong password. Only these are kept, because outsidePerSecond and the
// number of known browsers limit how many there can be. The lock is held.
func (c *admin) guessed(t *tries, by string) {
	now := c.resort.now()
	t.fails, t.last = t.fails+1, now
	if by != "" {
		maps.DeleteFunc(c.guesses, func(_ string, t *tries) bool { return now.Sub(t.last) >= loginLock })
		c.guesses[by] = t
	}
}

// entrance is the hash of what is in the entrance file, or nothing while the console is
// shut to the outside. It is read every time, so that taking the file away ends every
// login from outside at once.
func (c *admin) entrance() string {
	if c.config.EntranceFile == "" {
		return ""
	}
	data, err := os.ReadFile(c.config.EntranceFile)
	number := strings.TrimSpace(string(data))
	if err != nil || len(number) < entranceShortest || len(number) > entranceLongest {
		return ""
	}
	return digest("console entrance " + number)
}

// watchEntrance ends what was made at an entrance that is gone, so that it does not come
// back with the same number.
func (c *admin) watchEntrance() {
	for range time.Tick(time.Second) {
		c.forgetOutside()
	}
}

func (c *admin) forgetOutside() {
	entrance := c.entrance()
	c.mu.Lock()
	defer c.mu.Unlock()
	maps.DeleteFunc(c.sessions, func(_ string, s session) bool { return s.Entrance != "" && s.Entrance != entrance })
	book := c.codes.clone()
	maps.DeleteFunc(book.Browsers, func(_ string, b knownBrowser) bool { return b.Entrance != entrance })
	if len(book.Browsers) == len(c.codes.Browsers) {
		return
	}
	if err := c.keepCodes(book); err != nil {
		log.Printf("the browsers known outside are forgotten only until a restart: %v", err)
		c.codes = book
	}
}

// outside serves the console at an address of its own on the internet. It must have a port
// of its own, to which only the tunnel of that address leads.
func (c *admin) outside() http.Handler {
	name, pages := publicName(c.config.OutsideURL), c.pages()
	return fromPublicPort(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		guardConsole(w)
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		entrance := c.entrance()
		if entrance == "" || name == "" {
			refuse(w, http.StatusNotFound, "後台現在沒有開放從外面使用")
			return
		}
		if !calledBy(req, name) || !encrypted(req) {
			refuse(w, http.StatusForbidden, "只能從後台自己的 https 網址使用")
			return
		}
		if req.Method != http.MethodGet && req.Header.Get("Origin") != "https://"+name {
			refuse(w, http.StatusForbidden, "來源網頁不符")
			return
		}
		source, address, err := originOf(req)
		if err != nil || c.resort.sources.barred(source) {
			refuse(w, http.StatusForbidden, "這個來源不能使用後台")
			return
		}
		if strings.HasSuffix(req.URL.Path, "/login") {
			c.resort.sources.record(source, address, "", false)
		}
		servePages(pages, w, req.WithContext(context.WithValue(req.Context(), outsideKey{}, deskCaller{entrance, source})))
	}))
}

// greeting is what the login form needs: the names, and from outside whether a code is
// asked for. known is the name for which this browser needs none.
func (c *admin) greeting(req *http.Request) map[string]any {
	from := callerOf(req)
	found := map[string]any{"people": c.people(from), "code": from.outside()}
	if _, current, err := c.owners.password(); err == nil && from.outside() {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, name := range c.config.People {
			if _, known := c.known(req, name, current); known {
				found["known"] = name
			}
		}
	}
	return found
}

// loginNote tells in the journal that somebody came from outside, with the number of the
// source in place of its address.
func (c *admin) loginNote(from deskCaller, detail string) string {
	if !from.outside() {
		return detail
	}
	mark, err := c.resort.sources.numbered(from.source)
	if err != nil {
		log.Printf("a login from outside has no number: %v", err)
	}
	where := "從外面的網址，來源 " + cmp.Or(mark, "不明")
	if detail == "" {
		return where
	}
	return detail + "，" + where
}

// toDesk sends an owner from the address of the park to that of the console.
func (r *Resort) toDesk(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("Cache-Control", "no-store")
	if publicName(r.desk) == "" {
		http.NotFound(w, req)
		return
	}
	http.Redirect(w, req, "https://"+publicName(r.desk)+"/admin/", http.StatusFound)
}
