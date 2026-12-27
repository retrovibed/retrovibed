// Package eqx adapts github.com/egdaemon/eq to the durable work queues used by the daemon.
package eqx

import (
	"context"

	"github.com/egdaemon/eq"
)

// Handler processes a single message of a queue. an error returned by it is
// logged and the message is dropped, unless the context was cancelled.
type Handler interface {
	Message(ctx context.Context, m []byte) error
}

// Queue is a durable queue of messages.
type Queue interface {
	// Enqueue the message.
	Enqueue(ctx context.Context, m []byte) error
	// Consume the queue by delivering its messages to the handler in the background until
	// the context is cancelled.
	Consume(ctx context.Context, h Handler, options ...eq.ConsumerOption) error
}
