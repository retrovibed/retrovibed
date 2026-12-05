package ratex

import "golang.org/x/time/rate"

// Initial sets the starting limit, defaults to Min.
func Initial(r rate.Limit) Option {
	return func(c *config) { c.initial = r }
}
