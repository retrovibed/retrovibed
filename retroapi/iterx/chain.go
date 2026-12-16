package iterx

import (
	"context"
	"iter"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
)

func Chain[T any](choices ...Seq[T]) Seq[T] {
	return &chainseq[T]{inner: choices}
}

type chainseq[T any] struct {
	inner []Seq[T]
	err   error
}

func (t *chainseq[T]) Each(ctx context.Context) iter.Seq[T] {
	return func(yield func(T) bool) {
		defer func() {
			for _, s := range t.inner {
				t.err = errorsx.Compact(t.err, s.Err())
			}
			t.err = errorsx.Compact(t.err, ctx.Err())
		}()

		for _, s := range t.inner {
			if ctx.Err() != nil {
				return
			}
			for v := range s.Each(ctx) {
				if ctx.Err() != nil {
					return
				}
				if !yield(v) {
					return
				}
			}
		}
	}
}

func (t *chainseq[T]) Err() error {
	return t.err
}
