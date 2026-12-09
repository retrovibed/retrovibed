package media_test

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/gorilla/mux"
	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/storage"
	"github.com/james-lawrence/torrent/torrenttest"
	"github.com/james-lawrence/torrent/torrenttestx"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	rootenv "github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/atomicx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestWebsocket(t *testing.T) {
	t.Run("successful connection and update", func(t *testing.T) {
		const (
			torrentlen = bytesx.MiB
		)
		var (
			p  meta.Profile
			v  meta.Authz
			md tracking.Metadata
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		sdir := t.TempDir()
		info, expected, err := torrenttest.Random(sdir, torrentlen)
		require.NoError(t, err)
		smd, err := torrent.NewFromInfo(info, torrent.OptionStorage(storage.NewFile(sdir)))
		require.NoError(t, err)

		lmd, err := torrent.NewFromInfo(info)
		require.NoError(t, err)

		sclient := torrenttestx.QuickClient(t)
		stor, _, err := sclient.Start(smd)
		require.NoError(t, err)
		require.NoError(t, torrent.Verify(t.Context(), stor))

		tclient := torrenttestx.QuickClient(t)

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		md = tracking.NewMetadata(
			new(smd.ID),
			tracking.MetadataOptionFromInfo(info),
			tracking.MetadataOptionAutoDescription,
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, md).Scan(&md))

		vfs := fsx.DirVirtual(t.TempDir())
		storageClient := storage.NewFile(vfs.Path(), storage.FileOptionPathMakerInfohash)
		routes := mux.NewRouter()

		media.NewHTTPDiscovered(
			q,
			atomicx.PointerPtr(tclient),
			storageClient,
			asyncx.NewWakeup(ctx),
			media.HTTPDiscoveredOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			media.HTTPDiscoveredOptionRootStorage(vfs),
		).Bind(routes.PathPrefix("/").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)

		server := httptest.NewServer(routes)
		defer server.Close()

		wsURL := fmt.Sprintf("ws://%s/%s/socket", server.Listener.Addr().String(), md.ID)

		c, wsResp, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
			HTTPHeader: http.Header{
				"Authorization": []string{fmt.Sprintf("Bearer %s", token)},
			},
		})
		require.NoError(t, err)
		defer c.Close(websocket.StatusNormalClosure, "") //nolint: errcheck
		require.Equal(t, http.StatusSwitchingProtocols, wsResp.StatusCode)

		dl, added, err := tclient.Start(lmd, torrent.TuneClientPeer(sclient), torrent.TuneNewConns)
		require.NoError(t, err)
		require.True(t, added)
		require.NoError(t, torrent.Verify(t.Context(), dl))

		ctxTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()

		var (
			actual = md5.New()
			result media.Download
		)
		require.Eventually(t, func() bool {
			messageType, data, err := c.Read(ctxTimeout)
			require.NoError(t, err)
			require.Equal(t, websocket.MessageBinary, messageType)
			require.NoError(t, json.Unmarshal(data, &result))
			// downloaded bytes reach the total before verification finishes, wait for the completion timestamp as well.
			completed, err := grpcx.DecodeTime(result.CompletedAt)
			require.NoError(t, err)
			return result.Downloaded == torrentlen && completed.Before(time.Now().Add(time.Hour))
		}, 10*time.Second, 100*time.Millisecond)

		require.Equal(t, md.ID, result.Media.Id)
		require.EqualValues(t, torrentlen, result.Bytes)
		require.EqualValues(t, torrentlen, result.Downloaded)

		n, err := torrent.DownloadInto(t.Context(), actual, dl)
		require.NoError(t, err)
		require.EqualValues(t, torrentlen, n)
		require.Equal(t, md5x.FormatUUID(expected), md5x.FormatUUID(actual))

		completedAt, err := grpcx.DecodeTime(result.CompletedAt)
		require.NoError(t, err)
		require.WithinDuration(t, time.Now(), completedAt, time.Minute)
	})

	t.Run("download continues and completes after the websocket that started it closes", func(t *testing.T) {
		const (
			torrentlen = bytesx.MiB
		)
		var (
			p  meta.Profile
			v  meta.Authz
			md tracking.Metadata
		)
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)
		sdir := t.TempDir()
		info, _, err := torrenttest.Random(sdir, torrentlen)
		require.NoError(t, err)
		smd, err := torrent.NewFromInfo(info, torrent.OptionStorage(storage.NewFile(sdir)))
		require.NoError(t, err)

		lmd, err := torrent.NewFromInfo(info)
		require.NoError(t, err)

		sclient := torrenttestx.QuickClient(t)
		stor, _, err := sclient.Start(smd)
		require.NoError(t, err)
		require.NoError(t, torrent.Verify(t.Context(), stor))

		tclient := torrenttestx.QuickClient(t)

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		md = tracking.NewMetadata(
			new(smd.ID),
			tracking.MetadataOptionFromInfo(info),
			tracking.MetadataOptionAutoDescription,
		)
		require.NoError(t, tracking.MetadataInsertWithDefaults(ctx, q, md).Scan(&md))

		// the same layout as the daemon, the completed download is imported from the block cache.
		vfs := fsx.DirVirtual(t.TempDir())
		storageClient := blockcache.NewTorrentFromVirtualFS(fsx.DirVirtual(vfs.Path(rootenv.TorrentDirName)))
		routes := mux.NewRouter()

		media.NewHTTPDiscovered(
			q,
			atomicx.PointerPtr(tclient),
			storageClient,
			asyncx.NewWakeup(ctx),
			media.HTTPDiscoveredOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			media.HTTPDiscoveredOptionRootStorage(vfs),
		).Bind(routes.PathPrefix("/").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := httpauthtest.UnsafeClaimsToken(claims, httpauthtest.UnsafeJWTSecretSource)

		server := httptest.NewServer(routes)
		defer server.Close()

		wsURL := fmt.Sprintf("ws://%s/%s/socket", server.Listener.Addr().String(), md.ID)

		c, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
			HTTPHeader: http.Header{
				"Authorization": []string{fmt.Sprintf("Bearer %s", token)},
			},
		})
		require.NoError(t, err)

		// the first message is sent once the handler has added the torrent to the client.
		_, _, err = c.Read(ctx)
		require.NoError(t, err)

		// the client goes away, as the console does whenever it rebuilds a row.
		require.NoError(t, c.Close(websocket.StatusNormalClosure, ""))
		time.Sleep(250 * time.Millisecond)

		// only now can the torrent receive data, so it can only finish if the download outlives the socket.
		_, _, err = tclient.Start(lmd, torrent.TuneClientPeer(sclient), torrent.TuneNewConns)
		require.NoError(t, err)

		var actual tracking.Metadata
		require.Eventually(t, func() bool {
			require.NoError(t, tracking.MetadataFindByID(ctx, q, md.ID).Scan(&actual))
			return actual.CompletedAt.Before(time.Now())
		}, 15*time.Second, 100*time.Millisecond)
	})
}
