package deltatransform_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/TrueHopolok/fah/core/pack/transformation/deltatransform"
)

func TestErrors(t *testing.T) {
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

func TestTransformation(t *testing.T) {
	buf := &bytes.Buffer{}

	want := bytes.Repeat([]byte{1, 2, 3, 4}, 100_000)
	got := make([]byte, len(want))

	writer, err := deltatransform.NewDeltaTransform(nil, buf)
	if err != nil {
		t.Fatalf("new(nil, buf): %s", err)
	}

	reader, err := deltatransform.NewDeltaTransform(buf, nil)
	if err != nil {
		t.Fatalf("new(buf, nil): %s", err)
	}

	_, err = writer.Write(want)
	if err != nil {
		t.Fatalf("writer.write(): %s", err)
	}

	_, err = reader.Read(got)
	if err != nil {
		t.Fatalf("reader.read(): %s", err)
	}

	if !bytes.Equal(want, got) {
		t.Fatalf("results differ")
	}
}
