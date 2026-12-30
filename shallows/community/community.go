package community

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/env"
	"github.com/retrovibed/retrovibed/shallows/internal/envx"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
	"github.com/retrovibed/retrovibed/shallows/internal/squirrelx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
)

// AutodownloadEverything is the autodownload window that never excludes content, the longest whole hour
// duration. it is the default of the community.autodownload_window column.
const AutodownloadEverything = 2562047 * time.Hour

// Hosted reports if the community url is hosted by deeppool, everything else is a custom community.
func Hosted(uri string) bool {
	u, err := url.Parse(strings.TrimSpace(uri))
	return err == nil && strings.HasSuffix(u.Host, "."+envx.String("community.retrovibe.space", env.CommunityHost))
}

// CommunityURLFromDomain builds the standard hosted community url for the given
// domain label, e.g. "myslug" -> "https://myslug.community.retrovibe.space".
func CommunityURLFromDomain(domain string) string {
	return fmt.Sprintf("https://%s.%s", domain, envx.String("community.retrovibe.space", env.CommunityHost))
}

// CommunityDomainFromURL extracts the community subdomain label from a hosted
// community url, e.g. "https://myslug.community.retrovibe.space" -> "myslug".
// Urls that aren't hosted community urls are returned unchanged.
func CommunityDomainFromURL(uri string) string {
	host := envx.String("community.retrovibe.space", env.CommunityHost)

	u, err := url.Parse(strings.TrimSpace(uri))
	if err != nil || u.Host == "" {
		return uri
	}

	if !strings.HasSuffix(u.Host, host) {
		return u.Host
	}

	return langx.FirstNonZero(strings.Split(u.Host, ".")...)
}

// CommunityFromDeeppool converts a deeppool Community proto to the local DB model.
// Sync-only fields (AutoDownload, Genres, NextSyncAt, SyncFeedAt, SyncCursorPublishedContent)
// are left as zero values — they come from local state, not deeppool.
func CommunityFromDeeppool(c *deeppool.Community) Community {
	return Community{
		ID:                         c.Id,
		AccountID:                  stringsx.First(c.AccountId, uuidx.Nil().String()),
		CreatedAt:                  errorsx.Zero(grpcx.DecodeTime(c.CreatedAt)),
		UpdatedAt:                  errorsx.Zero(grpcx.DecodeTime(c.UpdatedAt)),
		Mimetype:                   c.Mimetype,
		Description:                c.Description,
		Entropy:                    c.Entropy,
		Bytes:                      int64(c.Bytes),
		DefaultPublishMode:         int32(c.DefaultPublishMode),
		Hidden:                     c.Hidden,
		URL:                        c.Url,
		Adult:                      c.Adult,
		DefaultTTL:                 int64(c.DefaultTtl),
		DefaultLanguage:            c.DefaultLanguage,
		Genres:                     stringsx.First(c.Genres, uuidx.Nil().String()),
		PosterURL:                  c.PosterUrl,
		SyncMimetype:               mimex.RetrovibedCommunity,
		SyncCursorPublishedContent: uuidx.Nil().String(),
		AutodownloadWindow:         AutodownloadEverything,
	}
}

func CommunitySearch(ctx context.Context, q sqlx.Queryer, b squirrel.SelectBuilder) CommunityScanner {
	return NewCommunityScannerStatic(b.RunWith(q).QueryContext(ctx))
}

func CommunitySearchBuilder() squirrel.SelectBuilder {
	return squirrelx.PSQL.Select(sqlx.Columns(CommunityScannerStaticColumns)...).From("community")
}

// CommunityQueryNeedsSync matches the communities due to be synced from deeppool.
func CommunityQueryNeedsSync() squirrel.Sqlizer {
	return squirrel.Expr("community.next_sync_at < NOW() AND community.sync_mimetype != ?", mimex.RSS)
}

// CommunityQueryNeedsContent matches the subscribed communities whose content is due to be checked.
func CommunityQueryNeedsContent() squirrel.Sqlizer {
	return squirrel.Expr("community.subscribed_at < NOW() AND community.next_content_at < NOW()")
}

// CommunityQueryAccountID matches communities owned by accountID; uuid.Nil
// (i.e. unset) matches every community, applying no filter.
func CommunityQueryAccountID(accountID string) squirrel.Sqlizer {
	if stringsx.Blank(accountID) || accountID == uuidx.Nil().String() {
		return squirrelx.Noop{}
	}

	return squirrel.Eq{"community.account_id": accountID}
}

// CommunityQueryGenres matches communities with any of the genres, no genres matches every community.
func CommunityQueryGenres(genres ...ddiscapi.Genre) squirrel.Sqlizer {
	if len(genres) == 0 {
		return squirrelx.Noop{}
	}

	matches := make(squirrel.Or, 0, len(genres))
	for _, g := range genres {
		bits := strings.ReplaceAll(ddiscapi.NewGenreSet(g).String(), "-", "")
		matches = append(matches, squirrel.Expr("(from_hex(replace(community.genres::VARCHAR, '-', ''))::BIT & from_hex(?)::BIT) = from_hex(?)::BIT", bits, bits))
	}

	return matches
}

func CommunityQueryID(id ...string) squirrel.Sqlizer {
	return squirrelx.In("community.id", id...)
}
