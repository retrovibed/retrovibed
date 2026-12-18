package envx_test

import (
	"path/filepath"
	"testing"

	"github.com/retrovibed/retrovibed/shallows/internal/envx"
	"github.com/stretchr/testify/require"
)

func TestWriteFile(t *testing.T) {
	t.Run("round trips through FromPath", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "out.env")
		require.NoError(t, envx.WriteFile(path, []string{"A=1", "B=2"}))

		pairs, err := envx.FromPath(path)
		require.NoError(t, err)
		require.Equal(t, []string{"A=1", "B=2"}, pairs)
	})
}
