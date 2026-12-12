package ddisc

import (
	"encoding/binary"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/library"
)

// KnownMediaFromDiscovered maps a Discovered candidate (already carrying a
// resolved known-media id, e.g. after KnownMediaDetector has run) to a
// library.Known catalog entry keyed by kid - see KnownMediaDynamic, which is
// the only caller. Callers are responsible for only calling this with a
// resolved, non-sentinel kid. TombstonedAt is stamped knownMediaTOFUTTL out
// from now, since this only ever feeds KnownInsertWithDefaultsTOFU - a
// discovery placeholder self-expires unless rediscovered (see that
// function's ON CONFLICT, which refreshes tombstoned_at on every write).
func KnownMediaFromDiscovered(kid uuidx.UUID, d Discovered) library.Known {
	// kid is folded into the hash (not just Title/Description) so the md5
	// column's UNIQUE NOT NULL constraint can't collide across two
	// different known-media ids that happen to share a blank/identical
	// title+description - a collision would fail the insert outright,
	// since ON CONFLICT (uid) only covers a uid conflict, not a md5 one.
	contentmd5 := md5x.Digest(kid.String(), d.Title, d.Description)
	uidmd5 := uuidx.FromBytesOrNil(contentmd5.Sum(nil))

	return library.Known{
		UID:             kid.String(),
		Md5:             uidmd5.String(),
		Md5Lower:        binary.LittleEndian.Uint64(uuidx.LowN(uidmd5, 64)),
		Title:           d.Title,
		Overview:        d.Description,
		PosterPath:      d.PosterURI,
		Source:          d.Source,
		Mimetype:        Generalize(d.Mimetype),
		Released:        timex.Inf(), // no release date available from the wire format
		AutoDescription: d.Title,
		ParentUID:       uuidx.Nil().String(), // standalone entry - discovery never yields episodes/children directly
		SyncID:          uuidx.Nil().String(), // not sourced from the deeppool golden copy
		Partition:       uuidx.Nil().String(), // not sourced from the deeppool golden copy
		TombstonedAt:    time.Now().Add(knownMediaTOFUTTL),
	}
}
