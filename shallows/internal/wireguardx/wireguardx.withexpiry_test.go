package wireguardx

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWithExpiry(t *testing.T) {
	t.Run("sets a positive duration", func(t *testing.T) {
		var o autohealOptions
		WithExpiry(90 * time.Second)(&o)
		require.Equal(t, 90*time.Second, o.expiry)
	})

	t.Run("zero is ignored so the default is kept", func(t *testing.T) {
		var o autohealOptions
		WithExpiry(0)(&o)
		require.Zero(t, o.expiry)
	})

	t.Run("zero does not clear a previously set value", func(t *testing.T) {
		var o autohealOptions
		WithExpiry(90 * time.Second)(&o)
		WithExpiry(0)(&o)
		require.Equal(t, 90*time.Second, o.expiry)
	})

	t.Run("negative is ignored", func(t *testing.T) {
		var o autohealOptions
		WithExpiry(-time.Second)(&o)
		require.Zero(t, o.expiry)
	})
}
