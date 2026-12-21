package ddisc_test

import (
	"context"
	"io"
	"sync/atomic"
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/stretchr/testify/require"
)

func TestTransfers(t *testing.T) {
	t.Run("should run one transfer per key no matter how many clients join", func(t *testing.T) {
		var (
			runs    atomic.Int32
			release = make(chan struct{})
			tr      = ddisc.NewTransfers()
		)

		run := func(ctx context.Context, dst io.Writer) error {
			runs.Add(1)
			<-release
			return nil
		}

		first := tr.Join(t.Context(), "a", 0, run)
		second := tr.Join(t.Context(), "a", 0, run)
		require.Same(t, first, second)
		require.Same(t, first, tr.Get("a"))

		close(release)
		<-first.Done()
		require.NoError(t, first.Err())
		require.EqualValues(t, 1, runs.Load())
	})

	t.Run("should share the transfer between ids of the same uri", func(t *testing.T) {
		var (
			runs    atomic.Int32
			release = make(chan struct{})
			tr      = ddisc.NewTransfers()
		)

		run := func(ctx context.Context, dst io.Writer) error {
			runs.Add(1)
			<-release
			return nil
		}

		first := tr.Join(t.Context(), ddisc.TransferKey("https://example.com/a.mp3"), 0, run)
		second := tr.Join(t.Context(), ddisc.TransferKey("https://example.com/a.mp3"), 0, run)
		require.Same(t, first, second)

		close(release)
		<-first.Done()
		require.EqualValues(t, 1, runs.Load())
	})

	t.Run("should not tie the transfer to the client that started it", func(t *testing.T) {
		var (
			tr      = ddisc.NewTransfers()
			release = make(chan struct{})
			ctxerr  = make(chan error, 1)
		)

		ctx, cancel := context.WithCancel(t.Context())
		x := tr.Join(ctx, "a", 0, func(ctx context.Context, dst io.Writer) error {
			<-release
			ctxerr <- ctx.Err()
			return nil
		})

		cancel()
		close(release)
		<-x.Done()
		require.NoError(t, <-ctxerr)
	})

	t.Run("should report the failure of the transfer and forget it", func(t *testing.T) {
		tr := ddisc.NewTransfers()
		cause := errorsx.New("boom")

		x := tr.Join(t.Context(), "a", 0, func(ctx context.Context, dst io.Writer) error {
			return cause
		})

		<-x.Done()
		require.ErrorIs(t, x.Err(), cause)
		require.Nil(t, tr.Get("a"), "a finished transfer must not be joined, the next client starts a new one")
	})

	t.Run("should count the partial download as downloaded", func(t *testing.T) {
		tr := ddisc.NewTransfers()
		release := make(chan struct{})

		x := tr.Join(t.Context(), "a", 100, func(ctx context.Context, dst io.Writer) error {
			<-release
			_, err := dst.Write([]byte("hello"))
			return err
		})

		require.EqualValues(t, 100, x.Downloaded())
		close(release)
		<-x.Done()
		require.EqualValues(t, 105, x.Downloaded())
	})

	t.Run("should wake the clients watching on progress and on the end", func(t *testing.T) {
		var (
			tr      = ddisc.NewTransfers()
			written = make(chan struct{})
			release = make(chan struct{})
		)

		x := tr.Join(t.Context(), "a", 0, func(ctx context.Context, dst io.Writer) error {
			_, err := dst.Write([]byte("hello"))
			close(written)
			<-release
			return err
		})

		require.EqualValues(t, 5, x.Wait(t.Context(), 0))
		<-written

		// nothing moves until the transfer ends, which wakes the watcher with what it has seen.
		close(release)
		require.EqualValues(t, 5, x.Wait(t.Context(), 5))
		<-x.Done()
	})

	t.Run("should stop waiting when the client leaves", func(t *testing.T) {
		tr := ddisc.NewTransfers()
		release := make(chan struct{})
		defer close(release)

		x := tr.Join(t.Context(), "a", 0, func(ctx context.Context, dst io.Writer) error {
			<-release
			return nil
		})

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		require.EqualValues(t, 0, x.Wait(ctx, 0))
	})
}
