package quicx

import (
	"net"
	"time"

	utp "github.com/anacrolix/go-libutp"
	"github.com/james-lawrence/torrent/sockets"
)

// gracefulUTP gives the closing packets of its connections time to leave before the socket is destroyed.
type gracefulUTP struct {
	*utp.Socket
}

func (t gracefulUTP) Close() error {
	time.Sleep(100 * time.Millisecond)
	return t.Socket.Close()
}

// legacyUTP builds the legacy socket used by the tests.
func legacyUTP(pc net.PacketConn) (sockets.PacketSocket, error) {
	s, err := utp.NewSocketFromPacketConn(pc)
	if err != nil {
		return nil, err
	}

	return gracefulUTP{Socket: s}, nil
}
