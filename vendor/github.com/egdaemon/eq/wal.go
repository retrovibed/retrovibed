package eq

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"google.golang.org/protobuf/encoding/protowire"
)

// records are framed as [len u32][crc32c u32][meta_len u16][eqpb.RecordMeta][body]. len and the
// checksum cover everything after them. the body is stored raw so it is never copied to be written or read.
const recordHeader = 8

// metaHeader is the length prefix of the record's metadata.
const metaHeader = 2

// MaxRecord is the largest encoded record a log will accept.
const MaxRecord = 64 << 20

var crctable = crc32.MakeTable(crc32.Castagnoli)

// ErrCorrupt indicates a record failed validation.
var ErrCorrupt = errors.New("corrupt record")

type segkey struct {
	window int64
	bucket uint8
}

// path of the log for the bucket of the window: {dir}/w/{ShortID(window)}/{window}.{bucket}.log
func segpath(dir string, k segkey) string {
	return filepath.Join(dir, "w", ShortID(windowID(k.window)), fmt.Sprintf("%d.%d.log", k.window, k.bucket))
}

func parsesegname(name string) (k segkey, ok bool) {
	base, found := strings.CutSuffix(name, ".log")
	if !found {
		return k, false
	}

	w, b, found := strings.Cut(base, ".")
	if !found {
		return k, false
	}

	window, err := strconv.ParseInt(w, 10, 64)
	if err != nil {
		return k, false
	}

	bucket, err := strconv.ParseUint(b, 10, 8)
	if err != nil {
		return k, false
	}

	return segkey{window: window, bucket: uint8(bucket)}, true
}

// record is a message in a segment log.
type record struct {
	ts    int64
	delay int64
	body  []byte
}

// field numbers of eqpb.RecordMeta.
const (
	metaTs    protowire.Number = 1
	metaDelay protowire.Number = 2
)

// appendmeta encodes the record's eqpb.RecordMeta without allocating a message.
func appendmeta(b []byte, r record) []byte {
	if r.ts != 0 {
		b = protowire.AppendTag(b, metaTs, protowire.VarintType)
		b = protowire.AppendVarint(b, uint64(r.ts))
	}
	if r.delay != 0 {
		b = protowire.AppendTag(b, metaDelay, protowire.VarintType)
		b = protowire.AppendVarint(b, uint64(r.delay))
	}
	return b
}

// decodemeta decodes eqpb.RecordMeta into the record, unknown fields are skipped.
func decodemeta(b []byte, r *record) error {
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return protowire.ParseError(n)
		}
		b = b[n:]

		if typ == protowire.VarintType && (num == metaTs || num == metaDelay) {
			v, n := protowire.ConsumeVarint(b)
			if n < 0 {
				return protowire.ParseError(n)
			}
			b = b[n:]

			if num == metaTs {
				r.ts = int64(v)
			} else {
				r.delay = int64(v)
			}
			continue
		}

		n = protowire.ConsumeFieldValue(num, typ, b)
		if n < 0 {
			return protowire.ParseError(n)
		}
		b = b[n:]
	}

	return nil
}

// maxHead is the largest encoded head of a record.
const maxHead = recordHeader + metaHeader + 2*(1+binary.MaxVarintLen64)

// encodehead encodes everything of the record but its body, which is written immediately after it.
// the head is encoded into dst's storage when it is large enough.
func encodehead(dst []byte, r record) ([]byte, error) {
	if cap(dst) < maxHead {
		dst = make([]byte, 0, maxHead)
	}
	b := appendmeta(dst[:recordHeader+metaHeader], r)
	meta := len(b) - recordHeader - metaHeader

	n := metaHeader + meta + len(r.body)
	if n > MaxRecord {
		return nil, fmt.Errorf("record of %d bytes exceeds the maximum of %d", n, MaxRecord)
	}

	binary.BigEndian.PutUint32(b[0:4], uint32(n))
	binary.BigEndian.PutUint16(b[recordHeader:recordHeader+metaHeader], uint16(meta))
	crc := crc32.Update(0, crctable, b[recordHeader:])
	binary.BigEndian.PutUint32(b[4:8], crc32.Update(crc, crctable, r.body))
	return b, nil
}

// encoderecord into a single buffer.
func encoderecord(r record) ([]byte, error) {
	head, err := encodehead(nil, r)
	if err != nil {
		return nil, err
	}

	return append(head, r.body...), nil
}

// readrecord at the offset, returning the record and its total encoded size. the record's body
// is a slice of the buffer the record was read into.
func readrecord(r io.ReaderAt, offset int64) (rec record, size int64, err error) {
	var header [recordHeader]byte
	if _, err := r.ReadAt(header[:], offset); err != nil {
		return rec, 0, err
	}

	n := binary.BigEndian.Uint32(header[0:4])
	if n > MaxRecord || n < metaHeader {
		return rec, 0, fmt.Errorf("%w: length %d at offset %d", ErrCorrupt, n, offset)
	}

	encoded := make([]byte, n)
	if _, err := r.ReadAt(encoded, offset+recordHeader); err != nil {
		if errors.Is(err, io.EOF) {
			return rec, 0, io.ErrUnexpectedEOF
		}
		return rec, 0, err
	}

	if crc32.Checksum(encoded, crctable) != binary.BigEndian.Uint32(header[4:8]) {
		return rec, 0, fmt.Errorf("%w: checksum mismatch at offset %d", ErrCorrupt, offset)
	}

	meta := metaHeader + int(binary.BigEndian.Uint16(encoded[:metaHeader]))
	if meta > len(encoded) {
		return rec, 0, fmt.Errorf("%w: metadata length %d exceeds the record at offset %d", ErrCorrupt, meta, offset)
	}

	if err := decodemeta(encoded[metaHeader:meta], &rec); err != nil {
		return rec, 0, fmt.Errorf("%w: %w", ErrCorrupt, err)
	}

	rec.body = encoded[meta:]
	return rec, recordHeader + int64(n), nil
}

// writerecord at the offset of the log without copying its body, returning its encoded size. the
// record's head is encoded into scratch, which callers reuse between writes.
func writerecord(f *os.File, offset int64, r record, scratch *[]byte) (int64, error) {
	head, err := encodehead(*scratch, r)
	if err != nil {
		return 0, err
	}
	*scratch = head

	return int64(len(head) + len(r.body)), writevat(f, offset, head, r.body)
}

// recover the log at path, truncating any torn record at its tail. returns the size of the
// valid portion and the timestamp of the last record.
func recoverlog(path string) (size int64, last int64, err error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return 0, 0, err
	}

	for size < info.Size() {
		rec, n, err := readrecord(f, size)
		if err != nil {
			break
		}

		size += n
		last = max(last, rec.ts)
	}

	if size == info.Size() {
		return size, last, nil
	}

	if err := f.Truncate(size); err != nil {
		return 0, 0, err
	}

	return size, last, f.Sync()
}

// scansegments of the topic directory, returning the size of every log.
func scansegments(dir string) (map[segkey]int64, error) {
	sizes := make(map[segkey]int64)
	err := filepath.WalkDir(filepath.Join(dir, "w"), func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		k, ok := parsesegname(d.Name())
		if !ok {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		sizes[k] = info.Size()
		return nil
	})

	return sizes, err
}
