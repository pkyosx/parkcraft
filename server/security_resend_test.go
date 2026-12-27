package main

import (
	"fmt"
	"testing"
)

// While the server's command has stopped the review, pending programs play and rejected
// ones do not. Sending one again must not be a way around that.
func TestSecurityResendWhileStopped(t *testing.T) {
	c := openDesk(t)
	r, token := c.park.reviewer(t), c.issue(t, "one", "model-a")
	c.act(t, "reviews/open", "", 200)
	c.upload(t, token, "reversi", "", variant(1))
	r.answer(t, rejection(r.next(t)), 200)
	plays := func() bool {
		script, err := c.Resort.arena.find("one-reversi@1")
		if err != nil {
			t.Fatal(err)
		}
		return c.Resort.reviews.allows(script)
	}
	c.Resort.reviews.mu.Lock()
	c.Resort.reviews.state.Stopped = true
	c.Resort.reviews.mu.Unlock()
	if plays() {
		t.Fatal("a rejected program plays before it is sent again")
	}
	code := c.send("POST", "reviews/resend", fmt.Sprintf(`{"avatar":"one-reversi","version":1,"sha256":%q}`, sumOf(variant(1))), nil).Code
	if plays() {
		t.Errorf("a rejected program plays after it was sent again (answer %d), and nobody approved it", code)
	}
}
