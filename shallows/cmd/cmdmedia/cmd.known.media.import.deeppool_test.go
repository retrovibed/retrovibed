package cmdmedia

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/communityapi"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/stretchr/testify/require"
)

func TestDeeppoolImportKnownFromPublished(t *testing.T) {
	m := deeppoolimport{Source: "deeppool"}

	t.Run("maps title and overview", func(t *testing.T) {
		pc := &communityapi.PublishedContent{
			Id:          uuidx.NewV7().String(),
			Title:       "My Movie",
			Description: "A great film",
			Mimetype:    mimex.Video,
		}
		known := m.knownFromPublished(pc)
		require.Equal(t, "My Movie", known.Title)
		require.Equal(t, "A great film", known.Overview)
		require.Equal(t, mimex.Video, known.Mimetype)
		require.Equal(t, "deeppool", known.Source)
		require.Equal(t, pc.Id, known.ID)
		// parent_uid is a NOT NULL UUID column; a deeppool item is never
		// anyone's child, so this must be the nil UUID, not Go's zero-value "".
		require.Equal(t, uuidx.Nil().String(), known.ParentUID)
	})

	t.Run("prefers known_media_id as uid when present", func(t *testing.T) {
		knownMediaID := uuidx.NewV7().String()
		pc := &communityapi.PublishedContent{
			Id:           uuidx.NewV7().String(),
			KnownMediaId: knownMediaID,
		}
		known := m.knownFromPublished(pc)
		require.Equal(t, knownMediaID, known.UID)
	})

	t.Run("falls back to namespaced pc id when known_media_id absent", func(t *testing.T) {
		id := uuidx.NewV7()
		pc := &communityapi.PublishedContent{Id: id.String()}
		known := m.knownFromPublished(pc)
		require.NotEmpty(t, known.UID)
		require.NotEqual(t, id.String(), known.UID, "uid should be namespaced, not the raw id")
	})

	// unidentified published content carries the max uuid as its known_media_id, using it as the uid
	// collapsed every unidentified item onto a single record.
	t.Run("falls back to namespaced pc id when known_media_id is the max uuid", func(t *testing.T) {
		first := &communityapi.PublishedContent{Id: uuidx.NewV7().String(), KnownMediaId: uuidx.Max().String()}
		second := &communityapi.PublishedContent{Id: uuidx.NewV7().String(), KnownMediaId: uuidx.Max().String()}

		a := m.knownFromPublished(first)
		b := m.knownFromPublished(second)

		require.NotEqual(t, uuidx.Max().String(), a.UID)
		require.Equal(t, ddiscapi.ImportedMediaUUID("deeppool", uuidx.FromStringOrNil(first.Id)).String(), a.UID)
		require.NotEqual(t, a.UID, b.UID, "distinct items must not share a uid")
	})

	t.Run("falls back to namespaced pc id when known_media_id is the nil uuid", func(t *testing.T) {
		pc := &communityapi.PublishedContent{Id: uuidx.NewV7().String(), KnownMediaId: uuidx.Nil().String()}
		known := m.knownFromPublished(pc)
		require.Equal(t, ddiscapi.ImportedMediaUUID("deeppool", uuidx.FromStringOrNil(pc.Id)).String(), known.UID)
	})

	t.Run("defaults mimetype to video when blank", func(t *testing.T) {
		pc := &communityapi.PublishedContent{Id: uuidx.NewV7().String()}
		known := m.knownFromPublished(pc)
		require.Equal(t, mimex.Video, known.Mimetype)
	})

	t.Run("encodes as json when published and created times are blank", func(t *testing.T) {
		var buf bytes.Buffer
		pc := &communityapi.PublishedContent{Id: uuidx.NewV7().String(), Title: "Undated Film"}
		require.NoError(t, json.NewEncoder(&buf).Encode(m.knownFromPublished(pc)))

		var decoded library.Known
		require.NoError(t, json.Unmarshal(buf.Bytes(), &decoded))
		require.Equal(t, "Undated Film", decoded.Title)
	})

	t.Run("md5 is stable for same input", func(t *testing.T) {
		pc := &communityapi.PublishedContent{Id: "01234567-89ab-7def-0123-456789abcdef", Title: "Stable Film"}
		a := m.knownFromPublished(pc)
		b := m.knownFromPublished(pc)
		require.Equal(t, a.Md5, b.Md5)
		require.Equal(t, a.Md5Lower, b.Md5Lower)
	})
}

