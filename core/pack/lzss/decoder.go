package lzss

import (
	"bufio"
	"errors"
	"io"
)

var ErrCorrupt = errors.New("lzss: corrupt input")

type LZSSDecoder struct {
	in      *bufio.Reader
	idx     int
	pending []byte
}

func NewLZSSDecoder(in io.Reader) *LZSSDecoder {
	return &LZSSDecoder{
		in:      bufio.NewReader(in),
		idx:     0,
		pending: make([]byte, 0),
	}
}

func (d *LZSSDecoder) Read(p []byte) (n int, err error) {
	for n < len(p) {
		if len(d.pending) == d.idx {
			err = d.Load()
			if err != nil {
				return n, err
			}
		}
		copied := copy(p[n:], d.pending[d.idx:])
		d.idx += copied
		n += copied
		if d.idx >= 2*LZSSWindowSize {
			d.pending = d.pending[LZSSWindowSize:]
			d.idx -= LZSSWindowSize
		}
	}
	return n, nil
}

func (d *LZSSDecoder) Load() error {
	flag, err := d.in.ReadByte()
	if err != nil {
		return err
	}

	for clean := 7; clean >= 0; clean-- {
		if flag&(1<<clean) == 0 {
			b, err := d.in.ReadByte()
			if err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
			d.pending = append(d.pending, b)
			continue
		}
		var m [3]byte
		_, err = io.ReadFull(d.in, m[:])
		if err != nil {
			return err
		}
		offset := ((int(m[0]) << 7) | (int(m[1]) >> 1)) + 1
		length := ((int(m[1]&1) << 8) | int(m[2]))
		k := len(d.pending) - offset
		if k < 0 {
			return ErrCorrupt
		}
		for j := k; j < k+length; j++ {
			d.pending = append(d.pending, d.pending[j])
		}
	}
	return nil
}
