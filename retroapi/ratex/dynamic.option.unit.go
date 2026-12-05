package ratex

import "golang.org/x/time/rate"

// Unit sets the growth quantum, the equivalent of QUIC's max datagram size.
// slow start adds one Unit per saturated success, cubic growth is 0.4 Unit/s^3.
// pick roughly the smallest meaningful change of the limit.
func Unit(r rate.Limit) Option {
	return func(c *config) { c.unit = r }
}
