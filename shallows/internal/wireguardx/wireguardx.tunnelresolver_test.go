package wireguardx_test

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"

	"github.com/retrovibed/retrovibed/shallows/internal/wireguardx"
	"github.com/stretchr/testify/require"
)

type recordingDialer struct {
	dialed chan string
}

func (t recordingDialer) DialContext(_ context.Context, network, address string) (net.Conn, error) {
	t.dialed <- network + " " + address
	return nil, errors.New("tunnel down")
}

func TestTunnelResolver(t *testing.T) {
	servers := []netip.Addr{netip.MustParseAddr("10.2.0.1")}

	for _, example := range []struct {
		name, doh string
		servers   []netip.Addr
		expected  string
	}{
		{name: "uses the dns servers of the configuration", servers: servers, expected: "udp 10.2.0.1:53"},
		{name: "prefers the dns over https endpoint", doh: "https://192.0.2.53/dns-query", servers: servers, expected: "tcp 192.0.2.53:443"},
		{name: "uses the default endpoint without dns servers", expected: "tcp 1.1.1.1:443"},
	} {
		t.Run(example.name, func(t *testing.T) {
			d := recordingDialer{dialed: make(chan string, 8)}
			c := &wireguardx.Config{Interface: wireguardx.Interface{
				Addresses: []netip.Prefix{netip.MustParsePrefix("10.2.0.2/32")},
				DNS:       example.servers,
			}}

			_, _, err := wireguardx.TunnelResolver(d, c, example.doh).LookupHost(t.Context(), "example.com")
			require.ErrorContains(t, err, "tunnel down")
			require.Equal(t, example.expected, <-d.dialed)
		})
	}
}
