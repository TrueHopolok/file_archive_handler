package core

import (
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

const FilesAmountTesting = 100

// GetArchivePath returns a valid path for creating an archive
func GetArchivePath(t *testing.T) string {
	const TestArchiveName = "test.fah"
	return filepath.Join(t.TempDir(), TestArchiveName)
}

// GetFilePath returns a valid path for creating a new file
func GetFilePath(t *testing.T) string {
	const TestFileName = "test.file"
	fileName := generateTmpFileName(TestFileName)
	return filepath.Join(t.TempDir(), fileName)
}

// COpenArchive creates and then opens a new empty archive
func CreateOpenArchive(t *testing.T) *Archive {
	archivePath := GetArchivePath(t)
	err := Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := Open(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

// CreateOpenFile creates a new file and fills with given `data`.
// Returns a file for read as `io.ReadWriteSeeker` by opening the file with `os.O_RDWR`.
func CreateOpenFile(t *testing.T, data []byte) *os.File {
	filePath := GetFilePath(t)
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Write(data)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		t.Fatal(err)
	}
	err = file.Sync()
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// CheckCloseError used for any archive or file closing like this:
//
//	defer func() {
//		CheckCloseError(t, stream.Close())
//	}()
func CheckCloseError(t *testing.T, err error) {
	if err != nil {
		t.Fatal(err)
	}
}

// CheckEntryExistence used to check whether or not entry exists in the archive
func (a *Archive) CheckEntryExistence(t *testing.T, entryName string) bool {
	return a.index.Exist(entryName)
}

func GetTestData(t *testing.T) []byte {
	const MaxFileSize = 200_000 // 200 KB
	const MinFileSize = 1_000   // 1 KB
	data := make([]byte, rand.Int()%(MaxFileSize-MinFileSize)+MinFileSize)
	for i := range len(data) {
		data[i] = byte(rand.Int())
	}
	return data
}
