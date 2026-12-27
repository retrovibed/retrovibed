package eqx

import (
	"context"
	"errors"

	"github.com/egdaemon/eq"
)

type uninitialized struct{}

func (uninitialized) Enqueue(context.Context, []byte) error {
	return errors.ErrUnsupported
}

func (uninitialized) Consume(context.Context, Handler, ...eq.ConsumerOption) error {
	return errors.ErrUnsupported
}

// Uninitialized queue, every operation fails.
func Uninitialized() Queue {
	return uninitialized{}
}
