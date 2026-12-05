package ratex

import "golang.org/x/time/rate"

// Min sets the floor the limit never drops below.
func Min(r rate.Limit) Option {
	return func(c *config) { c.min = r }
}
