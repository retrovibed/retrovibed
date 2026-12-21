package kongx_test

import (
	"testing"

	"github.com/alecthomas/kong"
	"github.com/retrovibed/retrovibed/retroapi/kongx"
	"github.com/stretchr/testify/require"
)

func TestKnown(t *testing.T) {
	var cli struct {
		Verbose bool `short:"v" help:"global"`
		Search  struct {
			Query string   `flag:"" name:"query"`
			Genre []string `flag:"" name:"genre"`
			Adult bool     `flag:"" name:"adult"`
		} `cmd:""`
		Other struct {
			Limit uint `flag:"" name:"limit"`
		} `cmd:""`
	}
	model := kong.Must(&cli).Model

	for _, c := range []struct {
		name     string
		args     []string
		expected []string
	}{
		{"all known", []string{"search", "--query", "a", "--adult"}, []string{"search", "--query", "a", "--adult"}},
		{"unknown bool flag last", []string{"search", "--query", "a", "--future"}, []string{"search", "--query", "a"}},
		{"unknown flag first", []string{"search", "--future", "--query", "a"}, []string{"search", "--query", "a"}},
		{"unknown flag with value", []string{"search", "--future", "x", "--query", "a"}, []string{"search", "--query", "a"}},
		{"unknown flag with equals", []string{"search", "--future=x", "--query", "a"}, []string{"search", "--query", "a"}},
		{"repeated known flag", []string{"search", "--genre", "a", "--genre", "b"}, []string{"search", "--genre", "a", "--genre", "b"}},
		{"known flag value starting with a dash", []string{"search", "--query", "-x"}, []string{"search", "--query", "-x"}},
		{"bool flag does not take the next token", []string{"search", "--adult", "positional"}, []string{"search", "--adult", "positional"}},
		{"global short flag", []string{"search", "-v", "--query", "a"}, []string{"search", "-v", "--query", "a"}},
		{"unknown short flag", []string{"search", "-z", "--query", "a"}, []string{"search", "--query", "a"}},
		{"flag of another command is unknown", []string{"search", "--limit", "3", "--query", "a"}, []string{"search", "--query", "a"}},
		{"flag of the subcommand in scope", []string{"other", "--limit", "3"}, []string{"other", "--limit", "3"}},
		{"after the terminator is kept", []string{"search", "--", "--future"}, []string{"search", "--", "--future"}},
		{"no args", nil, []string{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.expected, kongx.Known(model, c.args))
		})
	}
}
