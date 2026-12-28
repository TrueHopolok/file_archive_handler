package huffman_test

import (
	"bytes"
	"crypto/rand"
	"io"
	"testing"

	"github.com/TrueHopolok/fah/core/pack/huffman"
)

func roundTrip(t *testing.T, in []byte) {
	var buf bytes.Buffer
	enc := huffman.NewHuffmanEncoder(&buf)
	if _, err := enc.Write(in); err != nil {
		t.Fatal(err)
	}
	if _, err := enc.Flush(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(huffman.NewHuffmanDecoder(&buf))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(in, out) {
		t.Fatalf("mismatch: len in=%d out=%d", len(in), len(out))
	}
}

func TestRoundTrip(t *testing.T) {
	// single 8kb (> 4kb bufio)
	single8 := bytes.Repeat([]byte{0}, 8_000)

	// single 200kb (> 32kb LZSSWindow)
	single200 := bytes.Repeat([]byte{0}, 200_000)

	// abcd 8kb (> 4kb bufio)
	abcd8 := bytes.Repeat([]byte("abcd"), 2_000) // 4 * 2kb = 8kb

	// abcd 200kb (> 32kb LZSSWindow)
	abcd200 := bytes.Repeat([]byte("abcd"), 50_000) // 4 * 50kb = 200kb

	// rand 8kb (> 4kb bufio)
	rnd8 := make([]byte, 8_000)
	rand.Read(rnd8)

	// rand 200kb (> 32kb LZSSWindow)
	rnd200 := make([]byte, 200_000)
	rand.Read(rnd200)

	cases := [][]byte{
		// few small cases
		{}, []byte("a"), []byte("ab"), []byte("abc"), []byte("abc_abc_abc"),

		// big cases
		single8,
		single200,
		abcd8,
		abcd200,
		rnd8,
		rnd200,
	}
	for _, c := range cases {
		roundTrip(t, c)
	}
}
