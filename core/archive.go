package core

import (
	"os"

	"github.com/TrueHopolok/fah/core/index"
)

// Archive is a wrapper structure for a os.File to be passed as an argument in `core` package.
type Archive struct {
	file *os.File

	isFlagSecond bool // the origin of `footerOffset` and `footerSize`
	footerOffset int64
	footerSize   int64
	usedSpace    int64 // how much space is actually being used

	index index.FilesIndex
}

// Create makes an archive file by given path with empty metadata.
//
// Will close the file automatically after creation, so no `*Archive` is returned.
func Create(archivePath string) error {
	file, err := os.OpenFile(archivePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	_, err = file.Write(emptyHeader)
	if err != nil {
		return err
	}
	return file.Close()
}

// Open returns a read and write archive to be used further.
//
// Must be followed by `Archive.Close()` as with regular file operations.
func Open(archivePath string) (*Archive, error) {
	file, err := os.OpenFile(archivePath, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	a := &Archive{file: file}
	a.setIndex()
	err = a.readHeader()
	if err != nil {
		return nil, err
	}
	err = a.readFooter()
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (a *Archive) Close() error {
	return a.file.Close()
}
