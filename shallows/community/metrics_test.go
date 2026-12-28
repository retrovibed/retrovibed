package community

import (
	"log"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/stretchr/testify/require"
)

func TestCommunityMetricInsert(t *testing.T) {
	log.SetFlags(log.Flags() | log.Lshortfile)
	ctx, done := testx.Context(t)
	defer done()

	q := sqltestx.Metadatabase(t)

	now := time.Now()
	metric := CommunityMetric{
		CommunityID: uuidx.Nil().String(),
		PeriodStart: now.Add(-24 * time.Hour),
		PeriodEnd:   now,
		Subscribers: 100,
	}

	require.NoError(t, CommunityMetricInsertWithDefaults(ctx, q, metric).Scan(&metric))
	require.NotEmpty(t, metric.ID)
	require.Equal(t, uint32(100), metric.Subscribers)
}

func TestCommunityMetricUpsert(t *testing.T) {
	ctx, done := testx.Context(t)
	defer done()

	q := sqltestx.Metadatabase(t)

	now := time.Now()
	metric := CommunityMetric{
		CommunityID: uuidx.Nil().String(),
		PeriodStart: now.Add(-24 * time.Hour),
		PeriodEnd:   now,
		Subscribers: 100,
	}

	require.NoError(t, CommunityMetricInsertWithDefaults(ctx, q, metric).Scan(&metric))
	require.Equal(t, uint32(100), metric.Subscribers)

	metric.Subscribers = 150
	require.NoError(t, CommunityMetricInsertWithDefaults(ctx, q, metric).Scan(&metric))
	require.Equal(t, uint32(150), metric.Subscribers)
}

func TestPublishedCASMetricInsert(t *testing.T) {
	ctx, done := testx.Context(t)
	defer done()

	q := sqltestx.Metadatabase(t)

	now := time.Now()
	metric := PublishedCASMetric{
		PublishedContentID: uuidx.Nil().String(),
		PeriodStart:        now.Add(-24 * time.Hour),
		PeriodEnd:          now,
		Archivers:          50,
		Bytes:              1024,
		Revenue:            2048,
	}

	require.NoError(t, PublishedCASMetricInsertWithDefaults(ctx, q, metric).Scan(&metric))
	require.NotEmpty(t, metric.ID)
	require.Equal(t, uint32(50), metric.Archivers)
	require.Equal(t, int64(1024), metric.Bytes)
	require.Equal(t, int64(2048), metric.Revenue)
}

func TestCommunityInsert(t *testing.T) {
	ctx, done := testx.Context(t)
	defer done()

	q := sqltestx.Metadatabase(t)

	now := time.Now()
	state := Community{
		ID:                         uuidx.Nil().String(),
		AccountID:                  uuidx.Nil().String(),
		Genres:                     uuidx.Nil().String(),
		SyncCursorPublishedContent: uuidx.Nil().String(),
		NextSyncAt:                 now,
	}

	require.NoError(t, CommunityInsertWithDefaults(ctx, q, state).Scan(&state))
	require.Equal(t, uuidx.Nil().String(), state.ID)
}

