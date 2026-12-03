package fsx

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// concurrent first-time creators must never produce an interleaved file.
func TestAutoCachedConcurrentCreate(t *testing.T) {
	for i := 0; i < 50; i++ {
		path := filepath.Join(t.TempDir(), "cfg.json")
		long := []byte(fmt.Sprintf(`{"enabled":true,"padding":%q}`, strings.Repeat("x", 4096)))

		var wg sync.WaitGroup
		for j := 0; j < 8; j++ {
			content := long
			if j%2 == 0 {
				content = []byte(`{}`)
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := AutoCached(path, func() ([]byte, error) { return content, nil })
				require.NoError(t, err)
			}()
		}
		wg.Wait()

		encoded, err := AutoCached(path, func() ([]byte, error) { return nil, nil })
		require.NoError(t, err)
		require.True(t, json.Valid(encoded), "corrupt file: %q", encoded)
	}
}
