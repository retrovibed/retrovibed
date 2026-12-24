package cmdmedia

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestKnownQueryRun(t *testing.T) {
	t.Run("emits the input, output, confidence and garbled of each query", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		var out bytes.Buffer
		require.NoError(t, knownquery{}.run(ctx, strings.NewReader("{\"query\":\"Inception 2010\"}\n{\"query\":\"Dark Knight\"}\n"), &out, library.NewQueryCleanerFn(strings.ToUpper)))

		require.Equal(t, "{\"input\":\"Inception 2010\",\"output\":\"INCEPTION 2010\",\"confidence\":-1,\"garbled\":0}\n{\"input\":\"Dark Knight\",\"output\":\"DARK KNIGHT\",\"confidence\":-1,\"garbled\":0}\n", out.String())
	})

	t.Run("a failed clean is reported on its row and does not stop the run", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		var out bytes.Buffer
		require.NoError(t, knownquery{}.run(ctx, strings.NewReader("{\"query\":\"a\"}\n{\"query\":\"b\"}\n"), &out, library.QueryCleanerFn(func(_ context.Context, text string) (string, float32, float32, error) {
			if text == "a" {
				return "", 0.5, 0.25, errors.New("boom")
			}

			return text, 0.75, 0.125, nil
		})))

		require.Equal(t, "{\"input\":\"a\",\"output\":\"\",\"confidence\":0.5,\"garbled\":0.25,\"error\":\"boom\"}\n{\"input\":\"b\",\"output\":\"b\",\"confidence\":0.75,\"garbled\":0.125}\n", out.String())
	})

	t.Run("fails when stdin is empty", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		require.Error(t, knownquery{}.run(ctx, bytes.NewReader(nil), &bytes.Buffer{}, library.QueryCleanerNoop()))
	})
}