func TestCommunityUpsert(t *testing.T) {
	ctx, done := testx.Context(t)
	defer done()

	q := sqltestx.Metadatabase(t)

	now := time.Now()
	state := Community{
		ID:                         uuidx.Nil().String(),
		AccountID:                  uuidx.Nil().String(),
		Genres:                     uuidx.Nil().String(),
		SyncCursorPublishedContent: uuidx.Nil().String(),
		NextSyncAt:                 now,
	}

	require.NoError(t, CommunityInsertWithDefaults(ctx, q, state).Scan(&state))
	originalID := state.ID

	state.NextSyncAt = now.Add(time.Hour)
	require.NoError(t, CommunityInsertWithDefaults(ctx, q, state).Scan(&state))
	require.Equal(t, originalID, state.ID)

	t.Run("genres are only replaced when provided", func(t *testing.T) {
		news, jazz := ddiscapi.NewGenreSet(ddiscapi.GenreNews).String(), ddiscapi.NewGenreSet(ddiscapi.GenreMusicJazz).String()
		for _, tc := range []struct{ genres, expected string }{
			{news, news},
			{ddiscapi.NewGenreSet().String(), news},
			{jazz, jazz},
		} {
			state.Genres = tc.genres
			require.NoError(t, CommunityInsertWithDefaults(ctx, q, state).Scan(&state))
			require.Equal(t, tc.expected, state.Genres)
		}
	})

	t.Run("the sync cursor only moves forward", func(t *testing.T) {
		older, newer := uuidx.NewV7().String(), uuidx.NewV7().String()
		for _, tc := range []struct{ cursor, expected string }{
			{cursor: older, expected: older},
			{cursor: newer, expected: newer},
			{cursor: older, expected: newer},
			{cursor: uuidx.Nil().String(), expected: newer},
		} {
			state.SyncCursorPublishedContent = tc.cursor
			require.NoError(t, CommunityInsertWithDefaults(ctx, q, state).Scan(&state))
			require.Equal(t, tc.expected, state.SyncCursorPublishedContent)
		}
	})

	t.Run("the autodownload window and cache ttl only apply when created", func(t *testing.T) {
		created := Community{ID: uuidx.NewV7().String(), AccountID: state.AccountID, Genres: state.Genres, SyncCursorPublishedContent: uuidx.Nil().String(), AutodownloadWindow: 720 * time.Hour, CacheTTL: time.Hour}
		for range 2 {
			var stored Community
			require.NoError(t, CommunityInsertWithDefaults(ctx, q, created).Scan(&stored))
			require.Equal(t, 720*time.Hour, stored.AutodownloadWindow)
			require.Equal(t, time.Hour, stored.CacheTTL)
			created.AutodownloadWindow, created.CacheTTL = AutodownloadEverything, 0
		}
	})
}

func TestCommunityFindByID(t *testing.T) {
	ctx, done := testx.Context(t)
	defer done()

	q := sqltestx.Metadatabase(t)

	now := time.Now()
	state := Community{
		ID:                         uuidx.Nil().String(),
		AccountID:                  uuidx.Nil().String(),
		Genres:                     uuidx.Nil().String(),
		SyncCursorPublishedContent: uuidx.Nil().String(),
		NextSyncAt:                 now,
	}

	require.NoError(t, CommunityInsertWithDefaults(ctx, q, state).Scan(&state))

	var found Community
	require.NoError(t, CommunityFindByID(ctx, q, uuidx.Nil().String()).Scan(&found))
	require.Equal(t, state.ID, found.ID)
}

func TestPublishedCASMetricPerContentSearch(t *testing.T) {
	t.Run("returns one row per content with max archivers", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		now := time.Now()
		communityID := uuidx.NewV4().String()

		var pcA PublishedContent
		require.NoError(t, testx.Fake(&pcA, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.ID = uuidx.NewV4().String()
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV4().String()
			p.MagnetURI = "magnet:?xt=urn:btih:contentA"
			p.LibraryID = uuidx.NewV4().String()
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pcA).Scan(&pcA))

		metricA1 := PublishedCASMetric{
			PublishedContentID: pcA.ID,
			PeriodStart:        now.AddDate(0, 0, -3),
			PeriodEnd:          now.AddDate(0, 0, -3),
			Archivers:          10,
		}
		require.NoError(t, PublishedCASMetricInsertWithDefaults(ctx, q, metricA1).Scan(&metricA1))

		metricA2 := PublishedCASMetric{
			PublishedContentID: pcA.ID,
			PeriodStart:        now.AddDate(0, 0, -2),
			PeriodEnd:          now.AddDate(0, 0, -2),
			Archivers:          15,
		}
		require.NoError(t, PublishedCASMetricInsertWithDefaults(ctx, q, metricA2).Scan(&metricA2))

		metricA3 := PublishedCASMetric{
			PublishedContentID: pcA.ID,
			PeriodStart:        now.AddDate(0, 0, -1),
			PeriodEnd:          now.AddDate(0, 0, -1),
			Archivers:          20,
		}
		require.NoError(t, PublishedCASMetricInsertWithDefaults(ctx, q, metricA3).Scan(&metricA3))

		periodStart := now.AddDate(0, 0, -7)
		periodEnd := now

		results, err := PublishedCASMetricPerContentSearch(ctx, q, communityID, periodStart, periodEnd)
		require.NoError(t, err)
		require.Len(t, results, 1, "should return one row per content, not one per daily metric")
		require.Equal(t, pcA.ID, results[0].PublishedContentID)
		require.Equal(t, uint32(20), results[0].Archivers, "should return max archivers (20), not sum (45)")
	})
}

