package ratex

// Collapse sets how many consecutive cutbacks, with no success between,
// drop the limit straight to Min. 0 disables.
func Collapse(n uint) Option {
	return func(c *config) { c.collapse = n }
}
