package dnscache

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/dns/dnsmessage"
)

func TestDoHLookupHost(t *testing.T) {
	t.Run("merges the ipv4 and ipv6 answers", func(t *testing.T) {
		var contentType, accept, method atomic.Value
		var names atomic.Value
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			contentType.Store(r.Header.Get("Content-Type"))
			accept.Store(r.Header.Get("Accept"))
			method.Store(r.Method)

			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			var q dnsmessage.Message
			if err = q.Unpack(body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			names.Store(q.Questions[0].Name.String())

			resp := dnsmessage.Message{Header: dnsmessage.Header{Response: true}, Questions: q.Questions}
			switch q.Questions[0].Type {
			case dnsmessage.TypeA:
				resp.Answers = append(resp.Answers, dnsmessage.Resource{
					Header: dnsmessage.ResourceHeader{Name: q.Questions[0].Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: 60},
					Body:   &dnsmessage.AResource{A: [4]byte{192, 0, 2, 1}},
				})
			case dnsmessage.TypeAAAA:
				resp.Answers = append(resp.Answers, dnsmessage.Resource{
					Header: dnsmessage.ResourceHeader{Name: q.Questions[0].Name, Type: dnsmessage.TypeAAAA, Class: dnsmessage.ClassINET, TTL: 60},
					Body:   &dnsmessage.AAAAResource{AAAA: [16]byte{0x20, 0x01, 0x0d, 0xb8, 15: 1}},
				})
			}

			packed, err := resp.Pack()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/dns-message")
			_, _ = w.Write(packed)
		}))
		defer srv.Close()

		pool := x509.NewCertPool()
		pool.AddCert(srv.Certificate())

		addrs, _, err := NewDoH(srv.URL, &net.Dialer{}, DoHOptionTLS(&tls.Config{RootCAs: pool})).LookupHost(t.Context(), "example.com")
		require.NoError(t, err)
		require.ElementsMatch(t, []string{"192.0.2.1", "2001:db8::1"}, addrs)
		require.Equal(t, http.MethodPost, method.Load())
		require.Equal(t, "application/dns-message", contentType.Load())
		require.Equal(t, "application/dns-message", accept.Load())
		require.Equal(t, "example.com.", names.Load())
	})

	t.Run("an address is returned without asking the resolver", func(t *testing.T) {
		var requests atomic.Int64
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}))
		defer srv.Close()

		pool := x509.NewCertPool()
		pool.AddCert(srv.Certificate())

		addrs, _, err := NewDoH(srv.URL, &net.Dialer{}, DoHOptionTLS(&tls.Config{RootCAs: pool})).LookupHost(t.Context(), "203.0.113.7")
		require.NoError(t, err)
		require.Equal(t, []string{"203.0.113.7"}, addrs)
		require.Zero(t, requests.Load())
	})

	t.Run("an unknown host is not found", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			var q dnsmessage.Message
			if err = q.Unpack(body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			packed, err := (&dnsmessage.Message{
				Header:    dnsmessage.Header{Response: true, RCode: dnsmessage.RCodeNameError},
				Questions: q.Questions,
			}).Pack()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/dns-message")
			_, _ = w.Write(packed)
		}))
		defer srv.Close()

		pool := x509.NewCertPool()
		pool.AddCert(srv.Certificate())

		_, _, err := NewDoH(srv.URL, &net.Dialer{}, DoHOptionTLS(&tls.Config{RootCAs: pool})).LookupHost(t.Context(), "missing.example.com")

		var dnserr *net.DNSError
		require.ErrorAs(t, err, &dnserr)
		require.True(t, dnserr.IsNotFound)
	})

	t.Run("a failing endpoint is an error", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		pool := x509.NewCertPool()
		pool.AddCert(srv.Certificate())

		addrs, _, err := NewDoH(srv.URL, &net.Dialer{}, DoHOptionTLS(&tls.Config{RootCAs: pool})).LookupHost(t.Context(), "example.com")
		require.Error(t, err)
		require.Empty(t, addrs)
		require.Contains(t, err.Error(), "503")
	})

	t.Run("queries are sent through the provided dialer and fail when it does", func(t *testing.T) {
		// the dialer is the vpn, a lookup must never find another way to the endpoint.
		d := &stubDialer{err: errors.New("tunnel down")}

		addrs, _, err := NewDoH("https://192.0.2.53/dns-query", d).LookupHost(t.Context(), "example.com")
		require.Error(t, err)
		require.Empty(t, addrs)
		require.Equal(t, "192.0.2.53:443", d.dialedAddr)
		require.ErrorContains(t, err, "tunnel down")
	})
}
