package communityapi_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/httpauthtest"
	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/internal/formx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/stretchr/testify/require"
)

func TestPublishedListEndpoint(t *testing.T) {
	t.Run("returns published content for a community", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		lmd1 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Description:    "first media",
			Bytes:          1024,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd1).Scan(&lmd1))

		lmd2 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Description:    "second media",
			Bytes:          2048,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd2).Scan(&lmd2))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		// Publish two items to the same community.
		for _, lid := range []string{lmd1.ID, lmd2.ID} {
			body, err := json.Marshal(&communityapi.PublishContentRequest{
				PublishedContent: &communityapi.PublishedContent{LibraryId: lid},
			})
			require.NoError(t, err)

			resp, req, err := httptestx.BuildRequestContextBytes(
				ctx,
				http.MethodPost,
				"/c/"+communityID,
				body,
				httptestx.RequestOptionAuthorization(token),
				httptestx.RequestOptionContent("application/json"),
			)
			require.NoError(t, err)
			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code)
		}

		// List published content.
		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodGet,
			"/c/"+communityID,
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result communityapi.PublishedContentSearchResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
		require.Len(t, result.Items, 2)

		ids := []string{result.Items[0].LibraryId, result.Items[1].LibraryId}
		require.Contains(t, ids, lmd1.ID)
		require.Contains(t, ids, lmd2.ID)
	})

	t.Run("excludes tombstoned content from results", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		lmd1 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Description:    "active media",
			Bytes:          1024,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd1).Scan(&lmd1))

		lmd2 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Description:    "tombstoned media",
			Bytes:          2048,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd2).Scan(&lmd2))

		var pc1 community.PublishedContent
		require.NoError(t, testx.Fake(&pc1, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.LibraryID = lmd1.ID
			p.Bytes = lmd1.Bytes
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc1).Scan(&pc1))

		var pc2 community.PublishedContent
		require.NoError(t, testx.Fake(&pc2, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.LibraryID = lmd2.ID
			p.Bytes = lmd2.Bytes
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc2).Scan(&pc2))
		require.NoError(t, community.PublishedContentTombstone(ctx, q, pc2.ID).Scan(&pc2))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodGet,
			"/c/"+communityID,
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result communityapi.PublishedContentSearchResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
		require.Len(t, result.Items, 1)
		require.Equal(t, lmd1.ID, result.Items[0].LibraryId)
	})

	t.Run("returns content sorted by published_at descending", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		lmd1 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Bytes:          1024,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd1).Scan(&lmd1))

		lmd2 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Bytes:          2048,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd2).Scan(&lmd2))

		now := time.Now()

		var pc1 community.PublishedContent
		require.NoError(t, testx.Fake(&pc1, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.LibraryID = lmd1.ID
			p.Bytes = lmd1.Bytes
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc1).Scan(&pc1))
		require.NoError(t, community.PublishedContentUpdatePublishedAt(ctx, q, pc1.ID, now.Add(-48*time.Hour)).Scan(&pc1))

		var pc2 community.PublishedContent
		require.NoError(t, testx.Fake(&pc2, community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
			p.CommunityID = communityID
			p.LibraryID = lmd2.ID
			p.Bytes = lmd2.Bytes
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc2).Scan(&pc2))
		require.NoError(t, community.PublishedContentUpdatePublishedAt(ctx, q, pc2.ID, now.Add(-24*time.Hour)).Scan(&pc2))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodGet,
			"/c/"+communityID,
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result communityapi.PublishedContentSearchResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
		require.Len(t, result.Items, 2)
		require.Equal(t, lmd2.ID, result.Items[0].LibraryId) // newer published_at first
		require.Equal(t, lmd1.ID, result.Items[1].LibraryId)
	})

	t.Run("filters content by query matching title", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		lmd1 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Bytes:          1024,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd1).Scan(&lmd1))

		lmd2 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Bytes:          2048,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd2).Scan(&lmd2))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		for _, item := range []struct {
			lid   string
			title string
		}{
			{lmd1.ID, "alpha video"},
			{lmd2.ID, "beta video"},
		} {
			body, err := json.Marshal(&communityapi.PublishContentRequest{
				PublishedContent: &communityapi.PublishedContent{LibraryId: item.lid, Title: item.title},
			})
			require.NoError(t, err)

			resp, req, err := httptestx.BuildRequestContextBytes(
				ctx,
				http.MethodPost,
				"/c/"+communityID,
				body,
				httptestx.RequestOptionAuthorization(token),
				httptestx.RequestOptionContent("application/json"),
			)
			require.NoError(t, err)
			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code)
		}

		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodGet,
			"/c/"+communityID+"?query=alpha",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result communityapi.PublishedContentSearchResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
		require.Len(t, result.Items, 1)
		require.Equal(t, lmd1.ID, result.Items[0].LibraryId)
	})

	t.Run("returns empty list when query matches no titles", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		lmd1 := library.Metadata{
			ID:             uuidx.NewV7().String(),
			Bytes:          1024,
			TorrentID:      uuidx.Nil().String(),
			KnownMediaID:   uuidx.Nil().String(),
			ArchiveID:      uuidx.Nil().String(),
			DirectoryID:    uuidx.Nil().String(),
			EncryptionSeed: uuidx.NewV4().String(),
		}
		require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmd1).Scan(&lmd1))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		body, err := json.Marshal(&communityapi.PublishContentRequest{
			PublishedContent: &communityapi.PublishedContent{LibraryId: lmd1.ID, Title: "specific title"},
		})
		require.NoError(t, err)

		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodPost,
			"/c/"+communityID,
			body,
			httptestx.RequestOptionAuthorization(token),
			httptestx.RequestOptionContent("application/json"),
		)
		require.NoError(t, err)
		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		resp, req, err = httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodGet,
			"/c/"+communityID+"?query=nomatch",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result communityapi.PublishedContentSearchResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
		require.Empty(t, result.Items)
	})

	t.Run("returns empty list for community with no content", func(t *testing.T) {
		var (
			ctx, done   = testx.Context(t)
			q           = sqltestx.Metadatabase(t)
			p           meta.Profile
			v           meta.Authz
			communityID = uuidx.NewV7().String()
			mediaDir    = t.TempDir()
			torrentDir  = t.TempDir()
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
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodGet,
			"/c/"+communityID,
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result communityapi.PublishedContentSearchResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
		require.Empty(t, result.Items)
	})

	t.Run("paginates results using limit and offset", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		now := time.Now()
		lmds := make([]library.Metadata, 3)
		pcs := make([]community.PublishedContent, 3)
		for i := range lmds {
			lmds[i] = library.Metadata{
				ID:             uuidx.NewV7().String(),
				Bytes:          1024,
				TorrentID:      uuidx.Nil().String(),
				KnownMediaID:   uuidx.Nil().String(),
				ArchiveID:      uuidx.Nil().String(),
				DirectoryID:    uuidx.Nil().String(),
				EncryptionSeed: uuidx.NewV4().String(),
			}
			require.NoError(t, library.MetadataInsertWithDefaults(ctx, q, lmds[i]).Scan(&lmds[i]))

			require.NoError(t, testx.Fake(&pcs[i], community.PublishedContentOptionTestDefaults, func(p *community.PublishedContent) {
				p.CommunityID = communityID
				p.LibraryID = lmds[i].ID
				p.Bytes = lmds[i].Bytes
			}))
			require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pcs[i]).Scan(&pcs[i]))
			// oldest -> newest: lmds[0], lmds[1], lmds[2]; published_at DESC returns lmds[2] first.
			require.NoError(t, community.PublishedContentUpdatePublishedAt(ctx, q, pcs[i].ID, now.Add(-time.Duration(len(lmds)-i)*24*time.Hour)).Scan(&pcs[i]))
		}

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		expectedOrder := []string{lmds[2].ID, lmds[1].ID, lmds[0].ID}
		var seen []string
		for page, offset := range []int{0, 1, 2} {
			resp, req, err := httptestx.BuildRequestContextBytes(
				ctx,
				http.MethodGet,
				"/c/"+communityID+"?limit=1&offset="+strconv.Itoa(offset),
				nil,
				httptestx.RequestOptionAuthorization(token),
			)
			require.NoError(t, err)

			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code)

			var result communityapi.PublishedContentSearchResponse
			require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
			require.Len(t, result.Items, 1, "page %d", page)
			require.Equal(t, expectedOrder[page], result.Items[0].LibraryId, "page %d", page)
			seen = append(seen, result.Items[0].LibraryId)
		}

		require.ElementsMatch(t, expectedOrder, seen, "pagination must cover every item exactly once")

		// requesting beyond the last page returns no items.
		resp, req, err := httptestx.BuildRequestContextBytes(
			ctx,
			http.MethodGet,
			"/c/"+communityID+"?limit=1&offset=3",
			nil,
			httptestx.RequestOptionAuthorization(token),
		)
		require.NoError(t, err)

		routes.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code)

		var result communityapi.PublishedContentSearchResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
		require.Empty(t, result.Items)
	})

	t.Run("filters content by created date range", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		now := time.Now().UTC()

		// created 72h, 48h and 24h ago.
		var oldest, middle, newest community.PublishedContent
		for i, pc := range []*community.PublishedContent{&oldest, &middle, &newest} {
			require.NoError(t, testx.Fake(pc, community.PublishedContentOptionTestDefaults, func(c *community.PublishedContent) {
				c.CommunityID = communityID
				c.LibraryID = uuidx.NewV7().String()
				c.MagnetURI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			}))
			require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, *pc).Scan(pc))
			_, err := q.ExecContext(ctx, "UPDATE published_content SET created_at = $1 WHERE id = $2", now.Add(-time.Duration(3-i)*24*time.Hour), pc.ID)
			require.NoError(t, err)
		}

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		for _, tc := range []struct {
			name     string
			created  *meta.DateRange
			expected []string
		}{
			{
				name:     "oldest bound only",
				created:  &meta.DateRange{Oldest: grpcx.EncodeTime(now.Add(-60 * time.Hour))},
				expected: []string{middle.ID, newest.ID},
			},
			{
				name:     "newest bound only",
				created:  &meta.DateRange{Newest: grpcx.EncodeTime(now.Add(-36 * time.Hour))},
				expected: []string{oldest.ID, middle.ID},
			},
			{
				name:     "both bounds",
				created:  &meta.DateRange{Oldest: grpcx.EncodeTime(now.Add(-60 * time.Hour)), Newest: grpcx.EncodeTime(now.Add(-36 * time.Hour))},
				expected: []string{middle.ID},
			},
			{
				name:     "range matching nothing",
				created:  &meta.DateRange{Oldest: grpcx.EncodeTime(now.Add(-12 * time.Hour))},
				expected: nil,
			},
		} {
			params, err := formx.NewEncoder().Encode(&communityapi.PublishedContentSearchRequest{Created: tc.created})
			require.NoError(t, err, tc.name)

			resp, req, err := httptestx.BuildRequestContextBytes(
				ctx,
				http.MethodGet,
				"/c/"+communityID+"?"+params.Encode(),
				nil,
				httptestx.RequestOptionAuthorization(token),
			)
			require.NoError(t, err, tc.name)

			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code, tc.name)

			var result communityapi.PublishedContentSearchResponse
			require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result), tc.name)

			ids := make([]string, 0, len(result.Items))
			for _, item := range result.Items {
				ids = append(ids, item.Id)
			}
			require.ElementsMatch(t, tc.expected, ids, tc.name)
		}
	})

	t.Run("filters content by published date range", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		now := time.Now().UTC()

		// uploaded 48h ago, uploaded 24h ago and not yet uploaded (infinity).
		var older, newer, pending community.PublishedContent
		for _, pc := range []*community.PublishedContent{&older, &newer, &pending} {
			require.NoError(t, testx.Fake(pc, community.PublishedContentOptionTestDefaults, func(c *community.PublishedContent) {
				c.CommunityID = communityID
				c.LibraryID = uuidx.NewV7().String()
				c.MagnetURI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			}))
			require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, *pc).Scan(pc))
		}
		require.NoError(t, community.PublishedContentUpdatePublishedAt(ctx, q, older.ID, now.Add(-48*time.Hour)).Scan(&older))
		require.NoError(t, community.PublishedContentUpdatePublishedAt(ctx, q, newer.ID, now.Add(-24*time.Hour)).Scan(&newer))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		for _, tc := range []struct {
			name      string
			published *meta.DateRange
			expected  []string
		}{
			{
				name:      "no range returns everything",
				published: nil,
				expected:  []string{older.ID, newer.ID, pending.ID},
			},
			{
				name:      "oldest of infinity returns only content not yet uploaded",
				published: &meta.DateRange{Oldest: grpcx.EncodeTime(timex.RFC3339Inf())},
				expected:  []string{pending.ID},
			},
			{
				name:      "newest of now returns only uploaded content",
				published: &meta.DateRange{Newest: grpcx.EncodeTime(now)},
				expected:  []string{older.ID, newer.ID},
			},
			{
				name:      "both bounds",
				published: &meta.DateRange{Oldest: grpcx.EncodeTime(now.Add(-36 * time.Hour)), Newest: grpcx.EncodeTime(now)},
				expected:  []string{newer.ID},
			},
		} {
			params, err := formx.NewEncoder().Encode(&communityapi.PublishedContentSearchRequest{Published: tc.published})
			require.NoError(t, err, tc.name)

			resp, req, err := httptestx.BuildRequestContextBytes(
				ctx,
				http.MethodGet,
				"/c/"+communityID+"?"+params.Encode(),
				nil,
				httptestx.RequestOptionAuthorization(token),
			)
			require.NoError(t, err, tc.name)

			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code, tc.name)

			var result communityapi.PublishedContentSearchResponse
			require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result), tc.name)

			ids := make([]string, 0, len(result.Items))
			for _, item := range result.Items {
				ids = append(ids, item.Id)
			}
			require.ElementsMatch(t, tc.expected, ids, tc.name)
		}
	})

	t.Run("filters content to ids after the sync cursor", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		// ids are uuidv7, space the inserts out so they sort in insertion order.
		var first, second, third community.PublishedContent
		for _, pc := range []*community.PublishedContent{&first, &second, &third} {
			require.NoError(t, testx.Fake(pc, community.PublishedContentOptionTestDefaults, func(c *community.PublishedContent) {
				c.CommunityID = communityID
				c.LibraryID = uuidx.NewV7().String()
				c.MagnetURI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
			}))
			require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, *pc).Scan(pc))
			time.Sleep(5 * time.Millisecond)
		}

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		for _, tc := range []struct {
			name     string
			sync     string
			expected []string
		}{
			{
				name:     "blank cursor returns everything",
				sync:     "",
				expected: []string{first.ID, second.ID, third.ID},
			},
			{
				name:     "cursor before everything returns everything",
				sync:     uuidx.NewV7AtTime(time.Now().Add(-time.Hour)).String(),
				expected: []string{first.ID, second.ID, third.ID},
			},
			{
				name:     "cursor is exclusive",
				sync:     first.ID,
				expected: []string{second.ID, third.ID},
			},
			{
				name:     "cursor on the last item returns nothing",
				sync:     third.ID,
				expected: nil,
			},
		} {
			params, err := formx.NewEncoder().Encode(&communityapi.PublishedContentSearchRequest{Sync: tc.sync})
			require.NoError(t, err, tc.name)

			resp, req, err := httptestx.BuildRequestContextBytes(
				ctx,
				http.MethodGet,
				"/c/"+communityID+"?"+params.Encode(),
				nil,
				httptestx.RequestOptionAuthorization(token),
			)
			require.NoError(t, err, tc.name)

			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code, tc.name)

			var result communityapi.PublishedContentSearchResponse
			require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result), tc.name)

			ids := make([]string, 0, len(result.Items))
			for _, item := range result.Items {
				ids = append(ids, item.Id)
			}
			require.ElementsMatch(t, tc.expected, ids, tc.name)
		}
	})

	t.Run("ignores an invalid date bound", func(t *testing.T) {
		var (
			ctx, done  = testx.Context(t)
			q          = sqltestx.Metadatabase(t)
			p          meta.Profile
			v          meta.Authz
			mediaDir   = t.TempDir()
			torrentDir = t.TempDir()
		)
		defer done()

		communityID := uuidx.NewV7().String()

		require.NoError(t, testx.Fake(&p, meta.ProfileOptionTestDefaults))
		require.NoError(t, meta.ProfileInsertWithDefaults(ctx, q, p).Scan(&p))
		require.NoError(t, testx.Fake(&v, meta.AuthzOptionProfileID(p.ID), meta.AuthzOptionAdmin))
		require.NoError(t, meta.AuthzInsertWithDefaults(ctx, q, v).Scan(&v))

		var pc community.PublishedContent
		require.NoError(t, testx.Fake(&pc, community.PublishedContentOptionTestDefaults, func(c *community.PublishedContent) {
			c.CommunityID = communityID
			c.LibraryID = uuidx.NewV7().String()
			c.MagnetURI = "magnet:?xt=urn:btih:0beec7b5ea3f0fdbc95d0dd47f3c5bc275da8a33"
		}))
		require.NoError(t, community.PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))

		routes := mux.NewRouter()
		communityapi.NewHTTPPublished(
			q,
			communityapi.HTTPPublishedOptionJWTSecret(httpauthtest.UnsafeJWTSecretSource),
			communityapi.HTTPPublishedOptionHTTPClient(&http.Client{}),
			communityapi.HTTPPublishedOptionPublishQueue(eqtestx.NewDisk(t)),
			communityapi.HTTPPublishedOptionMediaStorage(fsx.DirVirtual(mediaDir)),
			communityapi.HTTPPublishedOptionTorrentStorage(fsx.DirVirtual(torrentDir)),
		).Bind(routes.PathPrefix("/c").Subrouter())

		claims := metaapi.NewJWTClaim(metaapi.TokenFromRegisterClaims(jwtx.NewJWTClaims(p.ID, jwtx.ClaimsOptionAuthnExpiration()), metaapi.TokenOptionFromAuthz(v)))
		token := "Bearer " + httpauthtest.UnsafeToken(claims, httpauthtest.UnsafeJWTSecretSource)

		// an unparseable bound is treated as absent, so the content is not filtered out.
		for _, tc := range []struct {
			name   string
			params *communityapi.PublishedContentSearchRequest
		}{
			{name: "created", params: &communityapi.PublishedContentSearchRequest{Created: &meta.DateRange{Oldest: "yesterday"}}},
			{name: "published", params: &communityapi.PublishedContentSearchRequest{Published: &meta.DateRange{Newest: "tomorrow"}}},
		} {
			params, err := formx.NewEncoder().Encode(tc.params)
			require.NoError(t, err, tc.name)

			resp, req, err := httptestx.BuildRequestContextBytes(
				ctx,
				http.MethodGet,
				"/c/"+communityID+"?"+params.Encode(),
				nil,
				httptestx.RequestOptionAuthorization(token),
			)
			require.NoError(t, err, tc.name)

			routes.ServeHTTP(resp, req)
			require.Equal(t, http.StatusOK, resp.Code, tc.name)

			var result communityapi.PublishedContentSearchResponse
			require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result), tc.name)
			require.Len(t, result.Items, 1, tc.name)
			require.Equal(t, pc.ID, result.Items[0].Id, tc.name)
		}
	})
}
