package huffman

import (
	"fmt"
	"io"
)

type HuffmanDecoder struct {
	in      io.Reader
	pending []byte
}

func NewHuffmanDecoder(in io.Reader) *HuffmanDecoder {
	return &HuffmanDecoder{
		in:      in,
		pending: make([]byte, 0),
	}
}

func (d *HuffmanDecoder) Read(p []byte) (n int, err error) {
	for n < len(p) {
		if len(d.pending) == 0 {
			_, err = d.Load()
			fmt.Println("loaded")
			if err != nil {
				return n, err
			}
		}
		copied := copy(p[n:], d.pending)
		d.pending = d.pending[copied:]
		n += copied
	}
	return n, nil
}

func (d *HuffmanDecoder) Load() (n int, err error) {
	buf := make([]byte, 256+4)
	if n, err = d.in.Read(buf); err != nil {
		return n, err
	}
	lengths := make(map[byte]int)
	for b := range 256 {
		f := buf[b]
		if f <= 0 {
			continue
		}
		lengths[byte(b)] = int(f)
	}
	tree := buildHuffmanTree(lengths, true)
	fmt.Println(lengths)
	size := 0
	for i := range 4 {
		size |= int(buf[256+i]) << (8 * (3 - i))
	}
	buf = make([]byte, (size+7)/8)
	k, err := d.in.Read(buf)
	n += k
	if err != nil {
		return n, err
	}

	d.pending = d.pending[:0]
	cur := tree
	for _, b := range buf {
		for i := range 8 {
			size--
			if b>>(7-i)&1 != 0 {
				cur = cur.right
			} else {
				cur = cur.left
			}
			if cur.left == nil && cur.right == nil {
				d.pending = append(d.pending, cur.lead)
				cur = tree
			}
			if size <= 0 {
				break
			}
		}
		if size <= 0 {
			break
		}
	}

	return n, nil
}
