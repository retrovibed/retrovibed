package cmdopts

import "io"

// Stdout is the kong binding commands accept to write their output, allowing tests
// to inject a writer instead of touching the process-global os.Stdout.
type Stdout interface {
	io.Writer
}
