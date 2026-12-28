package httpx

import (
	"bytes"
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/internal/langx"
	"golang.org/x/time/rate"
)

// DebugTransportOption (DTO) debugging transport, prints out the request and response
// to the provided
type DebugTransportOption func(*DebugTransport)

// DTORoundTripper override the default http.RoundTripper to delegate the request
// to. By default uses http.DefaultTransport.
func DTORoundTripper(rt http.RoundTripper) DebugTransportOption {
	return func(dt *DebugTransport) {
		if rt == nil {
			return
		}

		dt.delegate = rt
	}
}

func DTONoReqBody(dt *DebugTransport) {
	dt.dumpreqbody = false
}

func DTONoRespBody(dt *DebugTransport) {
	dt.dumprespbody = false
}

// NewDebugTransport builds a http.RoundTripper that prints the request
// to the standard logger.
func NewDebugTransport(options ...DebugTransportOption) DebugTransport {
	t := DebugTransport{
		dumpreqbody:  true,
		dumprespbody: true,
		delegate:     http.DefaultTransport,
	}

	for _, opt := range options {
		opt(&t)
	}

	return t
}

// DebugTransport - prints the request and response of an http request.
type DebugTransport struct {
	dumpreqbody  bool
	dumprespbody bool
	delegate     http.RoundTripper
}

// RoundTrip - implements http.RoundTripper
func (t DebugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var (
		raw  []byte
		err  error
		resp *http.Response
	)

	if raw, err = httputil.DumpRequest(req, t.dumpreqbody); err == nil {
		log.Println("RAW REQUEST")
		log.Println("Scheme:", req.URL.Scheme)
		log.Println(string(raw))
	}

	resp, err = t.delegate.RoundTrip(req)

	if resp != nil && resp.Body != nil {
		if raw, err = httputil.DumpResponse(resp, t.dumprespbody); err != nil {
			return resp, err
		}
		log.Println("RAW RESPONSE")
		log.Println(string(raw))
	}

	return resp, err
}

// DebugClient wraps the client's transport with in a debugger.
func DebugClient(c *http.Client, options ...DebugTransportOption) *http.Client {
	c.Transport = NewDebugTransport(DTORoundTripper(c.Transport), langx.Compose(options...))
	return c
}

// HeadersTransportOption (HTO)
type HeadersTransportOption func(*HeadersTransport)

// HTORoundTripper override the default http.RoundTripper to delegate the request
// to. By default uses http.DefaultTransport.
func HTORoundTripper(rt http.RoundTripper) HeadersTransportOption {
	return func(t *HeadersTransport) {
		if rt == nil {
			return
		}

		t.Delegate = rt
	}
}

// NewHeadersTransport builds a transport that adds additional headers.
func NewHeadersTransport(headers http.Header, options ...HeadersTransportOption) HeadersTransport {
	t := HeadersTransport{
		Header:   headers,
		Delegate: http.DefaultTransport,
	}

	for _, opt := range options {
		opt(&t)
	}

	return t
}

// HeadersTransport adds additional headers to a request.
type HeadersTransport struct {
	http.Header
	Delegate http.RoundTripper
}

// RoundTrip - implements http.RoundTripper
func (t HeadersTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	for k, values := range t.Header {
		for _, v := range values {
			req.Header.Add(k, v)
		}
	}

	return t.Delegate.RoundTrip(req)
}

// RateLimitTransportOption options for the RateLimitTransport
type RateLimitTransportOption func(*RateLimitTransport)

// RLTOptionLimiter sets the rate limit for the transport.
func RLTOptionLimiter(l *rate.Limiter) RateLimitTransportOption {
	return func(t *RateLimitTransport) {
		t.Limiter = l
	}
}

// RLTOptionTransport sets the delegate transport for the RateLimitTransport.
func RLTOptionTransport(rt http.RoundTripper) RateLimitTransportOption {
	return func(t *RateLimitTransport) {
		t.Delegate = rt
	}
}

