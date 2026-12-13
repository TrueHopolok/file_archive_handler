package pack

import (
	"errors"
	"io"
	"os"
)

func Compress(input io.Reader, archive io.Writer) error {
	inputFile, ok := input.(*os.File)
	if !ok {
		return errors.New("input is not a file")
	}
	archiveFile, ok := archive.(*os.File)
	if !ok {
		return errors.New("archive is not a file")
	}
	inputInfo, err := inputFile.Stat()
	if err != nil {
		return err
	}
	buf := make([]byte, inputInfo.Size())
	if _, err = inputFile.Read(buf); err != nil {
		return err
	}
	if _, err = archiveFile.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	if _, err = archiveFile.Write(buf); err != nil {
		return err
	}
	return nil
}

func Decompress(output io.Writer, archive io.Writer, offset int64, size int64) error {
	return errors.New("TODO")
}
