package eq

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/egdaemon/eq/eqpb"
	"github.com/zeebo/xxh3"
	"google.golang.org/protobuf/proto"
)

const (
	// DefaultBuckets a window is spread across.
	DefaultBuckets = 4
	// DefaultInflightTimeout before an unacknowledged message is delivered again.
	DefaultInflightTimeout = 30 * time.Second
	// DefaultSyncEvery fsyncs every message, a message is durable once publishing it returns.
	DefaultSyncEvery = 1
	// SyncNever never fsyncs the logs, writeback is left to the operating system.
	SyncNever = math.MaxUint32
)

// TopicOption configures a topic.
type TopicOption func(*eqpb.TopicOptions)

// TopicOptionBuckets the number of logs each window of the topic is spread across, between 1 and MaxBuckets.
func TopicOptionBuckets(n uint32) TopicOption {
	return func(o *eqpb.TopicOptions) {
		o.Buckets = n
	}
}

// TopicOptionInflightTimeout how long a delivered message may go unacknowledged before it is delivered again.
func TopicOptionInflightTimeout(d time.Duration) TopicOption {
	return func(o *eqpb.TopicOptions) {
		o.InflightTimeoutNs = int64(d)
	}
}

// TopicOptionSyncEvery fsyncs each of the topic's logs (one per bucket of a window) once n messages
// have been written to it. until then the messages survive the process crashing but may be lost if the
// operating system does. SyncNever leaves writeback to the operating system entirely.
func TopicOptionSyncEvery(n uint32) TopicOption {
	return func(o *eqpb.TopicOptions) {
		o.SyncEvery = n
	}
}

func topicoptions(options ...TopicOption) *eqpb.TopicOptions {
	o := &eqpb.TopicOptions{}
	for _, opt := range options {
		opt(o)
	}

	return normalizetopic(o)
}

func normalizetopic(o *eqpb.TopicOptions) *eqpb.TopicOptions {
	if o.Buckets == 0 {
		o.Buckets = DefaultBuckets
	}

	if o.InflightTimeoutNs <= 0 {
		o.InflightTimeoutNs = int64(DefaultInflightTimeout)
	}

	if o.SyncEvery == 0 {
		o.SyncEvery = DefaultSyncEvery
	}

	return o
}

func validatetopic(name string, o *eqpb.TopicOptions) error {
	if name == "" {
		return fmt.Errorf("%w: topic name is required", ErrInvalid)
	}

	if o.Buckets > MaxBuckets {
		return fmt.Errorf("%w: %d buckets exceeds the maximum of %d", ErrInvalid, o.Buckets, MaxBuckets)
	}

	return nil
}

const topicoptionsfile = "topic.pb"

func writetopicoptions(dir string, o *eqpb.TopicOptions) error {
	encoded, err := proto.Marshal(o)
	if err != nil {
		return err
	}

	return writeatomic(filepath.Join(dir, topicoptionsfile), encoded)
}

func readtopicoptions(dir string) (*eqpb.TopicOptions, error) {
	encoded, err := os.ReadFile(filepath.Join(dir, topicoptionsfile))
	if err != nil {
		return nil, err
	}

	o := &eqpb.TopicOptions{}
	if err := proto.Unmarshal(encoded, o); err != nil {
		return nil, err
	}

	return normalizetopic(o), nil
}

// writeatomic replaces the file at path with data, readers see either the old or the new contents.
func writeatomic(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		return err
	}

	if err = tmp.Sync(); err != nil {
		return err
	}

	if err = tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), path)
}

// topic is an open topic: its logs and channels.
type topic struct {
	name string
	id   [16]byte
	dir  string
	// how often channels write their state to disk.
	flush time.Duration

	// mu guards everything below; appends are serialized by it.
	mu      sync.Mutex
	options *eqpb.TopicOptions
	// committed size of every log by window then bucket, readers never read past it.
	segments map[int64][]int64
	// sizes of the logs when the topic was opened, after recovering them. channel state saved
	// before the topic opened can only refer to data within them.
	recovered map[int64][]int64
	// windows with at least one log, ascending. the last is the head, the only window written to.
	windows []int64
	// timestamp of the last record written, timestamps strictly increase.
	last int64
	// number of times a log was fsynced, for tests.
	syncs uint64
	// window the writers belong to, only the head window is ever written to.
	writing int64
	// open logs of the window being written, indexed by bucket.
	writers []*logwriter
	readers map[segkey]*os.File
	// scratch space for encoding the head of each record appended.
	scratch []byte
	// changed notifies channels waiting for messages to be appended.
	changed  signal
	channels map[string]*channel
	closed   bool
	done     chan struct{}
}

