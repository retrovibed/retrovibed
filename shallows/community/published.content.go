package community

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/ducktype"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/squirrelx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

type PublishedContentOption func(*PublishedContent)

func NewPublishedContent(prototype PublishedContent, options ...PublishedContentOption) PublishedContent {
	for _, o := range options {
		o(&prototype)
	}
	prototype.KnownMediaID = langx.FirstNonZero(prototype.KnownMediaID, uuidx.Nil().String())
	prototype.OAuthGoogleID = langx.FirstNonZero(prototype.OAuthGoogleID, uuidx.Nil().String())
	prototype.LineageID = langx.FirstNonZero(prototype.LineageID, uuidx.Nil().String())
	prototype.PublishedAt = langx.FirstNonZero(prototype.PublishedAt, timex.Inf())
	prototype.Contentmime = langx.FirstNonZero(prototype.Contentmime, mimex.Bittorrent)
	return prototype
}

// PublishedContentOptionTestDefaults normalizes the identifier/temporal fields
// to valid, deterministic values for tests. Combine with testx.Fake so free-form
// fields (Title, Description, URI, ...) are populated with non-empty fakes
// rather than Go zero values, which would otherwise trip the title CHECK constraint.
func PublishedContentOptionTestDefaults(t *PublishedContent) {
	t.ID = uuidx.Nil().String()
	t.CommunityID = uuidx.Nil().String()
	t.KnownMediaID = uuidx.Nil().String()
	t.LibraryID = uuidx.Nil().String()
	t.LineageID = uuidx.Nil().String()
	t.OAuthGoogleID = uuidx.Nil().String()
	t.PublishMode = 0
	t.PublishedAt = timex.Inf()
	t.TombstonedAt = timex.Inf()
	t.FailedAt = timex.Inf()
}

// PublishedContentOptionFromDB converts a database model to proto options.
func PublishedContentOptionFromDB(pc PublishedContent) func(*deeppool.PublishedContent) {
	return func(p *deeppool.PublishedContent) {
		p.Id = pc.ID
		p.Title = pc.Title
		p.Description = pc.Description
		p.CommunityId = pc.CommunityID
		p.KnownMediaId = pc.KnownMediaID
		p.Mimetype = pc.Mimetype
		p.Uri = pc.URI
		p.Contentmime = pc.Contentmime
		p.LibraryId = pc.LibraryID
		p.LineageId = pc.LineageID
		p.OauthGoogleId = pc.OAuthGoogleID
		p.PublishedAt = grpcx.EncodeTime(pc.PublishedAt)
		p.CreatedAt = grpcx.EncodeTime(pc.CreatedAt)
		p.UpdatedAt = grpcx.EncodeTime(pc.UpdatedAt)
		p.Bytes = pc.Bytes
	}
}

// PublishedContentOptionFromProto converts proto fields to a database model option.
func PublishedContentOptionFromProto(pc *deeppool.PublishedContent) func(*PublishedContent) {
	return func(p *PublishedContent) {
		p.ID = pc.Id
		p.Mimetype = pc.Mimetype
		p.Title = pc.Title
		p.Description = pc.Description
		p.CommunityID = pc.CommunityId
		p.URI = pc.Uri
		p.Contentmime = pc.Contentmime
		p.LineageID = pc.LineageId
		p.OAuthGoogleID = pc.OauthGoogleId
		p.Bytes = pc.Bytes
		p.PublishedAt = langx.FirstNonZero(errorsx.Zero(grpcx.DecodeTime(pc.PublishedAt)), timex.Inf())
	}
}

func PublishedContentSearch(ctx context.Context, q sqlx.Queryer, b squirrel.SelectBuilder) PublishedContentScanner {
	return NewPublishedContentScannerStatic(b.RunWith(q).QueryContext(ctx))
}

func PublishedContentSearchBuilder() squirrel.SelectBuilder {
	return squirrelx.PSQL.Select(sqlx.Columns(PublishedContentScannerStaticColumns)...).From("published_content")
}

func PublishedContentQueryCommunityID(cid string) squirrel.Sqlizer {
	return squirrel.Expr("published_content.community_id = ?", cid)
}

// PublishedContentQuerySync restricts the results to content created after the sync uid.
// ids are uuidv7 so they sort by creation time, any uuidv7 acts as a cursor.
func PublishedContentQuerySync(sync string) squirrel.Sqlizer {
	if sync == "" {
		return squirrelx.Noop{}
	}

	return squirrel.Gt{"published_content.id": sync}
}

// PublishedContentQueryCreated restricts the results to content created within the range.
func PublishedContentQueryCreated(r timex.Range) squirrel.Sqlizer {
	return squirrelx.Between("published_content.created_at", ducktype.NewNullTime(r.Start), ducktype.NewNullTime(r.End))
}

// PublishedContentQueryPublished restricts the results to content uploaded to deeppool within the range.
// content that is not yet uploaded is at infinity, so a range of only infinity selects just that content.
func PublishedContentQueryPublished(r timex.Range) squirrel.Sqlizer {
	return squirrelx.Between("published_content.published_at", ducktype.NewNullTime(r.Start), ducktype.NewNullTime(r.End))
}

func PublishedContentQueryFailed(r timex.Range) squirrel.Sqlizer {
	return squirrelx.Between("published_content.failed_at", ducktype.NewNullTime(r.Start), ducktype.NewNullTime(r.End))
}

// PublishedContentQueryLineage restricts the results to the versions of one lineage within a community.
func PublishedContentQueryLineage(communityID, lineageID string) squirrel.Sqlizer {
	return squirrel.And{
		squirrel.Expr("published_content.community_id = ?", communityID),
		squirrel.Expr("published_content.lineage_id = ?", lineageID),
	}
}

// PublishedContentQueryIDBefore restricts the results to content older than the id, ids are uuidv7
// so they sort by creation time.
func PublishedContentQueryIDBefore(id string) squirrel.Sqlizer {
	return squirrel.Lt{"published_content.id": id}
}

func PublishedContentQueryNotTombstoned() squirrel.Sqlizer {
	return squirrel.Expr("published_content.tombstoned_at = 'infinity'")
}
