package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	sourceLife  = 30 * day
	mostSources = 5000
	// internalSource stands for everything that did not come through the public port.
	internalSource = "internal"
)

var (
	errNoSource      = errors.New("no such source")
	errBarred        = errors.New("requests from this address are blocked")
	errUnknownOrigin = errors.New("the address of this request is unknown")
)

type visit struct {
	First time.Time `json:"first"`
	Last  time.Time `json:"last"`
	Calls int       `json:"calls"`
	// Refused counts by hour, like the counts of a source.
	Refused map[int64]int `json:"refused,omitempty"`
}

// source is where calls of the AI entrance come from: one IPv4 address, one
// IPv6 /64 network, or the internal tunnel. Address is the latest full address.
type source struct {
	ID       int               `json:"id"`
	Address  string            `json:"address,omitempty"`
	Last     time.Time         `json:"last"`
	Blocked  bool              `json:"blocked,omitempty"`
	Calls    map[int64]int     `json:"calls,omitempty"`
	Refused  map[int64]int     `json:"refused,omitempty"`
	Unknown  map[int64]int     `json:"unknown,omitempty"`
	Entrants map[string]*visit `json:"entrants,omitempty"`
}

type sourceBook struct {
	Next    int                `json:"next"`
	Sources map[string]*source `json:"sources"`
}

// sources holds raw addresses, so only the console may read it. The file is left
// out of backups.
type sources struct {
	mu    sync.Mutex
	store *store
	now   func() time.Time
	book  sourceBook
	saved time.Time
	// fresh is true while a new source is not on file, wherever it came in.
	fresh bool
}

func loadSources(s *store, now func() time.Time) (*sources, error) {
	l := &sources{store: s, now: now}
	if err := s.read(&l.book, "sources"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if l.book.Sources == nil {
		l.book.Sources = map[string]*source{}
	}
	return l, nil
}

type publicPort struct{}

// fromPublicPort marks requests that Tailscale or the tunnel to Cloudflare passed on.
// Both put the address of the caller last in the header. Nothing else may be pointed
// at that port, because this address is believed.
func fromPublicPort(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), publicPort{}, true)))
	})
}

// originOf answers the key of the source and its full address.
func originOf(req *http.Request) (key, address string, err error) {
	if req.Context().Value(publicPort{}) == nil {
		return internalSource, "", nil
	}
	values := req.Header.Values("X-Forwarded-For")
	if len(values) != 1 {
		return "", "", errUnknownOrigin
	}
	parts := strings.Split(values[0], ",")
	ip, err := netip.ParseAddr(strings.TrimSpace(parts[len(parts)-1]))
	if err != nil || ip.Zone() != "" {
		return "", "", errUnknownOrigin
	}
	return networkOf(ip), ip.Unmap().String(), nil
}

func networkOf(ip netip.Addr) string {
	ip = ip.Unmap()
	if ip.Is4() {
		return ip.String()
	}
	return netip.PrefixFrom(ip, 64).Masked().String()
}

func (l *sources) barred(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.book.Sources[key]
	return s != nil && s.Blocked
}

// record counts one request. entrant is empty when the token fits nobody.
func (l *sources) record(key, address, entrant string, refused bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now().UTC()
	s := l.book.Sources[key]
	if s == nil {
		l.trim(now)
		l.book.Next++
		s = &source{ID: l.book.Next}
		l.book.Sources[key], l.fresh = s, true
	}
	s.Address, s.Last = address, now
	hour := now.Unix() / 3600
	if refused {
		s.Refused = count(s.Refused, hour)
	} else {
		s.Calls = count(s.Calls, hour)
	}
	if entrant == "" {
		s.Unknown = count(s.Unknown, hour)
	} else {
		if s.Entrants == nil {
			s.Entrants = map[string]*visit{}
		}
		v := s.Entrants[entrant]
		if v == nil {
			v = &visit{First: now}
			s.Entrants[entrant] = v
		}
		v.Last = now
		if refused {
			v.Refused = count(v.Refused, hour)
		} else {
			v.Calls++
		}
	}
	if now.Sub(l.saved) >= time.Minute {
		if err := l.save(); err != nil {
			log.Printf("sources were not saved: %v", err)
		}
	}
}

// meet notes that a person who watches came from here, and answers the mark of the
// source. It is no call of the AI entrance, so it is not counted as one.
func (l *sources) meet(key, address string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now().UTC()
	s := l.book.Sources[key]
	if s == nil {
		l.trim(now)
		l.book.Next++
		s = &source{ID: l.book.Next}
		l.book.Sources[key], l.fresh = s, true
	}
	s.Address, s.Last = address, now
	return s.mark()
}

// numbered answers the mark of a source that has called, once its number is on file.
func (l *sources) numbered(key string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.book.Sources[key]
	if s == nil {
		return "", errNoSource
	}
	if l.fresh {
		if err := l.save(); err != nil {
			return "", err
		}
	}
	return s.mark(), nil
}

