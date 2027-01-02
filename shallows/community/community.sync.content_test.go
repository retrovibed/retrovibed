package community

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/eqtestx"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/httptestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/rss"
	"github.com/retrovibed/retrovibed/shallows/tracking"
	"github.com/stretchr/testify/require"
)

func TestSyncContent(t *testing.T) {
	const day = 24 * time.Hour

	magnet := func(n int) string { return fmt.Sprintf("magnet:?xt=urn:btih:%040x&dn=item.%d", n+1, n) }

	subscribe := func(t *testing.T, q sqlx.Queryer, uri string) (c Community) {
		t.Helper()
		kind := mimex.RetrovibedCommunity
		if !Hosted(uri) {
			kind = mimex.RSS
		}
		require.NoError(t, CommunityInsertWithDefaults(t.Context(), q, Community{
			SyncMimetype:               kind,
			ID:                         uuidx.NewV7().String(),
			AccountID:                  uuidx.NewV7().String(),
			Genres:                     uuidx.Nil().String(),
			SyncCursorPublishedContent: uuidx.Nil().String(),
			AutodownloadWindow:         AutodownloadEverything,
			URL:                        uri,
		}).Scan(&c))
		require.NoError(t, CommunitySubscribe(t.Context(), q, c.ID).Scan(&c))
		_, err := q.ExecContext(t.Context(), "UPDATE community SET subscribed_at = '2025-01-01' WHERE id = ?", c.ID)
		require.NoError(t, err)
		return c
	}

	started := func(t *testing.T, q sqlx.Queryer) int {
		t.Helper()
		return sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata WHERE initiated_at < 'infinity'")
	}

	// serves the items of a community the way deeppool does, in the order they're given.
	hosted := func(q sqlx.Queryer, downloads eqx.Queue, requests *atomic.Int32, items ...*deeppool.PublishedContent) ContentDeeppool {
		return NewContentDeeppool(q, deeppool.NewPublished(httptestx.NewTestClient(func(req *http.Request) *http.Response {
			requests.Add(1)
			params := req.URL.Query()
			limit, _ := strconv.Atoi(params.Get("limit"))
			msg := &deeppool.PublishedContentSearchResponse{}
			if req.URL.Path == "/p/sync" {
				// oldest first, after the cursor.
				after := slices.DeleteFunc(slices.Clone(items), func(pc *deeppool.PublishedContent) bool { return pc.Id <= params.Get("sync") })
				slices.SortFunc(after, func(a, b *deeppool.PublishedContent) int { return strings.Compare(a.Id, b.Id) })
				msg.Items = after[:min(limit, len(after))]
			}
			body, _ := jsonx.Marshal(msg)
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body))}
		})), downloads)
	}

	published := func(c Community, n int, ts time.Time) *deeppool.PublishedContent {
		return &deeppool.PublishedContent{
			Id:          uuidx.NewV7().String(),
			CommunityId: c.ID,
			Uri:         magnet(n),
			Title:       fmt.Sprintf("item.%d", n),
			PublishedAt: grpcx.EncodeTime(ts),
		}
	}

	// serves a feed, requests carrying credentials are rejected.
	feed := func(t *testing.T, requests *atomic.Int32, items ...rss.Item) string {
		t.Helper()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			if r.Header.Get("Authorization") != "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = rss.Generator().Generate(w, rss.Channel{Title: "example", Categories: []string{"Business"}}, slices.Values(items))
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}

	custom := func(q sqlx.Queryer, downloads eqx.Queue) ContentRSS {
		return NewContentRSS(q, http.DefaultClient, downloads)
	}

	episode := func(n int, ts time.Time) rss.Item {
		return rss.Item{
			Guid:        fmt.Sprintf("episode-%d", n),
			Title:       fmt.Sprintf("Episode %d", n),
			PublishDate: ts,
			Enclosures:  []rss.Enclosure{{URL: fmt.Sprintf("https://example.com/%d.mp3", n), Mimetype: "audio/mpeg", Length: 6}},
		}
	}

	torrent := func(n int, ts time.Time) rss.Item {
		return rss.Item{
			Guid:        fmt.Sprintf("torrent-%d", n),
			Title:       fmt.Sprintf("Torrent %d", n),
			PublishDate: ts,
			Enclosures:  []rss.Enclosure{{URL: magnet(n), Mimetype: mimex.Bittorrent}},
		}
	}

	queued := func(t *testing.T, wq *eqtestx.Queue) (requests []ddisc.Discovered) {
		t.Helper()
		for _, m := range wq.Snapshot() {
			var d ddisc.Discovered
			require.NoError(t, jsonx.Unmarshal(m, &d))
			requests = append(requests, d)
		}
		return requests
	}

	t.Run("each community is processed by the consumer it belongs to", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		q, downloads := sqltestx.Metadatabase(t), eqtestx.NewQueue()

		b, err := eqx.New(t.TempDir())
		require.NoError(t, err)
		defer b.Close()
		defer cancel()
		dq, err := eqx.NewTopic(ctx, b, "community.content", eqx.TopicOptionChannel("deeppool"))
		require.NoError(t, err)
		cq, err := eqx.NewTopic(ctx, b, "community.content", eqx.TopicOptionChannel("rss"))
		require.NoError(t, err)

		var requests atomic.Int32
		d := subscribe(t, q, CommunityURLFromDomain("example"))
		subscribe(t, q, feed(t, &requests, episode(1, time.Now())))

		deepjwt := httptestx.NewTestClient(func(req *http.Request) *http.Response {
			items := []*deeppool.PublishedContent{}
			if req.URL.Query().Get("community_id") == d.ID {
				items = append(items, published(d, 1, time.Now()))
			}
			body, _ := jsonx.Marshal(&deeppool.PublishedContentSearchResponse{Items: items})
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body))}
		})

		require.NoError(t, dq.Consume(ctx, NewContentDeeppool(q, deeppool.NewPublished(deepjwt), downloads)))
		require.NoError(t, cq.Consume(ctx, NewContentRSS(q, http.DefaultClient, downloads)))
		require.NoError(t, EnqueueContentSync(ctx, q, dq))
		// each consumer resumes everything marked, so an item can be queued more than once.
		require.Eventually(t, func() bool {
			ids := map[string]bool{}
			for _, d := range queued(t, downloads) {
				ids[d.ID] = true
			}
			return len(ids) == 2
		}, 10*time.Second, 50*time.Millisecond)
		require.EqualValues(t, 1, requests.Load())
	})

	t.Run("only queues subscribed communities that are due", func(t *testing.T) {
		q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
		c := subscribe(t, q, "https://example.com/feed.xml")
		unsubscribed := subscribe(t, q, "https://example.com/unsubscribed.xml")
		require.NoError(t, CommunityUnsubscribe(t.Context(), q, unsubscribed.ID).Scan(&unsubscribed))

		require.NoError(t, EnqueueContentSync(t.Context(), q, wq))
		require.NoError(t, EnqueueContentSync(t.Context(), q, wq))
		require.Equal(t, [][]byte{[]byte(c.ID)}, wq.Snapshot())
	})

	t.Run("communities unsubscribed while queued are never requested", func(t *testing.T) {
		var requests atomic.Int32
		q := sqltestx.Metadatabase(t)
		for _, uri := range []string{CommunityURLFromDomain("example"), feed(t, &requests)} {
			c := subscribe(t, q, uri)
			require.NoError(t, CommunityUnsubscribe(t.Context(), q, c.ID).Scan(&c))
			require.NoError(t, hosted(q, eqtestx.NewQueue(), &requests).Message(t.Context(), []byte(c.ID)))
			require.NoError(t, custom(q, eqtestx.NewQueue()).Message(t.Context(), []byte(c.ID)))
		}
		require.NoError(t, hosted(q, eqtestx.NewQueue(), &requests).Message(t.Context(), []byte(uuidx.NewV7().String())), "deleted communities")
		require.Zero(t, requests.Load())
	})

	t.Run("hosted", func(t *testing.T) {
		t.Run("downloads every page", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			items := make([]*deeppool.PublishedContent, 0, 257)
			for n := range cap(items) {
				items = append(items, published(c, n, time.Now().Add(-time.Duration(n)*day)))
			}

			require.NoError(t, hosted(q, wq, &requests, items...).Message(t.Context(), []byte(c.ID)))
			require.EqualValues(t, 2, requests.Load())
			require.Equal(t, len(items), wq.Len())
			require.Zero(t, sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata"), "the queue creates the torrents")
		})

		t.Run("only requests content after the cursor", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			older, newer := published(c, 1, time.Now().Add(-day)), published(c, 2, time.Now())
			older.Id, newer.Id = "019b0000-0000-7000-8000-000000000001", "019b0000-0000-7000-8000-000000000002"

			require.NoError(t, hosted(q, wq, &requests, older).Message(t.Context(), []byte(c.ID)))
			require.NoError(t, CommunityFindByID(t.Context(), q, c.ID).Scan(&c))
			require.Equal(t, older.Id, c.SyncCursorPublishedContent)

			// a full sync would import this one, it is before the cursor.
			before := published(c, 3, time.Now())
			before.Id = "019b0000-0000-7000-8000-000000000000"
			require.NoError(t, hosted(q, wq, &requests, newer, before, older).Message(t.Context(), []byte(c.ID)))
			require.NoError(t, CommunityFindByID(t.Context(), q, c.ID).Scan(&c))
			require.Equal(t, newer.Id, c.SyncCursorPublishedContent)

			ids := make([]string, 0, 3)
			for _, d := range queued(t, wq) {
				ids = append(ids, d.ID)
			}
			require.Equal(t, older.Id, ids[0])
			require.NotContains(t, ids, before.Id)
			require.Contains(t, ids[1:], newer.Id)
		})

		t.Run("the subscription sync only marks the content of subscribed communities for download", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			w := hosted(q, wq, &requests, published(c, 1, time.Now()))
			sync := func() {
				_, err := q.ExecContext(t.Context(), "UPDATE community SET next_sync_at = '-infinity'")
				require.NoError(t, err)
				require.NoError(t, syncSubscriptions(t.Context(), q, backoffx.Constant(time.Hour), w.client))
			}

			require.NoError(t, CommunityUnsubscribe(t.Context(), q, c.ID).Scan(&c))
			sync()
			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content"), "still listed")
			require.NoError(t, ddisc.DownloadResume(t.Context(), q, wq))
			require.Zero(t, wq.Len())

			require.NoError(t, CommunitySubscribe(t.Context(), q, c.ID).Scan(&c))
			require.NoError(t, w.Message(t.Context(), []byte(c.ID)))
			require.Zero(t, wq.Len(), "listed before subscribing")

			w = hosted(q, wq, &requests, published(c, 2, time.Now()))
			sync()
			require.NoError(t, w.Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 1, wq.Len())
			require.Equal(t, "item.2", queued(t, wq)[0].Title)
		})

		t.Run("only downloads content published since subscribing", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			older, newer := published(c, 1, time.Now()), published(c, 2, time.Now())
			older.Id = uuidx.NewV7AtTime(time.Now().Add(-day)).String()
			_, err := q.ExecContext(t.Context(), "UPDATE community SET subscribed_at = now() - INTERVAL '1 hour' WHERE id = ?", c.ID)
			require.NoError(t, err)

			require.NoError(t, hosted(q, wq, &requests, newer, older).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 2, sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content"), "still listed")
			require.Equal(t, 1, wq.Len())
			require.Equal(t, newer.Id, queued(t, wq)[0].ID)
		})

		t.Run("autodownload marks everything", func(t *testing.T) {
			for name, prepare := range map[string]func(q sqlx.Queryer, c *Community) error{
				"subscribed":     func(q sqlx.Queryer, c *Community) error { return CommunitySubscribe(t.Context(), q, c.ID).Scan(c) },
				"not subscribed": func(q sqlx.Queryer, c *Community) error { return CommunityUnsubscribe(t.Context(), q, c.ID).Scan(c) },
			} {
				t.Run(name, func(t *testing.T) {
					var requests atomic.Int32
					q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
					c := subscribe(t, q, CommunityURLFromDomain("example"))
					require.NoError(t, prepare(q, &c))
					older := published(c, 1, time.Now())
					older.Id = uuidx.NewV7AtTime(time.Now().Add(-day)).String()

					_, err := SyncContentFromDeeppool(t.Context(), q, hosted(q, wq, &requests, older).client, c.ID, true)
					require.NoError(t, err)
					require.NoError(t, ddisc.DownloadResume(t.Context(), q, wq))
					require.Equal(t, 1, wq.Len())
				})
			}
		})

		t.Run("records the content of communities which aren't known locally", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			c := Community{ID: uuidx.NewV7().String()}
			synced, err := SyncContentFromDeeppool(t.Context(), q, hosted(q, eqtestx.NewQueue(), &requests, published(c, 1, time.Now())).client, c.ID, false)
			require.NoError(t, err)
			require.Equal(t, 1, synced)
			require.Zero(t, sqltestx.Count(t, q, "SELECT COUNT(*) FROM community WHERE id = ?", c.ID))
		})

		t.Run("resumes content marked for download until it is removed", func(t *testing.T) {
			q := sqltestx.Metadatabase(t)
			c := Community{ID: uuidx.NewV7().String()} // not subscribed.
			marked := published(c, 1, time.Now())
			require.NoError(t, SyncPublishedContentItem(t.Context(), q, c, marked, true))
			require.NoError(t, SyncPublishedContentItem(t.Context(), q, c, published(c, 2, time.Now()), false))

			wq := eqtestx.NewQueue()
			require.NoError(t, ddisc.DownloadResume(t.Context(), q, wq))
			require.Len(t, queued(t, wq), 1)
			require.Equal(t, marked.Id, queued(t, wq)[0].ID)

			dl := ddisc.NewDownloadWorker(q, ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))))
			require.NoError(t, dl.Message(t.Context(), wq.Snapshot()[0]))
			require.Equal(t, 1, started(t, q))
			md, err := sqlx.ScanOne(tracking.MetadataSearch(t.Context(), q, tracking.MetadataSearchBuilder()))
			require.NoError(t, err)

			// what ResumeDownloads starts.
			running := func() int {
				return sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata WHERE initiated_at < NOW() AND completed_at = 'infinity' AND paused_at = 'infinity'")
			}
			require.NoError(t, dl.Message(t.Context(), wq.Snapshot()[0]))
			require.Equal(t, 1, running())
			require.NoError(t, tracking.MetadataPausedByID(t.Context(), q, md.ID).Scan(&md))
			wq = eqtestx.NewQueue()
			require.NoError(t, ddisc.DownloadResume(t.Context(), q, wq))
			require.Equal(t, 1, wq.Len())
			require.NoError(t, dl.Message(t.Context(), wq.Snapshot()[0]))
			require.Zero(t, running(), "stopped torrents stay stopped")

			// what deleting the download does.
			require.NoError(t, tracking.MetadataDeleteByID(t.Context(), q, md.ID).Scan(&md))
			require.NoError(t, sqlx.Discard(sqlx.Scan(ddisc.DiscoveredTombstoneDownloading(t.Context(), q, md.Infohash))))
			require.NoError(t, ddisc.DownloadResume(t.Context(), q, wq))
			require.Equal(t, 1, wq.Len())

			// marking it again doesn't bring it back.
			require.NoError(t, SyncPublishedContentItem(t.Context(), q, c, marked, true))
			require.NoError(t, ddisc.DownloadResume(t.Context(), q, wq))
			require.Equal(t, 1, wq.Len())
		})

		t.Run("pages by cursor and sends the initial cursor with every page", func(t *testing.T) {
			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			items := make([]*deeppool.PublishedContent, 0, 257)
			for n := range cap(items) {
				items = append(items, published(c, n, time.Now()))
			}

			var syncs, initials, offsets []string
			client := deeppool.NewPublished(httptestx.NewTestClient(func(req *http.Request) *http.Response {
				params := req.URL.Query()
				syncs, initials, offsets = append(syncs, params.Get("sync")), append(initials, params.Get("initial")), append(offsets, params.Get("offset"))
				after := slices.DeleteFunc(slices.Clone(items), func(pc *deeppool.PublishedContent) bool { return pc.Id <= params.Get("sync") })
				body, _ := jsonx.Marshal(&deeppool.PublishedContentSearchResponse{Items: after[:min(256, len(after))]})
				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body))}
			}))

			_, err := SyncContentFromDeeppool(t.Context(), q, client, c.ID, false)
			require.NoError(t, err)
			require.Equal(t, []string{uuidx.Nil().String(), items[255].Id}, syncs, "the second page follows the last id of the first")
			require.Equal(t, []string{uuidx.Nil().String(), uuidx.Nil().String()}, initials, "every page carries the cursor the sync started from")
			require.Equal(t, []string{"", ""}, offsets)
		})

		t.Run("keeps the cursor when a page fails", func(t *testing.T) {
			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			items := make([]*deeppool.PublishedContent, 0, 256)
			for n := range cap(items) {
				items = append(items, published(c, n, time.Now()))
			}

			client := deeppool.NewPublished(httptestx.NewTestClient(func(req *http.Request) *http.Response {
				// the second page, the cursor has moved.
				if req.URL.Query().Get("sync") != uuidx.Nil().String() {
					return &http.Response{StatusCode: http.StatusBadGateway, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(nil))}
				}
				body, _ := jsonx.Marshal(&deeppool.PublishedContentSearchResponse{Items: items})
				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body))}
			}))
			_, err := SyncContentFromDeeppool(t.Context(), q, client, c.ID, false)
			require.Error(t, err)
			require.NoError(t, CommunityFindByID(t.Context(), q, c.ID).Scan(&c))
			require.Equal(t, uuidx.Nil().String(), c.SyncCursorPublishedContent)
			require.Equal(t, len(items), sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content"))
		})

		t.Run("does not restart paused or removed torrents", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			w := hosted(q, wq, &requests, published(c, 1, time.Now()), published(c, 2, time.Now()), published(c, 3, time.Now()))
			require.NoError(t, w.Message(t.Context(), []byte(c.ID)))
			dl := ddisc.NewDownloadWorker(q, ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir()))))
			for _, m := range wq.Snapshot() {
				require.NoError(t, dl.Message(t.Context(), m))
			}
			require.Equal(t, 3, started(t, q))

			var mds []tracking.Metadata
			require.NoError(t, sqlx.ScanInto(tracking.MetadataSearch(t.Context(), q, tracking.MetadataSearchBuilder()), &mds))
			require.NoError(t, tracking.MetadataPausedByID(t.Context(), q, mds[0].ID).Scan(&mds[0]))
			for _, md := range mds[1:] {
				require.NoError(t, tracking.MetadataDeleteByID(t.Context(), q, md.ID).Scan(&md))
				require.NoError(t, sqlx.Discard(sqlx.Scan(ddisc.DiscoveredTombstoneDownloading(t.Context(), q, md.Infohash))))
			}

			// receive everything again.
			_, err := q.ExecContext(t.Context(), "UPDATE community SET sync_cursor_published_content = '00000000-0000-0000-0000-000000000000' WHERE id = ?", c.ID)
			require.NoError(t, err)
			wq = eqtestx.NewQueue()
			w.downloads = wq
			require.NoError(t, w.Message(t.Context(), []byte(c.ID)))
			for _, m := range wq.Snapshot() {
				require.NoError(t, dl.Message(t.Context(), m))
			}
			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata"))
			require.Zero(t, sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata WHERE paused_at = 'infinity'"))
		})
	})

	t.Run("custom", func(t *testing.T) {
		t.Run("queues episodes and records the genres of the feed", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			c := subscribe(t, q, feed(t, &requests, episode(1, time.Now())))
			_, err := q.ExecContext(t.Context(), "UPDATE community SET cache_ttl = INTERVAL '720 hours' WHERE id = ?", c.ID)
			require.NoError(t, err)
			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))

			found := queued(t, wq)
			require.Len(t, found, 1)
			require.Equal(t, "Episode 1", found[0].Title)
			require.Equal(t, "audio/mpeg", found[0].Mimetype)
			require.Equal(t, mimex.HTTP, found[0].Contentmime)
			require.Equal(t, "retrovibed.community."+c.ID, found[0].Source)
			require.Equal(t, 720*time.Hour, found[0].CacheTTL)
			require.True(t, found[0].Private, "never shared with peers")

			require.NoError(t, CommunityFindByID(t.Context(), q, c.ID).Scan(&c))
			require.Equal(t, ddiscapi.NewGenreSet(ddiscapi.GenreNewsBusiness).String(), c.Genres)
		})

		t.Run("records the poster of the feed and keeps it when the feed has none", func(t *testing.T) {
			images := `<image><url>https://example.com/1.jpg</url></image>`
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, `<rss version="2.0"><channel><title>example</title>`+images+`</channel></rss>`)
			}))
			defer srv.Close()

			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, srv.URL)
			for range 2 {
				require.NoError(t, custom(q, eqtestx.NewQueue()).Message(t.Context(), []byte(c.ID)))
				require.NoError(t, CommunityFindByID(t.Context(), q, c.ID).Scan(&c))
				require.Equal(t, "https://example.com/1.jpg", c.PosterURL)
				images = ""
			}
		})

		t.Run("records the poster and plain text description of each episode", func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, `<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>example</title><image><url>https://example.com/channel.jpg</url></image>`+
					`<item><guid>1</guid><title>Own</title><pubDate>Mon, 02 Jan 2006 15:04:05 GMT</pubDate><itunes:image href="https://example.com/1.jpg"/><description><![CDATA[<p>hello <b>world</b></p>]]></description><enclosure url="https://example.com/1.mp3" type="audio/mpeg"/></item>`+
					`<item><guid>2</guid><title>Channel</title><pubDate>Mon, 02 Jan 2006 15:04:05 GMT</pubDate><enclosure url="https://example.com/2.mp3" type="audio/mpeg"/></item>`+
					`</channel></rss>`)
			}))
			defer srv.Close()

			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, srv.URL)
			_, err := SyncContentFromRSS(t.Context(), q, http.DefaultClient, c.ID, false)
			require.NoError(t, err)

			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM ddisc_media WHERE title = 'Own' AND poster_uri = 'https://example.com/1.jpg' AND description = 'hello world'"))
			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM ddisc_media WHERE title = 'Channel' AND poster_uri = 'https://example.com/channel.jpg'"))
		})

		t.Run("downloads completed episodes once", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			c := subscribe(t, q, feed(t, &requests, episode(1, time.Now())))
			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))

			d := queued(t, wq)[0]
			d.AcquisitionState = int32(ddisc.AcquisitionStateCompleted)
			require.NoError(t, ddisc.DiscoveredInsertWithDefaults(t.Context(), q, d).Scan(&d))
			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 1, wq.Len())
		})

		t.Run("only downloads content published since subscribing", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			c := subscribe(t, q, feed(t, &requests, episode(1, time.Now()), episode(2, time.Now().Add(-60*day))))
			_, err := q.ExecContext(t.Context(), "UPDATE community SET subscribed_at = now() - INTERVAL '1 hour' WHERE id = ?", c.ID)
			require.NoError(t, err)

			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 2, sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content"), "still listed")
			require.Equal(t, 1, wq.Len())
			require.Equal(t, "Episode 1", queued(t, wq)[0].Title)
		})

		t.Run("skips content without a title or published date", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			untitled := episode(2, time.Now())
			untitled.Title = ""
			c := subscribe(t, q, feed(t, &requests, episode(1, time.Now()), untitled, episode(3, time.Time{})))

			synced, err := SyncContentFromRSS(t.Context(), q, http.DefaultClient, c.ID, false)
			require.NoError(t, err)
			require.Equal(t, 1, synced)
			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content"))
		})

		t.Run("lists torrents and direct downloads without downloading them", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			item := episode(1, time.Now())
			item.Link = "https://example.com/episodes/1"
			c := subscribe(t, q, feed(t, &requests, item, torrent(2, time.Now())))
			require.NoError(t, CommunityUnsubscribe(t.Context(), q, c.ID).Scan(&c))

			synced, err := SyncContentFromRSS(t.Context(), q, http.DefaultClient, c.ID, false)
			require.NoError(t, err)
			require.Equal(t, 2, synced)
			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content WHERE uri = 'https://example.com/1.mp3' AND contentmime = ?", mimex.HTTP))
			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content WHERE uri = ? AND contentmime = ?", magnet(2), mimex.Bittorrent))
			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM published_content p JOIN ddisc_media d ON d.id = p.id WHERE d.source_url = ?", item.Link))

			synced, err = SyncContentFromRSS(t.Context(), q, http.DefaultClient, c.ID, false)
			require.NoError(t, err)
			require.Zero(t, synced, "already recorded")

			require.NoError(t, ddisc.DownloadResume(t.Context(), q, wq))
			require.Zero(t, wq.Len())
		})

		t.Run("the subscription sync leaves feeds alone", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			subscribe(t, q, feed(t, &requests, episode(1, time.Now())))
			_, err := q.ExecContext(t.Context(), "UPDATE community SET next_sync_at = '-infinity'")
			require.NoError(t, err)

			require.Zero(t, sqltestx.Count(t, q, "SELECT COUNT(*) FROM community WHERE next_sync_at < NOW() AND sync_mimetype != ?", mimex.RSS))
			w := hosted(q, eqtestx.NewQueue(), &requests)
			require.NoError(t, syncSubscriptions(t.Context(), q, backoffx.Constant(time.Hour), w.client))
			require.Zero(t, requests.Load())
		})

		t.Run("prefers torrents and does not restart them once removed", func(t *testing.T) {
			var requests atomic.Int32
			q, wq := sqltestx.Metadatabase(t), eqtestx.NewQueue()
			item := torrent(1, time.Now())
			item.Enclosures = append(item.Enclosures, episode(1, time.Now()).Enclosures...)
			c := subscribe(t, q, feed(t, &requests, item))
			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 1, wq.Len())
			require.NoError(t, ddisc.NewDownloadWorker(q, ddisc.DownloadTorrent(tracking.NewURIImport(q, http.DefaultClient, fsx.DirVirtual(t.TempDir())))).Message(t.Context(), wq.Snapshot()[0]))
			require.Equal(t, 1, started(t, q))

			md, err := sqlx.ScanOne(tracking.MetadataSearch(t.Context(), q, tracking.MetadataSearchBuilder()))
			require.NoError(t, err)
			require.NoError(t, tracking.MetadataDeleteByID(t.Context(), q, md.ID).Scan(&md))
			require.NoError(t, sqlx.Discard(sqlx.Scan(ddisc.DiscoveredTombstoneDownloading(t.Context(), q, md.Infohash))))
			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 1, wq.Len())
			require.Zero(t, started(t, q))
		})
	})
}
