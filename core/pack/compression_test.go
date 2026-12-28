package pack_test

import (
	"bytes"
	"testing"

	"github.com/TrueHopolok/fah/core/byteio"
	"github.com/TrueHopolok/fah/core/pack"
)

var allFileTypes = []int{
	pack.FileTypeRegular,
	pack.FileTypeIndex,
	pack.FileTypeRaw,
	pack.FileTypeNumeric,
}

type testCase struct {
	name string

	// input is a data to be read and compressed
	input []byte

	// initial is starting state of the output
	// those bytes cannot be overwritten
	initial []byte

	// fileType expected type of an input
	// see `pack.FileType*`
	fileType int
}

var tests = []testCase{
	{
		name:    "EER",
		input:   []byte{},
		initial: []byte{},
	},

	{
		name:    "SER",
		input:   []byte("abcdefg"),
		initial: []byte{},
	},
	{
		name:    "SSR",
		input:   []byte("abcdefg"),
		initial: []byte("abcdefg"),
	},
	{
		name:    "SBR",
		input:   []byte("abcdefg"),
		initial: bytes.Repeat([]byte("Hello world!"), 200_000),
	},

	{
		name:    "BER",
		input:   bytes.Repeat([]byte("Hello world!"), 200_000),
		initial: []byte{},
	},
	{
		name:    "BSR",
		input:   bytes.Repeat([]byte("Hello world!"), 200_000),
		initial: []byte("abcdefg"),
	},
	{
		name:    "BBR",
		input:   bytes.Repeat([]byte("Hello world!"), 200_000),
		initial: bytes.Repeat([]byte("Hello world!"), 200_000),
	},
}

func compressionRoundTrip(t *testing.T, tc testCase) {
	readerCompress := byteio.NewReadSeeker(tc.input)
	writerCompress := byteio.NewWriteSeeker(tc.initial)

	offset, size, err := pack.Compress(readerCompress, writerCompress, tc.fileType)
	if err != nil {
		t.Fatal(err)
	}

	output := writerCompress.Bytes()
	readerDecompress := byteio.NewReadSeeker(output)
	writerDecompress := &byteio.WriteSeeker{}

	err = pack.Decompress(readerDecompress, writerDecompress, offset, size)
	if err != nil {
		t.Fatal(err)
	}

	got := writerDecompress.Bytes()
	if !bytes.Equal(tc.input, got) {
		t.Fatalf("mismatch; len(input)=%d len(got)=%d", len(tc.input), len(got))
	}
}

func TestCompressionRoundTrip(t *testing.T) {
	for _, tc := range tests {
		for _, fileType := range allFileTypes {
			tc.fileType = fileType
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				compressionRoundTrip(t, tc)
			})
		}
	}
}
