package quicx

import (
	"crypto/rand"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDemux(t *testing.T) {
	t.Run("long headers and short headers for our connection ids are quic, everything else is legacy", func(t *testing.T) {
		ids, err := newConnIDs()
		require.NoError(t, err)

		server, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		quic, legacy := Demux(server, ids)
		defer quic.Close()

		peer, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		defer peer.Close()

		read := func(pc net.PacketConn) (string, bool) {
			b := make([]byte, 128)
			pc.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
			n, _, err := pc.ReadFrom(b)
			return string(b[:n]), err == nil
		}

		ours, err := ids.GenerateConnectionID()
		require.NoError(t, err)
		foreign := make([]byte, connIDLen)
		_, err = rand.Read(foreign)
		require.NoError(t, err)

		for _, tc := range []struct {
			name   string
			packet []byte
			quic   bool
		}{
			{"dht", []byte("d1:ad2:id20:aaaaaaaaaaaaaaaaaaaae1:q4:pinge"), false},
			{"utp syn", []byte{0x41, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}, false},
			{"utp data", []byte{0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00}, false},
			{"quic v1 initial", []byte{0xC0, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00}, true},
			{"quic v2 initial", []byte{0xC0, 0x6b, 0x33, 0x43, 0xcf, 0x00, 0x00, 0x00}, true},
			{"long header, unknown version", []byte{0xC0, 0x12, 0x34, 0x56, 0x78, 0x00, 0x00, 0x00}, false},
			{"short header for one of our connection ids", append(append([]byte{0x5B}, ours.Bytes()...), 0x01, 0x02, 0x03), true},
			{"short header for a connection id which is not ours", append(append([]byte{0x5B}, foreign...), 0x01, 0x02, 0x03), false},
			{"short header which is too short to hold a connection id", []byte{0x5B, 0x01, 0x02}, false},
		} {
			_, err = peer.WriteTo(tc.packet, server.LocalAddr())
			require.NoError(t, err, tc.name)

			want, other := legacy, quic
			if tc.quic {
				want, other = quic, legacy
			}

			got, ok := read(want)
			require.True(t, ok, tc.name)
			require.Equal(t, string(tc.packet), got, tc.name)

			_, ok = read(other)
			require.False(t, ok, "delivered to the wrong side: %s", tc.name)
		}
	})
}
