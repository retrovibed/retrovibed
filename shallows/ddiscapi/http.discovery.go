package ddiscapi

import (
	"bytes"
	"context"
	"io"
	"log"
	"math"
	"net/http"
	"net/netip"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/coder/websocket"
	"github.com/go-playground/form/v4"
	"github.com/gorilla/mux"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/justinas/alice"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/formx"
	"github.com/retrovibed/retrovibed/retroapi/httpauth"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/searchplugin"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/numericx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/internal/websocketx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/media"
	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/metaapi"
	"github.com/retrovibed/retrovibed/shallows/tracking"
)

type HTTPDiscoveryOption func(*HTTPDiscovery)

func HTTPDiscoveryOptionJWTSecret(j jwtx.SecretSource) HTTPDiscoveryOption {
	return func(t *HTTPDiscovery) {
		t.jwtsecret = j
	}
}

func HTTPDiscoveryOptionQueryCleaner(mc library.QueryCleaner) HTTPDiscoveryOption {
	return func(t *HTTPDiscovery) {
		t.cleaner = mc
	}
}

// HTTPDiscoveryOptionTransfers watches the downloads running in x, it must be the registry
// the downloader was given (see ddisc.DownloadHTTPOptionTransfers) to report their progress.
func HTTPDiscoveryOptionTransfers(x *ddisc.Transfers) HTTPDiscoveryOption {
	return func(t *HTTPDiscovery) {
		t.transfers = x
	}
}

func NewHTTPDiscovery(q sqlx.Queryer, plugins searchplugin.T, peertube ddisc.DiscoverStrategy, dl ddisc.Downloader, options ...HTTPDiscoveryOption) *HTTPDiscovery {
	svc := langx.Clone(HTTPDiscovery{
		q:         q,
		plugins:   plugins,
		peertube:  peertube,
		dl:        dl,
		jwtsecret: env.JWTSecret,
		decoder:   formx.NewDecoder(),
		cleaner:   library.QueryCleanerNoop(),
		transfers: ddisc.NewTransfers(),
	}, options...)

	return &svc
}

type HTTPDiscovery struct {
	q         sqlx.Queryer
	plugins   searchplugin.T
	peertube  ddisc.DiscoverStrategy
	dl        ddisc.Downloader
	jwtsecret jwtx.SecretSource
	decoder   *form.Decoder
	cleaner   library.QueryCleaner
	// owns the http downloads, they outlive the sockets that watch them.
	transfers *ddisc.Transfers
}

func (t *HTTPDiscovery) Bind(r *mux.Router) {
	r.StrictSlash(false)
	r.Use(httpx.RouteInvoked)
	// r.Use(httpx.DebugRequest)

	r.Path("/").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.search))

	r.Path("/downloading").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.downloading))

	r.Path("/locate").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.websocket))

	r.Path("/").Methods(http.MethodPost).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		metaapi.AuthzTokenHTTP(t.jwtsecret, AuthzPermPeer),
		httpx.Timeout2s(),
	).ThenFunc(t.create))

	r.Path("/download").Methods(http.MethodPost).Handler(alice.New(
		httpx.ContextBufferPool1024(),
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.download))

	r.Path("/websocket").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool1024(),
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.downloadsocket))

	r.Path("/{id}").Methods(http.MethodDelete).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		metaapi.AuthzTokenHTTP(t.jwtsecret, AuthzPermPeer),
		httpx.Timeout2s(),
	).ThenFunc(t.delete))
}

