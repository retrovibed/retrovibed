package dnscache

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/retrovibed/retrovibed/shallows/internal/netx"
	"golang.org/x/net/dns/dnsmessage"
)

const (
	// DefaultDoHEndpoint is addressed by ip, there is nothing to bootstrap and no server name
	// to send in the tls handshake.
	DefaultDoHEndpoint = "https://1.1.1.1/dns-query"

	dohContentType = "application/dns-message"
	dohMaxResponse = 64 << 10
)

// DoH resolves hosts with dns over https (rfc 8484) so the queries are indistinguishable
// from any other https connection. dial it through the vpn so the queries never leave the tunnel.
type DoH struct {
	endpoint string
	client   *http.Client
}

// DoHOptionTLS sets the tls configuration used to connect to the endpoint.
func DoHOptionTLS(c *tls.Config) func(*DoH) {
	return func(t *DoH) {
		t.client.Transport.(*http.Transport).TLSClientConfig = c
	}
}

// NewDoH resolves hosts using the dns over https endpoint, connecting with d.
func NewDoH(endpoint string, d netx.Dialer, options ...func(*DoH)) DoH {
	t := DoH{
		endpoint: endpoint,
		client: &http.Client{
			Transport: &http.Transport{
				DialContext:         d.DialContext,
				ForceAttemptHTTP2:   true,
				TLSHandshakeTimeout: 10 * time.Second,
				IdleConnTimeout:     time.Minute,
				MaxIdleConns:        4,
			},
		},
	}

	for _, opt := range options {
		opt(&t)
	}

	return t
}

// LookupHost returns the ipv4 and ipv6 addresses of host and how long the answer may be cached, the smallest ttl of the records returned.
// hosts that are already addresses are never going to change, they are returned with the maximum ttl.
func (t DoH) LookupHost(ctx context.Context, host string) ([]string, time.Duration, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		return []string{ip.String()}, math.MaxInt64, nil
	}

	var (
		kinds    = []dnsmessage.Type{dnsmessage.TypeA, dnsmessage.TypeAAAA}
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

func (t DoH) query(ctx context.Context, host string, kind dnsmessage.Type) ([]string, time.Duration, error) {
	name, err := dnsmessage.NewName(strings.TrimSuffix(host, ".") + ".")
	if err != nil {
		return nil, 0, fmt.Errorf("invalid host %q: %w", host, err)
	}

	// the id is zero as recommended by rfc 8484, http does the matching.
	encoded, err := (&dnsmessage.Message{
		Header:    dnsmessage.Header{RecursionDesired: true},
		Questions: []dnsmessage.Question{{Name: name, Type: kind, Class: dnsmessage.ClassINET}},
	}).Pack()
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.endpoint, bytes.NewReader(encoded))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", dohContentType)
	req.Header.Set("Accept", dohContentType)

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("doh %s: unexpected status %d", t.endpoint, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, dohMaxResponse))
	if err != nil {
		return nil, 0, err
	}

	var m dnsmessage.Message
	if err = m.Unpack(body); err != nil {
		return nil, 0, fmt.Errorf("doh %s: invalid response: %w", t.endpoint, err)
	}

	switch m.RCode {
	case dnsmessage.RCodeSuccess:
	case dnsmessage.RCodeNameError:
		return nil, 0, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	default:
		return nil, 0, &net.DNSError{Err: m.RCode.String(), Name: host}
	}

	var (
		addrs []string
		ttl   time.Duration = math.MaxInt64
	)
	for _, answer := range m.Answers {
		switch b := answer.Body.(type) {
		case *dnsmessage.AResource:
			addrs = append(addrs, netip.AddrFrom4(b.A).String())
		case *dnsmessage.AAAAResource:
			addrs = append(addrs, netip.AddrFrom16(b.AAAA).String())
		default:
			continue
		}

		// the answer is only good for as long as its shortest lived record.
		ttl = min(ttl, time.Duration(answer.Header.TTL)*time.Second)
	}

	return addrs, ttl, nil
}
