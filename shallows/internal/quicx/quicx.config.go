// Package quicx fronts a udp packet connection with quic. quic traffic is served by a quic endpoint,
// everything else is passed through untouched to a legacy socket, so peers which do not
// speak quic see the same udp socket they would without quic.
package quicx

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"time"
)

// DefaultALPN is offered when no protocols are configured.
const DefaultALPN = "bittorrent/1"

// Config for a quic fronted socket.
type Config struct {
	// TLS is used for both accepted and dialed connections. when nil the socket is opportunistic:
	// a self signed certificate is generated and peers are not authenticated.
	TLS *tls.Config
	// ALPN protocols offered when dialing and accepted when serving, in preference order. the negotiated
	// protocol is available from the ConnectionState of every accepted/dialed conn. defaults to DefaultALPN.
	// when set, a peer which does not negotiate one of them fails the quic handshake and is dialed through the legacy socket.
	ALPN []string
}

func (t Config) tls() (server *tls.Config, client *tls.Config, err error) {
	alpn := t.ALPN
	if len(alpn) == 0 {
		alpn = []string{DefaultALPN}
	}

	base := t.TLS
	if base == nil {
		var crt tls.Certificate
		if crt, err = selfSigned(); err != nil {
			return nil, nil, err
		}
		base = &tls.Config{Certificates: []tls.Certificate{crt}, InsecureSkipVerify: true}
	}

	server = base.Clone()
	server.MinVersion = tls.VersionTLS13
	server.NextProtos = alpn
	client = server.Clone()
	return server, client, nil
}

func selfSigned() (tls.Certificate, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: "torrent"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &k.PublicKey, k)
	if err != nil {
		return tls.Certificate{}, err
	}

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: k}, nil
}
