package envfile_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/envfile"
	"github.com/stretchr/testify/require"
)

func TestRestore(t *testing.T) {
	t.Run("redacted value is replaced by the stored one", func(t *testing.T) {
		got := envfile.Restore("TOKEN=\"*****\"\n", []envfile.Variable{{Key: "TOKEN", Value: "hunter2"}})
		require.Equal(t, "TOKEN=hunter2\n", got)
	})

	t.Run("redacted value with nothing stored becomes blank", func(t *testing.T) {
		require.Equal(t, "TOKEN=\n", envfile.Restore("TOKEN=\"*****\"\n", nil))
	})

	t.Run("new values replace stored ones", func(t *testing.T) {
		content := "TOKEN=\"new\"\n"
		require.Equal(t, content, envfile.Restore(content, []envfile.Variable{{Key: "TOKEN", Value: "hunter2"}}))
	})

	t.Run("other lines are left byte identical", func(t *testing.T) {
		content := "# note\nNAME=\"bar\" # derp\nTOKEN=\"*****\" # secret\n"
		got := envfile.Restore(content, []envfile.Variable{{Key: "TOKEN", Value: "hunter2"}})
		require.Equal(t, "# note\nNAME=\"bar\" # derp\nTOKEN=hunter2 # secret\n", got)
	})
}
