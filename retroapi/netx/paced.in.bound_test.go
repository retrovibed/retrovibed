package netx

import (
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ratex"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestPacedInbound(t *testing.T) {
	t.Run("an address that sent us a packet is a known flow", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		key := flowkey("udp", "192.0.2.1:6881")

		p.inbound(key)

		require.True(t, p.flows.known(key))
	})

	t.Run("it takes no token and is not an established flow", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))

		p.inbound(flowkey("udp", "192.0.2.1:6881"))

		require.Equal(t, uint64(0), p.Established())
		require.Equal(t, uint64(0), p.Refused())
		fresh, err := p.admit(t.Context(), flowkey("udp", "192.0.2.2:6881")) // the token is still there.
		require.NoError(t, err)
		require.True(t, fresh)
	})

	t.Run("a known address is not admitted again", func(t *testing.T) {
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		key := flowkey("udp", "192.0.2.1:6881")

		p.inbound(key)

		fresh, err := p.admit(t.Context(), key)
		require.NoError(t, err)
		require.False(t, fresh)
		require.Equal(t, uint64(0), p.Established())
	})

	t.Run("an address only in the previous generation is renewed", func(t *testing.T) {
		now := time.Now()
		p := NewPaced(ratex.NewDynamic(rate.NewLimiter(100, 1), ratex.Initial(10), ratex.Min(1), ratex.Unit(1)))
		p.flows.now = func() time.Time { return now }
		p.flows.rotated = now
		key := flowkey("udp", "192.0.2.1:6881")

		p.inbound(key)
		now = now.Add(pacedFlowTTL) // rotates, the key is now only in prev.
		p.inbound(key)
		now = now.Add(pacedFlowTTL) // rotates again, prev is dropped unless the key was renewed.

		require.True(t, p.flows.known(key))
	})
}
