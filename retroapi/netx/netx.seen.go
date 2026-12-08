package netx

import (
	"sync"
	"time"
)

// Seen remembers keys, ie. addresses, for a while so the first time one is seen can be told apart from the rest.
// It is the flows filter behind a lock, sloppy in the same way: a key is forgotten after between 1 and 2 ttls
// and a false positive reports a new key as already seen, a seen key is never reported as new within its ttl.
type Seen struct {
	mu sync.Mutex
	f  *flows
}

// NewSeen remembers up to capacity keys per generation of the filter, with the false positive rate of fp.
func NewSeen(capacity uint, fp float64, ttl time.Duration) *Seen {
	return &Seen{f: newFlows(capacity, fp, ttl)}
}

// Fresh is true the first time key is seen within the ttl, and remembers it. Safe for concurrent use.
func (t *Seen) Fresh(key []byte) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.f.known(key) {
		return false
	}

	t.f.remember(key)
	return true
}
