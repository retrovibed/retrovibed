package ratex

import "golang.org/x/time/rate"

// config is what Options build; rates are events/sec.
type config struct {
	initial  rate.Limit
	min      rate.Limit
	unit     rate.Limit
	collapse uint
}

// Option configures NewDynamic.
type Option func(*config)
