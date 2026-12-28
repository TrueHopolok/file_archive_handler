package byteio_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/TrueHopolok/fah/core/byteio"
)

type testCaseWriteSeeker struct {
	name  string
	input [][]byte
}

var testsWriteSeeker []testCaseWriteSeeker = []testCaseWriteSeeker{
	{
		name:  "empty",
		input: [][]byte{},
	},
	{
		name: "single_small",
		input: [][]byte{
			[]byte("hello world!"),
		},
	},
	{
		name: "single_large",
		input: [][]byte{
			bytes.Repeat([]byte{1, 2, 3, 4}, 20_000),
		},
	},
	{
		name: "multiple_small",
		input: [][]byte{
			[]byte("hello world!\n"),
			[]byte("hello world!\n"),
			[]byte("hello world!\n"),
			[]byte("hello world!\n"),
		},
	},
	{
		name: "multiple_large",
		input: [][]byte{
			bytes.Repeat([]byte{1, 2, 3, 4}, 20_000),
			bytes.Repeat([]byte{1, 2, 3, 4}, 20_000),
			bytes.Repeat([]byte{1, 2, 3, 4}, 20_000),
			bytes.Repeat([]byte{1, 2, 3, 4}, 20_000),
		},
	},
}

func TestWriter(t *testing.T) {
	for _, tc := range testsWriteSeeker {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := byteio.WriteSeeker{}
			var want []byte
			for _, ti := range tc.input {
				_, err := w.Write(ti)
				if err != nil {
					t.Fatalf("test: %s\ngot write err: %s", t.Name(), err)
				}
				want = append(want, ti...)
			}
			if !bytes.Equal(w.Bytes(), want) {
				t.Fatalf("test: %s\nwrites results differ", t.Name())
			}
			offset, err := w.Seek(0, io.SeekEnd)
			if err != nil {
				t.Fatalf("test: %s\ngot seek end err: %s", t.Name(), err)
			}
			if offset != int64(len(want)) {
				t.Fatalf("test: %s\nend offsets differ", t.Name())
			}
			offset, err = w.Seek(0, io.SeekStart)
			if err != nil {
				t.Fatalf("test: %s\ngot seek start err: %s", t.Name(), err)
			}
			if offset != 0 {
				t.Fatalf("test: %s\nstart offsets differ", t.Name())
			}
			for _, ti := range tc.input {
				_, err := w.Write(ti)
				if err != nil {
					t.Fatalf("test: %s\ngot overwrite err: %s", t.Name(), err)
				}
			}
			if !bytes.Equal(w.Bytes(), want) {
				t.Fatalf("test: %s\noverwrites results differ", t.Name())
			}
		})
	}
}
