package wireguardx

import (
	"context"
	"log"
	"time"
)

type resolver interface {
	LookupHost(ctx context.Context, host string) (addrs []string, err error)
}

func HealthCheckDNS(r resolver, fqdn string) healthcheck {
	return func() (time.Duration, error) {
		log.Println("running dns health check", fqdn)
		_, err := r.LookupHost(context.Background(), fqdn)
		return 5 * time.Minute, err
	}
}
