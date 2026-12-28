package pack_test

import (
	"bytes"
	"testing"

	"github.com/TrueHopolok/fah/core/byteio"
	"github.com/TrueHopolok/fah/core/pack"
)

func roundTrip(t *testing.T, input []byte, startOffset int64, endOffset int64) {
	reader := byteio.NewReadSeeker(input)
	writer := &byteio.WriteSeeker{}
	normalizedOffset := int64(len(input)) - endOffset
	err := pack.Move(reader, writer, startOffset, normalizedOffset-startOffset)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(input[startOffset:normalizedOffset], writer.Bytes()) {
		t.Fatalf("mismatch; len(input)=%d len(writer)=%d", len(input[startOffset:normalizedOffset]), len(writer.Bytes()))
	}
}

func TestMoveRoundTrip(t *testing.T) {
	cases := [][]byte{
		[]byte("Hello world!"),
		bytes.Repeat([]byte("abcdefg"), 400_000),
	}
	for _, c := range cases {
		roundTrip(t, c, 0, 0)
		if len(c) >= 4 {
			roundTrip(t, c, int64(len(c)/4), int64(len(c)/4))
		}
	}
}
