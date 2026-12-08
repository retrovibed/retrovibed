package wireguardx

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewSettleBackoff(t *testing.T) {
	t.Run("starts at the expiry", func(t *testing.T) {
		b := newSettleBackoff(time.Minute, time.Hour)
		require.Equal(t, time.Minute, b.Backoff(0))
	})

	t.Run("doubles with each attempt", func(t *testing.T) {
		b := newSettleBackoff(time.Minute, time.Hour)
		require.Equal(t, 2*time.Minute, b.Backoff(1))
		require.Equal(t, 4*time.Minute, b.Backoff(2))
		require.Equal(t, 8*time.Minute, b.Backoff(3))
	})

	t.Run("capped at the max", func(t *testing.T) {
		b := newSettleBackoff(time.Minute, 10*time.Minute)
		require.Equal(t, 8*time.Minute, b.Backoff(3))
		require.Equal(t, 10*time.Minute, b.Backoff(4))
		require.Equal(t, 10*time.Minute, b.Backoff(10))
	})

	t.Run("large attempts do not overflow past the max", func(t *testing.T) {
		b := newSettleBackoff(time.Minute, 10*time.Minute)
		require.Equal(t, 10*time.Minute, b.Backoff(200))
	})

	t.Run("never below the expiry when the max is smaller", func(t *testing.T) {
		b := newSettleBackoff(time.Minute, 10*time.Second)
		require.Equal(t, time.Minute, b.Backoff(0))
		require.Equal(t, time.Minute, b.Backoff(5))
	})
}
