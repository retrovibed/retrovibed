package eqx

import (
	"context"
	"log"
	"time"

	"github.com/egdaemon/eq"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
)

const (
	// InflightTimeout how long a message may go unacknowledged before it is delivered again.
	// this only recovers messages whose handler was interrupted (a crash or shutdown), handlers
	// are long running (publishing, backups) so it is generous.
	InflightTimeout = 30 * time.Minute

	channel = "worker"
)

// NewTopic creates the topic within the broker if it doesn't exist and returns a Queue for it.
func NewTopic(ctx context.Context, b *eq.Broker, name string) (Queue, error) {
	if err := b.Create(ctx, name, eq.TopicOptionInflightTimeout(InflightTimeout)); err != nil {
		return nil, errorsx.Wrapf(err, "unable to create queue topic: %s", name)
	}

	return topic{b: b, name: name}, nil
}

type topic struct {
	b    *eq.Broker
	name string
}

func (t topic) Enqueue(ctx context.Context, m []byte) error {
	return errorsx.Wrap(t.b.Publish(ctx, t.name, m), "failed to enqueue")
}

// Consume delivers the messages to the handler. a handler error is logged and the message is
// acknowledged, failed messages are not retried. a message whose handler was interrupted by the
// context is not acknowledged, it is delivered again after the InflightTimeout.
func (t topic) Consume(ctx context.Context, h Handler, options ...eq.ConsumerOption) error {
	return errorsx.Wrapf(t.b.Connect(ctx, t.name, channel, eq.HandlerFunc(func(ctx context.Context, m *eq.Message) error {
		if err := h.Message(ctx, m.Body); err != nil {
			log.Println("failed to process message", t.name, err)
			return ctx.Err()
		}

		return nil
	}), options...), "failed to consume queue: %s", t.name)
}
