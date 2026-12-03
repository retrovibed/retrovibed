package eq

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"
)

// Message delivered to a consumer.
type Message struct {
	ID    ID
	Topic string
	// Ts the message was published.
	Ts   time.Time
	Body []byte
	// Attempts is the number of times the message has been delivered, including this one.
	Attempts uint32
}

type pending struct {
	Message
	delay time.Duration
}

// Option configures a published message.
type Option func(*pending)

// OptionDelay the message isn't delivered until the delay has passed since it was published.
func OptionDelay(d time.Duration) Option {
	return func(p *pending) {
		p.delay = max(d, 0)
	}
}

// pendings are reused to apply options, an option receives a pointer the compiler can't prove
// doesn't escape, so a fresh pending would be allocated by every publish.
var pendings = sync.Pool{New: func() any { return new(pending) }}

func newpending(body []byte, options ...Option) pending {
	p := pendings.Get().(*pending)
	*p = pending{Message: Message{Body: body}}
	for _, opt := range options {
		opt(p)
	}

	v := *p
	// don't retain the body.
	*p = pending{}
	pendings.Put(p)
	return v
}

// Handler processes messages. a message is acknowledged when HandleMessage returns nil,
// otherwise it is delivered again.
type Handler interface {
	HandleMessage(ctx context.Context, m *Message) error
}

// HandlerFunc adapts a function to a Handler.
type HandlerFunc func(ctx context.Context, m *Message) error

func (t HandlerFunc) HandleMessage(ctx context.Context, m *Message) error {
	return t(ctx, m)
}

// Publisher publishes messages to topics.
type Publisher interface {
	// Publish the message to the topic without copying its body, body may be reused once it returns.
	Publish(ctx context.Context, topic string, body []byte, options ...Option) error
}

// PublisherFrom publishes messages read from an io.Reader to topics.
type PublisherFrom interface {
	// PublishFrom publishes the message read from body, up to MaxBody bytes.
	PublishFrom(ctx context.Context, topic string, body io.Reader, options ...Option) error
}

// MaxBody is the largest message body that can be published.
const MaxBody = MaxRecord - maxHead + recordHeader

// bodies are pooled buffers messages are read into, see readbody.
var bodypool = sync.Pool{New: func() any { return new([]byte) }}

// maxPooledBody is the largest buffer returned to the pool, larger ones are left to the
// garbage collector so a single large message doesn't pin its memory.
const maxPooledBody = 1 << 20

// readbody reads the message from r into a pooled buffer, the caller must release the buffer
// once the body has been published.
func readbody(r io.Reader) (buf *[]byte, err error) {
	buf = bodypool.Get().(*[]byte)
	b := (*buf)[:0]
	if l, ok := r.(interface{ Len() int }); ok && cap(b) < l.Len() {
		b = make([]byte, 0, min(l.Len(), MaxBody+1))
	}

	for {
		if len(b) > MaxBody {
			*buf = b
			release(buf)
			return nil, fmt.Errorf("%w: message body exceeds %d bytes", ErrInvalid, MaxBody)
		}

		if len(b) == cap(b) {
			b = append(b, 0)[:len(b)]
		}

		n, err := r.Read(b[len(b):cap(b)])
		b = b[:len(b)+n]
		if err == io.EOF {
			*buf = b
			return buf, nil
		}
		if err != nil {
			*buf = b
			release(buf)
			return nil, err
		}
	}
}

// release the buffer read by readbody back to the pool.
func release(buf *[]byte) {
	if cap(*buf) > maxPooledBody {
		return
	}

	*buf = (*buf)[:0]
	bodypool.Put(buf)
}

// Consumer subscribes handlers to the channels of topics.
type Consumer interface {
	// Connect the handler to the channel of the topic and deliver messages to it until the context is
	// done. messages published to the topic are delivered to every channel, and to one consumer of
	// each channel. messages are delivered again when the handler fails or doesn't finish within the
	// topic's inflight timeout. a new channel starts from the topic's oldest message.
	//
	// Connect doesn't block, it returns once the subscription is established, or the error that
	// prevented it. messages are delivered in the background until the context is done. errors that
	// end the subscription afterwards (the topic was deleted or the session was lost) aren't reported.
	Connect(ctx context.Context, topic, channel string, handler Handler, options ...ConsumerOption) error
}

// Admin manages topics.
type Admin interface {
	Create(ctx context.Context, topic string, options ...TopicOption) error
	Delete(ctx context.Context, topic string) error
	Replace(ctx context.Context, old, topic string, options ...TopicOption) error
}

// ConsumerOption configures a subscription.
type ConsumerOption func(*consumeroptions)

type consumeroptions struct {
	maxInFlight uint32
}

// DefaultMaxInFlight is the number of messages a subscription processes concurrently.
const DefaultMaxInFlight = 1

// ConsumerOptionMaxInFlight the number of unacknowledged messages delivered to the subscription at once,
// they're handled concurrently.
func ConsumerOptionMaxInFlight(n uint32) ConsumerOption {
	return func(o *consumeroptions) {
		o.maxInFlight = max(n, 1)
	}
}

func newconsumeroptions(options ...ConsumerOption) consumeroptions {
	o := consumeroptions{maxInFlight: DefaultMaxInFlight}
	for _, opt := range options {
		opt(&o)
	}

	return o
}
