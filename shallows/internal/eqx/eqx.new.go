package eqx

import (
	"github.com/egdaemon/eq"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
)

// New broker storing its queues within the directory.
func New(dir string) (*eq.Broker, error) {
	b, err := eq.New(dir)
	return b, errorsx.Wrapf(err, "unable to create queue broker: %s", dir)
}
