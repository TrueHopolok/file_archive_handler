package byteio

import (
	"errors"
	"io"
)

// Writes and seeks from data given by the `Write` method
type WriteSeeker struct {
	buf []byte
	pos int64
}

// NewWriteSeeker wills buffer with given data
// Used to reutilize []byte repeatedly
func NewWriteSeeker(data []byte) *WriteSeeker {
	return &WriteSeeker{
		buf: data,
		pos: 0,
	}
}

func (w *WriteSeeker) Write(data []byte) (int, error) {
	w.buf = append(w.buf[:w.pos], data...)
	w.pos = int64(len(w.buf))
	return len(data), nil
}

func (w *WriteSeeker) Seek(offset int64, whence int) (int64, error) {
	if offset < 0 || int64(len(w.buf)) < offset {
		return 0, errors.New("byteslice.Writer: invalid offset")
	}
	switch whence {
	case io.SeekStart:
		w.pos = offset
		return offset, nil
	case io.SeekCurrent:
		w.pos += offset
		return offset, nil
	case io.SeekEnd:
		w.pos = int64(len(w.buf)) - offset
		return w.pos, nil
	default:
		return 0, errors.New("byteslice.Writer: invalid whence")
	}
}

func (w *WriteSeeker) Bytes() []byte {
	return w.buf
}
