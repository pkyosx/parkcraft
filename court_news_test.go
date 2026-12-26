package main

import (
	"slices"
	"testing"
	"time"
)

const courtHeard = "派出所有一場公開開庭"

// courtSays checks what the court tells everybody. Gatherings come and go by the time of the day.
func (p *park) courtSays(t *testing.T, when string, want ...string) {
	t.Helper()
	p.tell(2 * time.Second)
	var shown []string
	for _, e := range p.bulletins.current() {
		if slices.Contains([]string{verdictNews, clearedNews, hearingNews}, e.Kind) {
			shown = append(shown, e.Text)
		}
	}
	if !slices.Equal(shown, want) {
		t.Errorf("%s: %q, not %q", when, shown, want)
	}
}

func (p *park) turn(t *testing.T, id string, on bool) {
	t.Helper()
	if err := p.controls.setOpen(id, on); err != nil {
		t.Fatal(err)
	}
}

func openCourtNews(t *testing.T) (*park, map[string]string) {
	t.Helper()
	p := openPark(t, t.TempDir())
	p.at(12, 0)
	p.issue(t, "one", "model-a")
	tokens := p.judges(t)
	p.newsOn(t)
	return p, tokens
}

func TestCourtNewsHearing(t *testing.T) {
	charged := func(t *testing.T) (*park, map[string]string, string) {
		p, tokens := openCourtNews(t)
		p.turn(t, hearingSwitch, true)
		id := p.accuse(t, "one", "a")
		p.hears(t, tokens, prosecutePost, "charge", false)
		p.courtSays(t, "charged", courtHeard)
		return p, tokens, id
	}
	t.Run("until the verdict", func(t *testing.T) {
		p, tokens, _ := charged(t)
		p.clock = p.clock.Add(hearingWait + hearingSpeak)
		p.courtSays(t, "the judge reads", courtHeard)
		p.hears(t, tokens, trialPost, "guilty", false)
		p.courtSays(t, "found guilty", courtHeard)
		p.clock = p.clock.Add(hearingJudge)
		p.courtSays(t, "the hearing is over")
	})
	t.Run("decided before it starts", func(t *testing.T) {
		p, _, id := charged(t)
		if _, err := p.court.decide(id, "guilty", "override", "Alice"); err != nil {
			t.Fatal(err)
		}
		p.courtSays(t, "no hearing any more")
	})
	t.Run("called off", func(t *testing.T) {
		p, _, id := charged(t)
		if _, err := p.court.decide(id, "free", "", "Alice"); err != nil {
			t.Fatal(err)
		}
		p.courtSays(t, "let go")
	})
	t.Run("overturned after the verdict", func(t *testing.T) {
		p, _, id := charged(t)
		if _, err := p.court.decide(id, "guilty", "override", "Alice"); err != nil {
			t.Fatal(err)
		}
		if _, err := p.court.decide(id, "free", "", "Alice"); err != nil {
			t.Fatal(err)
		}
		p.courtSays(t, "overturned")
	})
	t.Run("hearings are switched off", func(t *testing.T) {
		p, _, _ := charged(t)
		p.turn(t, hearingSwitch, false)
		p.courtSays(t, "off")
	})
}
