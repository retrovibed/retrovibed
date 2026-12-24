package ddisc_test

import (
	"context"
	"errors"
	"testing"

	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/neurals"
	"github.com/stretchr/testify/require"
)

func TestKnownMediaDetector(t *testing.T) {
	t.Run("should stamp a known-media-id onto an unresolved candidate", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		var known library.Known
		require.NoError(t, testx.Fake(&known, library.KnownOptionTestDefaults, library.KnownOptionMimetype(mimex.Video)))
		known.Title = "The Grand Budapest Hotel"
		library.KnownOptionAutoDescription(&known)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, q, known).Scan(&known))

		id := int160.Random()
		cand := ddisc.NewDiscovered(&id,
			ddisc.DiscoveredOptionTitle(known.Title),
			ddisc.DiscoveredOptionMimetype(mimex.Video),
		)
		require.Equal(t, uuidx.Nil().String(), cand.KnownMediaID, "candidate must start unresolved for the detector to have anything to do")

		seq := ddisc.KnownMediaDetector(q, library.QueryCleanerNoop())(fakeDiscoverSeq{results: []ddisc.Discovered{cand}})

		var got []ddisc.Discovered
		for d := range seq.Each(ctx) {
			got = append(got, d)
		}
		require.NoError(t, seq.Err())
		require.Len(t, got, 1)
		require.Equal(t, known.UID, got[0].KnownMediaID)
	})

	t.Run("should leave an already resolved candidate alone", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		kid := uuidx.NewV4().String()
		id := int160.Random()
		cand := ddisc.NewDiscovered(&id,
			ddisc.DiscoveredOptionKnownMedia(kid),
			ddisc.DiscoveredOptionTitle("some completely unrelated title"),
			ddisc.DiscoveredOptionMimetype(mimex.Video),
		)

		seq := ddisc.KnownMediaDetector(q, library.QueryCleanerNoop())(fakeDiscoverSeq{results: []ddisc.Discovered{cand}})

		var got []ddisc.Discovered
		for d := range seq.Each(ctx) {
			got = append(got, d)
		}
		require.NoError(t, seq.Err())
		require.Len(t, got, 1)
		require.Equal(t, kid, got[0].KnownMediaID, "a candidate that already carries a known-media-id must not be overwritten")
	})

	t.Run("should leave a candidate unresolved when its title fails to clean but keep processing the rest", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := sqltestx.Metadatabase(t)

		var known library.Known
		require.NoError(t, testx.Fake(&known, library.KnownOptionTestDefaults, library.KnownOptionMimetype(mimex.Video)))
		known.Title = "The Grand Budapest Hotel"
		library.KnownOptionAutoDescription(&known)
		require.NoError(t, library.KnownInsertWithDefaults(ctx, q, known).Scan(&known))

		failingID := int160.Random()
		failing := ddisc.NewDiscovered(&failingID,
			ddisc.DiscoveredOptionTitle("trigger clean failure"),
			ddisc.DiscoveredOptionMimetype(mimex.Video),
		)

		okID := int160.Random()
		ok := ddisc.NewDiscovered(&okID,
			ddisc.DiscoveredOptionTitle(known.Title),
			ddisc.DiscoveredOptionMimetype(mimex.Video),
		)

		cleaner := library.QueryCleanerFn(func(_ context.Context, text string) (string, float32, float32, error) {
			if text == failing.Title {
				return "", neurals.ConfidenceUnknown, 0, errors.New("boom")
			}
			return text, neurals.ConfidenceUnknown, 0, nil
		})

		seq := ddisc.KnownMediaDetector(q, cleaner)(fakeDiscoverSeq{results: []ddisc.Discovered{failing, ok}})

		var got []ddisc.Discovered
		for d := range seq.Each(ctx) {
			got = append(got, d)
		}
		require.NoError(t, seq.Err(), "a per-candidate clean failure must be logged, not surfaced as the sequence error")
		require.Len(t, got, 2, "a clean failure must not drop the candidate, the rest of the sequence keeps processing")
		require.Equal(t, uuidx.Nil().String(), got[0].KnownMediaID, "the failing candidate is yielded unresolved")
		require.Equal(t, known.UID, got[1].KnownMediaID)
	})
}
