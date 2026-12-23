package deltatransform_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/TrueHopolok/fah/core/pack/transformation/deltatransform"
)

func TestExpectedErrors(t *testing.T) {
	in := &bytes.Buffer{}
	out := &bytes.Buffer{}

	_, err := deltatransform.NewDeltaTransform(in, out)
	if !errors.Is(err, deltatransform.ErrBothExist) {
		t.Fatalf("new(in, out): %s", err)
	}

	_, err = deltatransform.NewDeltaTransform(nil, nil)
	if !errors.Is(err, deltatransform.ErrBothNil) {
		t.Fatalf("new(nil, nil): %s", err)
	}

	writer, err := deltatransform.NewDeltaTransform(nil, out)
	if err != nil {
		t.Fatalf("new(nil, out): %s", err)
	}

	reader, err := deltatransform.NewDeltaTransform(in, nil)
	if err != nil {
		t.Fatalf("new(in, nil): %s", err)
	}

	_, err = writer.Read(nil)
	if !errors.Is(err, deltatransform.ErrNoIn) {
		t.Fatalf("writer.read(): %s", err)
	}

	_, err = reader.Write(nil)
	if !errors.Is(err, deltatransform.ErrNoOut) {
		t.Fatalf("reader.write(): %s", err)
	}
}

func TestHappyPaths(t *testing.T) {
	buf := &bytes.Buffer{}

	input := [][]byte{
		bytes.Repeat([]byte{1, 2, 4, 7}, 100_000),
		bytes.Repeat([]byte{7, 4, 2, 1}, 100_000),
		bytes.Repeat([]byte{1, 2, 1, 2}, 100_000),
		bytes.Repeat([]byte{0, 255, 0, 255}, 100_000),
	}

	writer, err := deltatransform.NewDeltaTransform(nil, buf)
	if err != nil {
		t.Fatalf("new(nil, buf): %s", err)
	}

	reader, err := deltatransform.NewDeltaTransform(buf, nil)
	if err != nil {
		t.Fatalf("new(buf, nil): %s", err)
	}

	for _, full := range input {
		parts := 4
		for part := range parts {
			size := len(full) / parts

			want := full[part*size : (part+1)*size]
			_, err = writer.Write(want)
			if err != nil {
				t.Fatalf("writer.write(): %s", err)
			}

			got := make([]byte, size)
			_, err = reader.Read(got)
			if err != nil {
				t.Fatalf("reader.read(): %s", err)
			}

			if !bytes.Equal(want, got) {
				t.Fatalf("results differ\nwant: %v\n got: %v", want, got)
			}
		}
	}
}

func TestBadPaths(t *testing.T) {
	input := bytes.Repeat([]byte{1, 2, 4, 7}, 100_000)

	buf := &bytes.Buffer{}
	writer, err := deltatransform.NewDeltaTransform(nil, buf)
	if err != nil {
		t.Fatalf("new(nil, buf): %s", err)
	}

	_, err = writer.Write(input)
	if err != nil {
		t.Fatalf("writer.write(): %s", err)
	}

	boom := errors.New("boom")
	encoded := buf.Bytes()
	src := iotest.DataErrReader(io.MultiReader(
		bytes.NewReader(encoded),
		iotest.ErrReader(boom),
	))

	reader, err := deltatransform.NewDeltaTransform(src, nil)
	if err != nil {
		t.Fatalf("new(src, nil): %s", err)
	}

	got, err := io.ReadAll(reader)
	if !errors.Is(err, boom) {
		t.Fatalf("unexpected error: %s", err)
	}
	if !bytes.Equal(input, got) {
		t.Fatalf("results differ\nwant: %v\n got: %v", input, got)
	}
}
