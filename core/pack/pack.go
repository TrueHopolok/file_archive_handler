package pack

import (
	"errors"
	"io"
	"os"
)

func Compress(reader io.Reader) ([]byte, error) {
	file, ok := reader.(*os.File)
	if !ok {
		return nil, errors.New("packing not a file")
	}
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	buf := make([]byte, info.Size())
	_, err = file.Read(buf)
	if err != nil {
		return nil, err
	}
	return buf, nil
}