// download starts downloading the discovery the client sends. it replies once the download is
// underway: http downloads carry on in the background (see downloadsocket to follow them),
// anything else is resolved before replying.
func (t *HTTPDiscovery) download(w http.ResponseWriter, r *http.Request) {
	var (
		msg DiscoveryDownloadRequest
	)

	if err := jsonx.UnmarshalRead(r.Body, &msg); err != nil && err != io.EOF {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}

	// the client resends the full payload it was streamed (whether already a
	// real ddisc_media row, e.g. the Local strategy's scan, or a candidate
	// never persisted, e.g. Known/Plugin/PeerTube) - there's genuinely
	// nothing to go on without it. Callers that only have an id in hand (e.g.
	// KnownMediaLocator, downloading an already-persisted row it never
	// streamed itself) send a Discovery with just the id and a blank uri;
	// look the rest up in that case.
	if msg.Discovery == nil {
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusNotFound))
		return
	}

	log.Println("discovery download requested", msg.Discovery.Id, "autodownload", msg.Autodownload)

	disc := NewDiscoveredFromDiscovery(msg.Discovery)
	if msg.Discovery.Uri == "" {
		if err := ddisc.DiscoveredFindByID(r.Context(), t.q, msg.Discovery.Id).Scan(&disc); err != nil {
			log.Println(errorsx.Wrap(err, "unable to find discovered"))
			errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusNotFound))
			return
		}
	}

	acquisition := ddisc.AcquisitionStateAvailable
	if msg.Autodownload {
		acquisition = ddisc.AcquisitionStateDownloading
	}

	// an http download takes as long as the file does, the transfer is owned by t.transfers
	// and outlives this request, so don't wait for it.
	if disc.Contentmime == mimex.HTTP && acquisition == ddisc.AcquisitionStateDownloading {
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			if _, err := ddisc.DownloadInto(context.WithoutCancel(r.Context()), t.q, t.dl, io.Discard, disc, acquisition); err != nil {
				log.Println(errorsx.Wrap(err, "unable to download discovered"))
			}
		}()

		// reply once the download is underway, that is what a client following it through
		// downloadsocket needs to find: the row marked downloading and the transfer running.
		for started := false; !started; {
			select {
			case <-finished:
				started = true
			case <-r.Context().Done():
				started = true
			case <-time.After(5 * time.Millisecond):
				started = t.transfers.Get(ddisc.TransferKey(disc.URI)) != nil
			}
		}
	} else {
		var err error
		if disc, err = ddisc.DownloadInto(r.Context(), t.q, t.dl, io.Discard, disc, acquisition); err != nil {
			log.Println(errorsx.Wrap(err, "unable to download discovered"))
			errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
			return
		}
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), DiscoveryDownloadResponse{
		Discovery: NewDiscoveryFromDiscovered(disc),
		Download:  new(langx.Clone(media.Download{}, media.DownloadOptionFromDiscovered(disc))),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to find response"))
		return
	}
}

// downloadsocket downloads the discovery the client sends as the first message (a DiscoveryDownloadRequest)
// and streams the progress back as media.Download messages, the last one is the completed download.
// the transfer is owned by t.transfers, not by the socket: the client leaving does not stop it, and
// asking again for a discovery that is still downloading follows the one in flight. asking again
// after a transfer died (a restart, a dropped connection) continues from the partial download
// when the server supports range requests.
func (t *HTTPDiscovery) downloadsocket(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println("failed to accept websocket", err)
		return
	}
	defer func() {
		errorsx.Log(c.Close(websocket.StatusNormalClosure, ""))
	}()

	rctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	_, raw, err := c.Read(rctx)
	cancel()
	if err != nil {
		log.Println(errorsx.Wrap(err, "unable to read download request"))
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusBadRequest), "invalid request"), "failed to close websocket"))
		return
	}

	var msg DiscoveryDownloadRequest
	if err := jsonx.UnmarshalRead(bytes.NewReader(raw), &msg); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusBadRequest), "invalid request"), "failed to close websocket"))
		return
	}

	ctx := c.CloseRead(context.Background())

	// the socket never starts a download (see download), it follows one: the row, not the client,
	// says whether there is anything to follow. so only the id is used.
	if msg.Discovery == nil {
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusNotFound), "not found"), "failed to close websocket"))
		return
	}

	log.Println("discovery download watched", msg.Discovery.Id)

	var disc ddisc.Discovered
	if err := ddisc.DiscoveredFindByID(ctx, t.q, msg.Discovery.Id).Scan(&disc); err != nil {
		log.Println(errorsx.Wrap(err, "unable to find discovered"))
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusNotFound), "not found"), "failed to close websocket"))
		return
	}

	buf := bytes.NewBuffer(nil)
	write := func(downloaded uint64, options ...media.DownloadOption) error {
		buf.Reset()
		options = append([]media.DownloadOption{media.DownloadOptionFromDiscovered(disc), media.DownloadOptionProgress(downloaded)}, options...)
		if err := jsonx.MarshalWrite(buf, new(langx.Clone(media.Download{}, options...))); err != nil {
			return errorsx.Wrap(err, "unable to encode download")
		}

		return c.Write(ctx, websocket.MessageBinary, buf.Bytes())
	}

	var (
		key        = ddisc.TransferKey(disc.URI)
		downloaded uint64
	)

	// follow the transfer that is running, or resume the one that stopped (the row still says it is
	// downloading, e.g. the daemon restarted), otherwise there is nothing to follow, report the row.
	resumable := disc.Contentmime == mimex.HTTP && ddisc.AcquisitionState(disc.AcquisitionState) == ddisc.AcquisitionStateDownloading
	if t.transfers.Get(key) == nil && !resumable {
		options := []media.DownloadOption{}
		if ddisc.AcquisitionState(disc.AcquisitionState) == ddisc.AcquisitionStateCompleted {
			options = append(options, media.DownloadOptionCompleted(disc.UpdatedAt))
		}

		if err := write(0, options...); err != nil {
			log.Println(errorsx.Wrap(err, "unable to write download state"))
		}
		return
	}

	// the download blocks until the transfer ended, the client leaving cancels
	// ctx which returns it early, the transfer carries on without the client.
	result := make(chan error, 1)
	go func() {
		_, err := ddisc.DownloadInto(ctx, t.q, t.dl, io.Discard, disc, ddisc.AcquisitionStateDownloading)
		result <- err
	}()

	// the end of the download, successful or not.
	finished := func(err error) {
		if err != nil {
			log.Println(errorsx.Wrap(err, "unable to download discovered"))
			errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusInternalServerError), "internal service error"), "failed to close websocket"))
			return
		}

		if err := write(downloaded, media.DownloadOptionCompleted(time.Now())); err != nil {
			log.Println(errorsx.Wrap(err, "unable to write download completion"))
		}
	}

	for {
		x := t.transfers.Get(key)
		if x == nil {
			// not started yet, or already ended (and not an http transfer at all for torrents).
			select {
			case err := <-result:
				finished(err)
				return
			case <-ctx.Done():
				return
			case <-time.After(30 * time.Millisecond):
				continue
			}
		}

		downloaded = x.Wait(ctx, downloaded)
		if ctx.Err() != nil {
			return
		}

		if err := write(downloaded); err != nil {
			// the client left, the transfer carries on without it.
			log.Println(errorsx.Wrap(err, "unable to write download progress"))
			return
		}

		select {
		case err := <-result:
			finished(err)
			return
		default:
		}
	}
}

