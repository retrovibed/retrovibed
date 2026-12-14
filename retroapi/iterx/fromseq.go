package iterx

import (
	"context"
	"iter"
)

// FromSeq adapts a plain iter.Seq into a Seq so it can be composed with the
// other iterx combinators (Take, Filter, ...). A plain iter.Seq has no error
// channel, so Err always reports nil.
func FromSeq[T any](s iter.Seq[T]) Seq[T] {
	return &seqSeq[T]{seq: s}
}

type seqSeq[T any] struct {
	seq iter.Seq[T]
}

func (t *seqSeq[T]) Each(context.Context) iter.Seq[T] {
	return t.seq
}

func (t *seqSeq[T]) Err() error {
	return nil
}
