package communityapi

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/go-playground/form/v4"
	"github.com/gorilla/mux"
	"github.com/justinas/alice"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/formx"
	"github.com/retrovibed/retrovibed/retroapi/httpauth"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/duckdbx"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/eqx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/lucenex"
	"github.com/retrovibed/retrovibed/shallows/internal/numericx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	meta "github.com/retrovibed/retrovibed/shallows/meta"
)

type HTTPPublishedOption func(*HTTPPublished)

func HTTPPublishedOptionNoop(*HTTPPublished) {}

func HTTPPublishedOptionJWTSecret(j jwtx.SecretSource) HTTPPublishedOption {
	return func(t *HTTPPublished) {
		t.jwtsecret = j
	}
}

func HTTPPublishedOptionHTTPClient(c *http.Client) HTTPPublishedOption {
	return func(t *HTTPPublished) {
		t.httpc = c
	}
}

func HTTPPublishedOptionPublishQueue(pq eqx.Queue) HTTPPublishedOption {
	return func(t *HTTPPublished) {
		t.publishq = pq
	}
}

func HTTPPublishedOptionPublishing(p *asyncx.Wakeup) HTTPPublishedOption {
	return func(t *HTTPPublished) {
		t.publishing = p
	}
}

func HTTPPublishedOptionMediaStorage(vfs fsx.Virtual) HTTPPublishedOption {
	return func(t *HTTPPublished) {
		t.mediastorage = vfs
	}
}

func HTTPPublishedOptionTorrentStorage(vfs fsx.Virtual) HTTPPublishedOption {
	return func(t *HTTPPublished) {
		t.torrentstorage = vfs
	}
}

func NewHTTPPublished(q sqlx.Queryer, options ...HTTPPublishedOption) *HTTPPublished {
	svc := langx.Clone(HTTPPublished{
		q:          q,
		jwtsecret:  env.JWTSecret,
		decoder:    formx.NewDecoder(),
		publishq:   eqx.Uninitialized(),
		publishing: asyncx.NewWakeup(context.Background()),
		lucene:     duckdbx.NewLucene(),
	}, options...)
	return &svc
}

type HTTPPublished struct {
	q              sqlx.Queryer
	jwtsecret      jwtx.SecretSource
	httpc          *http.Client
	publishq       eqx.Queue
	publishing     *asyncx.Wakeup
	decoder        *form.Decoder
	lucene         lucenex.Driver
	mediastorage   fsx.Virtual
	torrentstorage fsx.Virtual
}

func (t *HTTPPublished) Bind(r *mux.Router) {
	r.StrictSlash(false)
	// r.Use(httpx.DebugRequest)

	r.Path("/{cid}").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.search))

	r.Path("/{cid}").Methods(http.MethodPost).Handler(alice.New(
		httpx.RouteInvoked,
		// httpx.DebugRequest,
		httpx.ContextBufferPool512(),
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.publish))

	r.Path("/{id}").Methods(http.MethodDelete).Handler(alice.New(
		httpx.RouteInvoked,
		httpx.ContextBufferPool512(),
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.tombstoned))
}

