package uuidx_test

import (
	"testing"
	"time"

	. "github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/stretchr/testify/require"
)

func TestUUIDTime(t *testing.T) {
	t.Run("should return the timestamp embedded by NewV7AtTime to the millisecond", func(t *testing.T) {
		ts := time.Date(2020, time.January, 2, 3, 4, 5, 6_000_000, time.UTC)
		require.True(t, ts.Equal(NewV7AtTime(ts).Time()))
	})

	t.Run("should be close to now for a new v7 uuid", func(t *testing.T) {
		require.WithinDuration(t, time.Now(), NewV7().Time(), time.Minute)
	})

	t.Run("should step back an hour with NewV7AtTime", func(t *testing.T) {
		u := NewV7()
		earlier := NewV7AtTime(u.Time().Add(-time.Hour))
		require.Equal(t, -1, earlier.Compare(u))
		require.WithinDuration(t, u.Time().Add(-time.Hour), earlier.Time(), time.Millisecond)
	})
}
