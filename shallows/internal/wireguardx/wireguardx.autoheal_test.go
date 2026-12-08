package wireguardx

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// freshState returns an autohealState with lastRecovery backdated so the
// suppress guard does not interfere with the test scenario.
func freshState() autohealState {
	s := newAutohealState(autohealOptions{})
	s.lastRecovery = time.Now().Add(-1 * time.Hour)
	return s
}

func recentHandshake() int64 {
	return time.Now().Add(-10 * time.Second).Unix()
}

func staleHandshake(s autohealState) int64 {
	return time.Now().Add(-(s.backoff.Backoff(s.attempt) + time.Minute)).Unix()
}

func TestNeedsRecovery(t *testing.T) {
	t.Run("no peer", func(t *testing.T) {
		state := freshState()
		curr := Statistics{PeerKey: "", LastHandshakeSec: recentHandshake(), KeepaliveInterval: 25}
		require.False(t, state.needsRecovery(curr))
	})

	t.Run("no handshake ever", func(t *testing.T) {
		state := freshState()
		curr := Statistics{PeerKey: "abc", LastHandshakeSec: 0, KeepaliveInterval: 25}
		require.True(t, state.needsRecovery(curr))
	})

	t.Run("suppressed: handshake older than lastRecovery", func(t *testing.T) {
		state := newAutohealState(autohealOptions{}) // lastRecovery = time.Now()
		curr := Statistics{
			PeerKey:           "abc",
			KeepaliveInterval: 25,
			LastHandshakeSec:  time.Now().Add(-30 * time.Second).Unix(),
		}
		require.False(t, state.needsRecovery(curr))
	})

	t.Run("healthy: fresh handshake within expiry with keepalive", func(t *testing.T) {
		state := freshState()
		curr := Statistics{
			PeerKey:           "abc",
			KeepaliveInterval: 25,
			LastHandshakeSec:  recentHandshake(),
			TXBytes:           100,
			RXBytes:           100,
		}
		require.False(t, state.needsRecovery(curr))
	})

	t.Run("stale handshake with keepalive", func(t *testing.T) {
		state := freshState()
		curr := Statistics{
			PeerKey:           "abc",
			KeepaliveInterval: 25,
			LastHandshakeSec:  staleHandshake(state),
		}
		require.True(t, state.needsRecovery(curr))
	})

	t.Run("stale handshake without keepalive", func(t *testing.T) {
		state := freshState()
		curr := Statistics{
			PeerKey:           "abc",
			KeepaliveInterval: 0,
			LastHandshakeSec:  staleHandshake(state),
		}
		require.False(t, state.needsRecovery(curr))
	})

	t.Run("unbalanced pipe with baseline", func(t *testing.T) {
		state := freshState()
		state.prev = Statistics{TXBytes: 100, RXBytes: 500}
		curr := Statistics{
			PeerKey:          "abc",
			LastHandshakeSec: recentHandshake(),
			TXBytes:          200,
			RXBytes:          500,
		}
		require.True(t, state.needsRecovery(curr))
	})

	t.Run("settle window grown by attempts suppresses a recovery that would have fired", func(t *testing.T) {
		state := freshState()
		state.attempt = 2                                     // settle = 4 * 185s = 740s
		state.lastRecovery = time.Now().Add(-6 * time.Minute) // past the base 185s, inside the grown window
		curr := Statistics{PeerKey: "abc", LastHandshakeSec: 0, KeepaliveInterval: 25}
		require.False(t, state.needsRecovery(curr))
	})

	t.Run("settle window grown by attempts fires once it has passed", func(t *testing.T) {
		state := freshState()
		state.attempt = 2
		state.lastRecovery = time.Now().Add(-13 * time.Minute) // past 740s
		curr := Statistics{PeerKey: "abc", LastHandshakeSec: 0, KeepaliveInterval: 25}
		require.True(t, state.needsRecovery(curr))
	})

	t.Run("settle window is capped at the max", func(t *testing.T) {
		state := freshState()
		state.backoff = newSettleBackoff(10*time.Second, 20*time.Second)
		state.attempt = 30 // uncapped this would be enormous
		state.lastRecovery = time.Now().Add(-25 * time.Second)
		curr := Statistics{PeerKey: "abc", LastHandshakeSec: 0, KeepaliveInterval: 25}
		require.True(t, state.needsRecovery(curr))
	})

	t.Run("unbalanced pipe without baseline", func(t *testing.T) {
		state := freshState()
		state.prev = Statistics{TXBytes: 0, RXBytes: 0}
		curr := Statistics{
			PeerKey:          "abc",
			LastHandshakeSec: recentHandshake(),
			TXBytes:          100,
			RXBytes:          0,
		}
		require.False(t, state.needsRecovery(curr))
	})
}
