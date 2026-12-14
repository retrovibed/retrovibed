package wireguardx

import (
	"context"
	"time"
)

type resolver interface {
	LookupHost(ctx context.Context, host string) (addrs []string, err error)
}

func HealthCheckDNS(r resolver, fqdn string) healthcheck {
	return func() (time.Duration, error) {
		_, err := r.LookupHost(context.Background(), fqdn)
		return 0, err
	}
}
