package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/stretchr/testify/require"
)

// Registry only appends optional flags when they apply, and adds new ones over time, so a plugin must
// ignore flags it predates rather than fail the invocation.
func TestUnknownFlags(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "noop")
	build := exec.Command("go", "build", "-o", bin, ".")
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))

	run := func(t *testing.T, args ...string) (string, error) {
		var stdout, stderr bytes.Buffer
		cmd := exec.Command(bin, args...)
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		if err != nil {
			t.Log(stderr.String())
		}
		return stdout.String(), err
	}

	t.Run("search ignores an unknown boolean flag", func(t *testing.T) {
		stdout, err := run(t, "search", "--query", "ubuntu", "--future")
		require.NoError(t, err)

		var imp ddiscapi.Import
		require.NoError(t, json.Unmarshal([]byte(stdout), &imp))
		require.Contains(t, imp.Uri, "dn=ubuntu")
	})

	t.Run("search ignores an unknown flag with a value", func(t *testing.T) {
		stdout, err := run(t, "search", "--query", "ubuntu", "--future", "value")
		require.NoError(t, err)
		require.Contains(t, stdout, "dn=ubuntu")
	})

	t.Run("search ignores an unknown flag with an equals value", func(t *testing.T) {
		stdout, err := run(t, "search", "--query", "ubuntu", "--future=value")
		require.NoError(t, err)
		require.Contains(t, stdout, "dn=ubuntu")
	})

	t.Run("search ignores a repeated unknown flag", func(t *testing.T) {
		stdout, err := run(t, "search", "--query", "ubuntu", "--future", "a", "--future", "b")
		require.NoError(t, err)
		require.Contains(t, stdout, "dn=ubuntu")
	})

	t.Run("search known flags before an unknown one are still parsed", func(t *testing.T) {
		stdout, err := run(t, "search", "--query", "ubuntu", "--mimetype", "video", "--future", "value")
		require.NoError(t, err)

		var imp ddiscapi.Import
		require.NoError(t, json.Unmarshal([]byte(stdout), &imp))
		require.Contains(t, imp.Uri, "dn=ubuntu")
		require.Equal(t, "video", imp.Mimetype)

		stdout, err = run(t, "search", "--query", "ubuntu", "--public", "--future")
		require.NoError(t, err)
		// --public means this noop plugin returns nothing, proving the known flag was parsed.
		require.Empty(t, strings.TrimSpace(stdout))
	})

	t.Run("search known flags after an unknown one are still parsed", func(t *testing.T) {
		stdout, err := run(t, "search", "--future", "--query", "ubuntu", "--mimetype", "video")
		require.NoError(t, err)

		var imp ddiscapi.Import
		require.NoError(t, json.Unmarshal([]byte(stdout), &imp))
		require.Contains(t, imp.Uri, "dn=ubuntu")
		require.Equal(t, "video", imp.Mimetype)

		stdout, err = run(t, "search", "--future", "value", "--query", "ubuntu", "--public")
		require.NoError(t, err)
		require.Empty(t, strings.TrimSpace(stdout))
	})

	t.Run("search unknown flags interleaved with known flags", func(t *testing.T) {
		stdout, err := run(t, "search", "--a", "--query", "ubuntu", "--b=1", "--mimetype", "video", "--c", "x")
		require.NoError(t, err)
		require.Contains(t, stdout, "dn=ubuntu")
	})

	t.Run("search accepts genre", func(t *testing.T) {
		stdout, err := run(t, "search", "--query", "ubuntu", "--genre", string(ddiscapi.GenreVideoComedy), "--genre", string(ddiscapi.GenreVideoDrama))
		require.NoError(t, err)
		require.Contains(t, stdout, "dn=ubuntu")
	})

	t.Run("search still requires the query", func(t *testing.T) {
		_, err := run(t, "search", "--future")
		require.Error(t, err)
	})

	t.Run("recommendations ignores unknown flags", func(t *testing.T) {
		stdout, err := run(t, "recommendations", "--limit", "2", "--future", "value", "--other")
		require.NoError(t, err)
		require.Len(t, strings.Split(strings.TrimSpace(stdout), "\n"), 2)
	})
}