func opentopic(dir, name string, flush time.Duration) (_ *topic, err error) {
	options, err := readtopicoptions(dir)
	if err != nil {
		return nil, fmt.Errorf("topic %q: %w", name, err)
	}

	sizes, err := scansegments(dir)
	if err != nil {
		return nil, fmt.Errorf("topic %q: %w", name, err)
	}

	t := &topic{
		name:     name,
		id:       TopicID(name),
		dir:      dir,
		flush:    flush,
		options:  options,
		segments: make(map[int64][]int64),
		readers:  make(map[segkey]*os.File),
		channels: make(map[string]*channel),
		done:     make(chan struct{}),
	}

	for k, size := range sizes {
		t.setsize(k, size)
	}

	for window := range t.segments {
		t.windows = append(t.windows, window)
	}
	slices.Sort(t.windows)

	// only the head window is ever written to, so only its logs can hold a torn record.
	if head, ok := t.head(); ok {
		for k := range sizes {
			if k.window != head {
				continue
			}

			size, last, err := recoverlog(segpath(dir, k))
			if err != nil {
				return nil, fmt.Errorf("topic %q: recover %d.%d: %w", name, k.window, k.bucket, err)
			}

			t.setsize(k, size)
			t.last = max(t.last, last)
		}
	}

	t.recovered = make(map[int64][]int64, len(t.segments))
	for window, sizes := range t.segments {
		t.recovered[window] = slices.Clone(sizes)
	}

	return t, nil
}

func (t *topic) head() (int64, bool) {
	if len(t.windows) == 0 {
		return 0, false
	}

	return t.windows[len(t.windows)-1], true
}

func (t *topic) inflightTimeout() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	return time.Duration(t.options.InflightTimeoutNs)
}

// observe the topic before checking for messages: the sequence to wait on if there are none and
// the inflight timeout of messages that are.
func (t *topic) observe() (seen uint64, timeout time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.changed.seq, time.Duration(t.options.InflightTimeoutNs)
}

// appended returns a channel closed the next time a message is appended, ok is false when one was
// appended since seen was observed.
func (t *topic) appended(seen uint64) (<-chan struct{}, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.changed.wait(seen)
}

func bucketof(ts int64, buckets uint32) uint8 {
	return uint8(xxh3.Hash(binary.BigEndian.AppendUint64(nil, uint64(ts))) % uint64(buckets))
}

// append the message to the log, see TopicOptionSyncEvery for when it is durable.
func (t *topic) append(now time.Time, delay time.Duration, body []byte) (ID, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return ID{}, ErrTopicClosed
	}

	ts := max(now.UnixNano(), t.last+1)
	k := segkey{window: time.Unix(0, ts).Truncate(Window).UnixMilli(), bucket: bucketof(ts, t.options.Buckets)}

	rec := record{ts: ts, delay: int64(delay), body: body}
	w, err := t.writer(k)
	if err != nil {
		return ID{}, err
	}

	offset := t.size(k)
	n, err := writerecord(w.f, offset, rec, &t.scratch)
	if err != nil {
		return ID{}, err
	}

	t.last = ts
	t.setsize(k, offset+n)
	if t.options.SyncEvery != SyncNever {
		if w.unsynced++; w.unsynced >= t.options.SyncEvery {
			if err := t.sync(w); err != nil {
				return ID{}, err
			}
		}
	}
	if head, ok := t.head(); !ok || head < k.window {
		t.windows = append(t.windows, k.window)
	}

	t.changed.notify()

	return NewID(windowID(k.window), k.bucket, offset), nil
}

// logwriter is an open log of the window being written.
type logwriter struct {
	f *os.File
	// messages written since the log was last fsynced.
	unsynced uint32
}

