package netx

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestPacedAdmit(t *testing.T) {
	t.Run("a new key with a token is fresh and then known", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))

		fresh, err := p.admit(t.Context(), []byte("a"))
		require.NoError(t, err)
		require.True(t, fresh)

		fresh, err = p.admit(t.Context(), []byte("a"))
		require.NoError(t, err)
		require.False(t, fresh)
		require.Equal(t, uint64(1), p.Established())
	})

	t.Run("a new key without a token is pending and stays unknown", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		_, err := p.admit(t.Context(), []byte("a"))
		require.NoError(t, err)

		for range 2 { // the retry is judged by the limiter again.
			fresh, err := p.admit(t.Context(), []byte("b"))
			b, ok := errors.AsType[pending](err)
			require.True(t, ok)
			require.False(t, fresh)
			b.cancel()
		}
		require.Equal(t, uint64(1), p.Established())
		require.Equal(t, uint64(2), p.Refused())
	})

	t.Run("waiting out a pending key establishes it", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(1000, 1), ratex.Initial(1000), ratex.Min(1), ratex.Unit(1)))
		_, err := p.admit(t.Context(), []byte("a"))
		require.NoError(t, err)

		_, err = p.admit(t.Context(), []byte("b"))
		b, ok := errors.AsType[pending](err)
		require.True(t, ok)
		require.NoError(t, b.wait(t.Context()))
		require.Equal(t, uint64(2), p.Established())

		fresh, err := p.admit(t.Context(), []byte("b"))
		require.NoError(t, err)
		require.False(t, fresh)
	})

	t.Run("a wait that is cancelled is refused and stays unknown", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(1), ratex.Min(1), ratex.Unit(1)))
		_, err := p.admit(t.Context(), []byte("a"))
		require.NoError(t, err)

		_, err = p.admit(t.Context(), []byte("b"))
		b, ok := errors.AsType[pending](err)
		require.True(t, ok)

		ctx, done := context.WithCancel(t.Context())
		done()
		require.ErrorIs(t, b.wait(ctx), context.Canceled)
		require.Equal(t, uint64(1), p.Refused())
		require.Equal(t, uint64(1), p.Established())
	})

	t.Run("a delay beyond the deadline is a refusal and not pending", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(1), ratex.Min(1), ratex.Unit(1)))
		_, err := p.admit(t.Context(), []byte("a"))
		require.NoError(t, err)

		ctx, done := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer done()
		_, err = p.admit(ctx, []byte("b"))
		require.ErrorIs(t, err, context.DeadlineExceeded)
		_, ok := errors.AsType[pending](err)
		require.False(t, ok)
		require.Equal(t, uint64(1), p.Refused())
		require.Greater(t, p.limit.ReserveN(time.Now(), 1).Delay(), time.Duration(0), "the refused token was given back, not spent twice")
	})

	t.Run("a done context is a refusal", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1)))
		ctx, done := context.WithCancel(t.Context())
		done()

		_, err := p.admit(ctx, []byte("a"))
		require.ErrorIs(t, err, context.Canceled)
		require.Equal(t, uint64(1), p.Refused())
	})

	t.Run("a limiter without a burst is a refusal", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 0)))

		_, err := p.admit(t.Context(), []byte("a"))
		require.ErrorIs(t, err, errPacedBurst)
		require.Equal(t, uint64(1), p.Refused())
	})

	t.Run("simultaneous first contacts to one key pay once", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 16), ratex.Initial(100), ratex.Min(1), ratex.Unit(1)))
		var fresh atomic.Int32

		var wg sync.WaitGroup
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				f, err := p.admit(t.Context(), []byte("a"))
				require.NoError(t, err)
				if f {
					fresh.Add(1)
				}
			}()
		}
		wg.Wait()
		require.Equal(t, int32(1), fresh.Load())
		require.Equal(t, uint64(1), p.Established())
	})

	t.Run("concurrent admits of many keys are race free", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(1000, 1000), ratex.Initial(1000), ratex.Min(1), ratex.Unit(1)))

		var wg sync.WaitGroup
		for i := range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 50 {
					_, err := p.admit(t.Context(), []byte{byte(i % 4)})
					if b, ok := errors.AsType[pending](err); ok {
						b.cancel()
					}
				}
			}()
		}
		wg.Wait()
	})
}
