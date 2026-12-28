package byteio_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/TrueHopolok/fah/core/byteio"
)

type testCaseReadSeeker struct {
	name  string
	input []byte
}

var testsReadSeeker = []testCaseReadSeeker{}

func TestReader(t *testing.T) {
	for _, tc := range testsReadSeeker {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := byteio.NewReadSeeker(tc.input)
			inputSize := len(tc.input)

			buf := make([]byte, inputSize)
			_, err := r.Read(buf)
			if err != nil {
				t.Fatalf("test: %s\ngot read err: %s", t.Name(), err)
			}
			if !bytes.Equal(buf, tc.input) {
				t.Fatalf("test: %s\nreads results differ", t.Name())
			}

			offset, err := r.Seek(0, io.SeekEnd)
			if err != nil {
				t.Fatalf("test: %s\ngot seek end err: %s", t.Name(), err)
			}
			if offset != int64(len(tc.input)) {
				t.Fatalf("test: %s\nend offsets differ", t.Name())
			}
			offset, err = r.Seek(0, io.SeekStart)
			if err != nil {
				t.Fatalf("test: %s\ngot seek start err: %s", t.Name(), err)
			}
			if offset != 0 {
				t.Fatalf("test: %s\nstart offsets differ", t.Name())
			}
			_, err = r.Read(buf)
			if err != nil {
				t.Fatalf("test: %s\ngot reread err: %s", t.Name(), err)
			}
			if !bytes.Equal(buf, tc.input) {
				t.Fatalf("test: %s\nrereads results differ", t.Name())
			}
		})
	}
}