// writer for the log. when writing moves to a new window the logs of the previous one are synced
// and closed, they'll never be written again.
func (t *topic) writer(k segkey) (*logwriter, error) {
	if k.window != t.writing {
		if err := t.closewriters(); err != nil {
			return nil, err
		}
		t.writing = k.window
	}

	if int(k.bucket) < len(t.writers) && t.writers[k.bucket] != nil {
		return t.writers[k.bucket], nil
	}

	path := segpath(t.dir, k)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}

	if int(k.bucket) >= len(t.writers) {
		t.writers = append(t.writers, make([]*logwriter, int(k.bucket)+1-len(t.writers))...)
	}
	w := &logwriter{f: f}
	t.writers[k.bucket] = w
	return w, nil
}

// closewriters syncs the logs with unsynced messages and closes them, the caller must hold mu.
func (t *topic) closewriters() error {
	var errs []error
	for _, w := range t.writers {
		if w == nil {
			continue
		}

		if w.unsynced > 0 {
			errs = append(errs, t.sync(w))
		}
		errs = append(errs, w.f.Close())
	}
	t.writers = t.writers[:0]

	return errors.Join(errs...)
}

// sync the log, the caller must hold mu.
func (t *topic) sync(w *logwriter) error {
	w.unsynced = 0
	t.syncs++
	return w.f.Sync()
}

// segment copies the committed sizes of the logs of the window into dst, indexed by bucket.
func (t *topic) segment(window int64, dst []int64) []int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append(dst[:0], t.segments[window]...)
}

// size of the log, the caller must hold mu.
func (t *topic) size(k segkey) int64 {
	if sizes := t.segments[k.window]; int(k.bucket) < len(sizes) {
		return sizes[k.bucket]
	}
	return 0
}

// recoveredsize of the log when the topic opened, the caller must hold mu.
func (t *topic) recoveredsize(k segkey) int64 {
	if sizes := t.recovered[k.window]; int(k.bucket) < len(sizes) {
		return sizes[k.bucket]
	}
	return 0
}

// setsize of the log, the caller must hold mu.
func (t *topic) setsize(k segkey, n int64) {
	sizes := t.segments[k.window]
	if int(k.bucket) >= len(sizes) {
		sizes = append(sizes, make([]int64, int(k.bucket)+1-len(sizes))...)
	}
	sizes[k.bucket] = n
	t.segments[k.window] = sizes
}

// after the first window after the given one. a window is only written to while it is the head,
// so once a window has a successor it is complete.
func (t *topic) after(window int64) (int64, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	i, found := slices.BinarySearch(t.windows, window)
	if found {
		i++
	}

	if i >= len(t.windows) {
		return 0, false
	}

	return t.windows[i], true
}

// read the record at the offset of the log.
func (t *topic) read(k segkey, offset int64) (record, int64, error) {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return record{}, 0, ErrTopicClosed
	}

	if offset >= t.size(k) {
		t.mu.Unlock()
		return record{}, 0, fmt.Errorf("%w: offset %d beyond the log %d.%d", ErrNotFound, offset, k.window, k.bucket)
	}

	r, ok := t.readers[k]
	if !ok {
		var err error
		if r, err = os.Open(segpath(t.dir, k)); err != nil {
			t.mu.Unlock()
			return record{}, 0, err
		}
		t.readers[k] = r
	}
	t.mu.Unlock()

	return readrecord(r, offset)
}

// readid the record of the message.
func (t *topic) readid(id ID) (record, error) {
	rec, _, err := t.read(segkey{window: id.windowms(), bucket: id.Bucket()}, id.Offset())
	return rec, err
}

// channel opens the channel of the topic, creating it if necessary.
func (t *topic) channel(name string) (*channel, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return nil, ErrTopicClosed
	}

	if c, ok := t.channels[name]; ok {
		return c, nil
	}

	c, err := openchannel(t, name)
	if err != nil {
		return nil, err
	}

	t.channels[name] = c
	return c, nil
}

// close the topic, its channels are flushed and every waiter released.
func (t *topic) close() error {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return nil
	}

	t.closed = true
	close(t.done)
	t.changed.notify()
	channels := t.channels
	t.channels = nil
	t.mu.Unlock()

	var errs []error
	for _, c := range channels {
		errs = append(errs, c.close())
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	errs = append(errs, t.closewriters())
	for _, f := range t.readers {
		errs = append(errs, f.Close())
	}
	t.writers, t.readers = nil, nil

	return errors.Join(errs...)
}
