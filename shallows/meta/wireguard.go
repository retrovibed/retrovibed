package meta

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/squirrelx"
)

type WireguardRing uint32

const (
	WireguardRingUnspecified WireguardRing = iota
	WireguardRingDistribution
	WireguardRingSocial
	WireguardRingMax
)

func WireguardSearch(ctx context.Context, q sqlx.Queryer, b squirrel.SelectBuilder) WireguardScanner {
	return NewWireguardScannerStatic(b.RunWith(q).QueryContext(ctx))
}

func WireguardSearchBuilder() squirrel.SelectBuilder {
	return squirrelx.PSQL.Select(sqlx.Columns(WireguardScannerStaticColumns)...).From("meta_wireguard")
}

func WireguardOptionDescription(s string) func(*Wireguard) {
	return func(w *Wireguard) {
		w.Description = s
	}
}

func WireguardOptionAutoID(w *Wireguard) {
	w.ID = uuidx.NewV4().String()
}

func WireguardOptionDistribution(w *Wireguard) {
	w.Nettype = uint32(WireguardRingDistribution)
}

func WireguardOptionDNSRateLimit(n uint32) func(*Wireguard) {
	return func(w *Wireguard) {
		w.RateLimitDNS = n
	}
}

func WireguardOptionOutboundRateLimit(n uint32) func(*Wireguard) {
	return func(w *Wireguard) {
		w.RateLimitOutbound = n
	}
}

func WireguardOptionInboundRateLimit(n uint32) func(*Wireguard) {
	return func(w *Wireguard) {
		w.RateLimitInbound = n
	}
}

func WireguardOptionAutohealExpiry(d time.Duration) func(*Wireguard) {
	return func(w *Wireguard) {
		w.AutohealExpiry = int64(d)
	}
}

func WireguardOptionAutohealMax(d time.Duration) func(*Wireguard) {
	return func(w *Wireguard) {
		w.AutohealMax = int64(d)
	}
}

func WireguardOptionDHT(enabled bool) func(*Wireguard) {
	return func(w *Wireguard) {
		w.Dht = enabled
	}
}

func WireguardOptionTestDefauts(w *Wireguard) {
	w.ID = uuidx.NewV4().String()
	w.Nettype = w.Nettype % uint32(WireguardRingMax)
}

func NewWireguard(uid string, options ...func(*Wireguard)) Wireguard {
	return langx.Clone(Wireguard{
		ID:          uid,
		Description: "",
		Nettype:     uint32(WireguardRingUnspecified),
		Dht:         true,
	}, options...)
}
