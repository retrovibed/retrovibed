package searchplugin

import (
	"errors"
	"os"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
)

// Enable removes the flag file that disables the plugin at path (the .wasm file), see Disabled.
// enabling a plugin that is not disabled is not an error.
func Enable(path string) error {
	if err := os.Remove(disabledPath(path)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errorsx.Wrapf(err, "unable to enable search plugin: %s", path)
	}

	return nil
}
