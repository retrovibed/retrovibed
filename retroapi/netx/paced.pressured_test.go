package netx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPressured(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		young    bool
		expected bool
	}{
		{name: "nil", err: nil, young: true, expected: false},
		{name: "reset", err: syscall.ECONNRESET, young: false, expected: true},
		{name: "wrapped reset", err: fmt.Errorf("read: %w", &net.OpError{Err: syscall.ECONNRESET}), young: false, expected: true},
		{name: "broken pipe", err: syscall.EPIPE, young: false, expected: true},
		{name: "not permitted", err: syscall.EPERM, young: false, expected: true},
		{name: "network unreachable", err: syscall.ENETUNREACH, young: false, expected: true},
		{name: "refused is a peer not listening", err: syscall.ECONNREFUSED, young: true, expected: false},
		{name: "clean close", err: io.EOF, young: true, expected: false},
		{name: "unexpected eof on a young conn", err: io.ErrUnexpectedEOF, young: true, expected: true},
		{name: "unexpected eof on an old conn", err: io.ErrUnexpectedEOF, young: false, expected: false},
		{name: "timeout on a young conn", err: syscall.ETIMEDOUT, young: true, expected: true},
		{name: "timeout on an old conn", err: syscall.ETIMEDOUT, young: false, expected: false},
		{name: "cancelled", err: context.Canceled, young: true, expected: false},
		{name: "closed by us", err: net.ErrClosed, young: true, expected: false},
		{name: "unknown", err: errors.New("boom"), young: true, expected: false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.expected, pressured(c.err, c.young))
		})
	}
}
