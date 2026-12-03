package eq

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egdaemon/eq/eqpb"
)

// DefaultFlush is how often channels write their position to disk.
const DefaultFlush = 100 * time.Millisecond

// Broker holds the topics stored under a directory and serves publishers and consumers.
//
// directory structure:
//   - {root}/{EncodedID(topic)}/topic.pb                                     topic options.
//   - {root}/{EncodedID(topic)}/c/{EncodedID(channel)}.db                     channel position, pending and in flight messages.
//   - {root}/{EncodedID(topic)}/w/{ShortID(window)}/{window}.{bucket}.log     messages in publish order, see ID.
type Broker struct {
	root  string
	flush time.Duration

	mu     sync.RWMutex
	topics map[[16]byte]*topic
	closed bool

	// sessions served in process, see NewMemory.
	ctx      context.Context
	shutdown context.CancelFunc
	sessions sync.WaitGroup
}

// BrokerOption configures a broker.
type BrokerOption func(*Broker)

// BrokerOptionFlush how often channels write their position to disk. after a crash messages
// acknowledged within the interval may be delivered again.
func BrokerOptionFlush(d time.Duration) BrokerOption {
	return func(b *Broker) {
		if d > 0 {
			b.flush = d
		}
	}
}

// New broker for the topics stored in the root directory, it is created if necessary.
func New(root string, options ...BrokerOption) (_ *Broker, err error) {
	b := &Broker{root: root, flush: DefaultFlush, topics: make(map[[16]byte]*topic)}
	for _, opt := range options {
		opt(b)
	}
	b.ctx, b.shutdown = context.WithCancel(context.Background())

	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}

	dirents, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			b.Close()
		}
	}()

	for _, d := range dirents {
		if !d.IsDir() {
			continue
		}

		name, err := DecodeID(d.Name())
		if err != nil {
			continue
		}

		t, err := opentopic(filepath.Join(root, d.Name()), name, b.flush)
		if errors.Is(err, fs.ErrNotExist) {
			// a directory without topic options was never fully created.
			continue
		}
		if err != nil {
			return nil, err
		}

		b.topics[t.id] = t
	}

	return b, nil
}

func (b *Broker) topicdir(name string) string {
	return filepath.Join(b.root, EncodedID(name))
}

func (b *Broker) lookup(id [16]byte) (*topic, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.closed {
		return nil, ErrTopicClosed
	}

	t, ok := b.topics[id]
	if !ok {
		return nil, fmt.Errorf("%w: topic", ErrNotFound)
	}

	return t, nil
}

// Create the topic, it is not an error if the topic already exists; its options are left unchanged.
func (b *Broker) Create(ctx context.Context, name string, options ...TopicOption) error {
	o := topicoptions(options...)
	if err := validatetopic(name, o); err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return ErrTopicClosed
	}

	if _, ok := b.topics[TopicID(name)]; ok {
		return nil
	}

	dir := b.topicdir(name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	if err := writetopicoptions(dir, o); err != nil {
		return err
	}

	t, err := opentopic(dir, name, b.flush)
	if err != nil {
		return err
	}

	b.topics[t.id] = t
	return nil
}

// Delete the topic along with all its messages and channels. subscriptions to it end with ErrTopicClosed.
func (b *Broker) Delete(ctx context.Context, name string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return ErrTopicClosed
	}

	t, ok := b.topics[TopicID(name)]
	if !ok {
		return fmt.Errorf("%w: topic %q", ErrNotFound, name)
	}

	delete(b.topics, t.id)
	return errors.Join(t.close(), os.RemoveAll(t.dir))
}

