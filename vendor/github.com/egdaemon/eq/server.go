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

// session is a single stream with a client. a session may issue any number of requests and hold at most one subscription.
type session struct {
	b    *Broker
	conn io.ReadWriteCloser

	// wmu serializes writes, they come from the session and its subscription.
	wmu sync.Mutex
	w   *protocol.Writer
	ok  protocol.OK

	// id of the last message published, the payload of its reply.
	id ID
}

func (t *session) write(f protocol.Frame) error {
	t.wmu.Lock()
	defer t.wmu.Unlock()
	return t.w.Write(f)
}

func (t *session) reply(payload []byte, err error) error {
	if err != nil {
		return t.write(errframe(err))
	}

	t.wmu.Lock()
	defer t.wmu.Unlock()
	t.ok.Payload = payload
	return t.w.Write(&t.ok)
}

// ServeConn serves a single session until the stream ends or the context is done, the stream is
// closed when ServeConn returns.
func (b *Broker) ServeConn(ctx context.Context, conn io.ReadWriteCloser) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var once sync.Once
	closeconn := func() { once.Do(func() { conn.Close() }) }
	defer closeconn()
	stop := context.AfterFunc(ctx, closeconn)
	defer stop()

	s := &session{b: b, conn: conn, w: protocol.NewWriter(conn)}
	var (
		wg  sync.WaitGroup
		sub *delivery
	)
	defer wg.Wait()
	defer cancel()

	// requests are handled before the next is read, so the payload buffer is reused.
	r := protocol.NewReader(conn).Reuse()
	for {
		f, err := r.Read()
		if ctx.Err() != nil || errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			// tell the client why before hanging up, best effort.
			_ = s.write(errframe(fmt.Errorf("%w: %w", ErrInvalid, err)))
			return err
		}

		var werr error
		switch f := f.(type) {
		case *protocol.Pub:
			werr = s.reply(s.publish(f))
		case *protocol.Create:
			werr = s.reply(nil, s.create(ctx, f))
		case *protocol.Delete:
			werr = s.reply(nil, b.Delete(ctx, f.Topic))
		case *protocol.Replace:
			werr = s.reply(nil, s.replace(ctx, f))
		case *protocol.Sub:
			if sub != nil {
				werr = s.reply(nil, fmt.Errorf("%w: the session is already subscribed", ErrInvalid))
				break
			}

			d, serr := s.subscribe(f)
			if werr = s.reply(nil, serr); werr != nil || serr != nil {
				break
			}

			sub = d
			wg.Go(func() {
				defer cancel()
				if derr := sub.run(ctx, s); derr != nil && ctx.Err() == nil {
					_ = s.write(errframe(derr))
				}
			})
		case *protocol.Ack:
			if sub != nil {
				sub.ack(ID(f.ID))
			}
		default:
			werr = s.reply(nil, fmt.Errorf("%w: unexpected %s frame", ErrInvalid, f.Opcode()))
		}

		if werr != nil {
			return werr
		}
	}
}

func (t *session) publish(f *protocol.Pub) (_ []byte, err error) {
	delay, err := decodepublishoptions(f.Options)
	if err != nil {
		return nil, err
	}

	if t.id, err = t.b.publish(f.Topic, pending{Message: Message{Body: f.Body}, delay: max(delay, 0)}); err != nil {
		return nil, err
	}

	return t.id[:], nil
}

func (t *session) create(ctx context.Context, f *protocol.Create) error {
	opts, err := unmarshal[eqpb.TopicOptions](f.Options)
	if err != nil {
		return err
	}

	return t.b.Create(ctx, f.Topic, topicoptionsof(opts))
}

func (t *session) replace(ctx context.Context, f *protocol.Replace) error {
	opts, err := unmarshal[eqpb.TopicOptions](f.Options)
	if err != nil {
		return err
	}

	return t.b.Replace(ctx, f.Old, f.New, topicoptionsof(opts))
}

func (t *session) subscribe(f *protocol.Sub) (*delivery, error) {
	opts, err := unmarshal[eqpb.SubscribeOptions](f.Options)
	if err != nil {
		return nil, err
	}

	c, err := t.b.channel(f.Pattern, opts.Channel)
	if err != nil {
		return nil, err
	}

	return newdelivery(c, f.Pattern, max(opts.MaxInFlight, 1)), nil
}

// delivery of a channel's messages to a subscribed session.
type delivery struct {
	c     *channel
	topic [16]byte
	max   int

	mu       sync.Mutex
	inflight map[ID]time.Time
	freed    chan struct{}

	// reused for every message delivered.
	msg     protocol.Msg
	options []byte
}

func newdelivery(c *channel, topic [16]byte, max uint32) *delivery {
	return &delivery{
		c:        c,
		topic:    topic,
		max:      int(max),
		inflight: make(map[ID]time.Time),
		freed:    make(chan struct{}, 1),
	}
}

// available reports if another message may be sent, messages that exceeded the inflight timeout
// no longer count against the subscription; they've been handed to another subscriber. when no slot is
// available it returns when the earliest in flight message expires.
func (t *delivery) available(now time.Time) (bool, time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()

	var earliest time.Time
	for id, deadline := range t.inflight {
		if !deadline.After(now) {
			delete(t.inflight, id)
			continue
		}
		if earliest.IsZero() || deadline.Before(earliest) {
			earliest = deadline
		}
	}

	return len(t.inflight) < t.max, earliest
}

func (t *delivery) ack(id ID) {
	// the message may have expired and been delivered elsewhere, the ack still counts.
	_ = t.c.ack(id)

	t.mu.Lock()
	delete(t.inflight, id)
	t.mu.Unlock()

	select {
	case t.freed <- struct{}{}:
	default:
	}
}

func (t *delivery) run(ctx context.Context, s *session) error {
	defer t.release()

	timer := time.NewTimer(time.Hour)
	defer timer.Stop()

	for {
		for {
			ok, earliest := t.available(time.Now())
			if ok {
				break
			}

			timer.Reset(time.Until(earliest))
			select {
			case <-ctx.Done():
				return nil
			case <-t.freed:
			case <-timer.C:
			}
		}

		// the timer is idle between waiting for a slot and the next message, so they share it.
		m, err := t.c.next(ctx, timer)
		if ctx.Err() != nil {
			// the message was claimed as the session ended, give it back.
			if err == nil {
				_ = t.c.requeue(m.ID, 0)
			}
			return nil
		}
		if err != nil {
			return err
		}

		t.mu.Lock()
		t.inflight[m.ID] = time.Now().Add(t.c.t.inflightTimeout())
		t.mu.Unlock()

		t.options = appenddelivery(t.options[:0], m.Ts.UnixNano(), m.Attempts)
		t.msg = protocol.Msg{ID: m.ID, Topic: t.topic, Body: m.Body, Options: t.options}
		err = s.write(&t.msg)
		t.msg.Body = nil
		if err != nil {
			return err
		}
	}
}

// release unacknowledged messages for delivery to other subscribers.
func (t *delivery) release() {
	t.mu.Lock()
	defer t.mu.Unlock()

	for id := range t.inflight {
		_ = t.c.requeue(id, 0)
	}
	clear(t.inflight)
}
