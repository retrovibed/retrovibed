package eq

// signal is a broadcast to goroutines waiting for a change. it is guarded by its owner's mutex.
//
// notifying is O(1) and allocates nothing unless someone is waiting: the channel waiters block on
// is only created when the first of them goes to sleep, and is shared by all of them. under load,
// when waiters always find work, it is never created at all.
type signal struct {
	// seq counts notifications, waiters compare it with what they observed before checking for work.
	seq uint64
	c   chan struct{}
}

// notify waiters of a change.
func (t *signal) notify() {
	t.seq++
	if t.c != nil {
		close(t.c)
		t.c = nil
	}
}

// wait returns a channel closed by the next notification. ok is false, and there is nothing to wait
// for, when a notification happened since seen was observed.
func (t *signal) wait(seen uint64) (_ <-chan struct{}, ok bool) {
	if t.seq != seen {
		return nil, false
	}

	if t.c == nil {
		t.c = make(chan struct{})
	}

	return t.c, true
}
