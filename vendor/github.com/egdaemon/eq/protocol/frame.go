// Package protocol implements the binary wire protocol spoken between eq clients and brokers.
//
// every frame is a header followed by its payload:
//
//	opcode: uint8
//	length: uint32 big-endian, the byte length of the payload.
//
// integers are big-endian. options are opaque to this package; eq encodes them as protobuf messages.
package protocol

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
)

// Opcode identifies the kind of frame.
type Opcode uint8

const (
	// OpPub publishes a message to a topic.
	OpPub Opcode = 0x01
	// OpSub subscribes the stream to a topic.
	OpSub Opcode = 0x02
	// OpMsg delivers a message from the broker to a subscriber.
	OpMsg Opcode = 0x03
	// OpAck acknowledges a delivered message.
	OpAck Opcode = 0x04
	// OpCreate declares a topic.
	OpCreate Opcode = 0x05
	// OpDelete removes a topic.
	OpDelete Opcode = 0x06
	// OpReplace renames a topic and/or replaces its options.
	OpReplace Opcode = 0x07
	// OpOK is the successful response to PUB, SUB, CREATE, DELETE and REPLACE.
	OpOK Opcode = 0x08
	// OpErr is the failed response to a request, or the reason a subscription ended.
	OpErr Opcode = 0x09
)

func (t Opcode) String() string {
	switch t {
	case OpPub:
		return "PUB"
	case OpSub:
		return "SUB"
	case OpMsg:
		return "MSG"
	case OpAck:
		return "ACK"
	case OpCreate:
		return "CREATE"
	case OpDelete:
		return "DELETE"
	case OpReplace:
		return "REPLACE"
	case OpOK:
		return "OK"
	case OpErr:
		return "ERR"
	default:
		return fmt.Sprintf("0x%02x", uint8(t))
	}
}

// HeaderSize of every frame.
const HeaderSize = 5

// DefaultMaxFrame is the largest payload a Reader accepts unless configured otherwise.
const DefaultMaxFrame = 64<<20 + 1024

var (
	// ErrMalformed the frame's payload doesn't match its opcode's layout.
	ErrMalformed = errors.New("malformed frame")
	// ErrTooLarge the frame exceeds the reader's limit.
	ErrTooLarge = errors.New("frame too large")
	// ErrUnknownOpcode the frame's opcode isn't recognized.
	ErrUnknownOpcode = errors.New("unknown opcode")
)

// Frame is a decoded frame.
type Frame interface {
	Opcode() Opcode
	appendPayload([]byte) ([]byte, error)
	decode(*decoder) error
}

// Pub publishes Body to the topic.
//
//	topic_id [16]byte, options_len uint16, options, body_len uint32, body
type Pub struct {
	Topic   [16]byte
	Options []byte
	Body    []byte
}

// Sub subscribes the stream to the topic.
//
//	pattern_id [16]byte, options_len uint16, options
type Sub struct {
	Pattern [16]byte
	Options []byte
}

// Msg delivers a message to a subscriber.
//
//	msg_id [16]byte, topic_id [16]byte, body_len uint32, body, options_len uint16, options
//
// the trailing options (absent from the original specification) carry delivery metadata.
type Msg struct {
	ID      [16]byte
	Topic   [16]byte
	Body    []byte
	Options []byte
}

// Ack acknowledges a delivered message.
//
//	msg_id [16]byte
type Ack struct {
	ID [16]byte
}

// Create declares a topic.
//
//	topic_len uint16, topic, options_len uint16, options
type Create struct {
	Topic   string
	Options []byte
}

// Delete removes a topic.
//
//	topic_len uint16, topic
type Delete struct {
	Topic string
}

// Replace renames a topic and/or replaces its options.
//
//	old_topic_len uint16, old_topic, new_topic_len uint16, new_topic, options_len uint16, options
type Replace struct {
	Old     string
	New     string
	Options []byte
}

// OK is a successful response, the payload depends on the request. for PUB it is the message id.
//
//	payload (the remainder of the frame)
type OK struct {
	Payload []byte
}

// Err is a failed response.
//
//	code uint16, message_len uint16, message
type Err struct {
	Code    uint16
	Message string
}

func (Err) Opcode() Opcode     { return OpErr }
func (Pub) Opcode() Opcode     { return OpPub }
func (Sub) Opcode() Opcode     { return OpSub }
func (Msg) Opcode() Opcode     { return OpMsg }
func (Ack) Opcode() Opcode     { return OpAck }
func (Create) Opcode() Opcode  { return OpCreate }
func (Delete) Opcode() Opcode  { return OpDelete }
func (Replace) Opcode() Opcode { return OpReplace }
func (OK) Opcode() Opcode      { return OpOK }

