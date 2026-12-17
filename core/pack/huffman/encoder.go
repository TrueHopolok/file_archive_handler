package huffman

import (
	"fah/core/pack/packconst"
	"fmt"
	"io"
)

type HuffmanEncoder struct {
	out io.Writer
	buf []byte
}

func NewHuffmanEncoder(out io.Writer) *HuffmanEncoder {
	return &HuffmanEncoder{
		out: out,
		buf: make([]byte, 0, packconst.MaxTransformChunkSize),
	}
}

func (e *HuffmanEncoder) Write(p []byte) (n int, err error) {
	const maxSize = packconst.MaxTransformChunkSize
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

func (e *HuffmanEncoder) Flush() (n int, err error) {
	freq := make(map[byte]int)
	for _, b := range e.buf {
		freq[b]++
	}

	tree := buildHuffmanTree(freq, false)
	codes := buildCodesMap(tree)
	fmt.Println(codes)

	output := make([]byte, 256+4, packconst.MaxTransformChunkSize)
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
	size := (len(output)-256-4)*8 + (8 - clean)
	if clean != 8 {
		output = append(output, cur)
	}
	for i := range 4 {
		output[256+i] = byte(size >> (8 * (3 - i)))
	}

	e.buf = e.buf[:0]
	return e.out.Write(output)
}
