package communityapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/stretchr/testify/require"
)

func TestTombstonedEndpoint(t *testing.T) {
	t.Run("returns 404 when published content does not exist", func(t *testing.T) {
		var (
			ctx, done     = testx.Context(t)
			q             = sqltestx.Metadatabase(t)
			p             meta.Profile
			v             meta.Authz
			nonExistentID = uuidx.NewV7().String()
		)
		defer done()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(t.TempDir())),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(t.TempDir())),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodDelete,
			"/c/"+nonExistentID,
			nil,
			httptestx.RequestOptionAuthorization("Bearer "+httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)),
			httptestx.RequestOptionContent("application/json"),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusNotFound, resp.Code)
	})

	t.Run("returns error instead of masking it when the tombstone query fails for a reason other than no rows", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			p           meta.Profile
			v           meta.Authz
			communityID = uuidx.NewV7().String()
		)
		defer done()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		lmd := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Description:    "test media",
			Bytes:          1024,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.LibraryID = lmd.ID
			p.Bytes = lmd.Bytes
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(t.TempDir())),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(t.TempDir())),
		).Bind(routes.PathPrefix("/c").Subrouter())

		// a canceled request context causes the tombstone query to fail with
		// context.Canceled rather than sql.ErrNoRows, exercising the same
		// "Scan failed but wasn't ErrNoRows" path that leaves PublishedContent
		// zero-valued in production when the underlying query errors.
		reqCtx, cancel := context.WithCancel(ctx)
		cancel()

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestContextBytes(
			reqCtx,
			http.MethodDelete,
			"/c/"+pc.ID,
			nil,
			httptestx.RequestOptionAuthorization("Bearer "+httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)),
			httptestx.RequestOptionContent("application/json"),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusInternalServerError, resp.Code)
	})

	t.Run("deletes published content and returns it in response", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			p           meta.Profile
			v           meta.Authz
			communityID = uuidx.NewV7().String()
		)
		defer done()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		lmd := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Description:    "test media",
			Bytes:          1024,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.LibraryID = lmd.ID
			p.Bytes = lmd.Bytes
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(t.TempDir())),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(t.TempDir())),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodDelete,
			"/c/"+pc.ID,
			nil,
			httptestx.RequestOptionAuthorization("Bearer "+httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)),
			httptestx.RequestOptionContent("application/json"),
		)
		require.NoError(t, err)

		before := time.Now()
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result communityapi.PublishContentDeleteResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
		require.NotNil(t, result.PublishedContent)
		require.Equal(t, pc.ID, result.PublishedContent.Id)
		require.Equal(t, lmd.ID, result.PublishedContent.LibraryId)

		var tombstoned community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc.ID).Scan(&tombstoned))
		require.False(t, tombstoned.TombstonedAt.Before(before))
		require.NotEqual(t, timex.Inf(), tombstoned.TombstonedAt)
	})

	t.Run("deletes one of multiple published content items leaving others intact", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			p           meta.Profile
			v           meta.Authz
			communityID = uuidx.NewV7().String()
		)
		defer done()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		insertPC := func(libraryID string) community.PublishedContent {
			lmd := library.Metadata{
				ID:             libraryID,
				Description:    "test media " + libraryID,
				Bytes:          512,
				TorrentID:      uuidx.Nil().String(),
				KnownMediaID:   uuidx.Nil().String(),
				ArchiveID:      uuidx.Nil().String(),
				DirectoryID:    uuidx.Nil().String(),
				EncryptionSeed: uuidx.NewV4().String(),
			}
			require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))
			var pc community.PublishedContent
			require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
				p.CommunityID = communityID
				p.LibraryID = lmd.ID
				p.Bytes = lmd.Bytes
			}))
			require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))
			return pc
		}

		pc1 := insertPC(uuidx.NewV7().String())
		pc2 := insertPC(uuidx.NewV7().String())
		require.NotEmpty(t, pc1.ID)
		require.NotEmpty(t, pc2.ID)

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(t.TempDir())),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(t.TempDir())),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodDelete,
			"/c/"+pc1.ID,
			nil,
			httptestx.RequestOptionAuthorization("Bearer "+httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)),
			httptestx.RequestOptionContent("application/json"),
		)
		require.NoError(t, err)

		before := time.Now()
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var tombstoned community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc1.ID).Scan(&tombstoned))
		require.False(t, tombstoned.TombstonedAt.Before(before))
		require.NotEqual(t, timex.Inf(), tombstoned.TombstonedAt)

		var remaining community.PublishedContent
		require.NoError(t, community.PublishedContentFindByID(ctx, q, pc2.ID).Scan(&remaining))
		require.Equal(t, pc2.ID, remaining.ID)
		require.Equal(t, pc2.TombstonedAt, remaining.TombstonedAt)
	})

	t.Run("queues the tombstoned content for deeppool deletion", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			p           meta.Profile
			v           meta.Authz
			communityID = uuidx.NewV7().String()
		)
		defer done()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		lmd := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Description:    "test media",
			Bytes:          1024,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd).Scan(&lmd))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.LibraryID = lmd.ID
			p.Bytes = lmd.Bytes
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		broker, err := eqx.New(t.TempDir())
		require.NoError(t, err)
		defer broker.Close()

		pq, err := eqx.NewTopic(ctx, broker, "test")
		require.NoError(t, err)

		consumed := eqtestx.NewHandler()
		require.NoError(t, pq.Consume(ctx, consumed))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(t.TempDir())),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(t.TempDir())),
			communityapi.HTTPPublishedOptionPublishQueue(pq),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodDelete,
			"/c/"+pc.ID,
			nil,
			httptestx.RequestOptionAuthorization("Bearer "+httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)),
			httptestx.RequestOptionContent("application/json"),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		require.Eventually(t, func() bool { return consumed.Count() == 1 }, 5*time.Second, 10*time.Millisecond)

		var decoded community.PublishedContent
		require.NoError(t, jsonx.Unmarshal(consumed.Snapshot()[0], &decoded))
		require.Equal(t, pc.ID, decoded.ID)
		require.NotEqual(t, timex.Inf(), decoded.TombstonedAt)
	})
}
