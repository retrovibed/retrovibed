// Package dnscache caches DNS lookups
package dnscache

import (
	"container/heap"
	"context"
	"net"
	"sync"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/debugx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/netx"
	"golang.org/x/time/rate"
)

// Resolver resolves hosts, the same shape as net.Resolver.LookupHost.
type Resolver interface {
	LookupHost(ctx context.Context, host string) (addrs []string, err error)
}

// Endpoint resolves hosts and reports how long the answer may be cached, the ttl of the dns records.
// see AdaptedResolver for resolvers that cannot report the ttl.
type Endpoint interface {
	LookupHost(ctx context.Context, host string) (addrs []string, ttl time.Duration, err error)
}

func AutoProxyResolver() *ProxyPtr {
	return &ProxyPtr{_delegate: New(System(10 * time.Minute))}
}

type ProxyPtr struct {
	mu        sync.RWMutex
	_delegate Resolver
}

func (t *ProxyPtr) Store(c Resolver) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t._delegate = c
}

func (t *ProxyPtr) LookupHost(ctx context.Context, host string) (addrs []string, err error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t._delegate.LookupHost(ctx, host)
}

type Cache struct {
	endpoint Endpoint
	// max bounds the cache, the records expiring soonest are evicted first.
	max     int
	limiter *rate.Limiter
	lock    sync.RWMutex
	cache   map[string]record
	expiry  expiryheap
}

type record struct {
	expired   time.Time
	addresses []string
}

// New caches the answers of e for the ttl it reports, see AdaptedResolver for resolvers that don't.
func New(e Endpoint, options ...func(*Cache)) *Cache {
	return new(langx.Clone(Cache{
		endpoint: e,
		max:      256,
		limiter:  rate.NewLimiter(rate.Inf, 0),
		cache:    make(map[string]record, 128),
	}, options...))
}

func CacheOptionLimiter(l *rate.Limiter) func(*Cache) {
	return func(c *Cache) {
		c.limiter = l
	}
}

// CacheOptionRateLimit sets the limiter from a uint32 events-per-second value.
// A value of 0 is treated as infinite (no limiting).
func CacheOptionRateLimit(n uint32) func(*Cache) {
	return func(c *Cache) {
		if n == 0 {
			c.limiter = rate.NewLimiter(rate.Inf, 0)
		} else {
			c.limiter = rate.NewLimiter(rate.Limit(n), 1)
		}
	}
}

// LookupHost returns the addresses of host, answers are cached for the ttl of the endpoint.
func (t *Cache) LookupHost(ctx context.Context, host string) (addrs []string, err error) {
	t.lock.RLock()
	ts := time.Now()
	cached, ok := t.cache[host]
	t.lock.RUnlock()

	if ok && cached.expired.After(ts) {
		return cached.addresses, nil
	}

	if err = t.limiter.Wait(ctx); err != nil {
		return nil, err
	}

	t.lock.Lock()
	defer t.lock.Unlock()

	cached, ok = t.cache[host]
	if ok && cached.expired.After(ts) {
		return cached.addresses, nil
	}

	defer debugx.Println("------ cache miss", host, ts, ">", ok, t.limiter.Limit())

	ips, ttl, err := t.endpoint.LookupHost(ctx, host)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	// drop everything that has expired, the root of the heap is always the soonest.
	// this includes the previous record of host, we only get here when it was missing or expired.
	for len(t.expiry) > 0 && !t.expiry[0].expired.After(now) {
		delete(t.cache, heap.Pop(&t.expiry).(expiry).host)
	}

	// still full of live records, make room by evicting the ones closest to expiring.
	for len(t.expiry) >= t.max {
		delete(t.cache, heap.Pop(&t.expiry).(expiry).host)
	}

	expired := now.Add(ttl)
	t.cache[host] = record{expired: expired, addresses: ips}
	heap.Push(&t.expiry, expiry{host: host, expired: expired})

	return ips, nil
}

func NewDialer(r Resolver, d netx.Dialer) Dialer {
	return Dialer{Resolver: r, Dialer: d}
}

type Dialer struct {
	Resolver
	netx.Dialer
}

func (t Dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}

	addrs, err := t.LookupHost(ctx, host)
	if err != nil {
		return nil, err
	}

	return t.Dialer.DialContext(ctx, network, net.JoinHostPort(langx.FirstNonZero(addrs...), port))
}
