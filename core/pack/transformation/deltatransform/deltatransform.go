package deltatransform

import (
	"errors"
	"io"
)

var (
	ErrBothNil   = errors.New("NewDeltaTransform(): both in and out are nil")
	ErrBothExist = errors.New("NewDeltaTransform(): both in and out are not nil")

	ErrNoOut = errors.New("Write(): out is nil")
	ErrNoIn  = errors.New("Read(): in is nil")
)

type DeltaTransform struct {
	in   io.Reader
	out  io.Writer
	prev byte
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
		prev: 0,
	}, nil
}

func (e *DeltaTransform) Write(p []byte) (n int, err error) {
	if e.out == nil {
		return 0, ErrNoOut
	}
	start := e.prev
	buf := make([]byte, len(p))
	for i := range p {
		buf[i] = p[i] - e.prev
		e.prev = p[i]
	}
	n, err = e.out.Write(buf)
	if err != nil {
		if n > 0 {
			e.prev = p[n-1]
		} else {
			e.prev = start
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
		p[i] = p[i] + e.prev
		e.prev = p[i]
	}
	return n, err
}