// NewRateLimitTransport creates transport that is capable of adjusting the rate limit of requests.
// defaults to an unlimited rate.
func NewRateLimitTransport(options ...RateLimitTransportOption) (transport RateLimitTransport) {
	transport = RateLimitTransport{
		Limiter:  rate.NewLimiter(rate.Inf, 0),
		Delegate: http.DefaultTransport,
	}

	for _, opt := range options {
		opt(&transport)
	}

	return transport
}

// RateLimitTransport transport that limits the rate at which requests are made.
type RateLimitTransport struct {
	*rate.Limiter
	Delegate http.RoundTripper
}

// RoundTrip implements http.RoundTripper
func (t RateLimitTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.Wait(context.Background()); err != nil {
		return nil, err
	}

	return t.Delegate.RoundTrip(req)
}

func BindRetryTransport(c *http.Client, codes ...int) *http.Client {
	c.Transport = NewRetryTransport(c.Transport, codes...)
	return c
}

// NewRetryTransport create a Transport that reattempts a single time if the specified
// codes are seen.
func NewRetryTransport(rt http.RoundTripper, codes ...int) RetryTransport {
	if rt == nil {
		rt = http.DefaultTransport
	}

	m := make(map[int]struct{}, len(codes))
	for _, code := range codes {
		m[code] = struct{}{}
	}

	return RetryTransport{
		pool:     NewBufferPool(1024),
		codes:    m,
		Delegate: rt,
	}
}

// RetryTransport reattempts once on the specified status codes.
type RetryTransport struct {
	pool     BufferPool
	codes    map[int]struct{}
	Delegate http.RoundTripper
}

// RoundTrip - implements http.RoundTripper
func (t RetryTransport) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	if req.Body == nil {
		req.Body = io.NopCloser(bytes.NewBufferString(""))
	}

	o := req.Body
	defer o.Close()

	buf := bytes.NewBuffer(t.pool.Get())
	tee := io.NopCloser(io.TeeReader(req.Body, buf))
	req.Body = tee

	// a connection dropped by the server is an unexpected EOF or a closed connection, whichever the transport notices first.
	if resp, err = t.Delegate.RoundTrip(req); errorsx.Is(err, context.DeadlineExceeded, io.ErrUnexpectedEOF, net.ErrClosed) {
		// the body may only have been partially sent.
		req.Body = io.NopCloser(io.MultiReader(buf, o))
		return t.Delegate.RoundTrip(req)
	} else if err != nil {
		return resp, err
	}

	// retry once.
	if _, ok := t.codes[resp.StatusCode]; !ok {
		return resp, err
	}

	req.Body = io.NopCloser(buf)
	return t.Delegate.RoundTrip(req)
}

// fixedStatusTransport always returns a fixed HTTP status code for every request.
type fixedStatusTransport struct {
	code int
}

func (t fixedStatusTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: t.code,
		Body:       http.NoBody,
		Header:     make(http.Header),
		Request:    r,
	}, nil
}

// NewFixedStatusClient returns an http.Client that responds to every request with the given status code.
func NewFixedStatusClient(code int) *http.Client {
	return &http.Client{Transport: fixedStatusTransport{code: code}}
}

func RewriteHostTransport(dst *url.URL, d http.RoundTripper) http.RoundTripper {
	if d == nil {
		d = http.DefaultTransport
	}
	return rewritehosttransport{
		dst:      dst,
		Delegate: d,
	}
}

type rewritehosttransport struct {
	dst      *url.URL
	Delegate http.RoundTripper
}

// RoundTrip implements http.RoundTripper
func (t rewritehosttransport) RoundTrip(req *http.Request) (*http.Response, error) {
	dup := *t.dst
	dup.Path = req.URL.Path
	dup.RawQuery = req.URL.RawQuery

	// log.Println("rewriting", req.URL, req.RemoteAddr, req.Host, "->", dup)
	req.Host = dup.Host
	req.URL = &dup

	return t.Delegate.RoundTrip(req)
}
