package library

import (
	"encoding/binary"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// KnownFromDeeppool converts a deeppool golden copy media metadata record into a known media record.
func KnownFromDeeppool(m *deeppool.MediaMetadata) (zero Known) {
	md5 := uuidx.FromStringOrNil(m.Md5)

	return langx.Clone(Known{
		UID:              m.Uid,
		SyncID:           m.SyncId,
		Md5:              md5.String(),
		Md5Lower:         binary.LittleEndian.Uint64(uuidx.LowN(md5, 64)),
		Source:           m.Source,
		ID:               m.Id,
		TombstonedAt:     timex.FirstNonZero(errorsx.Zero(time.Parse(time.RFC3339Nano, m.TombstonedAt)), timex.Inf()),
		Released:         timex.FirstNonZero(errorsx.Zero(time.Parse(time.RFC3339Nano, m.Released)), timex.Inf()),
		Title:            m.Title,
		Popularity:       m.Popularity,
		Adult:            m.Adult,
		BackdropPath:     m.BackdropPath,
		PosterPath:       m.PosterPath,
		OriginalLanguage: m.OriginalLanguage,
		OriginalTitle:    m.OriginalTitle,
		Overview:         m.Overview,
		Mimetype:         m.Mimetype,
		Collation:        m.Collation,
		Subtitle:         m.Subtitle,
		ParentUID:        m.ParentUid,
		Partition:        stringsx.First(m.Partition, uuidx.Nil().String()),
	}, KnownOptionAutoDescription)
}
