package cmdddisc_test

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/searchplugin"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdddisc"
	cmdtestx "github.com/retrovibed/retrovibed/shallows/cmd/cmdtestx/v2"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/ddiscapi"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestDiscoveryLs(t *testing.T) {
	t.Run("lists all entries", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		keypath := filepath.Join(t.TempDir(), "id")
		q := sqltestx.Metadatabase(t)

		cmdtestx.Admin(t, ctx, q, keypath)

		var uh tracking.UnknownHash
		require.NoError(t, testx.Fake(&uh, tracking.UnknownHashOptionTestDefaults))
		require.NoError(t, tracking.UnknownHashInsertWithDefaults(ctx, q, uh).Scan(&uh))

		routes := mux.NewRouter()
		ddiscapi.NewHTTPDiscovery(
			q,
			searchplugin.Unimplemented{},
			ddisc.UnimplementedStrategy{},
			ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir())))),
			ddiscapi.HTTPDiscoveryOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/ddisc/discovery").Subrouter())
		srv := cmdtestx.NewTLSServer(t, q, routes)

		require.NoError(t, cmdtestx.New(t, &cmdddisc.Commands{}).Options(cmdtestx.Standard(t)).Run("discovery", "ls",
			"--private-key-path", keypath,
			"--endpoint", srv.URL))
	})

	t.Run("filters to entries needing a check", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		keypath := filepath.Join(t.TempDir(), "id")
		q := sqltestx.Metadatabase(t)

		cmdtestx.Admin(t, ctx, q, keypath)

		var due tracking.UnknownHash
		require.NoError(t, testx.Fake(&due, tracking.UnknownHashOptionTestDefaults))
		due.NextCheck = time.Now().Add(-time.Minute)
		require.NoError(t, tracking.UnknownHashInsertWithDefaults(ctx, q, due).Scan(&due))

		var future tracking.UnknownHash
		require.NoError(t, testx.Fake(&future, tracking.UnknownHashOptionTestDefaults))
		future.NextCheck = time.Now().Add(time.Hour)
		require.NoError(t, tracking.UnknownHashInsertWithDefaults(ctx, q, future).Scan(&future))

		routes := mux.NewRouter()
		ddiscapi.NewHTTPDiscovery(
			q,
			searchplugin.Unimplemented{},
			ddisc.UnimplementedStrategy{},
			ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir())))),
			ddiscapi.HTTPDiscoveryOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/ddisc/discovery").Subrouter())
		srv := cmdtestx.NewTLSServer(t, q, routes)

		require.NoError(t, cmdtestx.New(t, &cmdddisc.Commands{}).Options(cmdtestx.Standard(t)).Run(

			"discovery", "ls",
			"--private-key-path", keypath,
			"--endpoint", srv.URL,
			"--next-check", "30m"))
	})

	t.Run("filters to a specific id", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		keypath := filepath.Join(t.TempDir(), "id")
		q := sqltestx.Metadatabase(t)

		cmdtestx.Admin(t, ctx, q, keypath)

		var wanted tracking.UnknownHash
		require.NoError(t, testx.Fake(&wanted, tracking.UnknownHashOptionTestDefaults))
		require.NoError(t, tracking.UnknownHashInsertWithDefaults(ctx, q, wanted).Scan(&wanted))

		var other tracking.UnknownHash
		require.NoError(t, testx.Fake(&other, tracking.UnknownHashOptionTestDefaults))
		require.NoError(t, tracking.UnknownHashInsertWithDefaults(ctx, q, other).Scan(&other))

		routes := mux.NewRouter()
		ddiscapi.NewHTTPDiscovery(
			q,
			searchplugin.Unimplemented{},
			ddisc.UnimplementedStrategy{},
			ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir())))),
			ddiscapi.HTTPDiscoveryOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/ddisc/discovery").Subrouter())
		srv := cmdtestx.NewTLSServer(t, q, routes)

		require.NoError(t, cmdtestx.New(t, &cmdddisc.Commands{}).Options(cmdtestx.Standard(t)).Run(

			"discovery", "ls",
			"--private-key-path", keypath,
			"--endpoint", srv.URL,
			"--id", wanted.ID))
	})

	t.Run("filters to entries within an attempts range", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		keypath := filepath.Join(t.TempDir(), "id")
		q := sqltestx.Metadatabase(t)

		cmdtestx.Admin(t, ctx, q, keypath)

		var low tracking.UnknownHash
		require.NoError(t, testx.Fake(&low, tracking.UnknownHashOptionTestDefaults))
		low.Attempts = 1
		require.NoError(t, tracking.UnknownHashInsertWithDefaults(ctx, q, low).Scan(&low))

		var high tracking.UnknownHash
		require.NoError(t, testx.Fake(&high, tracking.UnknownHashOptionTestDefaults))
		high.Attempts = 10
		require.NoError(t, tracking.UnknownHashInsertWithDefaults(ctx, q, high).Scan(&high))

		routes := mux.NewRouter()
		ddiscapi.NewHTTPDiscovery(
			q,
			searchplugin.Unimplemented{},
			ddisc.UnimplementedStrategy{},
			ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir())))),
			ddiscapi.HTTPDiscoveryOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/ddisc/discovery").Subrouter())
		srv := cmdtestx.NewTLSServer(t, q, routes)

		require.NoError(t, cmdtestx.New(t, &cmdddisc.Commands{}).Options(cmdtestx.Standard(t)).Run(

			"discovery", "ls",
			"--private-key-path", keypath,
			"--endpoint", srv.URL,
			"--min-attempts", "5",
			"--max-attempts", "15"))
	})

	t.Run("paginates via offset", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		keypath := filepath.Join(t.TempDir(), "id")
		q := sqltestx.Metadatabase(t)

		cmdtestx.Admin(t, ctx, q, keypath)

		var uh tracking.UnknownHash
		require.NoError(t, testx.Fake(&uh, tracking.UnknownHashOptionTestDefaults))
		require.NoError(t, tracking.UnknownHashInsertWithDefaults(ctx, q, uh).Scan(&uh))

		routes := mux.NewRouter()
		ddiscapi.NewHTTPDiscovery(
			q,
			searchplugin.Unimplemented{},
			ddisc.UnimplementedStrategy{},
			ddisc.NewDownloader(ddisc.DownloadHTTP(http.DefaultClient, fsx.DirVirtual(t.TempDir())), ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir())))),
			ddiscapi.HTTPDiscoveryOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
		).Bind(routes.PathPrefix("/ddisc/discovery").Subrouter())
		srv := cmdtestx.NewTLSServer(t, q, routes)

		require.NoError(t, cmdtestx.New(t, &cmdddisc.Commands{}).Options(cmdtestx.Standard(t)).Run(

			"discovery", "ls",
			"--private-key-path", keypath,
			"--endpoint", srv.URL,
			"--offset", "1"))
	})
}
