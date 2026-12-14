package dnscache

import (
	"context"
	"time"
)

// AdaptedResolver adapts a resolver that cannot report the ttl of the dns records (net.Resolver for example)
// to an Endpoint, every answer is given ttl.
func AdaptedResolver(ttl time.Duration, r Resolver) Endpoint {
	return adaptedResolver{Resolver: r, ttl: ttl}
}

type adaptedResolver struct {
	Resolver
	ttl time.Duration
}

func (t adaptedResolver) LookupHost(ctx context.Context, host string) ([]string, time.Duration, error) {
	addrs, err := t.Resolver.LookupHost(ctx, host)
	return addrs, t.ttl, err
}
