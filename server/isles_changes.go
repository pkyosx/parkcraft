package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// keptGone is how long a page can stay away and still be told who left.
const keptGone = 2 * time.Minute

type seenResident struct {
	data []byte
	rev  int
}

type leftResident struct {
	rev int
	at  time.Time
}

// zoneChanges remembers what a zone looked like, to tell a page only what is new.
type zoneChanges struct {
	rev    int
	floor  int
	built  time.Time
	ground []Laid
	// summons are the same in every zone of an island.
	summons []Summons
	here    map[string]seenResident
	order   []string
	gone    map[string]leftResident
}

// changes answers the pages that follow the zones of the islands.
type changes struct {
	mu    sync.Mutex
	boot  string
	zones map[string]*zoneChanges
}

func newChanges(now time.Time) *changes {
	return &changes{boot: strconv.FormatInt(now.UnixNano(), 36), zones: map[string]*zoneChanges{}}
}

type ZoneNews struct {
	Now       time.Time         `json:"now"`
	Rev       string            `json:"rev"`
	Full      bool              `json:"full"`
	Island    string            `json:"island"`
	Zone      int               `json:"zone"`
	Residents []json.RawMessage `json:"residents"`
	Gone      []string          `json:"gone"`
	// Speech is all of the last minute, aloud and whispered.
	Speech []SpokenLine `json:"speech"`
	// Quiet is set while nobody can talk because no checker answers.
	Quiet bool `json:"quiet"`
	// Ground is always all of it, as there is little.
	Ground []Laid `json:"ground"`
	// Scene is always all of it. What is not in it looks as ever.
	Scene []SceneThing `json:"scene,omitempty"`
	// Summons is always all of it.
	Summons []Summons `json:"summons,omitempty"`
}

// since answers what changed after a revision, or everybody when that is not known.
// The zone is looked at once a second at most, however many pages ask.
func (c *changes) since(island string, zone int, rev string, now time.Time, look func() ([]ResidentView, []Laid, []Summons)) ZoneNews {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := fmt.Sprintf("%s/%d", island, zone)
	z := c.zones[key]
	if z == nil {
		z = &zoneChanges{here: map[string]seenResident{}, gone: map[string]leftResident{}}
		c.zones[key] = z
	}
	if z.rev == 0 || now.Sub(z.built).Abs() >= time.Second {
		residents, ground, summons := look()
		z.update(residents, now)
		z.ground, z.summons = ground, summons
	}
	from := -1
	if boot, number, found := strings.Cut(rev, "-"); found && boot == c.boot {
		if n, err := strconv.Atoi(number); err == nil && n >= z.floor && n <= z.rev {
			from = n
		}
	}
	news := ZoneNews{Now: now.UTC(), Rev: fmt.Sprintf("%s-%d", c.boot, z.rev), Full: from < 0, Island: island, Zone: zone, Residents: []json.RawMessage{}, Gone: []string{}, Ground: z.ground, Summons: z.summons}
	for _, id := range z.order {
		if one := z.here[id]; one.rev > from {
			news.Residents = append(news.Residents, one.data)
		}
	}
	if !news.Full {
		for id, left := range z.gone {
			if left.rev > from {
				news.Gone = append(news.Gone, id)
			}
		}
	}
	return news
}

func (z *zoneChanges) update(residents []ResidentView, now time.Time) {
	next, here := z.rev+1, make(map[string]seenResident, len(residents))
	changed := z.rev == 0
	z.order = z.order[:0]
	for _, r := range residents {
		data, _ := json.Marshal(r)
		one, known := z.here[r.ID]
		if !known || !bytes.Equal(one.data, data) {
			one, changed = seenResident{data, next}, true
		}
		here[r.ID] = one
		z.order = append(z.order, r.ID)
		delete(z.gone, r.ID)
	}
	for id := range z.here {
		if _, still := here[id]; !still {
			z.gone[id], changed = leftResident{next, now}, true
		}
	}
	for id, left := range z.gone {
		if now.Sub(left.at) > keptGone {
			z.floor = max(z.floor, left.rev)
			delete(z.gone, id)
		}
	}
	if changed {
		z.rev = next
	}
	z.here, z.built = here, now
}
