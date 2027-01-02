package meta_test

import (
	"context"
	"errors"
	"net"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/fsx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/stretchr/testify/require"
)

func TestNewRing(t *testing.T) {
	// a well formed configuration, nothing answers at its endpoint.
	const tunnel = `[Interface]
PrivateKey = YAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk=
Address = 10.2.0.2/32
DNS = 10.2.0.1

[Peer]
PublicKey = xTIBA5rboUvnH4htodjb6e697QjLERt1NAB4mZqp8Dg=
Endpoint = 127.0.0.1:1
AllowedIPs = 0.0.0.0/0
`

	t.Run("without a configuration the ring uses the host network", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer listener.Close()

		ring, err := meta.NewRing(ctx, t.TempDir(), meta.WireguardRingSocial, sqltestx.Metadatabase(t))
		require.NoError(t, err)
		require.NotNil(t, ring.Current())
		require.Nil(t, ring.Current().Net)

		conn, err := ring.Dialer.DialContext(ctx, "tcp", listener.Addr().String())
		require.NoError(t, err)
		require.NoError(t, conn.Close())
	})

	t.Run("a tunnel which can't be set up blocks the ring until its removed", func(t *testing.T) {
		var wg meta.Wireguard
		ctx, done := testx.Context(t)
		defer done()

		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer listener.Close()

		q := sqltestx.Metadatabase(t)
		require.NoError(t, meta.WireguardInsertWithDefaults(ctx, q, meta.NewWireguard(uuidx.NewV4().String())).Scan(&wg))
		require.NoError(t, meta.WireguardTouch(ctx, q, wg.ID, uint32(meta.WireguardRingSocial)).Scan(&wg))

		dir := fsx.DirVirtual(t.TempDir())
		require.NoError(t, os.WriteFile(dir.Path(wg.ID), []byte("not a wireguard configuration"), 0600))

		ring, err := meta.NewRing(ctx, dir.Path(), meta.WireguardRingSocial, q)
		require.NoError(t, err)
		require.Nil(t, ring.Current())

		_, err = ring.Dialer.DialContext(ctx, "tcp", listener.Addr().String())
		require.ErrorIs(t, err, errors.ErrUnsupported)
		_, err = ring.Resolver.LookupHost(ctx, "localhost")
		require.ErrorIs(t, err, errors.ErrUnsupported)

		require.NoError(t, meta.WireguardDeleteByID(ctx, q, wg.ID).Scan(&wg))

		require.Eventually(t, func() bool {
			conn, err := ring.Dialer.DialContext(ctx, "tcp", listener.Addr().String())
			if err != nil {
				return false
			}
			return conn.Close() == nil
		}, 10*time.Second, 100*time.Millisecond)
	})

	t.Run("a selected vpn whose configuration is missing blocks the ring until it appears", func(t *testing.T) {
		var wg meta.Wireguard
		ctx, done := testx.Context(t)
		defer done()

		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer listener.Close()

		q := sqltestx.Metadatabase(t)
		require.NoError(t, meta.WireguardInsertWithDefaults(ctx, q, meta.NewWireguard(uuidx.NewV4().String())).Scan(&wg))
		require.NoError(t, meta.WireguardTouch(ctx, q, wg.ID, uint32(meta.WireguardRingSocial)).Scan(&wg))

		dir := fsx.DirVirtual(t.TempDir())
		ring, err := meta.NewRing(ctx, dir.Path(), meta.WireguardRingSocial, q)
		require.NoError(t, err)
		require.Nil(t, ring.Current())

		_, err = ring.Dialer.DialContext(ctx, "tcp", listener.Addr().String())
		require.ErrorIs(t, err, errors.ErrUnsupported)
		_, err = ring.Resolver.LookupHost(ctx, "localhost")
		require.ErrorIs(t, err, errors.ErrUnsupported)

		require.NoError(t, os.WriteFile(dir.Path(wg.ID), []byte(tunnel), 0600))

		require.Eventually(t, func() bool {
			n := ring.Current()
			return n != nil && n.Net != nil
		}, 10*time.Second, 100*time.Millisecond)
	})

	t.Run("removing the configuration of a running tunnel returns the ring to the host network", func(t *testing.T) {
		var (
			wg       meta.Wireguard
			notified atomic.Uint64
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		require.NoError(t, meta.WireguardInsertWithDefaults(ctx, q, meta.NewWireguard(uuidx.NewV4().String())).Scan(&wg))
		require.NoError(t, meta.WireguardTouch(ctx, q, wg.ID, uint32(meta.WireguardRingSocial)).Scan(&wg))

		dir := fsx.DirVirtual(t.TempDir())
		require.NoError(t, os.WriteFile(dir.Path(wg.ID), []byte(tunnel), 0600))

		ring, err := meta.NewRing(ctx, dir.Path(), meta.WireguardRingSocial, q)
		require.NoError(t, err)
		require.NotNil(t, ring.Current())
		require.NotNil(t, ring.Current().Net)

		// runs once immediately, every run after that is a notification.
		asyncx.Background(ctx, ring, func(context.Context) error {
			notified.Add(1)
			return nil
		})
		require.Eventually(t, func() bool { return notified.Load() == 1 }, time.Second, 10*time.Millisecond)

		// checking an unchanged configuration again keeps the tunnel.
		first := ring.Current()
		require.NoError(t, os.WriteFile(dir.Path(wg.ID), []byte(tunnel), 0600))
		require.Never(t, func() bool { return ring.Current() != first }, time.Second, 100*time.Millisecond)

		// losing the file while the vpn is still selected keeps the tunnel.
		require.NoError(t, os.Remove(dir.Path(wg.ID)))
		require.Never(t, func() bool { return ring.Current() != first }, time.Second, 100*time.Millisecond)

		require.NoError(t, meta.WireguardDeleteByID(ctx, q, wg.ID).Scan(&wg))

		require.Eventually(t, func() bool {
			n := ring.Current()
			return n != nil && n.Net == nil && notified.Load() > 1
		}, 10*time.Second, 100*time.Millisecond)
	})
}
