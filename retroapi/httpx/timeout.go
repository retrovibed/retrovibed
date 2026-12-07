package httpx

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// Timeout10s 10 second timeout handler
func Timeout10s() func(http.Handler) http.Handler {
	return Timeout(10 * time.Second)
}

// Timeout1s 1 second timeout handler
func Timeout1s() func(http.Handler) http.Handler {
	return Timeout(time.Second)
}

// Timeout2s 2 second timeout handler
func Timeout2s() func(http.Handler) http.Handler {
	return Timeout(2 * time.Second)
}

// Timeout4s 4 second timeout handler
func Timeout4s() func(http.Handler) http.Handler {
	return Timeout(4 * time.Second)
}

// UnsafeTimeout1m 1 minute timeout handler - long requests are unsafe
// and lead to system instability.
func UnsafeTimeout1m() func(http.Handler) http.Handler {
	return Timeout(time.Minute)
}

// UnsafeTimeout4m 4 minute timeout handler - long requests are unsafe
// and lead to system instability.
func UnsafeTimeout4m() func(http.Handler) http.Handler {
	return Timeout(4 * time.Minute)
}

// Timeout applies a deadline to the http.Request context. If the deadline is exceeded
// the response status is rewritten to a 504 Gateway Timeout.
func Timeout(max time.Duration) func(http.Handler) http.Handler {
	return func(original http.Handler) http.Handler {
		return http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
			ctx, cancel := context.WithTimeout(req.Context(), max)
			defer cancel()
			original.ServeHTTP(&deadlinestatus{ResponseWriter: resp, ctx: ctx}, req.WithContext(ctx))
		})
	}
}

// deadlinestatus rewrites the response status to 504 when the request deadline has expired.
type deadlinestatus struct {
	http.ResponseWriter
	ctx context.Context
}

func (t *deadlinestatus) WriteHeader(code int) {
	if errors.Is(t.ctx.Err(), context.DeadlineExceeded) {
		code = http.StatusGatewayTimeout
	}

	t.ResponseWriter.WriteHeader(code)
}

func (t *deadlinestatus) Flush() {
	if f, ok := t.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap supports http.ResponseController.
func (t *deadlinestatus) Unwrap() http.ResponseWriter {
	return t.ResponseWriter
}

// TimeoutRollingRead specifies maximum duration between reads for a request.
func TimeoutRollingRead(max time.Duration) func(http.Handler) http.Handler {
	return func(original http.Handler) http.Handler {
		return http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
			ctx, cancel := context.WithCancel(req.Context())
			defer cancel()
			req.Body = newTimeoutReader(cancel, max, req.Body)
			original.ServeHTTP(resp, req.WithContext(ctx))
		})
	}
}

// TimeoutRollingWrite specifies maximum duration between writes for a response.
func TimeoutRollingWrite(max time.Duration) func(http.Handler) http.Handler {
	return func(original http.Handler) http.Handler {
		return http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
			ctx, cancel := context.WithCancel(req.Context())
			defer cancel()

			resp = newTimeoutWriter(cancel, max, resp)
			original.ServeHTTP(resp, req.WithContext(ctx))
		})
	}
}

func newTimeoutWriter(cancel context.CancelFunc, d time.Duration, r http.ResponseWriter) *timeoutresponse {
	return &timeoutresponse{
		ResponseWriter: r,
		cancel:         cancel,
		d:              d,
		timer:          time.NewTimer(d),
	}
}

type timeoutresponse struct {
	http.ResponseWriter
	cancel context.CancelFunc
	d      time.Duration
	timer  *time.Timer
}

func (t *timeoutresponse) Write(b []byte) (n int, err error) {
	n, err = t.ResponseWriter.Write(b)

	select {
	case <-t.timer.C:
		t.cancel()
		return 0, context.DeadlineExceeded
	default:
	}

	t.timer.Reset(t.d)

	return n, err
}

func newTimeoutReader(cancel context.CancelFunc, d time.Duration, r io.ReadCloser) *timeoutreader {
	return &timeoutreader{
		cancel: cancel,
		inner:  r,
		d:      d,
		timer:  time.NewTimer(d),
	}
}

type timeoutreader struct {
	cancel context.CancelFunc
	inner  io.ReadCloser
	d      time.Duration
	timer  *time.Timer
}

func (t *timeoutreader) Read(b []byte) (n int, err error) {
	n, err = t.inner.Read(b)
	select {
	case <-t.timer.C:
		t.cancel()
		return 0, context.DeadlineExceeded
	default:
	}

	t.timer.Reset(t.d)

	return n, err
}

func (t *timeoutreader) Close() error {
	return t.inner.Close()
}
