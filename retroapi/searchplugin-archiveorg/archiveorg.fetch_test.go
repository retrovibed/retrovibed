package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFetch(t *testing.T) {
	t.Run("DecodesDocs", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"response":{"numFound":2,"docs":[
				{"identifier":"one","title":"First","description":["a","b"],"item_size":1024,"downloads":7,"mediatype":"movies","licenseurl":"https://creativecommons.org/licenses/by/4.0/"},
				{"identifier":"two","mediatype":"etree"}
			]}}`))
		}))
		defer srv.Close()

		docs, err := fetch(t.Context(), srv.URL)
		require.NoError(t, err)
		require.Len(t, docs, 2)
		require.Equal(t, "one", docs[0].Identifier)
		require.Equal(t, text("First"), docs[0].Title)
		require.Equal(t, text("a\nb"), docs[0].Description)
		require.Equal(t, uint64(1024), docs[0].ItemSize)
		require.Equal(t, uint64(7), docs[0].Downloads)
		require.Equal(t, "two", docs[1].Identifier)
		require.Equal(t, text(""), docs[1].Title)
	})

	t.Run("NoResultsIsEmptyNotError", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"response":{"numFound":0,"docs":[]}}`))
		}))
		defer srv.Close()

		docs, err := fetch(t.Context(), srv.URL)
		require.NoError(t, err)
		require.Empty(t, docs)
	})

	t.Run("IdentifiesItselfToArchiveOrg", func(t *testing.T) {
		var agent, accept string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			agent, accept = r.Header.Get("User-Agent"), r.Header.Get("Accept")
			_, _ = w.Write([]byte(`{"response":{"docs":[]}}`))
		}))
		defer srv.Close()

		_, err := fetch(t.Context(), srv.URL)
		require.NoError(t, err)
		require.Equal(t, userAgent, agent)
		require.Equal(t, "application/json", accept)
	})

	t.Run("NonOKStatusIsAnError", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "slow down", http.StatusTooManyRequests)
		}))
		defer srv.Close()

		_, err := fetch(t.Context(), srv.URL)
		require.ErrorContains(t, err, "429")
	})

	t.Run("InvalidJSONIsAnError", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`<html>maintenance</html>`))
		}))
		defer srv.Close()

		_, err := fetch(t.Context(), srv.URL)
		require.ErrorContains(t, err, "decode")
	})

	t.Run("CancelledContextIsAnError", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"response":{"docs":[]}}`))
		}))
		defer srv.Close()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err := fetch(ctx, srv.URL)
		require.ErrorIs(t, err, context.Canceled)
	})

	t.Run("UnreachableServerIsAnError", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		u := srv.URL
		srv.Close()

		_, err := fetch(t.Context(), u)
		require.Error(t, err)
	})
}