func (t *HTTPPublished) tombstoned(w http.ResponseWriter, r *http.Request) {
	pid := mux.Vars(r)["id"]

	var (
		cs community.Community
		pc community.PublishedContent
	)

	if err := community.PublishedContentTombstone(r.Context(), t.q, pid).Scan(&pc); sqlx.ErrNoRows(err) != nil {
		log.Println(errorsx.Wrap(err, "unable to tombstone missing record"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusNotFound))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "unable to tombstone published content"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err := community.CommunityRequestFeedSync(r.Context(), t.q, community.Community{
		ID:         pc.CommunityID,
		SyncFeedAt: time.Now(),
	}).Scan(&cs); err != nil {
		log.Println(errorsx.Wrap(err, "unable to request feed sync for community"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusNotFound))
		return
	}

	if err := eqx.Enqueue(r.Context(), t.publishq, langx.Clone(pc, timex.JSONSafeEncodeOption)); err != nil {
		log.Println(errorsx.Wrap(err, "unable to queue published content deletion"))
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), &deeppool.PublishContentDeleteResponse{
		PublishedContent: new(
			langx.Clone(
				deeppool.PublishedContent{},
				community.PublishedContentOptionFromDB(langx.Clone(pc, timex.JSONSafeEncodeOption)),
			),
		),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}

	t.publishing.Broadcast()
}

func (t *HTTPPublished) publish(w http.ResponseWriter, r *http.Request) {
	var (
		err error
		lmd library.Metadata
		cid = mux.Vars(r)["cid"]
		req deeppool.PublishContentRequest
	)

	if t.httpc == nil {
		log.Println("http client is missing - unable to publish content")
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusServiceUnavailable))
		return
	}

	if err = jsonx.UnmarshalRead(r.Body, &req); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode publish request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}

	if req.PublishedContent.LibraryId == "" {
		log.Println("library_id is required")
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}

	if err = library.MetadataFindByID(r.Context(), t.q, req.PublishedContent.LibraryId).Scan(&lmd); sqlx.ErrNoRows(err) != nil {
		log.Println(errorsx.Wrap(err, "library item not found"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusNotFound))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "unable to find library metadata"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	req.PublishedContent.CommunityId = cid
	req.PublishedContent.Title = stringsx.First(req.PublishedContent.Title, lmd.Description)
	req.PublishedContent.KnownMediaId = stringsx.First(req.PublishedContent.KnownMediaId, lmd.KnownMediaID)
	// every version of a file shares a lineage, derived from its filename.
	req.PublishedContent.LineageId = stringsx.First(req.PublishedContent.LineageId, community.PublishedContentLineageID(cid, lmd.Description))

	pc := community.NewPublishedContent(
		community.PublishedContent{
			PublishMode:  int32(req.PublishMode),
			KnownMediaID: req.PublishedContent.KnownMediaId,
		},
		community.PublishedContentOptionFromProto(req.PublishedContent),
		PublishedContentOptionFromLibraryMetadata(lmd),
	)

	if err = community.PublishedContentInsertWithDefaults(r.Context(), t.q, pc).Scan(&pc); duckdbx.ErrUniqueConstraintViolation(err) != nil {
		log.Println(errorsx.Wrap(err, "unable to insert published content data constraint violation"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "unable to insert published content"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	pc = langx.Clone(pc, timex.JSONSafeEncodeOption)

	if err = eqx.Enqueue(r.Context(), t.publishq, pc); err != nil {
		log.Println(errorsx.Wrap(err, "unable to queue published content"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	// publishing a new version retires the older ones in its lineage.
	var retired int
	superseded := sqlx.Scan(community.PublishedContentTombstoneSuperseded(r.Context(), t.q, pc.CommunityID, pc.LineageID, pc.ID))
	for old := range superseded.Iter() {
		retired++
		if err = eqx.Enqueue(r.Context(), t.publishq, langx.Clone(old, timex.JSONSafeEncodeOption)); err != nil {
			log.Println(errorsx.Wrap(err, "unable to queue superseded published content deletion"))
		}
	}
	if err = superseded.Err(); err != nil {
		log.Println(errorsx.Wrap(err, "unable to tombstone superseded published content"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if retired > 0 {
		var cs community.Community
		if err = community.CommunityRequestFeedSync(r.Context(), t.q, community.Community{
			ID:         pc.CommunityID,
			SyncFeedAt: time.Now(),
		}).Scan(&cs); err != nil {
			log.Println(errorsx.Wrap(err, "unable to request feed sync for community"))
		}

		t.publishing.Broadcast()
	}

	if err = httpx.WriteJSON(w, httpx.GetBuffer(r), &deeppool.PublishContentResponse{
		PublishedContent: new(
			langx.Clone(
				deeppool.PublishedContent{},
				community.PublishedContentOptionFromDB(pc),
			),
		),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}

func (t *HTTPPublished) search(w http.ResponseWriter, r *http.Request) {
	cid := mux.Vars(r)["cid"]

	var msg deeppool.PublishedContentSearchResponse
	msg.Next = &deeppool.PublishedContentSearchRequest{
		CommunityId: cid,
		Created:     meta.NewDateRange(timex.NewRangeEverything()),
		Published:   meta.NewDateRange(timex.NewRangeEverything()),
		Failed:      meta.NewDateRange(timex.NewRangeEverything()),
		Limit:       100,
	}

	if err := t.decoder.Decode(msg.Next, r.Form); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}
	msg.Next.Limit = numericx.Min(msg.Next.Limit, 100)

	q := community.PublishedContentSearch(r.Context(), t.q, community.PublishedContentSearchBuilder().Where(
		squirrel.And{
			community.PublishedContentQueryCommunityID(cid),
			community.PublishedContentQueryNotTombstoned(),
			community.PublishedContentQuerySync(msg.Next.Sync),
			community.PublishedContentQueryCreated(meta.TimexRange(msg.Next.Created, timex.NewRangeEverything())),
			community.PublishedContentQueryPublished(meta.TimexRange(msg.Next.Published, timex.NewRangeEverything())),
			community.PublishedContentQueryFailed(meta.TimexRange(msg.Next.Failed, timex.NewRangeEverything())),
			lucenex.Query(t.lucene, msg.Next.Query, lucenex.WithDefaultField("title")),
		},
	).OrderBy("published_at DESC", "id ASC").Offset(msg.Next.Offset*msg.Next.Limit).Limit(msg.Next.Limit))

	qi := sqlx.Scan(q)

	for pc := range qi.Iter() {
		tmp := langx.Clone(deeppool.PublishedContent{}, community.PublishedContentOptionFromDB(langx.Clone(pc, timex.JSONSafeEncodeOption)))
		msg.Items = append(msg.Items, &tmp)
	}

	if err := qi.Err(); err != nil {
		log.Println(errorsx.Wrap(err, "unable to fetch published content"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), &msg); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}
