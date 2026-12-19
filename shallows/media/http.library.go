package media

import (
	"context"
	"crypto/md5"
	"database/sql"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/go-playground/form/v4"
	"github.com/gorilla/mux"
	"github.com/justinas/alice"
	"github.com/retrovibed/retrovibed/retroapi/blockcache"
	"github.com/retrovibed/retrovibed/retroapi/bytesx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/httpauth"
	"github.com/retrovibed/retrovibed/retroapi/httpx"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/jwtx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/asyncx"
	"github.com/retrovibed/retrovibed/shallows/internal/duckdbx"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/formx"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
	"github.com/retrovibed/retrovibed/shallows/internal/iox"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/lucenex"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/numericx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/meta"
)

type HTTPLibraryOption func(*HTTPLibrary)

func HTTPLibraryOptionJWTSecret(j jwtx.SecretSource) HTTPLibraryOption {
	return func(t *HTTPLibrary) {
		t.jwtsecret = j
	}
}

func HTTPLibraryOptionTorrentStorage(vfs fsx.Virtual) HTTPLibraryOption {
	return func(t *HTTPLibrary) {
		t.torrentstorage = vfs
	}
}

func NewHTTPLibrary(q sqlx.Queryer, archival *asyncx.Wakeup, identification *asyncx.Wakeup, media fsx.Virtual, deeppool *http.Client, options ...HTTPLibraryOption) *HTTPLibrary {
	svc := langx.Clone(HTTPLibrary{
		q:              q,
		jwtsecret:      env.JWTSecret,
		decoder:        formx.NewDecoder(),
		mediastorage:   media,
		fts:            duckdbx.NewLucene(),
		deeppool:       deeppool,
		archival:       archival,
		identification: identification,
	}, options...)

	return &svc
}

type HTTPLibrary struct {
	q              sqlx.Queryer
	jwtsecret      jwtx.SecretSource
	decoder        *form.Decoder
	deeppool       *http.Client
	mediastorage   fsx.Virtual
	torrentstorage fsx.Virtual
	fts            lucenex.Driver
	archival       *asyncx.Wakeup
	identification *asyncx.Wakeup
}

func (t *HTTPLibrary) Bind(r *mux.Router) {
	r.StrictSlash(false)

	r.Path("/").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.search))

	r.Path("/").Methods(http.MethodPost).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.TimeoutRollingRead(3*time.Second),
	).ThenFunc(t.upload))

	r.Path("/random").Methods(http.MethodGet).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.random))

	r.Path("/{id}/metadatasync").Methods(http.MethodPost).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.patch))

	r.Path("/{id}").Methods(http.MethodPost).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.patch))

	r.Path("/{id}").Methods(http.MethodDelete).Handler(alice.New(
		httpx.ContextBufferPool512(),
		httpx.ParseForm,
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout2s(),
	).ThenFunc(t.delete))

	r.Path("/{id}").Methods(http.MethodGet).Handler(alice.New(
		httpauth.AuthenticateWithToken(t.jwtsecret),
		httpx.Timeout10s(),
	).Then(http.FileServerFS(library.New(t.deeppool, t.mediastorage, func(ctx context.Context, s string) (*library.Metadata, error) {
		var (
			md library.Metadata
		)
		return &md, library.MetadataFindByID(ctx, t.q, strings.TrimPrefix(s, "m/")).Scan(&md)
	}))))

}

