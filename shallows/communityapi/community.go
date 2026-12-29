package communityapi

import (
	"time"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
)

func NewCommunity(opts ...func(*deeppool.Community)) *deeppool.Community {
	var c deeppool.Community
	for _, opt := range opts {
		opt(&c)
	}

	return &c
}

// CommunityOptionFromDB converts a local DB community to proto options.
// Call site should apply timex.JSONSafeEncodeOption before passing the DB value.
func CommunityOptionFromDB(c community.Community) func(*deeppool.Community) {
	return func(p *deeppool.Community) {
		p.Id = c.ID
		p.AccountId = c.AccountID
		p.CreatedAt = grpcx.EncodeTime(c.CreatedAt)
		p.UpdatedAt = grpcx.EncodeTime(c.UpdatedAt)
		p.SubscribedAt = grpcx.EncodeTime(c.SubscribedAt)
		p.Mimetype = c.Mimetype
		p.Description = c.Description
		p.Entropy = c.Entropy
		p.Bytes = uint64(c.Bytes)
		p.DefaultPublishMode = deeppool.PublishMode(c.DefaultPublishMode)
		p.Hidden = c.Hidden
		p.Url = c.URL
		p.Adult = c.Adult
		p.DefaultTtl = uint64(c.DefaultTTL)
		p.DefaultLanguage = c.DefaultLanguage
		p.NextSyncAt = grpcx.EncodeTime(c.NextSyncAt)
		p.Genres = c.Genres
		p.AutodownloadWindow = uint64(c.AutodownloadWindow / time.Second)
		p.CacheTtl = uint64(c.CacheTTL / time.Second)
		p.PosterUrl = c.PosterURL
	}
}

// CommunityMetricOptionFromDB converts a database model to proto options.
func CommunityMetricOptionFromDB(cm community.CommunityMetric) func(*CommunityMetric) {
	return func(m *CommunityMetric) {
		m.Id = cm.ID
		m.CommunityId = cm.CommunityID
		m.PeriodStart = grpcx.EncodeTime(cm.PeriodStart)
		m.PeriodEnd = grpcx.EncodeTime(cm.PeriodEnd)
		m.Subscribers = cm.Subscribers
	}
}