func TestPublishedContentMultipleCommunities(t *testing.T) {
	t.Run("same library item can be published to multiple communities", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		libraryID := uuidx.NewV4().String()
		knownMediaID := uuidx.NewV4().String()
		communityA := uuidx.NewV4().String()
		communityB := uuidx.NewV4().String()

		var pcA PublishedContent
		require.NoError(t, testx.Fake(&pcA, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.CommunityID = communityA
			p.KnownMediaID = knownMediaID
			p.MagnetURI = "magnet:?xt=urn:btih:abc123"
			p.LibraryID = libraryID
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pcA).Scan(&pcA))
		require.NotEmpty(t, pcA.ID)

		var pcB PublishedContent
		require.NoError(t, testx.Fake(&pcB, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.CommunityID = communityB
			p.KnownMediaID = knownMediaID
			p.MagnetURI = "magnet:?xt=urn:btih:abc123"
			p.LibraryID = libraryID
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pcB).Scan(&pcB))
		require.NotEmpty(t, pcB.ID)
		require.NotEqual(t, pcA.ID, pcB.ID)

		var foundA PublishedContent
		require.NoError(t, PublishedContentFindByID(ctx, q, pcA.ID).Scan(&foundA))
		require.Equal(t, communityA, foundA.CommunityID)
		require.Equal(t, libraryID, foundA.LibraryID)

		var foundB PublishedContent
		require.NoError(t, PublishedContentFindByID(ctx, q, pcB.ID).Scan(&foundB))
		require.Equal(t, communityB, foundB.CommunityID)
		require.Equal(t, libraryID, foundB.LibraryID)
	})
}

func TestPublishedContentRepublish(t *testing.T) {
	t.Run("republishing same library item to same community updates magnet uri", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		libraryID := uuidx.NewV4().String()
		knownMediaID := uuidx.NewV4().String()
		communityID := uuidx.NewV4().String()

		var pc PublishedContent
		require.NoError(t, testx.Fake(&pc, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = knownMediaID
			p.MagnetURI = "magnet:?xt=urn:btih:original"
			p.LibraryID = libraryID
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))
		originalID := pc.ID
		require.NotEmpty(t, originalID)

		var pc2 PublishedContent
		require.NoError(t, testx.Fake(&pc2, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = knownMediaID
			p.MagnetURI = "magnet:?xt=urn:btih:updated"
			p.LibraryID = libraryID
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pc2).Scan(&pc2))
		require.Equal(t, originalID, pc2.ID)
		require.Equal(t, "magnet:?xt=urn:btih:updated", pc2.MagnetURI)

		var found PublishedContent
		require.NoError(t, PublishedContentFindByID(ctx, q, originalID).Scan(&found))
		require.Equal(t, "magnet:?xt=urn:btih:updated", found.MagnetURI)
	})

	t.Run("republishing updates known_media_id", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		libraryID := uuidx.NewV4().String()
		knownMediaIDOriginal := uuidx.NewV4().String()
		knownMediaIDUpdated := uuidx.NewV4().String()
		communityID := uuidx.NewV4().String()

		var pc PublishedContent
		require.NoError(t, testx.Fake(&pc, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = knownMediaIDOriginal
			p.MagnetURI = "magnet:?xt=urn:btih:abc123"
			p.LibraryID = libraryID
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pc).Scan(&pc))
		originalID := pc.ID

		var pc2 PublishedContent
		require.NoError(t, testx.Fake(&pc2, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.CommunityID = communityID
			p.KnownMediaID = knownMediaIDUpdated
			p.MagnetURI = "magnet:?xt=urn:btih:abc123"
			p.LibraryID = libraryID
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pc2).Scan(&pc2))
		require.Equal(t, originalID, pc2.ID)

		var found PublishedContent
		require.NoError(t, PublishedContentFindByID(ctx, q, originalID).Scan(&found))
		require.Equal(t, knownMediaIDUpdated, found.KnownMediaID)
	})
}

