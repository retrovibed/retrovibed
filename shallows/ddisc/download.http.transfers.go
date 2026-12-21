package ddisc

import (
	"context"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

// progressInterval is the shortest time between two wakeups of the clients watching a transfer.
const progressInterval = 30 * time.Millisecond

// Transfers owns the downloads running on behalf of clients that may come and
// go. a transfer runs once per key no matter how many clients watch it, and keeps
// running when they leave, the next client to ask joins what is already running.
type Transfers struct {
	mu     sync.Mutex
	active map[string]*Transfer
}

func NewTransfers() *Transfers {
	return &Transfers{active: make(map[string]*Transfer)}
}

// Join returns the transfer running for key, starting run when there is none. run is
// given the transfer as its dst, which counts the bytes written to it. partial is how many
// bytes a previous attempt already holds, they count as downloaded. the context run
// receives keeps the values of ctx but is not cancelled with it, a client leaving does
// not stop the transfer.
func (t *Transfers) Join(ctx context.Context, key string, partial uint64, run func(ctx context.Context, dst io.Writer) error) *Transfer {
	t.mu.Lock()
	defer t.mu.Unlock()

	if x, ok := t.active[key]; ok {
		return x
	}

	x := &Transfer{
		limit: rate.NewLimiter(rate.Every(progressInterval), 1),
		done:  make(chan struct{}),
	}
	x.cond = sync.NewCond(&x.mu)
	x.downloaded.Store(partial)
	t.active[key] = x

	go func() {
		err := run(context.WithoutCancel(ctx), x)

		// leave the registry before announcing completion so a client reacting
		// to it by asking again starts a new transfer instead of joining the finished one.
		t.mu.Lock()
		delete(t.active, key)
		t.mu.Unlock()

		x.finish(err)
	}()

	return x
}

// Get returns the transfer running for key, nil when there is none.
func (t *Transfers) Get(key string) *Transfer {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.active[key]
}

// Transfer is a download in flight. it is the io.Writer the downloaded bytes are
// copied into, and what clients watch to follow the progress.
type Transfer struct {
	downloaded atomic.Uint64
	limit      *rate.Limiter

	mu   sync.Mutex
	cond *sync.Cond    // wakes the clients in Wait.
	done chan struct{} // closed once the transfer ended.
	err  error         // written once before done is closed, nil when it completed.
}

func (t *Transfer) Write(p []byte) (int, error) {
	t.downloaded.Add(uint64(len(p)))

	// writes arrive far faster than a client can use, only wake them every so often.
	if t.limit.Allow() {
		t.wake()
	}

	return len(p), nil
}

func (t *Transfer) wake() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.cond.Broadcast()
}

func (t *Transfer) finish(err error) {
	t.err = err
	close(t.done)

	// always announce the end so the last bytes are never left unreported.
	t.wake()
}

// Downloaded is how many bytes have been transferred so far.
func (t *Transfer) Downloaded() uint64 {
	return t.downloaded.Load()
}

// Done is closed when the transfer ended, successfully or not, see Err.
func (t *Transfer) Done() <-chan struct{} {
	return t.done
}

// Err is why the transfer failed, nil when it completed. only valid once Done is closed.
func (t *Transfer) Err() error {
	return t.err
}

func (t *Transfer) ended() bool {
	select {
	case <-t.done:
		return true
	default:
		return false
	}
}

// Wait blocks until more than seen bytes were downloaded, the transfer ended, or ctx is
// done, and returns how many bytes were downloaded by then.
func (t *Transfer) Wait(ctx context.Context, seen uint64) uint64 {
	stop := context.AfterFunc(ctx, t.wake)
	defer stop()

	t.mu.Lock()
	defer t.mu.Unlock()

	for t.downloaded.Load() == seen && ctx.Err() == nil && !t.ended() {
		t.cond.Wait()
	}

	return t.downloaded.Load()
}
