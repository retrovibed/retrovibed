package eq

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/egdaemon/eq/eqpb"
	"github.com/egdaemon/eq/protocol"
)

// Client of a broker over any transport, see NewMemory, NewUnix and NewQUIC.
type Client struct {
	dialer Dialer

	// mu serializes requests over the control session.
	mu        sync.Mutex
	conn      io.ReadWriteCloser
	r         *protocol.Reader
	w         *protocol.Writer
	closeconn func()

	// reused for every publish.
	pub     protocol.Pub
	options []byte
}

var (
	_ Publisher     = (*Client)(nil)
	_ PublisherFrom = (*Client)(nil)
	_ Consumer      = (*Client)(nil)
	_ Admin         = (*Client)(nil)
	_ Publisher     = (*Broker)(nil)
	_ PublisherFrom = (*Broker)(nil)
	_ Consumer      = (*Broker)(nil)
	_ Admin         = (*Broker)(nil)
)

// NewClient of the broker reached through the dialer.
func NewClient(d Dialer) *Client {
	return &Client{dialer: d}
}

// roundtrip sends the request over the control session and waits for the response.
func (t *Client) roundtrip(ctx context.Context, f protocol.Frame) (*protocol.OK, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.roundtriplocked(ctx, f)
}

// roundtriplocked sends the request over the control session and waits for the response, the
// caller must hold mu. the response is only valid until the next request. the session is
// discarded when the stream fails, the next request dials a new one.
func (t *Client) roundtriplocked(ctx context.Context, f protocol.Frame) (*protocol.OK, error) {
	if t.conn == nil {
		conn, err := t.dialer.Dial(ctx)
		if err != nil {
			return nil, err
		}
		// responses are used before the next request, so the payload buffer is reused.
		t.conn, t.r, t.w = conn, protocol.NewReader(conn).Reuse(), protocol.NewWriter(conn)
		t.closeconn = func() { conn.Close() }
	}

	// a context that can't be cancelled needs nothing to interrupt the exchange.
	var stop func() bool
	if ctx.Done() != nil {
		stop = context.AfterFunc(ctx, t.closeconn)
	}

	err := t.w.Write(f)
	var resp protocol.Frame
	if err == nil {
		resp, err = t.r.Read()
	}

	if (stop != nil && !stop()) || err != nil {
		t.conn.Close()
		t.conn, t.r, t.w, t.closeconn = nil, nil, nil, nil
		if cause := context.Cause(ctx); cause != nil {
			return nil, cause
		}
		return nil, err
	}

	return response(resp)
}

func exchange(w io.Writer, r *protocol.Reader, f protocol.Frame) (protocol.Frame, error) {
	if err := protocol.Write(w, f); err != nil {
		return nil, err
	}

	return r.Read()
}

func response(f protocol.Frame) (*protocol.OK, error) {
	switch f := f.(type) {
	case *protocol.OK:
		return f, nil
	case *protocol.Err:
		return nil, fromframe(f)
	default:
		return nil, fmt.Errorf("%w: unexpected %s frame in response", ErrInvalid, f.Opcode())
	}
}

// PublishFrom publishes the message read from body to the topic, see Broker.PublishFrom.
func (t *Client) PublishFrom(ctx context.Context, topic string, body io.Reader, options ...Option) error {
	buf, err := readbody(body)
	if err != nil {
		return err
	}
	defer release(buf)

	return t.Publish(ctx, topic, *buf, options...)
}

// Publish the message to the topic without copying its body, see Broker.Publish.
func (t *Client) Publish(ctx context.Context, topic string, body []byte, options ...Option) error {
	_, err := t.publish(ctx, topic, body, options...)
	return err
}

func (t *Client) publish(ctx context.Context, topic string, body []byte, options ...Option) (ID, error) {
	p := newpending(body, options...)

	t.mu.Lock()
	defer t.mu.Unlock()

	t.options = appendpublishoptions(t.options[:0], p.delay)
	t.pub = protocol.Pub{Topic: TopicID(topic), Options: t.options, Body: body}
	resp, err := t.roundtriplocked(ctx, &t.pub)
	t.pub.Body = nil
	if err != nil {
		return ID{}, err
	}

	return IDFromBytes(resp.Payload), nil
}

