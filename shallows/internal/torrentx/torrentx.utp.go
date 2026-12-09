package torrentx

import (
	"net"
	"time"

	utp "github.com/anacrolix/go-libutp"
	"github.com/james-lawrence/torrent/sockets"
)

// gracefulUTP gives the closing packets of its connections time to leave before the socket is destroyed.
// closing a connection only queues its FIN when the send window is full, and destroying the socket
// discards anything unsent, leaving the peer holding a dead connection until it times out.
type gracefulUTP struct {
	*utp.Socket
}

func (t gracefulUTP) Close() error {
	time.Sleep(100 * time.Millisecond)
	return t.Socket.Close()
}

// utpLegacy builds the uTP socket which serves every packet that is not quic, see quicx.Wrap.
func utpLegacy(pc net.PacketConn) (sockets.PacketSocket, error) {
	s, err := utp.NewSocketFromPacketConn(pc)
	if err != nil {
		return nil, err
	}

	return gracefulUTP{Socket: s}, nil
}
