package torrenttestx

import (
	"log"
	"testing"

	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/autobind"
	"github.com/james-lawrence/torrent/dht"
	"github.com/james-lawrence/torrent/storage"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func QuickDHT(t testing.TB, options ...dht.Option) *dht.Server {
	dhts, err := dht.NewServer(
		32,
		options...,
	)
	require.NoError(t, err)
	return dhts
}

func QuickClient(t testing.TB, options ...torrent.ClientConfigOption) *torrent.Client {
	cdir := t.TempDir()
	return Client(t, autobind.NewLoopback(), torrent.NewMetadataCache(cdir), storage.NewFile(cdir), options...)
}

func QuickClientWithDHT(t testing.TB, dhts *dht.Server, options ...torrent.ClientConfigOption) *torrent.Client {
	cdir := t.TempDir()
	return ClientWithDHT(t, dhts, autobind.NewLoopback(), torrent.NewMetadataCache(cdir), storage.NewFile(cdir), options...)
}

// Client binds a new client, and a default dht server, to the sockets of the binder.
func Client(t testing.TB, binder autobind.Autobind, mdcache torrent.MetadataStore, scache storage.ClientImpl, options ...torrent.ClientConfigOption) *torrent.Client {
	d := QuickDHT(t)
	t.Cleanup(func() { errorsx.Log(d.Close()) })
	return ClientWithDHT(t, d, binder, mdcache, scache, options...)
}

// ClientWithDHT binds a new client and the given dht server to the sockets of the binder.
func ClientWithDHT(t testing.TB, d *dht.Server, binder autobind.Autobind, mdcache torrent.MetadataStore, scache storage.ClientImpl, options ...torrent.ClientConfigOption) *torrent.Client {
	cdir := t.TempDir()

	gateway := testx.Must(binder.Gateway())(t)
	testx.Must(gateway.Bind(d))(t)

	return testx.Must(gateway.BindMaybe(torrent.NewClient(

		torrent.NewDefaultClientConfig(
			mdcache,
			scache,
			torrent.ClientConfigCacheDirectory(cdir),
			torrent.ClientConfigSeed(true),
			torrent.ClientConfigDHT(d),
			torrent.ClientConfigInfoLogger(log.New(log.Writer(), "[torrent] ", log.Flags())),
			torrent.ClientConfigDebugLogger(log.New(log.Writer(), "[torrent] ", log.Flags())),
			torrent.ClientConfigCompose(options...),
			torrent.ClientConfigDialPoolSize(1),
			torrent.ClientConfigUploadLimit(rate.NewLimiter(rate.Inf, 10)),
		))))(t)
}
