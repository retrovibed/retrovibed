package communityapi

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/coder/websocket"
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
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/duckdbx"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/lucenex"
	"github.com/retrovibed/retrovibed/shallows/internal/numericx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/internal/websocketx"
)

type HTTPOption func(*HTTP)

func HTTPOptionNoop(*HTTP) {}

func HTTPOptionJWTSecret(j jwtx.SecretSource) HTTPOption {
	return func(t *HTTP) {
		t.jwtsecret = j
	}
}

func HTTPOptionHTTPClient(c *http.Client) HTTPOption {
	return func(t *HTTP) {
		t.httpc = c
	}
}

// HTTPOptionDiscover sets where communities unknown to this device are found.
func HTTPOptionDiscover(strategies ...community.DiscoverStrategy) HTTPOption {
	return func(t *HTTP) {
		t.strategies = strategies
	}
}

func HTTPOptionCommunitySync(w *asyncx.Wakeup) HTTPOption {
	return func(t *HTTP) {
		t.communitysync = w
	}
}

func NewHTTP(q sqlx.Queryer, options ...HTTPOption) *HTTP {
	svc := langx.Clone(HTTP{
		q:             q,
		jwtsecret:     env.JWTSecret,
		decoder:       formx.NewDecoder(),
		lucene:        duckdbx.NewLucene(),
		communitysync: asyncx.NewWakeup(context.Background()),
	}, options...)

	return &svc
}

type HTTP struct {
	q             sqlx.Queryer
	jwtsecret     jwtx.SecretSource
	decoder       *form.Decoder
	httpc         *http.Client
	lucene        lucenex.Driver
	strategies    []community.DiscoverStrategy
	communitysync *asyncx.Wakeup
}

func (t *HTTP) Bind(r *mux.Router) {
	r.StrictSlash(false)

	r.Path("/").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout10s(),
	).ThenFunc(t.search))

	r.Path("/discover").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.discover))

	r.Path("/{id}/subscribe").Methods(http.MethodPost).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.subscribe))

	r.Path("/{id}/resync").Methods(http.MethodPost).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout10s(),
	).ThenFunc(t.resync))
}

func (t *HTTP) search(w http.ResponseWriter, r *http.Request) {
	var req = deeppool.CommunitySearchRequest{
		Limit: 100,
	}
	if err := t.decoder.Decode(&req, r.Form); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode search request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}
	req.Limit = numericx.Min(req.Limit, 100)

	aid, _, err := httpauth.IssuerSubjectID(r.Context(), t.jwtsecret, r)
	if err != nil {
		log.Println(errorsx.Wrap(err, "unable to retrieve token"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}

	if t.httpc != nil {
		err = community.SyncSearch(r.Context(), t.q, deeppool.NewCommunities(t.httpc), &req)
	}
	if cause, ok := httpx.Errored(err); ok {
		log.Println(errorsx.Wrap(err, "unable to search communities"))
		errorsx.Log(httpx.WriteEmptyJSON(w, cause.Code))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "unable to search communities"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadGateway))
		return
	}

	resp := deeppool.CommunitySearchResponse{Next: &req}
	found := sqlx.Scan(community.CommunitySearch(r.Context(), t.q, community.CommunitySearchBuilder().Where(squirrel.And{
		squirrel.Expr("1=1"),
		community.CommunityQueryAccountID(req.AccountId),
		community.CommunityQueryGenres(ddisc.FilterGenres(req.Genres, mimex.Audio, mimex.Video)...),
		squirrel.Or{
			lucenex.Query(t.lucene, req.Query, lucenex.WithDefaultField("description")),
			lucenex.Query(t.lucene, req.Query, lucenex.WithDefaultField("url")),
		},
	}).OrderByClause("(community.account_id::VARCHAR = ?) DESC, community.id", aid).Offset(req.Offset*req.Limit).Limit(req.Limit)))
	for c := range found.Iter() {
		resp.Items = append(resp.Items, NewCommunity(CommunityOptionFromDB(langx.Clone(c, timex.JSONSafeEncodeOption))))
	}

	if err := found.Err(); err != nil {
		log.Println(errorsx.Wrap(err, "unable to search local communities"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), &resp); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}

