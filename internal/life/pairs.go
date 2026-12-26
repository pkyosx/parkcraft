package life

import (
	"slices"
	"time"
)

// Next stands for whoever comes next, in place of a name.
const Next = "next"

const (
	MomentMet   = "met"
	MomentCatch = "catch"
	MomentGift  = "gift"
	MomentFound = "found"
	// MomentLoose is a fish that With had lost before Who landed it.
	MomentLoose = "loose"
	// MomentTogether is something else that two did with each other.
	MomentTogether = "together"
	// Treated is what Who did when With got some of the soup.
	Treated = "treat"

	momentsMost = 8
	knownMost   = 30
)

// Moment is something that happened to two residents together. The words for it are
// chosen when it is told, so only the facts are kept.
type Moment struct {
	N     int       `json:"n,omitempty"`
	Time  time.Time `json:"time,omitzero"`
	Kind  string    `json:"kind"`
	Who   string    `json:"who"`
	With  string    `json:"with"`
	Place string    `json:"place,omitempty"`
	Thing string    `json:"thing,omitempty"`
	CM    int       `json:"cm,omitempty"`
	Did   string    `json:"did,omitempty"`
	// Prints is set if both got a print of the fish.
	Prints bool `json:"prints,omitempty"`
	// Told are those of the two who were reminded of it. Nobody is twice.
	Told []string `json:"told,omitempty"`
}

// How somebody remembers a moment, where the two do not remember it alike.
const (
	Prints = "prints"
	Gave   = "gave"
	Got    = "got"
	Left   = "left"
	Landed = "landed"
	Lost   = "lost"
)

// For tells how one of the two remembers it.
func (m *Moment) For(who string) string {
	first := m.Who == who
	switch {
	case m.Kind == MomentCatch && m.Prints:
		return Prints
	case m.Kind == MomentGift && first:
		return Gave
	case m.Kind == MomentGift:
		return Got
	case m.Kind == MomentFound && first:
		return Left
	case m.Kind == MomentLoose && first:
		return Landed
	case m.Kind == MomentLoose:
		return Lost
	case m.Kind == MomentTogether:
		return MomentMet
	}
	return m.Kind
}

type Told struct {
	With string `json:"with"`
	N    int    `json:"n"`
}

type Pair struct {
	Moments []Moment `json:"moments"`
	// Recalled is when each of them was last reminded of the other.
	Recalled map[string]time.Time `json:"recalled,omitempty"`
}

func pairOf(a, b string) string { return min(a, b) + "|" + max(a, b) }

func (b *Book) pair(who, other string) *Pair {
	key := pairOf(who, other)
	p := b.state.Pairs[key]
	if p == nil {
		p = &Pair{}
		b.state.Pairs[key] = p
		b.know(who, other)
		b.know(other, who)
	}
	return p
}

// stranger finds the first one whom somebody has only met, or -1.
func (b *Book) stranger(who string) int {
	return slices.IndexFunc(b.owner(who).Known, func(id string) bool {
		moments := b.state.Pairs[pairOf(who, id)].Moments
		return len(moments) == 1 && moments[0].Kind == MomentMet
	})
}

// onlyFriends tells whether somebody can only take in another one by forgetting one with
// whom something happened.
func (b *Book) onlyFriends(who string) bool {
	return b.state.Owners[who] != nil && len(b.state.Owners[who].Known) >= knownMost && b.stranger(who) < 0
}

// know lets somebody forget another one if there are too many: those who were only
// met before those with whom something happened, and the oldest first.
func (b *Book) know(who, other string) {
	o := b.owner(who)
	if len(o.Known) >= knownMost {
		n := max(0, b.stranger(who))
		gone := o.Known[n]
		delete(b.state.Pairs, pairOf(who, gone))
		o.Known = slices.Delete(o.Known, n, n+1)
		theirs := b.owner(gone)
		theirs.Known = slices.DeleteFunc(theirs.Known, func(id string) bool { return id == who })
	}
	o.Known = append(o.Known, other)
}

// keep adds a moment. The first one stays for good; of the others, those that both
// were told go before those they were not.
func (p *Pair) keep(m Moment) {
	if p.Moments = append(p.Moments, m); len(p.Moments) <= momentsMost {
		return
	}
	drop := 1 + slices.IndexFunc(p.Moments[1:], func(m Moment) bool { return len(m.Told) > 1 })
	p.Moments = slices.Delete(p.Moments, max(1, drop), max(1, drop)+1)
}

func (p *Pair) tell(who string, n int, at time.Time) {
	if p.Recalled == nil {
		p.Recalled = map[string]time.Time{}
	}
	p.Recalled[who] = at
	for i := range p.Moments {
		if m := &p.Moments[i]; m.N == n && !slices.Contains(m.Told, who) {
			m.Told = append(slices.Clone(m.Told), who)
		}
	}
}

func (b *Book) didToday(who, with, did string) bool {
	p := b.state.Pairs[pairOf(who, with)]
	return p != nil && slices.ContainsFunc(p.Moments, func(m Moment) bool { return m.Did == did && b.date(m.Time) == b.date(b.now()) })
}

// Together writes down something else that two did with each other. Did names it. The
// same thing counts once a day, so that it does not take the place of all others. To
// have met is not written down where one of the two would forget a friend for it.
func (b *Book) Together(who, with, did, place string) error {
	kind := MomentTogether
	if did == "" {
		if !b.Know(who, with) && (b.onlyFriends(who) || b.onlyFriends(with)) {
			return nil
		}
		kind = MomentMet
	} else if b.didToday(who, with, did) {
		return nil
	}
	return b.record(&Entry{Why: whyMoment, Who: who, Moments: []Moment{{Kind: kind, Who: who, With: with, Place: place, Did: did}}})
}

// Know tells whether anything has happened between two.
func (b *Book) Know(who, other string) bool { return b.state.Pairs[pairOf(who, other)] != nil }

// Recall finds the latest thing from before that somebody was not reminded of yet, and
// remembers that it now was. Whoever was reminded since then is not reminded again.
// That two have met is only worth telling while there is nothing else.
func (b *Book) Recall(who, other string, before time.Time) (*Moment, error) {
	p := b.state.Pairs[pairOf(who, other)]
	if p == nil || !p.Recalled[who].Before(before) {
		return nil, nil
	}
	for _, m := range slices.Backward(p.Moments) {
		if m.Time.Before(before) && !slices.Contains(m.Told, who) && (m.Kind != MomentMet || len(p.Moments) == 1) {
			return &m, b.record(&Entry{Why: whyTold, Who: who, Told: &Told{other, m.N}})
		}
	}
	return nil, nil
}
