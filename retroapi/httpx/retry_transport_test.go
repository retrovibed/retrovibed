package httpx_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/internal/httptestx"
	"github.com/stretchr/testify/require"
)

type roundtripper func(req *http.Request) (*http.Response, error)

func (t roundtripper) RoundTrip(req *http.Request) (*http.Response, error) { return t(req) }

func TestRetryTransport(t *testing.T) {
	t.Run("retries once on matching status code", func(t *testing.T) {
		invoked := 0
		var body []byte
		c := httptestx.NewTestClient(func(req *http.Request) *http.Response {
			body, _ = io.ReadAll(req.Body)
			invoked++
			return &http.Response{
				StatusCode: http.StatusBadGateway,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     http.Header{},
			}
		})
		c.Transport = httpx.NewRetryTransport(c.Transport, http.StatusBadGateway)

		req, err := http.NewRequest(http.MethodGet, "http://example.com/", strings.NewReader("Hello World"))
		require.NoError(t, err)
		resp, err := c.Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusBadGateway, resp.StatusCode)
		require.Equal(t, 2, invoked)
		require.Equal(t, []byte("Hello World"), body)
	})

	t.Run("retries on context.DeadlineExceeded", func(t *testing.T) {
		s := httptest.NewServer(http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
			time.Sleep(time.Hour)
		}))
		defer s.Close()

		c := &http.Client{}
		c.Transport = httpx.NewRetryTransport(c.Transport, http.StatusBadGateway)

		ctx, cancel := context.WithTimeout(context.Background(), -1*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, strings.NewReader("Hello World"))
		require.NoError(t, err)
		resp, err := c.Do(req)
		require.Error(t, err)
		require.Nil(t, resp)
	})

	t.Run("retries once on unexpected EOF", func(t *testing.T) {
		invoked := 0
		var body []byte
		s := httptest.NewServer(http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
			invoked++
			if invoked == 1 {
				conn, _, err := resp.(http.Hijacker).Hijack()
				require.NoError(t, err)
				_, _ = conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 5\r\n"))
				_ = conn.Close()
				return
			}

			body, _ = io.ReadAll(req.Body)
			resp.WriteHeader(http.StatusOK)
		}))
		defer s.Close()

		c := &http.Client{}
		c.Transport = httpx.NewRetryTransport(c.Transport, http.StatusBadGateway)

		req, err := http.NewRequest(http.MethodPost, s.URL, strings.NewReader("Hello World"))
		require.NoError(t, err)
		resp, err := c.Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.Equal(t, 2, invoked)
		require.Equal(t, []byte("Hello World"), body)
	})

	t.Run("retries once with the entire body when the connection closes while sending", func(t *testing.T) {
		invoked := 0
		var body []byte
		c := &http.Client{Transport: httpx.NewRetryTransport(roundtripper(func(req *http.Request) (*http.Response, error) {
			invoked++
			if invoked == 1 {
				_, _ = io.ReadFull(req.Body, make([]byte, 5))
				return nil, &net.OpError{Op: "write", Net: "tcp", Err: net.ErrClosed}
			}

			body, _ = io.ReadAll(req.Body)
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Header: http.Header{}}, nil
		}))}

		resp, err := c.Post("http://example.com/", "text/plain", strings.NewReader("Hello World"))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.Equal(t, 2, invoked)
		require.Equal(t, "Hello World", string(body))
	})

	t.Run("retries with a nil body", func(t *testing.T) {
		invoked := 0
		var body []byte
		c := httptestx.NewTestClient(func(req *http.Request) *http.Response {
			body, _ = io.ReadAll(req.Body)
			invoked++
			return &http.Response{
				StatusCode: http.StatusBadGateway,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     http.Header{},
			}
		})
		c.Transport = httpx.NewRetryTransport(c.Transport, http.StatusBadGateway)

		req, err := http.NewRequest(http.MethodGet, "http://example.com/", nil)
		require.NoError(t, err)
		resp, err := c.Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusBadGateway, resp.StatusCode)
		require.Equal(t, 2, invoked)
		require.Equal(t, []byte(""), body)
	})
}
