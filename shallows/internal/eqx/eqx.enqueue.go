package eqx

import (
	"context"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
)

// Enqueue the json encoding of v.
func Enqueue(ctx context.Context, q Queue, v any) error {
	encoded, err := jsonx.Marshal(v)
	if err != nil {
		return errorsx.Wrap(err, "failed to encode")
	}

	return q.Enqueue(ctx, encoded)
}
