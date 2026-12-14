package dnscache

import (
	"net"
	"time"

	"github.com/miekg/dns"
)

const resolvconf = "/etc/resolv.conf"

// System resolves hosts with the nameservers of the system, read once from /etc/resolv.conf, so the
// ttl of the dns records is available. systems without a usable resolv.conf (windows) fall back to the net.DefaultResolver,
// which cannot report the ttl, answers are cached for fallbackttl.
func System(fallbackttl time.Duration) Endpoint {
	cfg, err := dns.ClientConfigFromFile(resolvconf)
	if err != nil || len(cfg.Servers) == 0 {
		return AdaptedResolver(fallbackttl, net.DefaultResolver)
	}

	servers := make([]string, 0, len(cfg.Servers))
	for _, s := range cfg.Servers {
		servers = append(servers, net.JoinHostPort(s, cfg.Port))
	}

	return NewDNS(&net.Dialer{}, servers)
}
