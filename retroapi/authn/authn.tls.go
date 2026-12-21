package authn

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"log"
	"net"
	"sync"

	"github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/tlsx"
)

var initpool = sync.OnceValue(func() tlsx.Pool {
	pool, err := tlsx.NewPool(env.TLSPoolDir())
	if err != nil {
		log.Fatalln("failed to initialize tls pool", err)
	}
	return pool
})

// TLSConfig returns a *tls.Config backed by the process-wide TOFU certificate
// pool. The pool is initialized once on first call using the default pool dir.
func TLSConfig() *tls.Config {
	return initpool().Config()
}

// ValidateCertificate validates a DER-encoded certificate for a given hostname
// against the process-wide TOFU pool.
func ValidateCertificate(ctx context.Context, hostname string, der []byte) error {
	cert, err := x509.ParseCertificates(der)
	if err != nil {
		return err
	}

	return initpool().Validate(ctx, hostname, cert)
}

// CertificatePath connects to hostport (host:port), validates the certificate it presents against the
// process-wide TOFU pool, and returns the path of a PEM file holding it, stored next to its pool entry.
func CertificatePath(ctx context.Context, hostport string) (string, error) {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		return "", err
	}

	pool := initpool()
	d := tls.Dialer{Config: tlsx.MustClone(pool.Config(), tlsx.OptionServerName(host))}
	conn, err := d.DialContext(ctx, "tcp", hostport)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	certs := conn.(*tls.Conn).ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return "", errors.New("no certificates provided by peer")
	}

	return pool.CertificatePath(hostport, certs[0])
}

// ResetCertificates clears the process-wide TOFU pool.
func ResetCertificates() error {
	return initpool().Reset()
}
