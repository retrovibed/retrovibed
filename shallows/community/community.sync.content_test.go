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
	"sync/atomic"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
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
		require.NoError(t, CommunityInsertWithDefaults(t.Context(), q, Community{
			ID:                         uuidx.NewV7().String(),
			AccountID:                  uuidx.NewV7().String(),
			Genres:                     uuidx.Nil().String(),
			SyncCursorPublishedContent: uuidx.Nil().String(),
			AutodownloadWindow:         AutodownloadEverything,
			URL:                        uri,
		}).Scan(&c))
		require.NoError(t, CommunitySubscribe(t.Context(), q, c.ID).Scan(&c))
		return c
	}

	narrow := func(t *testing.T, q sqlx.Queryer, c Community) {
		t.Helper()
		_, err := q.ExecContext(t.Context(), "UPDATE community SET autodownload_window = INTERVAL '30 days' WHERE id = ?", c.ID)
		require.NoError(t, err)
	}

	started := func(t *testing.T, q sqlx.Queryer) int {
		t.Helper()
		return sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata WHERE initiated_at < 'infinity'")
	}

	// serves the items of a community the way deeppool does, newest first.
	hosted := func(q sqlx.Queryer, requests *atomic.Int32, items ...*deeppool.PublishedContent) ContentDeeppool {
		return NewContentDeeppool(q, deeppool.NewPublished(httptestx.NewTestClient(func(req *http.Request) *http.Response {
			requests.Add(1)
			params := req.URL.Query()
			offset, _ := strconv.Atoi(params.Get("offset"))
			limit, _ := strconv.Atoi(params.Get("limit"))
			msg := &deeppool.PublishedContentSearchResponse{}
			if req.URL.Path == "/p/sync" {
				after := slices.DeleteFunc(slices.Clone(items), func(pc *deeppool.PublishedContent) bool { return pc.Id <= params.Get("sync") })
				msg.Items = after[min(offset*limit, len(after)):min((offset+1)*limit, len(after))]
			}
			body, _ := jsonx.Marshal(msg)
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body))}
		})), asyncx.NewWakeup(context.Background()))
	}

	published := func(c Community, n int, ts time.Time) *deeppool.PublishedContent {
		return &deeppool.PublishedContent{
			Id:          uuidx.NewV7().String(),
			CommunityId: c.ID,
			MagnetUri:   magnet(n),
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

		require.NoError(t, dq.Consume(ctx, NewContentDeeppool(q, deeppool.NewPublished(deepjwt), asyncx.NewWakeup(ctx))))
		require.NoError(t, cq.Consume(ctx, NewContentRSS(q, http.DefaultClient, downloads)))
		require.NoError(t, EnqueueContentSync(ctx, q, dq))
		require.Eventually(t, func() bool { return started(t, q) == 1 && downloads.Len() == 1 }, 10*time.Second, 50*time.Millisecond)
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
			require.NoError(t, hosted(q, &requests).Message(t.Context(), []byte(c.ID)))
			require.NoError(t, custom(q, eqtestx.NewQueue()).Message(t.Context(), []byte(c.ID)))
		}
		require.NoError(t, hosted(q, &requests).Message(t.Context(), []byte(uuidx.NewV7().String())), "deleted communities")
		require.Zero(t, requests.Load())
	})

	t.Run("hosted", func(t *testing.T) {
		t.Run("downloads every page", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			items := make([]*deeppool.PublishedContent, 0, 257)
			for n := range cap(items) {
				items = append(items, published(c, n, time.Now().Add(-time.Duration(n)*day)))
			}

			require.NoError(t, hosted(q, &requests, items...).Message(t.Context(), []byte(c.ID)))
			require.EqualValues(t, 2, requests.Load())
			require.Equal(t, len(items), started(t, q))
		})

		t.Run("only requests content after the cursor", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			older, newer := published(c, 1, time.Now().Add(-day)), published(c, 2, time.Now())
			older.Id, newer.Id = "019b0000-0000-7000-8000-000000000001", "019b0000-0000-7000-8000-000000000002"

			require.NoError(t, hosted(q, &requests, older).Message(t.Context(), []byte(c.ID)))
			require.NoError(t, CommunityFindByID(t.Context(), q, c.ID).Scan(&c))
			require.Equal(t, older.Id, c.SyncCursorPublishedContent)

			// a full sync would import this one, it is before the cursor.
			before := published(c, 3, time.Now())
			before.Id = "019b0000-0000-7000-8000-000000000000"
			require.NoError(t, hosted(q, &requests, newer, before, older).Message(t.Context(), []byte(c.ID)))
			require.NoError(t, CommunityFindByID(t.Context(), q, c.ID).Scan(&c))
			require.Equal(t, newer.Id, c.SyncCursorPublishedContent)
			require.Equal(t, 2, started(t, q))
		})

		t.Run("ignores content outside the window", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			narrow(t, q, c)

			require.NoError(t, hosted(q, &requests, published(c, 1, time.Now()), published(c, 2, time.Now().Add(-60*day))).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 1, started(t, q))
			require.Equal(t, 1, sqltestx.Count(t, q, "SELECT COUNT(*) FROM torrents_metadata"))
		})

		t.Run("downloads content the subscription sync already recorded", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			item := published(c, 1, time.Now())
			require.NoError(t, SyncPublishedContentItem(t.Context(), q, item, false))
			require.Zero(t, started(t, q))

			require.NoError(t, hosted(q, &requests, item).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 1, started(t, q))
		})

		t.Run("does not restart paused or removed torrents", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, CommunityURLFromDomain("example"))
			w := hosted(q, &requests, published(c, 1, time.Now()), published(c, 2, time.Now()), published(c, 3, time.Now()))
			require.NoError(t, w.Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 3, started(t, q))

			var mds []tracking.Metadata
			require.NoError(t, sqlx.ScanInto(tracking.MetadataSearch(t.Context(), q, tracking.MetadataSearchBuilder()), &mds))
			require.NoError(t, tracking.MetadataPausedByID(t.Context(), q, mds[0].ID).Scan(&mds[0]))
			require.NoError(t, tracking.MetadataTombstoneByID(t.Context(), q, mds[1].ID).Scan(&mds[1]))
			require.NoError(t, tracking.MetadataDeleteByID(t.Context(), q, mds[2].ID).Scan(&mds[2]))

			// receive everything again.
			_, err := q.ExecContext(t.Context(), "UPDATE community SET sync_cursor_published_content = '00000000-0000-0000-0000-000000000000' WHERE id = ?", c.ID)
			require.NoError(t, err)
			require.NoError(t, w.Message(t.Context(), []byte(c.ID)))
			require.Zero(t, started(t, q))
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

		t.Run("everything is downloaded unless the window is narrowed", func(t *testing.T) {
			var requests atomic.Int32
			q := sqltestx.Metadatabase(t)
			c := subscribe(t, q, feed(t, &requests, episode(1, time.Now()), episode(2, time.Now().Add(-60*day)), episode(3, time.Time{})))

			wq := eqtestx.NewQueue()
			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 3, wq.Len())

			narrow(t, q, c)
			wq = eqtestx.NewQueue()
			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 1, wq.Len())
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
			require.NoError(t, custom(q, wq).Message(t.Context(), []byte(c.ID)))
			require.Equal(t, 1, wq.Len())
			require.Zero(t, started(t, q))
		})
	})
}
