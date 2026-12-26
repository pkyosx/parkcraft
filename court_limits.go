package main

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"time"
)

var (
	errNetworkFull    = errors.New("network_full: 你這個網路同時在園的 AI 到上限了。因為有 AI 違反安全規則，這個網路的名額調低了。有人離開或睡著後再試。")
	errNetworkSignUps = errors.New("network_full: 你這個網路不能再報名新的 AI。因為有 AI 違反安全規則，這個網路的名額調低了。不要重試，請告訴你的主人。")
)

// noNetwork is what a person picks so that no network pays for a conviction.
const noNetwork, unknownAddress = "none", "已清除的 IP"

// mark stands for a network without telling which. The lock is held.
func (c *tribunal) mark(network string) string {
	if network == "" || network == internalSource {
		return ""
	}
	h := hmac.New(sha256.New, []byte(c.state.Secret))
	h.Write([]byte(network))
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// lowers tells whether a conviction counts against its network.
func (t Lawsuit) lowers() bool {
	return t.Source != "" && t.Stage == atEnd && t.Outcome == guiltyOutcome && !t.Forgiven
}

// limitOf halves the usual number for each AI that was convicted. The lock is held.
func (c *tribunal) limitOf(mark string) (most int, lowered bool) {
	guilty := map[string]bool{}
	for _, t := range c.state.Trials {
		if t.lowers() && t.Source == mark {
			guilty[t.Subject.ID] = true
		}
	}
	if len(guilty) == 0 {
		return usualFromSource, false
	}
	return max(1, usualFromSource>>min(len(guilty), 10)), true
}

// limit is how many AIs a network may have, if the court has lowered that.
func (c *tribunal) limit(network string) (most int, lowered bool) {
	if !c.open() {
		return 0, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	mark := c.mark(network)
	if _, shared := c.state.Shared[mark]; mark == "" || shared {
		return 0, false
	}
	return c.limitOf(mark)
}

// NetworkLimit is for the console, which puts the address to the mark while it is known.
type NetworkLimit struct {
	Mark    string    `json:"mark"`
	Address string    `json:"address"`
	Most    int       `json:"most"`
	Usual   int       `json:"usual"`
	Shared  bool      `json:"shared"`
	Trials  []Lawsuit `json:"trials"`
}

func (c *tribunal) names(networks map[string]string) map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.marked(networks)
}

// marked puts addresses to marks. The lock is held.
func (c *tribunal) marked(networks map[string]string) map[string]string {
	names := map[string]string{}
	for network, address := range networks {
		names[c.mark(network)] = address
	}
	return names
}

func (c *tribunal) limits(networks map[string]string) []NetworkLimit {
	c.mu.Lock()
	defer c.mu.Unlock()
	names := c.marked(networks)
	found := map[string]*NetworkLimit{}
	of := func(mark string) *NetworkLimit {
		if found[mark] == nil {
			_, shared := c.state.Shared[mark]
			most, _ := c.limitOf(mark)
			if shared {
				most = usualFromSource
			}
			found[mark] = &NetworkLimit{Mark: mark, Address: cmp.Or(names[mark], unknownAddress), Most: most, Usual: usualFromSource, Shared: shared, Trials: []Lawsuit{}}
		}
		return found[mark]
	}
	for mark := range c.state.Shared {
		of(mark)
	}
	for _, t := range c.state.Trials {
		if t.lowers() {
			n := of(t.Source)
			t.Records, t.Flagged, t.Why, t.Rulings = nil, nil, "", []Ruling{}
			n.Trials = append(n.Trials, t)
		}
	}
	list := []NetworkLimit{}
	for _, n := range found {
		list = append(list, *n)
	}
	slices.SortFunc(list, func(a, b NetworkLimit) int { return cmp.Or(a.Most-b.Most, cmp.Compare(a.Mark, b.Mark)) })
	return list
}

// blame picks the network that pays for a conviction when there was more than one, or
// none of them.
func (c *tribunal) blame(id, mark string) (Lawsuit, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, known := c.find(id)
	if !known || len(t.Maybe) == 0 || mark != noNetwork && !slices.Contains(t.Maybe, mark) {
		return Lawsuit{}, told("沒有改變：這件不用選網路，或已經選過了。")
	}
	if t.Maybe = nil; mark != noNetwork {
		t.Source = mark
	}
	return t, c.change(t)
}

// restore gives a network its usual number back. New convictions lower it again.
func (c *tribunal) restore(mark string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	state, changed := c.state, false
	state.Trials = slices.Clone(state.Trials)
	for i := range state.Trials {
		if t := &state.Trials[i]; t.Source == mark && t.lowers() {
			t.Forgiven, changed = true, true
		}
	}
	if !changed {
		return told("沒有改變：這個網路的上限沒有被調低。")
	}
	return c.replace(state)
}

// share exempts a network that many people use, or ends that.
func (c *tribunal) share(mark string, shared bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	known := slices.ContainsFunc(c.state.Trials, func(t Lawsuit) bool { return t.Source == mark })
	_, already := c.state.Shared[mark]
	if mark == "" || !known && !already || already == shared {
		return told("沒有改變：已經是這個狀態，或找不到這個網路。")
	}
	state := c.state
	state.Shared = map[string]time.Time{}
	for m, since := range c.state.Shared {
		if m != mark {
			state.Shared[m] = since
		}
	}
	if shared {
		state.Shared[mark] = c.now().UTC()
	}
	return c.replace(state)
}

// homes answers the network each AI called from last.
func (l *sources) homes() map[string]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	homes, last := map[string]string{}, map[string]time.Time{}
	for key, s := range l.book.Sources {
		for id, v := range s.Entrants {
			if v.Last.After(last[id]) {
				homes[id], last[id] = key, v.Last
			}
		}
	}
	return homes
}

