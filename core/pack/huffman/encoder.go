package huffman

import (
	"fah/core/pack/packconst"
	"fmt"
	"io"
)

type StaticHuffmanEncoder struct {
	out io.Writer
	buf []byte
}

func New(out io.Writer) *StaticHuffmanEncoder {
	return &StaticHuffmanEncoder{
		out: out,
		buf: make([]byte, 0, packconst.MaxTransformChunkSize),
	}
}

func (e *StaticHuffmanEncoder) Write(p []byte) (n int, err error) {
	const maxSize = packconst.MaxTransformChunkSize

	fmt.Printf("%-4s=%d\n", "p", len(p))
	for len(p) > 0 {
		e.buf = append(e.buf, p[:min(len(p), maxSize-len(e.buf))]...)
		p = p[min(len(p), maxSize-len(e.buf)):]
		if len(e.buf) == maxSize {
			wrote, err := e.Flush()
			n += wrote
			if err != nil {
				return n, err
			}
		}
	}

	return n, nil
}

func (e *StaticHuffmanEncoder) Flush() (n int, err error) {
	freq := make(map[byte]int)
	for _, b := range e.buf {
		freq[b]++
	}

	fmt.Printf("%-4s=%d\n", "e", len(e.buf))

	tree := buildHuffmanTree(freq)
	codes := buildCodesMap(tree)

	output := make([]byte, 256, packconst.MaxTransformChunkSize)
	for b := range 256 {
		output[b] = 0
	}
	for b, c := range codes {
		output[b] = byte(c.size)
	}

	cur := byte(0)
	clean := 8
	for _, b := range e.buf {
		c := codes[b]
		for i := range c.size {
			bit := byte((c.code[i/8] >> (7 - i%8)) & 1)
			clean--
			cur |= bit << clean
			if clean == 0 {
				output = append(output, cur)
				cur = 0x00
				clean = 8
			}
		}
	}
	if clean != 8 {
		output = append(output, cur)
	}

	e.buf = e.buf[:0]
	fmt.Printf("%-4s=%d\n", "o", len(output))
	return e.out.Write(output)
}