// websocket runs a live, synchronous-only (no DHT) discovery search and
// streams each ranked candidate to the client as it's found; the very last
// message sent before the connection closes is always the best candidate
// found (or nothing was found at all, if no messages were sent). Fully
// ephemeral - unlike POST /, nothing is queued for a background daemon to
// keep searching after the socket closes.
func (t *HTTPDiscovery) websocket(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println("failed to accept websocket", err)
		return
	}
	defer func() {
		errorsx.Log(c.Close(websocket.StatusNormalClosure, ""))
	}()

	var req Locate
	if err := t.decoder.Decode(&req, r.Form); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusBadRequest), "invalid request"), "failed to close websocket"))
		return
	}

	if req.Query == "" && req.KnownMediaId == "" {
		log.Println("locate socket requires a query or known_media_id")
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusBadRequest), "query or known_media_id required"), "failed to close websocket"))
		return
	}

	ctx := c.CloseRead(context.Background())

	discreq := ddisc.DiscoverRequestFromLocate(ddisc.Locate{
		KnownMediaID: req.KnownMediaId,
		Query:        req.Query,
		Mimetype:     req.Mimetype,
		Adult:        req.Adult,
	}, ddisc.DiscoverRequestOptionGenres(ddisc.FilterGenres(req.Genres, ddisc.Category(req.Mimetype)...)...))

	strategies := ddisc.SyncStrategies(t.q, t.plugins, t.peertube, discreq.KnownMediaID)
	seq := ddisc.Discover(
		ctx,
		ddisc.DefaultPolicy(),
		discreq,
		[]ddisc.DiscoverOption{
			ddisc.DiscoverOptionFilter(ddisc.NewTitleFilter(t.q, discreq).Match),
			ddisc.DiscoverOptionDetectMedia(
				ddisc.KnownMediaDetector(t.q, t.cleaner),
			),
			ddisc.DiscoverOptionKnownMediaDynamic(ddisc.KnownMediaDynamic(t.q)),
		},
		strategies...,
	)

	var (
		buf   = bytes.NewBuffer(nil)
		best  = ddisc.Worst()
		found bool
	)

	write := func(d ddisc.Discovered) error {
		buf.Reset()
		if err := jsonx.MarshalWrite(buf, NewDiscoveryFromDiscovered(d)); err != nil {
			return errorsx.Wrap(err, "unable to encode discovery")
		}
		return c.Write(ctx, websocket.MessageBinary, buf.Bytes())
	}

	for d := range seq.Each(ctx) {
		if d.PolicyRejection != "" {
			continue
		}

		if err := write(d); err != nil {
			log.Println(errorsx.Wrap(err, "unable to write discovery"))
			return
		}

		if ddisc.Compare(d, best) < 0 {
			best, found = d, true
		}
	}

	if err := seq.Err(); err != nil {
		log.Println(errorsx.Wrap(err, "locate search failed"))
		errorsx.Log(errorsx.Wrap(c.Close(websocketx.PrivateStatus(http.StatusInternalServerError), "search failed"), "failed to close websocket"))
		return
	}

	if found {
		if err := write(best); err != nil {
			log.Println(errorsx.Wrap(err, "unable to write best discovery"))
			return
		}
	}
}

