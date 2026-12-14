package dnscache

import (
	"context"
	"errors"
	"math"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/miekg/dns"
	"github.com/retrovibed/retrovibed/shallows/internal/netx"
)

// DNS resolves hosts with plain dns, the queries are sent in the clear to the servers.
// connections are made with the dialer so the queries can be sent through a tunnel, *net.Dialer works for the system network.
type DNS struct {
	dialer  netx.Dialer
	servers []string
	// udpsize is the largest udp response we advertise, the default avoids fragmentation, see dnsflagday 2020.
	udpsize uint16
	// kinds are the record types queried, a host is resolved to the addresses of all of them.
	kinds []uint16
}

// DNSOptionKinds sets the record types queried, dns.TypeA and dns.TypeAAAA. defaults to both.
// restrict it to the address families the network can reach, no kinds resolves nothing.
func DNSOptionKinds(kinds ...uint16) func(*DNS) {
	return func(t *DNS) {
		t.kinds = kinds
	}
}

// DNSOptionInterfaces restricts the record types queried to the address families of the interface addresses,
// ipv4 addresses query dns.TypeA and ipv6 addresses dns.TypeAAAA. no addresses resolves nothing.
func DNSOptionInterfaces(addrs ...netip.Prefix) func(*DNS) {
	return func(t *DNS) {
		t.kinds = nil
		if slices.ContainsFunc(addrs, func(p netip.Prefix) bool { return p.Addr().Is4() }) {
			t.kinds = append(t.kinds, dns.TypeA)
		}
		if slices.ContainsFunc(addrs, func(p netip.Prefix) bool { return p.Addr().Is6() }) {
			t.kinds = append(t.kinds, dns.TypeAAAA)
		}
	}
}

// NewDNS resolves hosts using the servers in order, each a host or host:port, the port defaults to 53.
func NewDNS(d netx.Dialer, servers []string, options ...func(*DNS)) DNS {
	addrs := make([]string, 0, len(servers))
	for _, s := range servers {
		if _, _, err := net.SplitHostPort(s); err != nil {
			s = net.JoinHostPort(s, "53")
		}
		addrs = append(addrs, s)
	}

	t := DNS{dialer: d, servers: addrs, udpsize: 1232, kinds: []uint16{dns.TypeA, dns.TypeAAAA}}
	for _, opt := range options {
		opt(&t)
	}

	return t
}

// LookupHost returns the ipv4 and ipv6 addresses of host and how long the answer may be cached, the smallest ttl of the records returned.
// hosts that are already addresses are never going to change, they are returned with the maximum ttl.
func (t DNS) LookupHost(ctx context.Context, host string) ([]string, time.Duration, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		return []string{ip.String()}, math.MaxInt64, nil
	}

	var (
		kinds    = t.kinds
		results  = make([][]string, len(kinds))
		ttls     = make([]time.Duration, len(kinds))
		failures = make([]error, len(kinds))
		wg       sync.WaitGroup
	)

	for i, kind := range kinds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], ttls[i], failures[i] = t.query(ctx, host, kind)
		}()
	}
	wg.Wait()

	var (
		addrs []string
		ttl   time.Duration = math.MaxInt64
	)
	for i, r := range results {
		if len(r) == 0 {
			continue
		}
		addrs = append(addrs, r...)
		ttl = min(ttl, ttls[i])
	}

	if len(addrs) > 0 {
		return addrs, ttl, nil
	}

	if err := errors.Join(failures...); err != nil {
		return nil, 0, err
	}

	return nil, 0, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

// query asks each server in turn until one answers. a server that is unreachable or fails the query is skipped,
// an answer that the name doesn't exist is final.
func (t DNS) query(ctx context.Context, host string, kind uint16) (addrs []string, ttl time.Duration, err error) {
	m := new(dns.Msg)
	m.SetQuestion(dns.Fqdn(host), kind)
	m.SetEdns0(t.udpsize, false)

	var failures []error
	for _, server := range t.servers {
		r, err := t.exchange(ctx, "udp", server, m)
		if err == nil && r.Truncated {
			r, err = t.exchange(ctx, "tcp", server, m)
		}
		if err != nil {
			failures = append(failures, err)
			continue
		}

		switch r.Rcode {
		case dns.RcodeSuccess:
		case dns.RcodeNameError:
			return nil, 0, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true, Server: server}
		default:
			failures = append(failures, &net.DNSError{Err: dns.RcodeToString[r.Rcode], Name: host, Server: server})
			continue
		}

		ttl = math.MaxInt64
		for _, rr := range r.Answer {
			switch b := rr.(type) {
			case *dns.A:
				addrs = append(addrs, b.A.String())
			case *dns.AAAA:
				addrs = append(addrs, b.AAAA.String())
			default:
				continue
			}

			// the answer is only good for as long as its shortest lived record.
			ttl = min(ttl, time.Duration(rr.Header().Ttl)*time.Second)
		}

		return addrs, ttl, nil
	}

	return nil, 0, errors.Join(failures...)
}

func (t DNS) exchange(ctx context.Context, network, server string, m *dns.Msg) (*dns.Msg, error) {
	conn, err := t.dialer.DialContext(ctx, network, server)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	// the dialer made the connection, the client only speaks dns over it.
	r, _, err := (&dns.Client{Net: network, UDPSize: t.udpsize}).ExchangeWithConnContext(ctx, m, &dns.Conn{Conn: conn})
	return r, err
}
