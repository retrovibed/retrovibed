package eq

import (
	"bytes"
	"encoding/base32"
	"encoding/binary"
	"time"
	"uuid"

	"github.com/zeebo/xxh3"
)

// Window is the amount of time covered by a single segment of a topic's log.
const Window = 15 * time.Second

const (
	// bucketBits of the 62 rand_b bits hold the bucket of the segment.
	bucketBits = 8
	// offsetBits of the 62 rand_b bits hold the byte offset within the bucket's log.
	offsetBits = 62 - bucketBits
	offsetMask = uint64(1)<<offsetBits - 1
	bucketMask = uint64(1)<<bucketBits - 1
	// randbMask covers the 62 rand_b bits, everything in the second half besides the variant.
	randbMask = uint64(1)<<62 - 1

	// MaxBuckets a topic may spread a window across.
	MaxBuckets = 1 << bucketBits
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// ID of a message, it is also its position within the topic's log. it is a UUIDv7 whose
// timestamp is the start of the message's segment window and whose rand_b bits (62) hold the bucket
// (8 bits) and the byte offset (54 bits) of the message within that bucket's log. ids are ordered by
// bytes.Compare. the zero value is the beginning of the log.
type ID [16]byte

// NewID for the message at offset within the bucket of the window, see WindowID.
func NewID(window ID, bucket uint8, offset int64) ID {
	id := window.Window()
	b := binary.BigEndian.Uint64(id[8:])
	binary.BigEndian.PutUint64(id[8:], b|uint64(bucket)<<offsetBits|uint64(offset)&offsetMask)
	return id
}

// WindowID is the id at the start of the window containing t. the timestamp is the start of the window
// and every other bit is zero (besides version and variant), the smallest id for the window.
func WindowID(t time.Time) ID {
	return windowID(t.Truncate(Window).UnixMilli())
}

func windowID(ms int64) (id ID) {
	binary.BigEndian.PutUint64(id[:8], uint64(ms)<<16)
	id[6] = id[6]&0x0f | 0x70 // version 7
	id[8] = id[8]&0x3f | 0x80 // RFC 9562 variant
	return id
}

// IDFromBytes decodes an id from its wire form, the zero id if it is not one.
func IDFromBytes(b []byte) (id ID) {
	if len(b) == len(id) {
		copy(id[:], b)
	}

	return id
}

// Window of the id with the bucket and offset cleared.
func (t ID) Window() ID {
	binary.BigEndian.PutUint64(t[8:], binary.BigEndian.Uint64(t[8:])&^randbMask)
	return t
}

// Bucket of the window the message was written to.
func (t ID) Bucket() uint8 {
	return uint8(binary.BigEndian.Uint64(t[8:]) >> offsetBits & bucketMask)
}

// Offset in bytes of the message within the bucket's log.
func (t ID) Offset() int64 {
	return int64(binary.BigEndian.Uint64(t[8:]) & offsetMask)
}

// Timestamp of the start of the window the message belongs to.
func (t ID) Timestamp() time.Time {
	return time.UnixMilli(t.windowms()).UTC()
}

func (t ID) windowms() int64 {
	return int64(binary.BigEndian.Uint64(t[:8]) >> 16)
}

// Compare the ids, see bytes.Compare.
func (t ID) Compare(o ID) int {
	return bytes.Compare(t[:], o[:])
}

// UUID representation of the id.
func (t ID) UUID() uuid.UUID {
	return uuid.UUID(t)
}

func (t ID) String() string {
	return uuid.UUID(t).String()
}

// Bytes the wire form of the id, nil for the zero id.
func (t ID) Bytes() []byte {
	if t == (ID{}) {
		return nil
	}

	return t[:]
}

func timestamp(id ID) (b [8]byte) {
	copy(b[:], id[:8])
	return b
}

// EncodedID is a filesystem safe encoding of raw.
func EncodedID(raw string) string {
	return encoding.EncodeToString([]byte(raw))
}

// DecodeID reverses EncodedID.
func DecodeID(encoded string) (string, error) {
	raw, err := encoding.DecodeString(encoded)
	return string(raw), err
}

// ShortID hashes the timestamp portion of the id, it spreads the windows of a topic across
// the keyspace to prevent hotspots.
func ShortID(id ID) string {
	ts := timestamp(id)
	return encoding.EncodeToString(binary.BigEndian.AppendUint64(nil, xxh3.Hash(ts[:])))
}

// TopicID of the topic's name, used to address the topic on the wire.
func TopicID(name string) [16]byte {
	return xxh3.HashString128(name).Bytes()
}