func (t Err) Error() string {
	return fmt.Sprintf("%d: %s", t.Code, t.Message)
}

func (t Pub) appendPayload(b []byte) (_ []byte, err error) {
	b = append(b, t.Topic[:]...)
	if b, err = appendShort(b, t.Options); err != nil {
		return nil, err
	}
	return appendLong(b, t.Body)
}

func (t *Pub) decode(d *decoder) error {
	d.fixed(t.Topic[:])
	t.Options = d.short()
	t.Body = d.long()
	return d.err
}

func (t Sub) appendPayload(b []byte) ([]byte, error) {
	b = append(b, t.Pattern[:]...)
	return appendShort(b, t.Options)
}

func (t *Sub) decode(d *decoder) error {
	d.fixed(t.Pattern[:])
	t.Options = d.short()
	return d.err
}

func (t Msg) appendPayload(b []byte) (_ []byte, err error) {
	b = append(b, t.ID[:]...)
	b = append(b, t.Topic[:]...)
	if b, err = appendLong(b, t.Body); err != nil {
		return nil, err
	}
	return appendShort(b, t.Options)
}

func (t *Msg) decode(d *decoder) error {
	d.fixed(t.ID[:])
	d.fixed(t.Topic[:])
	t.Body = d.long()
	t.Options = d.short()
	return d.err
}

func (t Ack) appendPayload(b []byte) ([]byte, error) {
	return append(b, t.ID[:]...), nil
}

func (t *Ack) decode(d *decoder) error {
	d.fixed(t.ID[:])
	return d.err
}

func (t Create) appendPayload(b []byte) (_ []byte, err error) {
	if b, err = appendShort(b, []byte(t.Topic)); err != nil {
		return nil, err
	}
	return appendShort(b, t.Options)
}

func (t *Create) decode(d *decoder) error {
	t.Topic = string(d.short())
	t.Options = d.short()
	return d.err
}

func (t Delete) appendPayload(b []byte) ([]byte, error) {
	return appendShort(b, []byte(t.Topic))
}

func (t *Delete) decode(d *decoder) error {
	t.Topic = string(d.short())
	return d.err
}

func (t Replace) appendPayload(b []byte) (_ []byte, err error) {
	if b, err = appendShort(b, []byte(t.Old)); err != nil {
		return nil, err
	}
	if b, err = appendShort(b, []byte(t.New)); err != nil {
		return nil, err
	}
	return appendShort(b, t.Options)
}

func (t *Replace) decode(d *decoder) error {
	t.Old = string(d.short())
	t.New = string(d.short())
	t.Options = d.short()
	return d.err
}

func (t OK) appendPayload(b []byte) ([]byte, error) {
	return append(b, t.Payload...), nil
}

func (t *OK) decode(d *decoder) error {
	t.Payload = d.rest()
	return d.err
}

func (t Err) appendPayload(b []byte) ([]byte, error) {
	b = binary.BigEndian.AppendUint16(b, t.Code)
	msg := t.Message
	if len(msg) > 0xffff {
		msg = msg[:0xffff]
	}
	return appendShort(b, []byte(msg))
}

func (t *Err) decode(d *decoder) error {
	t.Code = d.uint16()
	t.Message = string(d.short())
	return d.err
}

func appendShort(b, v []byte) ([]byte, error) {
	if len(v) > 0xffff {
		return nil, fmt.Errorf("%w: field of %d bytes exceeds the uint16 limit", ErrTooLarge, len(v))
	}
	b = binary.BigEndian.AppendUint16(b, uint16(len(v)))
	return append(b, v...), nil
}

func appendLong(b, v []byte) ([]byte, error) {
	if uint64(len(v)) > 0xffffffff {
		return nil, fmt.Errorf("%w: field of %d bytes exceeds the uint32 limit", ErrTooLarge, len(v))
	}
	b = binary.BigEndian.AppendUint32(b, uint32(len(v)))
	return append(b, v...), nil
}

// decoder reads the fields of a payload, the first failure is sticky.
type decoder struct {
	b   []byte
	err error
}

func (d *decoder) take(n int) []byte {
	if d.err != nil {
		return nil
	}
	if n > len(d.b) {
		d.err = fmt.Errorf("%w: need %d bytes, %d remain", ErrMalformed, n, len(d.b))
		return nil
	}
	v := d.b[:n:n]
	d.b = d.b[n:]
	return v
}

func (d *decoder) fixed(dst []byte) {
	copy(dst, d.take(len(dst)))
}

func (d *decoder) uint16() uint16 {
	if v := d.take(2); v != nil {
		return binary.BigEndian.Uint16(v)
	}
	return 0
}

