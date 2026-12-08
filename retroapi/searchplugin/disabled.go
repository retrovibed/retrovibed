package searchplugin

import "os"

// Disabled reports whether the plugin at the given path (the .wasm file) is disabled.
// a plugin is disabled by a flag file next to it, the same name with a .disabled extension
// (foo.wasm -> foo.disabled). the plugin stays installed and loaded so it is still listed and its
// settings can still be edited, it is only skipped when searching.
func Disabled(path string) bool {
	_, err := os.Stat(disabledPath(path))
	return err == nil
}
