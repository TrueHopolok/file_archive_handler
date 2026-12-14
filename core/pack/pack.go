package pack

import (
	"errors"
	"io"
	"os"
)

func Move(input io.ReadSeeker, pos int64, size int64, output io.Writer) error {
	if _, err := input.Seek(pos, io.SeekStart); err != nil {
		return err
	}
	buf := make([]byte, size)
	if _, err := input.Read(buf); err != nil {
		return err
	}
	if _, err := output.Write(buf); err != nil {
		return err
	}
	return nil
}

func Compress(input io.Reader, archive io.WriteSeeker) error {
	inputFile, ok := input.(*os.File)
	if !ok {
		return errors.New("input is not a file")
	}
	inputInfo, err := inputFile.Stat()
	if err != nil {
		return err
	}
	buf := make([]byte, inputInfo.Size())
	if _, err = inputFile.Read(buf); err != nil {
		return err
	}
	if _, err = archive.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	if _, err = archive.Write(buf); err != nil {
		return err
	}
	return nil
}

func Decompress(output io.Writer, archive io.ReadSeeker, offset int64, size int64) error {
	buf := make([]byte, size)
	if _, err := archive.Seek(offset, io.SeekStart); err != nil {
		return err
	}
	if _, err := archive.Read(buf); err != nil {
		return err
	}
	if _, err := output.Write(buf); err != nil {
		return err
	}
	return nil
}