// discover streams the communities found by the strategies as they arrive, they are stored and can be subscribed to.
// the close status is an error when a strategy failed, what the others found is still streamed.
func (t *HTTP) discover(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println("failed to accept websocket", err)
		return
	}
	defer func() {
		errorsx.Log(c.Close(websocket.StatusNormalClosure, ""))
	}()

	var req = deeppool.CommunitySearchRequest{
		Limit: 100,
	}
	if err := t.decoder.Decode(&req, r.Form); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode discover request"))
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusBadRequest), "invalid request"), "failed to close websocket"))
		return
	}
	req.Limit = numericx.Min(req.Limit, 100)

	ctx := c.CloseRead(context.Background())
	// the socket outlives the deadline, to report it.
	dctx, done := context.WithTimeout(ctx, 30*time.Second)
	defer done()

	buf := bytes.NewBuffer(nil)
	found := community.Discover(dctx, t.q, &req, t.strategies...)
	for v := range found.Each(dctx) {
		buf.Reset()
		if err := jsonx.MarshalWrite(buf, NewCommunity(CommunityOptionFromDB(langx.Clone(v, timex.JSONSafeEncodeOption)))); err != nil {
			log.Println(errorsx.Wrap(err, "unable to encode community"))
			continue
		}

		if err := c.Write(ctx, websocket.MessageBinary, buf.Bytes()); err != nil {
			log.Println(errorsx.Wrap(err, "unable to write community"))
			return
		}
	}

	if ctx.Err() != nil {
		return // the client left.
	}

	if err := found.Err(); err != nil {
		code := http.StatusBadGateway
		if cause, ok := httpx.Errored(err); ok {
			code = cause.Code
		}

		log.Println(errorsx.Wrap(err, "unable to discover communities"))
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(code), "discover failed"), "failed to close websocket"))
	}
}

func (t *HTTP) subscribe(w http.ResponseWriter, r *http.Request) {
	cid := mux.Vars(r)["id"]

	existing, err := refresh(r.Context(), t.q, t.httpc, cid)
	if cause, ok := httpx.Errored(err); ok {
		log.Println(errorsx.Wrap(err, "unable to refresh community"))
		errorsx.Log(httpx.WriteEmptyJSON(w, cause.Code))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "unable to refresh community"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadGateway))
		return
	}

	subscribed := existing.SubscribedAt.Before(timex.Inf())

	if subscribed {
		// already subscribed — toggle off
		if err = community.CommunityUnsubscribe(r.Context(), t.q, cid).Scan(&existing); err != nil {
			log.Println(errorsx.Wrap(err, "unable to unsubscribe"))
			errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
			return
		}
	} else {
		// not subscribed — subscribe
		if existing, err = SubscribeCommunity(r.Context(), t.q, t.httpc, cid); err != nil {
			if cause, ok := httpx.Errored(err); ok {
				log.Println(errorsx.Wrap(err, "unable to subscribe to community"))
				errorsx.Log(httpx.WriteEmptyJSON(w, cause.Code))
				return
			}

			log.Println(errorsx.Wrap(err, "unable to subscribe to community"))
			errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
			return
		}
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), &deeppool.CommunitySubscribeResponse{
		Community: NewCommunity(CommunityOptionFromDB(langx.Clone(existing, timex.JSONSafeEncodeOption))),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}

func (t *HTTP) resync(w http.ResponseWriter, r *http.Request) {
	cid := mux.Vars(r)["id"]

	existing, err := ResyncOne(r.Context(), t.q, t.httpc, cid)
	if cause, ok := httpx.Errored(err); ok {
		log.Println(errorsx.Wrap(err, "unable to resync community"))
		errorsx.Log(httpx.WriteEmptyJSON(w, cause.Code))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "unable to resync community"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadGateway))
		return
	}

	t.communitysync.Broadcast()

	var msg deeppool.PublishedContentSearchResponse
	msg.Community = new(langx.Clone(deeppool.Community{}, CommunityOptionFromDB(langx.Clone(*existing, timex.JSONSafeEncodeOption))))
	msg.Next = &deeppool.PublishedContentSearchRequest{CommunityId: cid, Offset: 0, Limit: 128}

	q := community.PublishedContentSearch(r.Context(), t.q, community.PublishedContentSearchBuilder().Where(
		squirrel.And{
			community.PublishedContentQueryCommunityID(cid),
			community.PublishedContentQueryNotTombstoned(),
		},
	).OrderBy("published_at DESC").Limit(128))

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