// Replace renames the old topic and/or replaces its options, messages and channels are kept.
// options that aren't given are reset to their defaults. subscriptions to the old topic end with ErrTopicClosed.
func (b *Broker) Replace(ctx context.Context, old, name string, options ...TopicOption) error {
	o := topicoptions(options...)
	if err := validatetopic(name, o); err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return ErrTopicClosed
	}

	t, ok := b.topics[TopicID(old)]
	if !ok {
		return fmt.Errorf("%w: topic %q", ErrNotFound, old)
	}

	if _, exists := b.topics[TopicID(name)]; exists && old != name {
		return fmt.Errorf("%w: topic %q", ErrExists, name)
	}

	if err := t.close(); err != nil {
		return err
	}
	delete(b.topics, t.id)

	replaced, err := b.replace(t, name, o)
	if err != nil {
		// put the old topic back the way it was.
		if restored, rerr := opentopic(t.dir, old, b.flush); rerr == nil {
			b.topics[restored.id] = restored
		} else {
			err = errors.Join(err, rerr)
		}

		return err
	}

	b.topics[replaced.id] = replaced
	return nil
}

func (b *Broker) replace(t *topic, name string, o *eqpb.TopicOptions) (*topic, error) {
	dir := b.topicdir(name)
	if dir != t.dir {
		if err := os.Rename(t.dir, dir); err != nil {
			return nil, err
		}
	}

	if err := writetopicoptions(dir, o); err != nil {
		if dir != t.dir {
			err = errors.Join(err, os.Rename(dir, t.dir))
		}
		return nil, err
	}

	return opentopic(dir, name, b.flush)
}

// PublishFrom publishes the message read from body to the topic, up to MaxBody bytes. the body
// is read into a pooled buffer, see Publish.
func (b *Broker) PublishFrom(ctx context.Context, topic string, body io.Reader, options ...Option) error {
	buf, err := readbody(body)
	if err != nil {
		return err
	}
	defer release(buf)

	return b.Publish(ctx, topic, *buf, options...)
}

// Publish the message to the topic without copying its body, body may be reused once it returns.
// see TopicOptionSyncEvery for when it is durable.
func (b *Broker) Publish(ctx context.Context, topic string, body []byte, options ...Option) error {
	_, err := b.publish(TopicID(topic), newpending(body, options...))
	return err
}

func (b *Broker) publish(id [16]byte, p pending) (ID, error) {
	t, err := b.lookup(id)
	if err != nil {
		return ID{}, err
	}

	return t.append(time.Now(), p.delay, p.Body)
}

func (b *Broker) channel(id [16]byte, name string) (*channel, error) {
	t, err := b.lookup(id)
	if err != nil {
		return nil, err
	}

	return t.channel(name)
}

// Connect the handler to the channel of the topic and deliver messages to it in the background
// until the context is done or the broker is closed, see Consumer.
func (b *Broker) Connect(ctx context.Context, topic, channel string, handler Handler, options ...ConsumerOption) error {
	c, err := b.channel(TopicID(topic), channel)
	if err != nil {
		return err
	}

	o := newconsumeroptions(options...)

	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return ErrTopicClosed
	}

	// the subscription ends with the broker as well as the caller's context.
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(b.ctx, cancel)
	b.sessions.Go(func() {
		defer cancel()
		defer stop()
		// failures after setup have no caller to report to, the subscription simply ends.
		_ = consume(ctx, c, handler, o.maxInFlight)
	})

	return nil
}

// consume messages from the channel with the handler until the context is done.
func consume(ctx context.Context, c *channel, handler Handler, max uint32) error {
	var wg sync.WaitGroup
	defer wg.Wait()

	timer := time.NewTimer(time.Hour)
	defer timer.Stop()

	slots := make(chan struct{}, max)
	for {
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			return nil
		}

		m, err := c.next(ctx, timer)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return err
		}

		wg.Go(func() {
			defer func() { <-slots }()
			if err := handler.HandleMessage(ctx, &m); err != nil {
				return
			}

			// the message may have been delivered again if the handler exceeded the timeout.
			_ = c.ack(m.ID)
		})
	}
}

// Close the broker, channel positions are written to disk.
func (b *Broker) Close() error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	topics := b.topics
	b.topics = nil
	b.mu.Unlock()

	b.shutdown()
	b.sessions.Wait()

	var errs []error
	for _, t := range topics {
		errs = append(errs, t.close())
	}

	return errors.Join(errs...)
}
