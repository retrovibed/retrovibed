// Package kongx extends kong for plugins, which are invoked by a host that may be newer than they are.
package kongx

import (
	"os"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
)

// Parse is kong.Parse (parses os.Args[1:], exits on error) except flags the CLI doesn't declare are ignored
// instead of failing the invocation. Plugins use it so a host can pass flags added after the plugin was built.
func Parse(cli any, options ...kong.Option) *kong.Context {
	parser := kong.Must(cli, options...)
	kctx, err := parser.Parse(Known(parser.Model, os.Args[1:]))
	parser.FatalIfErrorf(err)
	return kctx
}

// Known returns args without the flags the model doesn't declare. kong has no ignore unknown flags option and
// stops tracing at the first one it rejects, so the filtering happens beforehand against the model.
//
// A flag may be given as --name, --name=value or --name value (and the short -n forms). An unknown flag is
// dropped along with the token after it when that token doesn't start with '-', its value being
// indistinguishable from a positional argument. Everything after a bare "--" is kept as is.
func Known(model *kong.Application, args []string) []string {
	node := model.Node
	out := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			return append(out, args[i:]...)
		}

		if !strings.HasPrefix(arg, "-") || arg == "-" {
			// a subcommand narrows the flags in scope, anything else is a positional.
			for _, child := range node.Children {
				if child.Type == kong.CommandNode && (child.Name == arg || slices.Contains(child.Aliases, arg)) {
					node = child
					break
				}
			}
			out = append(out, arg)
			continue
		}

		name, _, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		flag := lookup(node, name, strings.HasPrefix(arg, "--"))

		if flag == nil {
			if !hasValue && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
			}
			continue
		}

		out = append(out, arg)
		if !hasValue && !flag.IsBool() && !flag.IsCounter() && i+1 < len(args) {
			i++
			out = append(out, args[i])
		}
	}

	return out
}

// lookup finds the flag by name, or by short rune when the argument had a single dash, from the node and its ancestors.
func lookup(node *kong.Node, name string, long bool) *kong.Flag {
	for n := node; n != nil; n = n.Parent {
		for _, f := range n.Flags {
			if long && (f.Name == name || slices.Contains(f.Aliases, name)) {
				return f
			}
			if !long && f.Short != 0 && string(f.Short) == name {
				return f
			}
		}
	}
	return nil
}