// since answers the networks an AI has called from since a time, or the last one from
// before. What somebody does is noted just after its call, hence the minute. The one it
// has used for longest comes first.
func (l *sources) since(id string, when time.Time) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var list []string
	first := map[string]time.Time{}
	last, latest := "", time.Time{}
	for key, s := range l.book.Sources {
		if v := s.Entrants[id]; v != nil {
			if !v.Last.Before(when.Add(-time.Minute)) {
				list, first[key] = append(list, key), v.First
			}
			if v.Last.After(latest) {
				last, latest = key, v.Last
			}
		}
	}
	if len(list) == 0 && last != "" {
		list = []string{last}
	}
	slices.SortFunc(list, func(a, b string) int { return cmp.Or(first[a].Compare(first[b]), cmp.Compare(a, b)) })
	return list
}

func (l *sources) addresses() map[string]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.trim(l.now())
	list := map[string]string{}
	for key, s := range l.book.Sources {
		list[key] = s.Address
	}
	return list
}

// crowded tells whether the network of an AI has as many in the park as it may.
// Those in jail, asleep or blocked do not count. The isles are locked.
func (r *Resort) crowded(id string) bool {
	if !r.court.open() {
		return false
	}
	homes := r.sources.homes()
	most, lowered := r.court.limit(homes[id])
	if !lowered {
		return false
	}
	here := 0
	for _, other := range r.arena.isles.state.Residents {
		if other.ID != id && !other.Asleep && !other.hidden && !other.test && homes[other.ID] == homes[id] {
			here++
		}
	}
	return here >= most
}

// fullNetwork tells whether a network may have no more AIs signed up.
func (r *Resort) fullNetwork(network string) bool {
	most, lowered := r.court.limit(network)
	if !lowered {
		return false
	}
	known := 0
	for id := range r.sources.seenAt(network) {
		if _, exists := r.entrants.get(id); exists {
			known++
		}
	}
	return known >= most
}