func (d *decoder) uint32() uint32 {
	if v := d.take(4); v != nil {
		return binary.BigEndian.Uint32(v)
	}
	return 0
}

func (d *decoder) short() []byte {
	n := d.uint16()
	return d.take(int(n))
}

func (d *decoder) long() []byte {
	n := d.uint32()
	return d.take(int(n))
}

func (d *decoder) rest() []byte {
	v := d.b
	d.b = nil
	return v
}

// Encode the frame including its header.
func Encode(f Frame) ([]byte, error) {
	return encode(make([]byte, 0, 64), f)
}

// encode the frame, appending it to dst.
func encode(dst []byte, f Frame) ([]byte, error) {
	b, err := f.appendPayload(append(dst, make([]byte, HeaderSize)...))
	if err != nil {
		return nil, err
	}

	if uint64(len(b)-len(dst)-HeaderSize) > 0xffffffff {
		return nil, fmt.Errorf("%w: payload of %d bytes", ErrTooLarge, len(b)-len(dst)-HeaderSize)
	}

	b[len(dst)] = byte(f.Opcode())
	binary.BigEndian.PutUint32(b[len(dst)+1:len(dst)+HeaderSize], uint32(len(b)-len(dst)-HeaderSize))
	return b, nil
}

// Decode the frame from its payload.
func Decode(op Opcode, payload []byte) (Frame, error) {
	var f Frame
	switch op {
	case OpPub:
		f = &Pub{}
	case OpSub:
		f = &Sub{}
	case OpMsg:
		f = &Msg{}
	case OpAck:
		f = &Ack{}
	case OpCreate:
		f = &Create{}
	case OpDelete:
		f = &Delete{}
	case OpReplace:
		f = &Replace{}
	case OpOK:
		f = &OK{}
	case OpErr:
		f = &Err{}
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownOpcode, op)
	}

	d := &decoder{b: payload}
	if err := decoded(op, d, f.decode(d)); err != nil {
		return nil, err
	}

	return f, nil
}

// decoded checks the result of decoding a frame.
func decoded(op Opcode, d *decoder, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if len(d.b) != 0 {
		return fmt.Errorf("%s: %w: %d trailing bytes", op, ErrMalformed, len(d.b))
	}

	return nil
}

// flusher is implemented by buffered streams, e.g. QUIC streams.
type flusher interface {
	Flush() error
}

// VectorThreshold is the body size at which a Writer sends a frame's body as its own buffer instead
// of copying it into the encoded frame. below it a copy is cheaper than the extra write.
const VectorThreshold = 4 << 10

// vectored frames carry a body that can be written without copying it.
type vectored interface {
	Frame
	// vectors appends the payload, except for the body, to b. b[:split] precedes the body and
	// b[split:] follows it.
	vectors(b []byte) (_ []byte, split int, body []byte, err error)
}

func (t *Pub) vectors(b []byte) (_ []byte, split int, body []byte, err error) {
	b = append(b, t.Topic[:]...)
	if b, err = appendShort(b, t.Options); err != nil {
		return nil, 0, nil, err
	}
	b = binary.BigEndian.AppendUint32(b, uint32(len(t.Body)))
	return b, len(b), t.Body, nil
}

func (t *Msg) vectors(b []byte) (_ []byte, split int, body []byte, err error) {
	b = append(b, t.ID[:]...)
	b = append(b, t.Topic[:]...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(t.Body)))
	split = len(b)
	b, err = appendShort(b, t.Options)
	return b, split, t.Body, err
}

func bodylen(f Frame) int {
	switch f := f.(type) {
	case *Pub:
		return len(f.Body)
	case *Msg:
		return len(f.Body)
	default:
		return 0
	}
}

// Writer writes frames to a stream, reusing its buffers between frames. it is not safe for concurrent use.
type Writer struct {
	w   io.Writer
	buf []byte
	vec [3][]byte
	out net.Buffers
}

// NewWriter of frames to w.
func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

// Write the frame, flushing the stream when it is buffered. bodies of VectorThreshold bytes or more
// are written from the frame without being copied; streams that support vectored io (e.g. net.Conn)
// receive the frame in a single call.
func (t *Writer) Write(f Frame) (err error) {
	if v, ok := f.(vectored); ok && bodylen(f) >= VectorThreshold {
		err = t.writevectored(v)
	} else {
		err = t.writeencoded(f)
	}
	if err != nil {
		return err
	}

	if fl, ok := t.w.(flusher); ok {
		return fl.Flush()
	}

	return nil
}