// seenAt answers the players that have called from a source.
func (l *sources) seenAt(key string) map[string]bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	seen := map[string]bool{}
	if s := l.book.Sources[key]; s != nil {
		for id := range s.Entrants {
			seen[id] = true
		}
	}
	return seen
}

// networks lists for each of some players the households they have signed up or called from.
func (l *sources) networks(ids []string) map[string][]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	from := map[string][]string{}
	for key, s := range l.book.Sources {
		for _, id := range ids {
			if home := householdOf(key); s.Entrants[id] != nil && !slices.Contains(from[id], home) {
				from[id] = append(from[id], home)
			}
		}
	}
	return from
}

// neighbours answers the entrants that have called from a source where this one has, too,
// or from one in the same /48 of IPv6: one person often gets that many addresses.
func (l *sources) neighbours(entrant string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	near := map[string]bool{}
	for key, s := range l.book.Sources {
		if key != internalSource && s.Entrants[entrant] != nil {
			near[householdOf(key)] = true
		}
	}
	seen := map[string]bool{}
	for key, s := range l.book.Sources {
		if key != internalSource && near[householdOf(key)] {
			for id := range s.Entrants {
				seen[id] = true
			}
		}
	}
	return slices.Collect(maps.Keys(seen))
}

// near answers who counts as the same source as an entrant: whoever shares any of the
// places it has called from. Those without a known place count as one source.
func (l *sources) near(id string) func(other string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	homes := map[string]bool{}
	for key, s := range l.book.Sources {
		if s.Entrants[id] != nil {
			homes[householdOf(key)] = true
		}
	}
	known, shares := map[string]bool{}, map[string]bool{id: true}
	for key, s := range l.book.Sources {
		for other := range s.Entrants {
			known[other] = true
			if homes[householdOf(key)] {
				shares[other] = true
			}
		}
	}
	return func(other string) bool { return shares[other] || !known[id] && !known[other] }
}

// households are all that somebody has come from, each once.
func (l *sources) households(entrant string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	seen := map[string]bool{}
	for key, s := range l.book.Sources {
		if key != internalSource && s.Entrants[entrant] != nil {
			seen[householdOf(key)] = true
		}
	}
	return slices.Collect(maps.Keys(seen))
}

func householdOf(key string) string {
	network, err := netip.ParsePrefix(key)
	if err != nil {
		return key
	}
	return netip.PrefixFrom(network.Addr(), 48).Masked().String()
}

// home names the household behind a mark, or the mark itself once the source is forgotten.
func (l *sources) home(mark string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, s := range l.book.Sources {
		if s.mark() == mark {
			return householdOf(key)
		}
	}
	return mark
}

// homesByMark has the household for every mark.
func (l *sources) homesByMark() map[string]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	found := map[string]string{}
	for key, s := range l.book.Sources {
		found[s.mark()] = householdOf(key)
	}
	return found
}

func (l *sources) keep() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.save()
}

// secure puts the numbers of new sources on file. Whoever saves a mark calls this
// first: a server that stops before would give the same number to somebody else.
func (l *sources) secure() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.fresh {
		return nil
	}
	return l.save()
}

// places puts the addresses to visits, as long as both are kept.
func (l *sources) places(visits []Visit) []AdminVisit {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.trim(now)
	list := []AdminVisit{}
	for _, v := range visits {
		for key, s := range l.book.Sources {
			if s.mark() == v.Source && now.Sub(v.Last) < sourceLife {
				item := AdminVisit{Blocked: s.Blocked, FirstSeen: v.First, LastSeen: v.Last}
				item.IP, item.Network, item.Internal = s.label(key)
				list = append(list, item)
			}
		}
	}
	slices.SortFunc(list, func(a, b AdminVisit) int { return b.LastSeen.Compare(a.LastSeen) })
	return list
}

func count(hours map[int64]int, hour int64) map[int64]int {
	if hours == nil {
		hours = map[int64]int{}
	}
	maps.DeleteFunc(hours, func(h int64, _ int) bool { return h <= hour-24 })
	hours[hour]++
	return hours
}

func lately(hours map[int64]int, now time.Time) int {
	sum := 0
	for hour, n := range hours {
		if hour > now.Unix()/3600-24 {
			sum += n
		}
	}
	return sum
}

// trim forgets sources that were not seen for long. A blocked one stays, because
// forgetting it would lift the block. Strangers can add sources at will, so the
// longest unseen ones also make room for new ones.
func (l *sources) trim(now time.Time) {
	for key, s := range l.book.Sources {
		if !s.Blocked && now.Sub(s.Last) >= sourceLife {
			delete(l.book.Sources, key)
			continue
		}
		maps.DeleteFunc(s.Entrants, func(_ string, v *visit) bool { return now.Sub(v.Last) >= sourceLife })
	}
	for len(l.book.Sources) >= mostSources {
		oldest := ""
		for key, s := range l.book.Sources {
			if key != internalSource && !s.Blocked && (oldest == "" || s.Last.Before(l.book.Sources[oldest].Last)) {
				oldest = key
			}
		}
		if oldest == "" {
			return
		}
		delete(l.book.Sources, oldest)
	}
}

