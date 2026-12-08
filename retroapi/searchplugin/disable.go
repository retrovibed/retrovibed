package searchplugin

import (
	"os"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
)

// Disable creates the flag file that disables the plugin at path (the .wasm file), see Disabled.
// disabling a disabled plugin is not an error.
func Disable(path string) error {
	f, err := os.OpenFile(disabledPath(path), os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return errorsx.Wrapf(err, "unable to disable search plugin: %s", path)
	}

	return f.Close()
}
