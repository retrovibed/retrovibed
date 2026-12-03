package eq

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egdaemon/eq/eqpb"
	"google.golang.org/protobuf/proto"
)

// entry is a message read from the log that has not been acknowledged.
type entry struct {
	id       ID
	at       time.Time
	attempts uint32
	inflight bool
	index    int
}

// schedule of pending entries ordered by when they are (re)delivered, then by id.
type schedule []*entry

func (s schedule) Len() int { return len(s) }
func (s schedule) Less(i, j int) bool {
	if s[i].at.Equal(s[j].at) {
		return s[i].id.Compare(s[j].id) < 0
	}
	return s[i].at.Before(s[j].at)
}
func (s schedule) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
	s[i].index, s[j].index = i, j
}
func (s *schedule) Push(x any) {
	e := x.(*entry)
	e.index = len(*s)
	*s = append(*s, e)
}
func (s *schedule) Pop() any {
	old := *s
	e := old[len(old)-1]
	old[len(old)-1] = nil
	*s = old[:len(old)-1]
	e.index = -1
	return e
}

type peeked struct {
	rec  record
	size int64
}

// channel is an independent cursor over a topic. every message of the topic is delivered to
// each channel, and to one of the channel's subscribers at a time.
type channel struct {
	t     *topic
	name  string
	path  string
	flush time.Duration

	mu      sync.Mutex
	window  int64
	offsets []int64
	peeked  []*peeked
	// sizes is scratch space for the sizes of the window being read.
	sizes   []int64
	pending map[ID]*entry
	queue   schedule
	// changed notifies waiters of messages requeued and the channel closing.
	changed signal
	dirty   bool
	closed  bool

	flushmu sync.Mutex
	stop    chan struct{}
	stopped chan struct{}
}

func channelpath(dir, name string) string {
	return filepath.Join(dir, "c", EncodedID(name)+".db")
}

func openchannel(t *topic, name string) (*channel, error) {
	if name == "" {
		return nil, fmt.Errorf("%w: channel name is required", ErrInvalid)
	}

	c := &channel{
		t:       t,
		name:    name,
		path:    channelpath(t.dir, name),
		flush:   t.flush,
		pending: make(map[ID]*entry),
		stop:    make(chan struct{}),
		stopped: make(chan struct{}),
	}

	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return nil, err
	}

	if err := c.load(); err != nil {
		return nil, fmt.Errorf("channel %q of topic %q: %w", name, t.name, err)
	}

	go c.flusher()

	return c, nil
}

// load the channel's state, the caller must hold the topic's mu.
//
// unless every message is fsynced the logs may have lost messages the channel had already read
// when the operating system crashed. positions beyond the recovered logs are clamped to their end,
// and pending messages that no longer exist are dropped, so the channel never reads from the middle of a record.
func (c *channel) load() error {
	encoded, err := os.ReadFile(c.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	state := &eqpb.ChannelState{}
	if err := proto.Unmarshal(encoded, state); err != nil {
		return err
	}

	c.window = state.WindowMs
	c.offsets = state.Offsets
	for b := range c.offsets {
		c.offsets[b] = min(c.offsets[b], c.t.recoveredsize(segkey{window: c.window, bucket: uint8(b)}))
	}

	now := time.Now()
	for _, p := range state.Pending {
		e := &entry{id: IDFromBytes(p.Id), at: time.Unix(0, p.AtNs), attempts: p.Attempts}
		if e.id.Offset() >= c.t.recoveredsize(segkey{window: e.id.windowms(), bucket: e.id.Bucket()}) {
			c.dirty = true
			continue
		}

		// nobody holds a message delivered before a restart, it is delivered again right away.
		if p.Inflight {
			e.at = now
		}
		c.pending[e.id] = e
		heap.Push(&c.queue, e)
	}

	return nil
}

func (c *channel) snapshot() *eqpb.ChannelState {
	state := &eqpb.ChannelState{
		WindowMs: c.window,
		Offsets:  append([]int64(nil), c.offsets...),
		Pending:  make([]*eqpb.Pending, 0, len(c.queue)),
	}

	for _, e := range c.queue {
		state.Pending = append(state.Pending, &eqpb.Pending{
			Id:       e.id.Bytes(),
			AtNs:     e.at.UnixNano(),
			Attempts: e.attempts,
			Inflight: e.inflight,
		})
	}

	return state
}

// sync writes the channel's state to disk if it changed.
func (c *channel) sync() error {
	c.flushmu.Lock()
	defer c.flushmu.Unlock()

	c.mu.Lock()
	if !c.dirty {
		c.mu.Unlock()
		return nil
	}
	state := c.snapshot()
	c.dirty = false
	c.mu.Unlock()

	encoded, err := proto.Marshal(state)
	if err == nil {
		err = writeatomic(c.path, encoded)
	}

	if err != nil {
		c.mu.Lock()
		c.dirty = true
		c.mu.Unlock()
	}

	return err
}

func (c *channel) flusher() {
	defer close(c.stopped)

	ticker := time.NewTicker(c.flush)
	defer ticker.Stop()

	for {
		select {
		case <-c.stop:
			return
		case <-ticker.C:
			// failures leave the channel dirty, it is retried on the next tick.
			_ = c.sync()
		}
	}
}

// wake waiters for the channel, the caller must hold mu.
func (c *channel) wake() {
	c.changed.notify()
}

func (c *channel) message(id ID, rec record, attempts uint32) Message {
	return Message{
		ID:       id,
		Topic:    c.t.name,
		Ts:       time.Unix(0, rec.ts).UTC(),
		Body:     rec.body,
		Attempts: attempts,
	}
}

// next blocks until a message is ready for delivery, the message is in flight once returned:
// it is delivered again unless it is acknowledged before the topic's inflight timeout. the timer
// is owned by the caller and reused across calls to wait for delayed and expired messages.
func (c *channel) next(ctx context.Context, timer *time.Timer) (Message, error) {
	for {
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return Message{}, ErrTopicClosed
		}

		// observed before checking for messages, so an append after the check isn't missed.
		seen, timeout := c.t.observe()
		now := time.Now()

		if len(c.queue) > 0 && !c.queue[0].at.After(now) {
			e := c.queue[0]
			rec, err := c.t.readid(e.id)
			if err != nil {
				c.mu.Unlock()
				return Message{}, err
			}

			e.attempts++
			e.inflight = true
			e.at = now.Add(timeout)
			heap.Fix(&c.queue, e.index)
			c.dirty = true
			c.mu.Unlock()
			return c.message(e.id, rec, e.attempts), nil
		}

		id, rec, ok, err := c.advance()
		if err != nil {
			c.mu.Unlock()
			return Message{}, err
		}

		if ok {
			e := &entry{id: id, at: time.Unix(0, rec.ts+rec.delay)}
			if e.at.After(now) {
				c.pending[id] = e
				heap.Push(&c.queue, e)
				c.mu.Unlock()
				continue
			}

			e.attempts, e.inflight, e.at = 1, true, now.Add(timeout)
			c.pending[id] = e
			heap.Push(&c.queue, e)
			c.mu.Unlock()
			return c.message(id, rec, e.attempts), nil
		}

		remote, ok := c.t.appended(seen)
		if !ok {
			c.mu.Unlock()
			continue
		}

		// mu has been held since checking the channel, nothing can have changed it.
		local, _ := c.changed.wait(c.changed.seq)

		wait := time.Hour
		if len(c.queue) > 0 {
			wait = c.queue[0].at.Sub(now)
		}
		timer.Reset(wait)
		c.mu.Unlock()

		select {
		case <-ctx.Done():
			return Message{}, context.Cause(ctx)
		case <-c.t.done:
			return Message{}, ErrTopicClosed
		case <-local:
		case <-remote:
		case <-timer.C:
		}
	}
}

