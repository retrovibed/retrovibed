package quicx

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"

	"github.com/quic-go/quic-go"
)

const (
	nonceLen = 8
	tagLen   = 8
	// connIDLen is the length of every connection id issued by this socket.
	connIDLen = nonceLen + tagLen
)

// connIDs issues connection ids which prove they are ours: a random nonce followed by a keyed tag of it.
// the destination connection id of a short header packet is always one we issued, so the demux
// can tell quic packets from legacy packets without any state, see Demux.
type connIDs struct {
	key [32]byte
}

func newConnIDs() (*connIDs, error) {
	t := &connIDs{}
	if _, err := rand.Read(t.key[:]); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *connIDs) tag(nonce []byte) []byte {
	m := hmac.New(sha256.New, t.key[:])
	m.Write(nonce)
	return m.Sum(nil)[:tagLen]
}

// GenerateConnectionID implements quic.ConnectionIDGenerator.
func (t *connIDs) GenerateConnectionID() (quic.ConnectionID, error) {
	b := make([]byte, connIDLen)
	if _, err := rand.Read(b[:nonceLen]); err != nil {
		return quic.ConnectionID{}, err
	}
	copy(b[nonceLen:], t.tag(b[:nonceLen]))
	return quic.ConnectionIDFromBytes(b), nil
}

// ConnectionIDLen implements quic.ConnectionIDGenerator.
func (t *connIDs) ConnectionIDLen() int {
	return connIDLen
}

// ours reports whether the packet is a quic short header addressed to a connection id we issued.
func (t *connIDs) ours(b []byte) bool {
	if len(b) < 1+connIDLen || b[0]&0xC0 != 0x40 {
		return false
	}

	id := b[1 : 1+connIDLen]
	return hmac.Equal(id[nonceLen:], t.tag(id[:nonceLen]))
}