func (t *HTTPLibrary) delete(w http.ResponseWriter, r *http.Request) {
	var (
		md library.Metadata
		id = mux.Vars(r)["id"]
	)

	if err := library.MetadataTombstoneByID(r.Context(), t.q, id).Scan(&md); sqlx.ErrNoRows(err) != nil {
		log.Println(errorsx.Wrap(err, "unable to tombstone metadata"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusNotFound))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "unable to tombstone metadata"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), &MediaDeleteResponse{
		Media: new(
			langx.Clone(
				Media{},
				MediaOptionFromLibraryMetadata(langx.Clone(md, timex.JSONSafeEncodeOption)),
			),
		),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}

func (t *HTTPLibrary) patch(w http.ResponseWriter, r *http.Request) {
	var (
		req MediaUpdateRequest
		md  library.Metadata
		id  = mux.Vars(r)["id"]
	)

	if err := jsonx.UnmarshalRead(r.Body, &req); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decoded update"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}

	md = langx.Clone(
		md,
		library.MetadataOptionDescription(req.Media.Description),
		library.MetadataOptionKnownMediaID(req.Media.KnownMediaId),
		library.MetadataOptionArchiveID(req.Media.ArchiveId),
		library.MetadataOptionEncryptionSeed(req.Media.EncryptionSeed),
	)

	if err := library.MetadataUpdate(r.Context(), t.q, id, md).Scan(&md); sqlx.ErrNoRows(err) != nil {
		log.Println(errorsx.Wrap(err, "update ignored"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusNotFound))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "unable to update metadata"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), &MediaUpdateResponse{
		Media: new(
			langx.Clone(
				Media{},
				MediaOptionFromLibraryMetadata(langx.Clone(md, timex.JSONSafeEncodeOption)),
			),
		),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}

	if uuidx.Max() == uuidx.FromStringOrNil(md.ArchiveID) {
		// signal that archival needs to be done.
		t.archival.Broadcast()
	}
}

func (t *HTTPLibrary) upload(w http.ResponseWriter, r *http.Request) {
	var (
		err    error
		f      multipart.File
		fh     *multipart.FileHeader
		buf    [bytesx.MiB]byte
		copied = &iox.Copied{Result: new(uint64)}
		mhash  = md5.New()
		// the filesystem endpoint names a destination when it uploads into a directory.
		directory = stringsx.First(r.FormValue("directory_id"), uuidx.Nil().String())
	)

	if f, fh, err = r.FormFile("content"); err != nil {
		log.Println(errorsx.Wrap(err, "content parameter required"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}
	defer f.Close()

	tmp, err := os.MkdirTemp(t.mediastorage.Path(), "retrovibed.upload.*")
	if err != nil {
		log.Println(errorsx.Wrap(err, "unable to create temporary file"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}
	defer func() {
		if err == nil {
			return
		}

		log.Println("failure receiving upload, removing attempt", err)
		errorsx.Log(errorsx.Wrap(os.RemoveAll(tmp), "unable to remove tmp"))
	}()

	bcache, err := blockcache.NewDirectoryCache(tmp)
	if err != nil {
		log.Println(errorsx.Wrap(err, "unable to create block cache"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if _, err = io.CopyBuffer(io.MultiWriter(io.NewOffsetWriter(bcache, 0), mhash, copied), f, buf[:]); err != nil {
		log.Println(errorsx.Wrap(err, "unable to create temporary file"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	lmd := library.NewMetadata(
		md5x.FormatUUID(mhash),
		library.MetadataOptionBytes(*copied.Result),
		library.MetadataOptionDescription(fh.Filename),
		library.MetadataOptionMimetype(fh.Header.Get("Content-Type")),
		library.MetadataOptionKnownMediaID(uuidx.Max().String()),
		library.MetadataOptionAutoDescription(library.NormalizedDescription(fh.Filename)),
		library.MetadataOptionDirectoryID(directory),
	)

	if err = library.MetadataInsertWithDefaults(r.Context(), t.q, lmd).Scan(&lmd); err != nil {
		log.Println(errorsx.Wrap(err, "unable to record library metadata record"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	// id is the md5 of the content, so re-uploading a file that already exists conflicts
	// onto the filed row, and directory_id is absent from that conflict clause
	// so so a torrent completion or a filesystem rescan cannot flatten the library. a
	// client that named a destination meant it, which makes the move this call site's job.
	if stringsx.Present(r.FormValue("directory_id")) {
		if err = library.MetadataMoveByID(r.Context(), t.q, lmd.ID, directory).Scan(&lmd); err != nil {
			log.Println(errorsx.Wrap(err, "unable to file uploaded media"))
			errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
			return
		}
	}

	if err = os.RemoveAll(t.mediastorage.Path(lmd.ID)); err != nil && !os.IsNotExist(err) {
		log.Println(errorsx.Wrap(err, "unable to remove existing media"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err = fsx.Rename(t.mediastorage, tmp, lmd.ID); err != nil {
		log.Println(errorsx.Wrap(err, "unable to record library metadata record"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err := httpx.WriteJSON(w, httpx.GetBuffer(r), &MediaUploadResponse{
		Media: new(
			langx.Clone(
				Media{},
				MediaOptionFromLibraryMetadata(lmd),
				MediaOptionImageAuto(r),
			),
		),
	}); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}

	t.identification.Broadcast()
}

func (t *HTTPLibrary) random(w http.ResponseWriter, r *http.Request) {
	var (
		err error
		req = MediaSearchRequest{
			Limit: 1,
		}
		result MediaFindResponse
	)

	if err = t.decoder.Decode(&req, r.Form); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}
	req.Limit = numericx.Min(req.Limit, 1)

	perform := func(id string) (library.Metadata, error) {
		q := library.MetadataSearchBuilder().Where(squirrel.And{
			library.MetadataQueryHidden(req.Hidden),
			library.MetadataQueryNotTombstoned(),
			library.MetadataQueryIsDirectory(false),
			library.MetadataQueryMimetypes(req.Mimetypes...),
		}).Limit(req.Limit)

		if tmp, err := sqlx.ScanOne(library.MetadataSearch(r.Context(), t.q, q.Where(library.MetadataQueryRandomAfter(id)))); err == nil {
			return tmp, nil
		}

		return sqlx.ScanOne(library.MetadataSearch(r.Context(), t.q, q.Where(library.MetadataQueryRandomBefore(id))))
	}

	tmp, err := perform(uuidx.NewV4().String())
	if errorsx.Is(err, sql.ErrNoRows) {
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusNotFound))
		return
	} else if err != nil {
		log.Println(errorsx.Wrap(err, "retrieval failure"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	result.Media = new(
		langx.Clone(
			Media{},
			MediaOptionFromLibraryMetadata(langx.Clone(tmp, timex.JSONSafeEncodeOption)),
			MediaOptionImageAuto(r),
		),
	)

	if err = httpx.WriteJSON(w, httpx.GetBuffer(r), &result); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}

func (t *HTTPLibrary) search(w http.ResponseWriter, r *http.Request) {
	var (
		err error
		msg = MediaSearchResponse{
			Next: &MediaSearchRequest{
				Limit:   100,
				Created: meta.NewDateRange(timex.NewRangeEverything()),
				Updated: meta.NewDateRange(timex.NewRangeEverything()),
			},
		}
	)

	if err = t.decoder.Decode(msg.Next, r.Form); err != nil {
		log.Println(errorsx.Wrap(err, "unable to decode request"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusBadRequest))
		return
	}
	msg.Next.Limit = numericx.Min(msg.Next.Limit, 100)

	ordering := "created_at DESC, description ASC"
	if stringsx.Present(msg.Next.Query) {
		ordering = "description ASC"
	}

	q := library.MetadataSearchBuilder().Where(squirrel.And{
		library.MetadataQueryNotTombstoned(),
		library.MetadataQueryHidden(msg.Next.Hidden),
		library.MetadataQueryMimetypes(msg.Next.Mimetypes...),
		library.MetadataQueryCreatedBetween(meta.TimexRange(msg.Next.Created, timex.NewRangeEverything())),
		library.MetadataQueryUpdatedBetween(meta.TimexRange(msg.Next.Updated, timex.NewRangeEverything())),
		lucenex.Query(t.fts, msg.Next.Query, lucenex.WithDefaultField("auto_description")),
	}).OrderBy(ordering).Offset(msg.Next.Offset * msg.Next.Limit).Limit(msg.Next.Limit)

	qi := sqlx.Scan(library.MetadataSearch(r.Context(), t.q, q))
	for v := range qi.Iter() {
		tmp := langx.Clone(Media{}, MediaOptionFromLibraryMetadata(langx.Clone(v, timex.JSONSafeEncodeOption)), MediaOptionImageAuto(r))
		msg.Items = append(msg.Items, &tmp)
	}

	if err = qi.Err(); err != nil {
		log.Println(errorsx.Wrap(err, "encoding failed"))
		errorsx.Log(httpx.WriteEmptyJSON(w, http.StatusInternalServerError))
		return
	}

	if err = httpx.WriteJSON(w, httpx.GetBuffer(r), &msg); err != nil {
		log.Println(errorsx.Wrap(err, "unable to write response"))
		return
	}
}
