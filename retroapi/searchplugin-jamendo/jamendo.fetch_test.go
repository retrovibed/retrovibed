package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFetch(t *testing.T) {
	t.Run("DecodesTracks", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"headers":{"code":0},"results":[
				{"id":"1","name":"First","artist_name":"Artist","duration":120,"audiodownload":"https://example.com/1.mp3","audiodownload_allowed":true,"musicinfo":{"tags":{"genres":["rock","pop"]}}},
				{"id":"2"}
			]}`))
		}))
		defer srv.Close()

		tracks, err := fetch(t.Context(), srv.URL)
		require.NoError(t, err)
		require.Len(t, tracks, 2)
		require.Equal(t, "First", tracks[0].Name)
		require.Equal(t, "Artist", tracks[0].ArtistName)
		require.Equal(t, uint32(120), tracks[0].Duration)
		require.True(t, tracks[0].AudioDownloadOK)
		require.Equal(t, []string{"rock", "pop"}, tracks[0].MusicInfo.Tags.Genres)
		require.Equal(t, "2", tracks[1].ID)
		require.False(t, tracks[1].AudioDownloadOK)
	})

	t.Run("NoResultsIsEmptyNotError", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"headers":{"code":0},"results":[]}`))
		}))
		defer srv.Close()

		tracks, err := fetch(t.Context(), srv.URL)
		require.NoError(t, err)
		require.Empty(t, tracks)
	})

	t.Run("IdentifiesItselfToJamendo", func(t *testing.T) {
		var agent, accept string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			agent, accept = r.Header.Get("User-Agent"), r.Header.Get("Accept")
			_, _ = w.Write([]byte(`{"headers":{"code":0},"results":[]}`))
		}))
		defer srv.Close()

		_, err := fetch(t.Context(), srv.URL)
		require.NoError(t, err)
		require.Equal(t, userAgent, agent)
		require.Equal(t, "application/json", accept)
	})

	t.Run("HeaderErrorCodeIsAnErrorDespiteHTTP200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"headers":{"code":5,"error_message":"invalid client_id"},"results":[]}`))
		}))
		defer srv.Close()

		_, err := fetch(t.Context(), srv.URL)
		require.ErrorContains(t, err, "code 5")
		require.ErrorContains(t, err, "invalid client_id")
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
			_, _ = w.Write([]byte(`not json`))
		}))
		defer srv.Close()

		_, err := fetch(t.Context(), srv.URL)
		require.ErrorContains(t, err, "decode")
	})
}
