package deltatransform

import (
	"bytes"
	"errors"
	"io"
)

const DeltaLookup = 3

var (
	ErrBothNil   = errors.New("NewDeltaTransform(): both in and out are nil")
	ErrBothExist = errors.New("NewDeltaTransform(): both in and out are not nil")

	ErrNoOut = errors.New("Write(): out is nil")
	ErrNoIn  = errors.New("Read(): in is nil")
)

type DeltaTransform struct {
	in   io.Reader
	out  io.Writer
	prev []byte
	pos  int
}

func NewDeltaTransform(in io.Reader, out io.Writer) (*DeltaTransform, error) {
	if in == nil && out == nil {
		return nil, ErrBothNil
	}
	if in != nil && out != nil {
		return nil, ErrBothExist
	}
	return &DeltaTransform{
		in:   in,
		out:  out,
		prev: bytes.Repeat([]byte{0}, DeltaLookup),
		pos:  0,
	}, nil
}

func (e *DeltaTransform) Write(p []byte) (n int, err error) {
	if e.out == nil {
		return 0, ErrNoOut
	}
	startPrev := e.prev
	startPos := e.pos
	buf := make([]byte, len(p))
	for i := range p {
		buf[i] = p[i] - e.prev[e.pos]
		e.prev[e.pos] = p[i]
		e.pos = (e.pos + 1) % DeltaLookup
	}
	n, err = e.out.Write(buf)
	if err != nil {
		e.prev = startPrev
		e.pos = (startPos + n) % DeltaLookup
		for k, l := n, DeltaLookup; k > 0 && l > 0; k, l = k-1, l-1 {
			e.prev[e.pos] = p[k-1]
			e.pos = (e.pos - 1 + DeltaLookup) % DeltaLookup
		}
	}
	return n, err
}

func (e *DeltaTransform) Read(p []byte) (n int, err error) {
	if e.in == nil {
		return 0, ErrNoIn
	}
	n, err = e.in.Read(p)
	for i := range n {
		p[i] = p[i] + e.prev[e.pos]
		e.prev[e.pos] = p[i]
		e.pos = (e.pos + 1) % DeltaLookup
	}
	return n, err
}
