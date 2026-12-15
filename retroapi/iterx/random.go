package iterx

import (
	"context"
	"iter"
	"log"
	"math/rand"
	"slices"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
)

func Random[T any](choices ...Seq[T]) Seq[T] {
	return RandomSrc(rand.New(rand.NewSource(time.Now().UnixNano())), choices...)
}

func RandomSrc[T any](src rand.Source64, choices ...Seq[T]) Seq[T] {
	return &randomseq[T]{src: src, inner: choices}
}

type randomseq[T any] struct {
	src   rand.Source64
	inner []Seq[T]
	err   error
}

func (t *randomseq[T]) Each(ctx context.Context) iter.Seq[T] {
	next := make([]func() (T, bool), 0, len(t.inner))
	stop := make([]func(), 0, len(t.inner))
	for _, s := range t.inner {
		_next, _stop := iter.Pull(s.Each(ctx))
		next = append(next, _next)
		stop = append(stop, _stop)
	}

	return func(yield func(T) bool) {
		defer func() {
			for _, _s := range stop {
				_s()
			}
			for _, s := range t.inner {
				t.err = errorsx.Compact(t.err, s.Err())
			}
			t.err = errorsx.Compact(t.err, ctx.Err())
		}()

		log.Println("DERP DERP 0", len(next))
		for v, remaining := t.src.Uint64(), len(next); remaining > 0; v = t.src.Uint64() {
			if ctx.Err() != nil {
				return
			}
			idx := int(v) % len(next)
			idx = max(idx, -1*idx)

			log.Println("DERP DERP z", len(next), idx)
			n := next[idx]
			v, ok := n()
			if !ok {
				lold := len(next)
				next = slices.Delete(next, idx, idx+1)
				stop = slices.Delete(stop, idx, idx+1)
				remaining -= 1
				log.Println("DERP DERP DONE", lold, remaining)
				continue
			}

			if !yield(v) {
				return
			}
		}
	}
}

func (t *randomseq[T]) Err() error {
	return t.err
}
