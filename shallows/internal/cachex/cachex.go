package cachex

import (
	"sync"
	"sync/atomic"
	"time"
)

// Cached provides read access to a value which may be refreshed behind the scenes.
type Cached[T any] interface {
	Load() T
}

// Static is a Cached that always returns the same value.
type Static[T any] struct {
	v T
}

// NewStatic returns a Cached that always returns v.
func NewStatic[T any](v T) Static[T] {
	return Static[T]{v: v}
}

func (t Static[T]) Load() T {
	return t.v
}

// Ptr is a swappable Cached, mirrors dnscache.ProxyPtr.
// returns the zero value until a delegate is stored.
type Ptr[T any] struct {
	delegate atomic.Pointer[Cached[T]]
}

func (t *Ptr[T]) Store(c Cached[T]) {
	t.delegate.Store(&c)
}

func (t *Ptr[T]) Load() (zero T) {
	if d := t.delegate.Load(); d != nil {
		return (*d).Load()
	}

	return zero
}

// TTL returns a Cached which calls refresh with the previous value to replace it once the ttl has elapsed.
// the first Load always calls refresh, with the zero value.
func TTL[T any](ttl time.Duration, refresh func(prev T) T) Cached[T] {
	return &cachedTTL[T]{ttl: ttl, refresh: refresh}
}

type cachedTTL[T any] struct {
	ttl     time.Duration
	refresh func(prev T) T
	lock    sync.Mutex
	expires time.Time
	value   T
}

func (t *cachedTTL[T]) Load() T {
	t.lock.Lock()
	defer t.lock.Unlock()

	if now := time.Now(); now.After(t.expires) {
		t.value, t.expires = t.refresh(t.value), now.Add(t.ttl)
	}

	return t.value
}