func (t *HTTPDiscovery) search(w http.ResponseWriter, r *http.Request) {
	var (
		err  error
		resp = DiscoverySearchResponse{
			Next: &DiscoverySearchRequest{
				Offset:      0,
				Limit:       100,
				NextCheck:   meta.NewDateRange(timex.NewRangeEverything()),
				AttemptsMax: math.MaxInt64,
			},
		}
	)

	if err = t.decoder.Decode(resp.Next, r.Form); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}
	resp.Next.Limit = numericx.Min(resp.Next.Limit, 1024)

	query := tracking.UnknownSearchBuilder().
		Offset(resp.Next.Offset * resp.Next.Limit).Limit(resp.Next.Limit).
		Where(squirrel.And{
			tracking.UnknownHashQueryAttemptsRange(resp.Next.AttemptsMin, resp.Next.AttemptsMax),
			tracking.UnknownHashQueryByIDs(resp.Next.Id...),
			tracking.UnknownHashQueryNextCheck(meta.TimexRange(resp.Next.NextCheck, timex.NewRangeEverything())),
		})

	q := sqlx.Scan(tracking.UnknownSearch(r.Context(), t.q, query))
	for uh := range q.Iter() {
		resp.Items = append(resp.Items, NewDiscoveryFromTrackingUnknownHash(uh))
	}

	if err = q.Err(); err != nil {
		log.Println(errorsx.Wrap(err, "discovery generation failed"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err = httpx.WriteJSON(w, httpx.GetBuffer(r), &resp); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}

func (t *HTTPDiscovery) create(w http.ResponseWriter, r *http.Request) {
	var (
		err error
		msg DiscoveryCreateRequest
		uh  tracking.UnknownHash
	)

	if err = jsonx.UnmarshalRead(r.Body, &msg); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}

	uh = tracking.NewUnknownHash(
		int160.FromBytesOrZero(msg.Discovery.GetInfohash()),
		func(uh *tracking.UnknownHash) { uh.IP = netip.IPv6Unspecified() },
	)

	if err = tracking.UnknownHashInsertWithDefaults(r.Context(), t.q, uh).Scan(&uh); err != nil {
		log.Println(errorsx.Wrap(err, "unable to create discovery entry"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}

	if err = httpx.WriteJSON(w, httpx.GetBuffer(r), &DiscoveryCreateResponse{
		Discovery: NewDiscoveryFromTrackingUnknownHash(uh),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}

// downloading lists in-flight http downloads. they have no torrent metadata, they're
// tracked by their discovered record. the torrent downloads are listed by media's /d/downloading.
func (t *HTTPDiscovery) downloading(w http.ResponseWriter, r *http.Request) {
	var (
		msg = media.DownloadSearchResponse{
			Next: &media.DownloadSearchRequest{
				Limit: 100,
			},
		}
	)

	if err := t.decoder.Decode(msg.Next, r.Form); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}
	msg.Next.Limit = numericx.Min(msg.Next.Limit, 100)

	q := ddisc.DiscoveredSearchBuilder().Where(
		ddisc.DiscoveredQueryHTTPDownloading(),
	).OrderBy("ddisc_media.updated_at DESC").Offset(msg.Next.Offset * msg.Next.Limit).Limit(msg.Next.Limit)

	qq := sqlx.Scan(ddisc.DiscoveredSearch(r.Context(), t.q, q))
	for d := range qq.Iter() {
		tmp := langx.Clone(media.Download{}, media.DownloadOptionFromDiscovered(d))
		// the progress lives with the transfer, it isn't persisted.
		if x := t.transfers.Get(ddisc.TransferKey(d.URI)); x != nil {
			media.DownloadOptionProgress(x.Downloaded())(&tmp)
		}
		msg.Items = append(msg.Items, &tmp)
	}

	if err := qq.Err(); err != nil {
		log.Println(errorsx.Wrap(err, "encoding failed"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), &msg); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}

func (t *HTTPDiscovery) delete(w http.ResponseWriter, r *http.Request) {
	var (
		err  error
		vars = mux.Vars(r)
		uh   tracking.UnknownHash
	)

	if err := tracking.UnknownHashDeleteByID(r.Context(), t.q, vars["id"]).Scan(&uh); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}

	if err = httpx.WriteJSON(w, httpx.GetBuffer(r), &DiscoveryDeleteResponse{
		Discovery: NewDiscoveryFromTrackingUnknownHash(uh),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}
