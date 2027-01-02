package library_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestEnqueueLineage(t *testing.T) {
	t.Run("queues an event for content with a lineage", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := eqtestx.NewQueue()
		e := library.LineageEvent{CommunityID: uuidx.NewV7().String(), LineageID: uuidx.NewV7().String(), ID: uuidx.NewV7().String(), Mimetype: "application/wasm"}
		require.NoError(t, library.EnqueueLineage(ctx, q, e))

		encoded, err := jsonx.Marshal(e)
		require.NoError(t, err)
		require.Equal(t, 1, q.Len())
		require.Equal(t, [][]byte{encoded}, q.Snapshot())
	})

	t.Run("queues nothing for content without a lineage", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		q := eqtestx.NewQueue()
		require.NoError(t, library.EnqueueLineage(ctx, q, library.LineageEvent{CommunityID: uuidx.NewV7().String(), LineageID: uuidx.Nil().String(), ID: uuidx.NewV7().String()}))
		require.NoError(t, library.EnqueueLineage(ctx, q, library.LineageEvent{CommunityID: uuidx.NewV7().String(), ID: uuidx.NewV7().String()}))
		require.Equal(t, 0, q.Len())
	})
}
