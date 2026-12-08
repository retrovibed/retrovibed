package wireguardx

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWithMax(t *testing.T) {
	t.Run("sets a positive duration", func(t *testing.T) {
		var o autohealOptions
		WithMax(10 * time.Minute)(&o)
		require.Equal(t, 10*time.Minute, o.max)
	})

	t.Run("zero is ignored so the default is kept", func(t *testing.T) {
		var o autohealOptions
		WithMax(0)(&o)
		require.Zero(t, o.max)
	})

	t.Run("zero does not override an earlier fallback", func(t *testing.T) {
		// the environment fallback is applied first, a zero database value must not clear it.
		var o autohealOptions
		WithMax(30 * time.Minute)(&o)
		WithMax(0)(&o)
		require.Equal(t, 30*time.Minute, o.max)
	})

	t.Run("later positive value takes precedence", func(t *testing.T) {
		var o autohealOptions
		WithMax(30 * time.Minute)(&o)
		WithMax(5 * time.Minute)(&o)
		require.Equal(t, 5*time.Minute, o.max)
	})

	t.Run("negative is ignored", func(t *testing.T) {
		var o autohealOptions
		WithMax(-time.Second)(&o)
		require.Zero(t, o.max)
	})
}
