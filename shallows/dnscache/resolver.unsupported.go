package dnscache

import (
	"context"
	"errors"
)

// ErrResolver is a drop-in replacement for Resolver that refuses to resolve,
// returning errors.ErrUnsupported instead.
type ErrResolver struct{}

func (t ErrResolver) LookupHost(ctx context.Context, host string) ([]string, error) {
	return nil, errors.ErrUnsupported
}
