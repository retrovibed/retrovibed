package eq

import (
	"io"
	"os"

	"golang.org/x/sys/unix"
)

// writevat writes the buffers contiguously at the offset of the file with pwritev, without
// concatenating them.
func writevat(f *os.File, offset int64, bufs ...[]byte) error {
	rc, err := f.SyscallConn()
	if err != nil {
		return err
	}

	var werr error
	err = rc.Write(func(fd uintptr) bool {
		for {
			for len(bufs) > 0 && len(bufs[0]) == 0 {
				bufs = bufs[1:]
			}
			if len(bufs) == 0 {
				return true
			}

			n, err := unix.Pwritev(int(fd), bufs, offset)
			if err == unix.EINTR {
				continue
			}
			if err != nil {
				werr = err
				return true
			}
			if n == 0 {
				werr = io.ErrShortWrite
				return true
			}

			offset += int64(n)
			for n > 0 {
				if n < len(bufs[0]) {
					bufs[0] = bufs[0][n:]
					break
				}
				n -= len(bufs[0])
				bufs = bufs[1:]
			}
		}
	})
	if err != nil {
		return err
	}

	return werr
}