// Create the topic, see Broker.Create.
func (t *Client) Create(ctx context.Context, topic string, options ...TopicOption) error {
	_, err := t.roundtrip(ctx, &protocol.Create{Topic: topic, Options: marshal(topicoptions(options...))})
	return err
}

// Delete the topic, see Broker.Delete.
func (t *Client) Delete(ctx context.Context, topic string) error {
	_, err := t.roundtrip(ctx, &protocol.Delete{Topic: topic})
	return err
}

// Replace the topic, see Broker.Replace.
func (t *Client) Replace(ctx context.Context, old, topic string, options ...TopicOption) error {
	_, err := t.roundtrip(ctx, &protocol.Replace{Old: old, New: topic, Options: marshal(topicoptions(options...))})
	return err
}

// Connect the handler to the channel of the topic over a dedicated session, see Consumer. it returns
// once the subscription is established, messages are delivered in the background.
func (t *Client) Connect(ctx context.Context, topic, channel string, handler Handler, options ...ConsumerOption) error {
	o := newconsumeroptions(options...)

	conn, err := t.dialer.Dial(ctx)
	if err != nil {
		return err
	}

	// the session ends with the context, or when setup fails.
	var once sync.Once
	closeconn := func() { once.Do(func() { conn.Close() }) }
	stop := context.AfterFunc(ctx, closeconn)

	r := protocol.NewReader(conn)
	resp, err := exchange(conn, r, &protocol.Sub{
		Pattern: TopicID(topic),
		Options: marshal(&eqpb.SubscribeOptions{Channel: channel, MaxInFlight: o.maxInFlight}),
	})
	if ctx.Err() != nil {
		stop()
		closeconn()
		return nil
	}
	if err == nil {
		_, err = response(resp)
	}
	if err != nil {
		stop()
		closeconn()
		return err
	}

	go func() {
		defer closeconn()
		defer stop()
		// failures after setup have no caller to report to, the subscription simply ends.
		_ = receive(ctx, conn, r, topic, handler, o.maxInFlight)
	}()

	return nil
}

// receive messages from the subscribed session and handle them, acknowledging the ones that succeed.
func receive(ctx context.Context, conn io.Writer, r *protocol.Reader, topic string, handler Handler, max uint32) error {
	var (
		wg  sync.WaitGroup
		wmu sync.Mutex
		// acks are written by the handlers, serialized by wmu.
		w   = protocol.NewWriter(conn)
		ack protocol.Ack
	)
	defer wg.Wait()

	slots := make(chan struct{}, max)
	for {
		f, err := r.Read()
		if ctx.Err() != nil {
			return nil
		}
		if errors.Is(err, io.EOF) {
			return io.ErrUnexpectedEOF
		}
		if err != nil {
			return err
		}

		switch f := f.(type) {
		case *protocol.Msg:
			ts, attempts, err := decodedelivery(f.Options)
			if err != nil {
				return err
			}

			m := &Message{
				ID:       ID(f.ID),
				Topic:    topic,
				Ts:       time.Unix(0, ts).UTC(),
				Body:     f.Body,
				Attempts: attempts,
			}

			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return nil
			}

			wg.Go(func() {
				defer func() { <-slots }()
				if err := handler.HandleMessage(ctx, m); err != nil {
					return
				}

				wmu.Lock()
				defer wmu.Unlock()
				// a failed ack is redelivered after the inflight timeout.
				ack.ID = m.ID
				_ = w.Write(&ack)
			})
		case *protocol.Err:
			return fromframe(f)
		default:
			return fmt.Errorf("%w: unexpected %s frame on subscription", ErrInvalid, f.Opcode())
		}
	}
}

// Close the client's control session, subscriptions are closed independently.
func (t *Client) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	var errs []error
	if t.conn != nil {
		errs = append(errs, t.conn.Close())
		t.conn, t.r = nil, nil
	}

	if c, ok := t.dialer.(io.Closer); ok {
		errs = append(errs, c.Close())
	}

	return errors.Join(errs...)
}
