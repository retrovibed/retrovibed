package netx

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFlows(t *testing.T) {
	t.Run("an address is unknown until remembered", func(t *testing.T) {
		f := newFlows(1024, 0.01, time.Minute)
		require.False(t, f.known([]byte("192.0.2.1:6881")))
		require.False(t, f.known([]byte("192.0.2.1:6881"))) // knowing an address does not remember it.
		f.remember([]byte("192.0.2.1:6881"))
		require.True(t, f.known([]byte("192.0.2.1:6881")))
		require.False(t, f.known([]byte("192.0.2.2:6881")))
	})

	t.Run("an address survives one rotation", func(t *testing.T) {
		now := time.Now()
		f := newFlows(1024, 0.01, time.Minute)
		f.now = func() time.Time { return now }
		f.rotated = now

		f.remember([]byte("192.0.2.1:6881"))
		now = now.Add(time.Minute)
		require.True(t, f.known([]byte("192.0.2.1:6881")))
	})

	t.Run("an address untouched for two rotations is forgotten", func(t *testing.T) {
		now := time.Now()
		f := newFlows(1024, 0.01, time.Minute)
		f.now = func() time.Time { return now }
		f.rotated = now

		f.remember([]byte("192.0.2.1:6881"))
		now = now.Add(time.Minute)
		require.False(t, f.known([]byte("192.0.2.2:6881"))) // rotates, the first address is now only in prev.
		now = now.Add(time.Minute)
		require.False(t, f.known([]byte("192.0.2.3:6881"))) // rotates again, prev is dropped.
		require.False(t, f.known([]byte("192.0.2.1:6881")))
	})

	t.Run("an idle gap longer than two ttls forgets everything", func(t *testing.T) {
		now := time.Now()
		f := newFlows(1024, 0.01, time.Minute)
		f.now = func() time.Time { return now }
		f.rotated = now

		f.remember([]byte("192.0.2.1:6881"))
		now = now.Add(5 * time.Minute)
		require.False(t, f.known([]byte("192.0.2.1:6881")))
	})

	t.Run("a known address is kept alive for another ttl", func(t *testing.T) {
		now := time.Now()
		f := newFlows(1024, 0.01, time.Minute)
		f.now = func() time.Time { return now }
		f.rotated = now

		f.remember([]byte("192.0.2.1:6881"))
		now = now.Add(time.Minute)
		require.True(t, f.known([]byte("192.0.2.1:6881"))) // rotates, renewed into the current generation.
		now = now.Add(time.Minute)
		require.True(t, f.known([]byte("192.0.2.1:6881")))
	})
}

func TestFlowkey(t *testing.T) {
	t.Run("the same address on different networks is a different flow", func(t *testing.T) {
		f := newFlows(1024, 0.01, time.Minute)
		f.remember(flowkey("tcp", "192.0.2.1:6881"))
		require.False(t, f.known(flowkey("udp", "192.0.2.1:6881")))
		f.remember(flowkey("udp", "192.0.2.1:6881"))
		require.True(t, f.known(flowkey("tcp", "192.0.2.1:6881")))
		require.True(t, f.known(flowkey("udp", "192.0.2.1:6881")))
	})
}
