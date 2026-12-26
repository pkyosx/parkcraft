package main

import (
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"
)

// Viewers may say what they think while a hearing is on. It is only shown afterwards: no
// officer ever gets any of it, so a crowd can change a number on a page and no verdict.
const (
	opinionSwitch = "court-opinions"
	// fewOpinions is the least that is shown as numbers.
	fewOpinions = 5
	// perHousehold is how many browsers count for one network.
	perHousehold = 3
	mostOpinions = 5000
)

var (
	errNoOpinions  = errors.New("nobody can say what they think about this case now")
	opinionEach    = Pace{Rate: 1, Burst: 5}
	opinionsOrigin = Pace{Rate: 5, Burst: 30}
)

// Opinions are the numbers in the end. They stay with the trial.
type Opinions struct {
	Guilty    int `json:"guilty"`
	NotGuilty int `json:"not_guilty"`
}

// PublicOpinions is what the page gets. The numbers come with the verdict.
type PublicOpinions struct {
	Open bool `json:"open"`
	// Few is true if there were too few for numbers.
	Few bool `json:"few,omitempty"`
	*Opinions
}

// ballot lives in memory and only until it is counted. The secret makes the marks in it
// worthless afterwards, and different for each case.
type ballot struct {
	secret string
	// homes has the browsers that count for each network, and said what they think.
	homes map[string][]string
	said  map[string]string
}

func (b *ballot) add(viewer, origin, opinion string) {
	who, home := hashOf(b.secret+"viewer"+viewer), hashOf(b.secret+"home"+householdOf(origin))
	if b.said[who] == "" {
		// Nobody is told that they do not count: that would tell others about a network.
		if len(b.homes[home]) >= perHousehold || len(b.said) >= mostOpinions {
			return
		}
		b.homes[home] = append(b.homes[home], who)
	}
	b.said[who] = opinion
}

func (b *ballot) count() *Opinions {
	total := &Opinions{}
	if b == nil {
		return total
	}
	for _, opinion := range b.said {
		if opinion == "guilty" {
			total.Guilty++
		} else {
			total.NotGuilty++
		}
	}
	return total
}

// asksViewers tells whether viewers are asked at a step. The judge does not wait for them, so it
// ends with the verdict.
func asksViewers(step string) bool { return step == atCrime || step == atJudging }

// think takes the opinion of a viewer. The answer is the same whether it counts or not.
func (c *tribunal) think(id, viewer, origin, opinion string) error {
	if !slices.Contains(courtAnswers[askVerdict], opinion) {
		return errors.New("send guilty or not_guilty")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	t, known := c.find(id)
	if !known || !c.public() || !c.listens() || t.Hearing == nil || !t.Hearing.Listens {
		return errNoOpinions
	}
	if step, _ := t.step(now); !asksViewers(step) {
		return errNoOpinions
	}
	if wait := max(c.thinkers.wait(viewer, 1, opinionEach, now), c.crowds.wait(origin, 1, opinionsOrigin, now)); wait > 0 {
		return slowDown{wait}
	}
	c.thinkers.take(viewer, 1, opinionEach, now)
	c.crowds.take(origin, 1, opinionsOrigin, now)
	if c.ballots[id] == nil {
		c.ballots[id] = &ballot{secret: crand.Text(), homes: map[string][]string{}, said: map[string]string{}}
	}
	c.ballots[id].add(viewer, origin, opinion)
	return nil
}

// tidyOpinions drops the ballots that were counted or are not needed. The lock is held.
func (c *tribunal) tidyOpinions(now time.Time) {
	c.thinkers.clear(opinionEach, now)
	c.crowds.clear(opinionsOrigin, now)
	for id := range c.ballots {
		if t, known := c.find(id); !known || t.Hearing == nil || t.Hearing.Opinions != nil || !t.Hearing.Ended.IsZero() {
			delete(c.ballots, id)
		}
	}
}

// counted tells when the numbers became public, which is with the last decision.
func (t Lawsuit) counted() (time.Time, bool) {
	return t.Closed, t.Hearing.Opinions != nil && t.Outcome != "" && t.Stage == atEnd
}

// opinions answers what is public.
func (c *tribunal) opinions(t Lawsuit, step string) *PublicOpinions {
	if !t.Hearing.Listens || step == toBeHeard || step == noHearing {
		return nil
	}
	report := &PublicOpinions{Open: c.listens() && asksViewers(step)}
	got := t.Hearing.Opinions
	if _, public := t.counted(); public && step == atResult {
		if report.Few = got.Guilty+got.NotGuilty < fewOpinions; !report.Few {
			report.Opinions = got
		}
	}
	return report
}

func (s *Stage) opinionRoute(mux *http.ServeMux) {
	court := s.arena.resort.court
	mux.Handle("POST /api/court/hearings/{case}/opinion", fromViewer(256, func(w http.ResponseWriter, req *http.Request, body []byte) {
		var input struct{ Opinion string }
		if err := json.Unmarshal(body, &input); err != nil {
			refuseViewer(w, err)
			return
		}
		// Before play, which keeps the address.
		if !court.public() || !court.listens() {
			refuseViewer(w, errNoOpinions)
			return
		}
		viewer, err := s.viewers.play(w, req)
		if err == nil {
			var origin string
			if origin, _, err = originOf(req); err == nil {
				err = court.think(req.PathValue("case"), viewer, origin, input.Opinion)
			}
		}
		if err != nil {
			refuseViewer(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]string{"mine": input.Opinion})
	}))
}