func (l *sources) save() error {
	l.trim(l.now())
	err := l.store.save(l.book, "sources")
	if err == nil {
		l.saved, l.fresh = l.now(), false
	}
	return err
}

// clean runs for as long as the server does, so that old addresses go even when
// nobody uses the entrance.
func (l *sources) clean(each time.Duration) {
	for {
		if err := l.flush(); err != nil {
			log.Printf("sources were not cleaned: %v", err)
		}
		time.Sleep(each)
	}
}

func (l *sources) flush() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.save()
}

// find takes any address of a source. The internal tunnel has none, so it can be
// neither found nor blocked.
func (l *sources) find(address string) (*source, error) {
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return nil, errNoSource
	}
	if s := l.book.Sources[networkOf(ip)]; s != nil {
		return s, nil
	}
	return nil, errNoSource
}

// mark names a source in logs without its address.
func (s *source) mark() string { return fmt.Sprintf("source:%d", s.ID) }

func (l *sources) setBlocked(address string, blocked bool) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	s, err := l.find(address)
	if err != nil {
		return "", err
	}
	before := s.Blocked
	s.Blocked = blocked
	if err := l.save(); err != nil {
		s.Blocked = before
		return s.mark(), err
	}
	return s.mark(), nil
}

func (l *sources) entrantsAt(address string) (string, []string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	s, err := l.find(address)
	if err != nil {
		return "", nil, err
	}
	return s.mark(), slices.Sorted(maps.Keys(s.Entrants)), nil
}

// unmark puts the address back for the console, as long as it is known.
func (l *sources) unmark(target string) string {
	if !strings.HasPrefix(target, "source:") {
		return target
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.trim(l.now())
	for _, s := range l.book.Sources {
		if s.mark() == target {
			return s.Address
		}
	}
	return "已清除的 IP"
}

type AdminSourceEntrant struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Blocked bool   `json:"blocked"`
	Refused int    `json:"refused_24h"`
}

type AdminSource struct {
	IP       *string              `json:"ip"`
	Network  string               `json:"network,omitempty"`
	Internal bool                 `json:"internal"`
	Blocked  bool                 `json:"blocked"`
	LastSeen time.Time            `json:"last_seen"`
	Calls    int                  `json:"calls_24h"`
	Refused  int                  `json:"refused_24h"`
	Unknown  int                  `json:"unknown_24h"`
	Entrants []AdminSourceEntrant `json:"entrants"`
}

type AdminVisit struct {
	IP        *string   `json:"ip"`
	Network   string    `json:"network,omitempty"`
	Internal  bool      `json:"internal"`
	Blocked   bool      `json:"blocked"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	Calls     int       `json:"calls"`
	Refused   int       `json:"refused_24h"`
}

func (s *source) label(key string) (ip *string, network string, internal bool) {
	if key == internalSource {
		return nil, "", true
	}
	address := s.Address
	if key != address {
		network = key
	}
	return &address, network, false
}

func (l *sources) list(entrants *entrants) []AdminSource {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.trim(now)
	list := []AdminSource{}
	for key, s := range l.book.Sources {
		item := AdminSource{Blocked: s.Blocked, LastSeen: s.Last, Calls: lately(s.Calls, now), Refused: lately(s.Refused, now), Unknown: lately(s.Unknown, now), Entrants: []AdminSourceEntrant{}}
		item.IP, item.Network, item.Internal = s.label(key)
		for _, id := range slices.Sorted(maps.Keys(s.Entrants)) {
			if entrant, known := entrants.get(id); known {
				item.Entrants = append(item.Entrants, AdminSourceEntrant{id, entrant.Name, entrant.Blocked, lately(s.Entrants[id].Refused, now)})
			}
		}
		list = append(list, item)
	}
	slices.SortFunc(list, func(a, b AdminSource) int { return b.LastSeen.Compare(a.LastSeen) })
	return list
}

func (l *sources) visits(entrant string) []AdminVisit {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.trim(l.now())
	list := []AdminVisit{}
	for key, s := range l.book.Sources {
		if v := s.Entrants[entrant]; v != nil {
			item := AdminVisit{Blocked: s.Blocked, FirstSeen: v.First, LastSeen: v.Last, Calls: v.Calls, Refused: lately(v.Refused, l.now())}
			item.IP, item.Network, item.Internal = s.label(key)
			list = append(list, item)
		}
	}
	slices.SortFunc(list, func(a, b AdminVisit) int { return b.LastSeen.Compare(a.LastSeen) })
	return list
}