func TestPublishedCASMetricAggregateSearch(t *testing.T) {
	t.Run("returns max archivers per content not sum of all metrics", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		now := time.Now()
		communityID := uuidx.NewV4().String()

		var pcA PublishedContent
		require.NoError(t, testx.Fake(&pcA, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.ID = uuidx.NewV4().String()
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV4().String()
			p.MagnetURI = "magnet:?xt=urn:btih:contentA"
			p.LibraryID = uuidx.NewV4().String()
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pcA).Scan(&pcA))

		var pcB PublishedContent
		require.NoError(t, testx.Fake(&pcB, PublishedContentOptionTestDefaults, func(p *PublishedContent) {
			p.ID = uuidx.NewV4().String()
			p.CommunityID = communityID
			p.KnownMediaID = uuidx.NewV4().String()
			p.MagnetURI = "magnet:?xt=urn:btih:contentB"
			p.LibraryID = uuidx.NewV4().String()
		}))
		require.NoError(t, PublishedContentInsertWithDefaults(ctx, q, pcB).Scan(&pcB))

		metricA1 := PublishedCASMetric{
			PublishedContentID: pcA.ID,
			PeriodStart:        now.AddDate(0, 0, -3),
			PeriodEnd:          now.AddDate(0, 0, -3),
			Archivers:          10,
		}
		require.NoError(t, PublishedCASMetricInsertWithDefaults(ctx, q, metricA1).Scan(&metricA1))

		metricA2 := PublishedCASMetric{
			PublishedContentID: pcA.ID,
			PeriodStart:        now.AddDate(0, 0, -2),
			PeriodEnd:          now.AddDate(0, 0, -2),
			Archivers:          15,
		}
		require.NoError(t, PublishedCASMetricInsertWithDefaults(ctx, q, metricA2).Scan(&metricA2))

		metricA3 := PublishedCASMetric{
			PublishedContentID: pcA.ID,
			PeriodStart:        now.AddDate(0, 0, -1),
			PeriodEnd:          now.AddDate(0, 0, -1),
			Archivers:          20,
		}
		require.NoError(t, PublishedCASMetricInsertWithDefaults(ctx, q, metricA3).Scan(&metricA3))

		metricB := PublishedCASMetric{
			PublishedContentID: pcB.ID,
			PeriodStart:        now.AddDate(0, 0, -1),
			PeriodEnd:          now.AddDate(0, 0, -1),
			Archivers:          30,
		}
		require.NoError(t, PublishedCASMetricInsertWithDefaults(ctx, q, metricB).Scan(&metricB))

		periodStart := now.AddDate(0, 0, -7)
		periodEnd := now

		totalArchivers, err := PublishedCASMetricAggregateSearch(ctx, q, communityID, periodStart, periodEnd)
		require.NoError(t, err)
		require.Equal(t, int32(50), totalArchivers, "should be max(A)=20 + max(B)=30 = 50, not sum of all metrics")
	})
}
