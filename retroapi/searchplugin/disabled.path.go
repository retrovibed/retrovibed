package searchplugin

import "strings"

// disabledPath is the flag file that disables the plugin at path (the .wasm file), see Disabled.
func disabledPath(path string) string {
	return strings.TrimSuffix(path, ".wasm") + ".disabled"
}
