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

func GetArchivePath(t *testing.T) string {
	return filepath.Join(t.TempDir(), archiveName)
}

func TestCreate(t *testing.T) {
	// Create empty archive
	archivePath := GetArchivePath(t)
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

func TestOpenClose(t *testing.T) {
	// Check non existing
	archivePath := GetArchivePath(t)
	_, err := Open(archivePath)
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fail on %s opening:\n%s", archivePath, err)
	}

	// Normal creation
	err = Create(archivePath)
	if err != nil {
		t.Fatalf("fail on %s creation:\n%s", archivePath, err)
	}

	// Normal opening
	a, err := Open(archivePath)
	if err != nil {
		t.Fatalf("fail on %s opening:\n%s", archivePath, err)
	}

	// Check if empty archive opened and wasn't corrupted
	output, err := io.ReadAll(a.file)
	if err != nil {
		t.Fatalf("fail on %s reading:\n%s", archivePath, err)
	}
	if !bytes.Equal(output, emptyHeader) {
		t.Fatalf("fail on %s checking:\narchive contents differ", archivePath)
	}

	// Check closing
	err = a.Close()
	if err != nil {
		t.Fatalf("fail on %s closing:\n%s", archivePath, err)
	}
}
