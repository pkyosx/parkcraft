package main

import "sync"

// readers lets every credential have one read at a time. A new one ends the one
// before it.
type readers struct {
	mu sync.Mutex
	on map[string]chan struct{}
}

func (r *readers) begin(who string) chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	if before := r.on[who]; before != nil {
		close(before)
	}
	replaced := make(chan struct{})
	r.on[who] = replaced
	return replaced
}

func (r *readers) end(who string, mine chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.on[who] == mine {
		delete(r.on, who)
	}
}

// stop ends the read of one reader, or all of them if who is empty.
func (r *readers) stop(who string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, reading := range r.on {
		if who == "" || id == who {
			close(reading)
			delete(r.on, id)
		}
	}
}