// advance reads the next record of the log, ok is false when the channel has read everything
// that has been published. the caller must hold mu.
func (c *channel) advance() (id ID, rec record, ok bool, err error) {
	for {
		c.sizes = c.t.segment(c.window, c.sizes)
		sizes := c.sizes

		best := -1
		for b, size := range sizes {
			if len(c.offsets) <= b {
				c.offsets = append(c.offsets, make([]int64, b+1-len(c.offsets))...)
			}
			if len(c.peeked) <= b {
				c.peeked = append(c.peeked, make([]*peeked, b+1-len(c.peeked))...)
			}

			if c.offsets[b] >= size {
				continue
			}

			if c.peeked[b] == nil {
				rec, n, err := c.t.read(segkey{window: c.window, bucket: uint8(b)}, c.offsets[b])
				if err != nil {
					return id, record{}, false, err
				}
				c.peeked[b] = &peeked{rec: rec, size: n}
			}

			if best == -1 || c.peeked[b].rec.ts < c.peeked[best].rec.ts {
				best = b
			}
		}

		if best >= 0 {
			p := c.peeked[best]
			id = NewID(windowID(c.window), uint8(best), c.offsets[best])
			c.offsets[best] += p.size
			c.peeked[best] = nil
			c.dirty = true
			return id, p.rec, true, nil
		}

		next, found := c.t.after(c.window)
		if !found {
			return id, record{}, false, nil
		}

		// the window is complete now that it has a successor, make sure nothing was appended
		// to it since its sizes were read.
		if c.sizes = c.t.segment(c.window, c.sizes); exhausted(c.offsets, c.sizes) {
			c.window, c.offsets, c.peeked = next, nil, nil
			c.dirty = true
		}
	}
}

func exhausted(offsets, sizes []int64) bool {
	for b, size := range sizes {
		if b >= len(offsets) || offsets[b] < size {
			return false
		}
	}

	return true
}

// ack the in flight message, it will not be delivered again.
func (c *channel) ack(id ID) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.pending[id]
	if !ok || !e.inflight {
		return fmt.Errorf("%w: message %s is not in flight", ErrNotFound, id)
	}

	heap.Remove(&c.queue, e.index)
	delete(c.pending, id)
	c.dirty = true
	return nil
}

// requeue the in flight message, it is delivered again after the delay.
func (c *channel) requeue(id ID, delay time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.pending[id]
	if !ok || !e.inflight {
		return fmt.Errorf("%w: message %s is not in flight", ErrNotFound, id)
	}

	e.inflight = false
	e.at = time.Now().Add(delay)
	heap.Fix(&c.queue, e.index)
	c.dirty = true
	c.wake()
	return nil
}

// depth is the number of messages read from the log that haven't been acknowledged.
func (c *channel) depth() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.pending)
}

func (c *channel) close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.wake()
	c.mu.Unlock()

	close(c.stop)
	<-c.stopped

	return c.sync()
}
