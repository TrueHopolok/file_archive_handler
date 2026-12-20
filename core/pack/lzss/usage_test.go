package lzss_test

import (
	"bytes"
	"crypto/rand"
	"io"
	"testing"

	"github.com/TrueHopolok/fah/core/pack/lzss"
)

func roundTrip(t *testing.T, in []byte) {
	var enc bytes.Buffer
	if _, err := lzss.NewLZSSEncoder(&enc).Write(in); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(lzss.NewLZSSDecoder(&enc))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(in, out) {
		t.Fatalf("mismatch: len in=%d out=%d", len(in), len(out))
	}
}

func TestRoundTrip(t *testing.T) {
	rnd := make([]byte, 200_000)
	rand.Read(rnd)
	text := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 5000)

	cases := [][]byte{
		{}, []byte("a"), []byte("ab"), []byte("abc"), []byte("abcabcabc"),
		bytes.Repeat([]byte{0}, 100_000), // long runs, overlapping matches
		rnd,                              // incompressible, > 64 KB (window trim)
		text,                             // > 4 KB (bufio boundary)
	}
	for n := 0; n <= 20; n++ { // short final groups
		cases = append(cases, text[:n])
	}
	// file, err := os.Open("test.bmp")
	// if err != nil {
	// 	t.Fatalf("error: %s", err)
	// }
	// defer file.Close()
	// buf, err := io.ReadAll(file)
	// if err != nil {
	// 	t.Fatalf("error: %s", err)
	// }
	// cases = append(cases, buf)
	for _, c := range cases {
		roundTrip(t, c)
	}
}

// TODO: add split payload test