func (t *Writer) writeencoded(f Frame) (err error) {
	if t.buf, err = encode(t.buf[:0], f); err != nil {
		return err
	}

	_, err = t.w.Write(t.buf)
	return err
}

func (t *Writer) writevectored(f vectored) (err error) {
	var (
		split int
		body  []byte
	)
	if t.buf, split, body, err = f.vectors(append(t.buf[:0], make([]byte, HeaderSize)...)); err != nil {
		return err
	}

	if uint64(len(body)) > 0xffffffff {
		return fmt.Errorf("%w: field of %d bytes exceeds the uint32 limit", ErrTooLarge, len(body))
	}

	n := uint64(len(t.buf) - HeaderSize + len(body))
	if n > 0xffffffff {
		return fmt.Errorf("%w: payload of %d bytes", ErrTooLarge, n)
	}

	t.buf[0] = byte(f.Opcode())
	binary.BigEndian.PutUint32(t.buf[1:HeaderSize], uint32(n))

	t.vec = [3][]byte{t.buf[:split], body, t.buf[split:]}
	t.out = t.vec[:]
	if len(t.vec[2]) == 0 {
		t.out = t.vec[:2]
	}

	_, err = t.out.WriteTo(t.w)
	clear(t.vec[:])
	return err
}

// Write the frame to w, see Writer.Write. a Writer reuses its buffers between frames.
func Write(w io.Writer, f Frame) error {
	return NewWriter(w).Write(f)
}

// Reader reads frames from a stream. it is not safe for concurrent use.
type Reader struct {
	r      io.Reader
	max    uint32
	reuse  bool
	header [HeaderSize]byte
	buf    []byte
	frames struct {
		pub     Pub
		sub     Sub
		msg     Msg
		ack     Ack
		create  Create
		delete  Delete
		replace Replace
		ok      OK
		err     Err
	}
}

// NewReader of frames up to DefaultMaxFrame bytes.
func NewReader(r io.Reader) *Reader {
	return &Reader{r: r, max: DefaultMaxFrame}
}

// Limit the size of frame payloads.
func (t *Reader) Limit(n uint32) *Reader {
	t.max = n
	return t
}

// Reuse the payload buffer between frames, the byte slices of a frame (bodies, options and payloads)
// are then only valid until the next Read. without it every payload is freshly allocated.
func (t *Reader) Reuse() *Reader {
	t.reuse = true
	return t
}

// Read the next frame. io.EOF is returned when the stream ends between frames. the frame itself is
// reused by the reader and is only valid until the next Read, see Reuse for its byte slices.
func (t *Reader) Read() (Frame, error) {
	if _, err := io.ReadFull(t.r, t.header[:]); err != nil {
		return nil, err
	}

	n := binary.BigEndian.Uint32(t.header[1:])
	if n > t.max {
		return nil, fmt.Errorf("%w: payload of %d bytes exceeds %d", ErrTooLarge, n, t.max)
	}

	var payload []byte
	if t.reuse {
		if uint32(cap(t.buf)) < n {
			t.buf = make([]byte, n)
		}
		payload = t.buf[:n]
	} else {
		payload = make([]byte, n)
	}

	if _, err := io.ReadFull(t.r, payload); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}

	op := Opcode(t.header[0])
	d := decoder{b: payload}
	var (
		f   Frame
		err error
	)
	// concrete calls keep the decoder off the heap.
	switch op {
	case OpPub:
		t.frames.pub = Pub{}
		f, err = &t.frames.pub, t.frames.pub.decode(&d)
	case OpSub:
		t.frames.sub = Sub{}
		f, err = &t.frames.sub, t.frames.sub.decode(&d)
	case OpMsg:
		t.frames.msg = Msg{}
		f, err = &t.frames.msg, t.frames.msg.decode(&d)
	case OpAck:
		t.frames.ack = Ack{}
		f, err = &t.frames.ack, t.frames.ack.decode(&d)
	case OpCreate:
		t.frames.create = Create{}
		f, err = &t.frames.create, t.frames.create.decode(&d)
	case OpDelete:
		t.frames.delete = Delete{}
		f, err = &t.frames.delete, t.frames.delete.decode(&d)
	case OpReplace:
		t.frames.replace = Replace{}
		f, err = &t.frames.replace, t.frames.replace.decode(&d)
	case OpOK:
		t.frames.ok = OK{}
		f, err = &t.frames.ok, t.frames.ok.decode(&d)
	case OpErr:
		t.frames.err = Err{}
		f, err = &t.frames.err, t.frames.err.decode(&d)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownOpcode, op)
	}

	if err = decoded(op, &d, err); err != nil {
		return nil, err
	}

	return f, nil
}
