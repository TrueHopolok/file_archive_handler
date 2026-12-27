package core

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

const archiveName = "test.fah"

func TestCreate(t *testing.T) {
	// Create empty archive
	archivePath := filepath.Join(t.TempDir(), archiveName)
	err := Create(archivePath)
	if err != nil {
		t.Fatalf("fail on %s creation:\n%s", archivePath, err)
	}

	// Check archive contents
	file, err := os.Open(archivePath)
	if err != nil {
		t.Fatalf("fail on %s opening:\n%s", archivePath, err)
	}
	output, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("fail on %s reading:\n%s", archivePath, err)
	}
	err = file.Close()
	if err != nil {
		t.Fatalf("fail on %s closing: %s", archivePath, err)
	}
	if !bytes.Equal(output, emptyHeader) {
		t.Fatalf("fail on %s checking:\narchive contents differ", archivePath)
	}

	// Block duplicate archive creation
	err = Create(archivePath)
	if err == nil || !errors.Is(err, os.ErrExist) {
		t.Fatalf("fail on %s duplicate:\n%s", archivePath, err)
	}
}
