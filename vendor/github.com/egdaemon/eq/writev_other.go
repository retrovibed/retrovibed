//go:build !linux

package eq

import "os"

// writevat writes the buffers contiguously at the offset of the file, one write per buffer.
func writevat(f *os.File, offset int64, bufs ...[]byte) error {
	for _, b := range bufs {
		if _, err := f.WriteAt(b, offset); err != nil {
			return err
		}
		offset += int64(len(b))
	}

	return nil
}
