package eq

import "errors"

var (
	// ErrNotFound the topic or message does not exist.
	ErrNotFound = errors.New("not found")
	// ErrExists the topic already exists.
	ErrExists = errors.New("already exists")
	// ErrInvalid the request is malformed.
	ErrInvalid = errors.New("invalid")
	// ErrTopicClosed the topic was closed, deleted, or replaced while in use.
	ErrTopicClosed = errors.New("topic closed")
)
