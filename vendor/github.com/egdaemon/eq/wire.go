package eq

import (
	"errors"
	"fmt"
	"time"

	"github.com/egdaemon/eq/eqpb"
	"github.com/egdaemon/eq/protocol"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

// error codes of ERR frames.
const (
	codeInternal uint16 = iota + 1
	codeNotFound
	codeExists
	codeInvalid
	codeTopicClosed
)

var codes = []struct {
	code uint16
	err  error
}{
	{codeNotFound, ErrNotFound},
	{codeExists, ErrExists},
	{codeInvalid, ErrInvalid},
	{codeTopicClosed, ErrTopicClosed},
}

func errframe(err error) *protocol.Err {
	for _, c := range codes {
		if errors.Is(err, c.err) {
			return &protocol.Err{Code: c.code, Message: err.Error()}
		}
	}

	return &protocol.Err{Code: codeInternal, Message: err.Error()}
}

// RemoteError is a failure reported by the broker that doesn't map to one of the package's errors.
type RemoteError struct {
	Code    uint16
	Message string
}

func (t RemoteError) Error() string {
	return fmt.Sprintf("remote error %d: %s", t.Code, t.Message)
}

// fromframe converts the ERR frame back into the error it represents, errors.Is works across the wire.
func fromframe(f *protocol.Err) error {
	for _, c := range codes {
		if c.code == f.Code {
			return remoteerr{sentinel: c.err, msg: f.Message}
		}
	}

	return RemoteError{Code: f.Code, Message: f.Message}
}

type remoteerr struct {
	sentinel error
	msg      string
}

func (t remoteerr) Error() string { return t.msg }
func (t remoteerr) Unwrap() error { return t.sentinel }

func marshal(m proto.Message) []byte {
	b, err := proto.Marshal(m)
	if err != nil {
		// marshalling the package's own option messages cannot fail.
		panic(err)
	}
	return b
}

func unmarshal[T any, P interface {
	*T
	proto.Message
}](b []byte) (P, error) {
	var v P = new(T)
	if err := proto.Unmarshal(b, v); err != nil {
		return nil, fmt.Errorf("%w: options: %w", ErrInvalid, err)
	}
	return v, nil
}

// topicoptionsof copies the options received on the wire.
func topicoptionsof(o *eqpb.TopicOptions) TopicOption {
	return func(dst *eqpb.TopicOptions) {
		proto.Merge(dst, o)
	}
}

// field numbers of the options encoded on every message, see eqpb.PublishOptions and eqpb.Delivery.
// they're encoded and decoded with protowire so no message is allocated.
const (
	publishDelay     protowire.Number = 1
	deliveryTs       protowire.Number = 1
	deliveryAttempts protowire.Number = 2
)

func appendvarint(b []byte, num protowire.Number, v uint64) []byte {
	if v == 0 {
		return b
	}
	b = protowire.AppendTag(b, num, protowire.VarintType)
	return protowire.AppendVarint(b, v)
}

// nextvarint consumes fields from b until a varint field, skipping any other field. ok is false
// once b is exhausted.
func nextvarint(b []byte) (num protowire.Number, v uint64, rest []byte, ok bool, err error) {
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return 0, 0, nil, false, fmt.Errorf("%w: options: %w", ErrInvalid, protowire.ParseError(n))
		}
		b = b[n:]

		if typ == protowire.VarintType {
			v, n := protowire.ConsumeVarint(b)
			if n < 0 {
				return 0, 0, nil, false, fmt.Errorf("%w: options: %w", ErrInvalid, protowire.ParseError(n))
			}
			return num, v, b[n:], true, nil
		}

		if n = protowire.ConsumeFieldValue(num, typ, b); n < 0 {
			return 0, 0, nil, false, fmt.Errorf("%w: options: %w", ErrInvalid, protowire.ParseError(n))
		}
		b = b[n:]
	}

	return 0, 0, nil, false, nil
}

// appendpublishoptions encodes eqpb.PublishOptions.
func appendpublishoptions(b []byte, delay time.Duration) []byte {
	return appendvarint(b, publishDelay, uint64(delay))
}

// decodepublishoptions decodes eqpb.PublishOptions.
func decodepublishoptions(b []byte) (delay time.Duration, err error) {
	for {
		num, v, rest, ok, err := nextvarint(b)
		if err != nil || !ok {
			return delay, err
		}
		if num == publishDelay {
			delay = time.Duration(int64(v))
		}
		b = rest
	}
}

// appenddelivery encodes eqpb.Delivery.
func appenddelivery(b []byte, ts int64, attempts uint32) []byte {
	b = appendvarint(b, deliveryTs, uint64(ts))
	return appendvarint(b, deliveryAttempts, uint64(attempts))
}

// decodedelivery decodes eqpb.Delivery.
func decodedelivery(b []byte) (ts int64, attempts uint32, err error) {
	for {
		num, v, rest, ok, err := nextvarint(b)
		if err != nil || !ok {
			return ts, attempts, err
		}
		switch num {
		case deliveryTs:
			ts = int64(v)
		case deliveryAttempts:
			attempts = uint32(v)
		}
		b = rest
	}
}
