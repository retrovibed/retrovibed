package errorsx

import "io"

type errReader struct {
	error
}

func (t errReader) Read([]byte) (int, error) {
	return 0, t.error
}

// Reader returns an io.Reader that returns the provided error.
// useful for designing some apis.
func Reader(err error) io.Reader {
	return errReader{err}
}
