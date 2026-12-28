package byteio

import (
	"errors"
	"io"
)

// Reads and seeks from data given on creation
type ReadSeeker struct {
	buf []byte
	pos int64
}

func NewReadSeeker(data []byte) *ReadSeeker {
	return &ReadSeeker{
		buf: data,
		pos: 0,
	}
}

func (r *ReadSeeker) Read(data []byte) (int, error) {
	n := 0
	d := len(data)
	b := int64(len(r.buf))
	for n < d && r.pos < b {
		data[n] = r.buf[r.pos]
		n++
		r.pos++
	}
	if n != d {
		return n, io.EOF
	}
	return n, nil
}

func (w *ReadSeeker) Seek(offset int64, whence int) (int64, error) {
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
