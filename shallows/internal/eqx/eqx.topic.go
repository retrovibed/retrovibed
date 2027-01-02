package eqx

import (
	"context"
	"log"
	"time"

	"github.com/egdaemon/eq"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
)

const (
	// InflightTimeout how long a message may go unacknowledged before it is delivered again.
	// this only recovers messages whose handler was interrupted (a crash or shutdown), handlers
	// are long running (publishing, backups) so it is generous.
	InflightTimeout = 30 * time.Minute

	defaultchannel = "default"
)

type TopicOption func(*topic)

// TopicOptionChannel consume the topic through the named channel. every channel of a topic receives all of its messages.
func TopicOptionChannel(name string) TopicOption {
	return func(t *topic) {
		t.channel = name
	}
}

// NewTopic creates the topic within the broker if it doesn't exist and returns a Queue for it.
func NewTopic(ctx context.Context, b *eq.Broker, name string, options ...TopicOption) (Queue, error) {
	if err := b.Create(ctx, name, eq.TopicOptionInflightTimeout(InflightTimeout)); err != nil {
		return nil, errorsx.Wrapf(err, "unable to create queue topic: %s", name)
	}

	return langx.Clone(topic{b: b, name: name, channel: defaultchannel}, options...), nil
}

// Consume creates the topic within the broker if it doesn't exist and delivers its messages to the handler
// through the channel, for consumers which never publish to the topic.
func Consume(ctx context.Context, b *eq.Broker, topic, channel string, h Handler, options ...TopicOption) error {
	q, err := NewTopic(ctx, b, topic, langx.Compose(options...), TopicOptionChannel(channel))
	if err != nil {
		return err
	}

	return q.Consume(ctx, h)
}

type topic struct {
	b       *eq.Broker
	name    string
	channel string
}

func (t topic) Enqueue(ctx context.Context, m []byte) error {
	return errorsx.Wrap(t.b.Publish(ctx, t.name, m), "failed to enqueue")
}

// Consume delivers the messages to the handler. a handler error is logged and the message is
// acknowledged, failed messages are not retried. a message whose handler was interrupted by the
// context is not acknowledged, it is delivered again after the InflightTimeout.
func (t topic) Consume(ctx context.Context, h Handler, options ...eq.ConsumerOption) error {
	return errorsx.Wrapf(t.b.Connect(ctx, t.name, t.channel, eq.HandlerFunc(func(ctx context.Context, m *eq.Message) error {
		if err := h.Message(ctx, m.Body); err != nil {
			log.Println("failed to process message", t.name, err)
			return ctx.Err()
		}

		return nil
	}), options...), "failed to consume queue: %s", t.name)
}