func TestDeeppoolImportRun(t *testing.T) {
	makeItem := func(id, title string) *communityapi.PublishedContent {
		return &communityapi.PublishedContent{Id: id, Title: title, Mimetype: mimex.Video}
	}

	syncResponse := func(items ...*communityapi.PublishedContent) communityapi.PublishedContentSearchResponse {
		return communityapi.PublishedContentSearchResponse{Items: items}
	}

	decodeAll := func(t *testing.T, buf *bytes.Buffer) []library.Known {
		t.Helper()
		var results []library.Known
		dec := json.NewDecoder(buf)
		for dec.More() {
			var v library.Known
			require.NoError(t, dec.Decode(&v))
			results = append(results, v)
		}
		return results
	}

	t.Run("uses start date as initial cursor", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		startAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		var firstCursor string

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if firstCursor == "" {
				firstCursor = r.URL.Query().Get("sync")
			}
			require.NoError(t, json.NewEncoder(w).Encode(syncResponse()))
		}))
		defer srv.Close()

		m := deeppoolimport{StartAt: startAt, Source: "deeppool"}
		require.NoError(t, m.run(ctx, json.NewEncoder(&bytes.Buffer{}), &http.Client{Transport: httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), nil)}))

		parsed := uuidx.FromStringOrNil(firstCursor)
		require.False(t, parsed.IsZero())
		require.Equal(t, uuidx.V7, parsed.Version())
		// top 48 bits of UUID v7 are milliseconds since Unix epoch
		ms := int64(binary.BigEndian.Uint64(parsed[:8]) >> 16)
		require.Equal(t, startAt.UnixMilli(), ms)
	})

	t.Run("zero state cursor", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		startAt := time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC)
		var firstCursor string

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if firstCursor == "" {
				firstCursor = r.URL.Query().Get("sync")
			}
			require.NoError(t, json.NewEncoder(w).Encode(syncResponse()))
		}))
		defer srv.Close()

		m := deeppoolimport{StartAt: startAt, Source: "deeppool"}
		require.NoError(t, m.run(ctx, json.NewEncoder(&bytes.Buffer{}), &http.Client{Transport: httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), nil)}))

		parsed := uuidx.FromStringOrNil(firstCursor)
		require.False(t, parsed.IsZero())
		require.Equal(t, uuidx.V7, parsed.Version())
		// top 48 bits of UUID v7 are milliseconds since Unix epoch; dates before
		// 1970 clamp to the epoch instead of wrapping around.
		ms := int64(binary.BigEndian.Uint64(parsed[:8]) >> 16)
		require.Zero(t, ms)
	})

	t.Run("returns records from a single page", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		id1 := uuidx.NewV7().String()
		id2 := uuidx.NewV7().String()

		call := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			call++
			require.Equal(t, "/p/sync", r.URL.Path)
			if call == 1 {
				require.NoError(t, json.NewEncoder(w).Encode(syncResponse(
					makeItem(id1, "Film One"),
					makeItem(id2, "Film Two"),
				)))
			} else {
				require.NoError(t, json.NewEncoder(w).Encode(syncResponse()))
			}
		}))
		defer srv.Close()

		var buf bytes.Buffer
		m := deeppoolimport{Source: "deeppool"}
		require.NoError(t, m.run(ctx, json.NewEncoder(&buf), &http.Client{Transport: httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), nil)}))

		results := decodeAll(t, &buf)
		require.Len(t, results, 2)
		require.Equal(t, "Film One", results[0].Title)
		require.Equal(t, "Film Two", results[1].Title)
	})

	t.Run("paginates until empty page", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		call := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			call++
			if call == 1 {
				require.NoError(t, json.NewEncoder(w).Encode(syncResponse(
					makeItem("aaaaaaaa-0000-0000-0000-000000000001", "Film A"),
					makeItem("aaaaaaaa-0000-0000-0000-000000000002", "Film B"),
				)))
			} else {
				require.NoError(t, json.NewEncoder(w).Encode(syncResponse()))
			}
		}))
		defer srv.Close()

		var buf bytes.Buffer
		m := deeppoolimport{Source: "deeppool"}
		require.NoError(t, m.run(ctx, json.NewEncoder(&buf), &http.Client{Transport: httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), nil)}))
		require.Len(t, decodeAll(t, &buf), 2)
		require.Equal(t, 2, call)
	})

	t.Run("advances cursor to last item id", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		page1LastID := "bbbbbbbb-0000-0000-0000-000000000002"
		var seenCursors []string

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cursor := r.URL.Query().Get("sync")
			seenCursors = append(seenCursors, cursor)
			if cursor == page1LastID {
				require.NoError(t, json.NewEncoder(w).Encode(syncResponse()))
			} else {
				require.NoError(t, json.NewEncoder(w).Encode(syncResponse(
					makeItem("bbbbbbbb-0000-0000-0000-000000000001", "Film B1"),
					makeItem(page1LastID, "Film B2"),
				)))
			}
		}))
		defer srv.Close()

		m := deeppoolimport{Source: "deeppool"}
		require.NoError(t, m.run(ctx, json.NewEncoder(&bytes.Buffer{}), &http.Client{Transport: httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), nil)}))
		require.Len(t, seenCursors, 2)
		require.Equal(t, page1LastID, seenCursors[1])
	})

	t.Run("returns error on server failure", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		m := deeppoolimport{Source: "deeppool"}
		require.Error(t, m.run(ctx, json.NewEncoder(&bytes.Buffer{}), &http.Client{Transport: httpx.RewriteHostTransport(testx.Must(url.ParseRequestURI(srv.URL))(t), nil)}))
	})
}
