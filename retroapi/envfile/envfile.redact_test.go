package envfile_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/envfile"
	"github.com/stretchr/testify/require"
)

func TestRedact(t *testing.T) {
	t.Run("masks values the declaration marks sensitive", func(t *testing.T) {
		declared := "# sensitive\nTOKEN=\"\"\nNAME=\"\"\n"
		got := envfile.Redact(declared, []envfile.Variable{
			{Key: "TOKEN", Value: "hunter2"},
			{Key: "NAME", Value: "alice"},
		})
		require.Equal(t, []envfile.Variable{
			{Key: "TOKEN", Value: envfile.Redacted, Sensitive: true},
			{Key: "NAME", Value: "alice"},
		}, got)
	})

	t.Run("masks values the declaration marks with the redacted value", func(t *testing.T) {
		got := envfile.Redact("TOKEN=\"*****\"\n", []envfile.Variable{{Key: "TOKEN", Value: "hunter2"}})
		require.Equal(t, envfile.Redacted, got[0].Value)
	})

	t.Run("leaves everything when nothing is declared sensitive", func(t *testing.T) {
		saved := []envfile.Variable{{Key: "TOKEN", Value: "hunter2"}}
		require.Equal(t, saved, envfile.Redact("TOKEN=\"\"\n", saved))
	})
}
