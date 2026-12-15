package pack

import (
	"errors"
	"io"
)

/*
Decompress takes `input` as given `offset` from `io.SeekStart` and up until `size`,
then follows the steps of the algorithm below to decompress the data
and finally appending at the end of `output` the decompressed result.

Used by extract command to read entries from archive.
  - input is archive
  - output is new file

Algorithm for decompression works in this way:

	TODO
*/
func Decompress(input io.ReadSeeker, output io.WriteSeeker, offset int64, size int64) error {
	if offset < 0 || size < 0 {
		return errors.New("pack.Decompress(): invalid offset or size arguments")
	}
	if _, err := output.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	if _, err := input.Seek(offset, io.SeekStart); err != nil {
		return err
	}

	buf := make([]byte, MaxMoveChunkSize)
	for running := true; running && size > 0; {
		chunkSize := min(size, MaxMoveChunkSize) // since currently it acts as Move operation
		size -= chunkSize
		n, err := input.Read(buf[:chunkSize])
		if err != nil {
			running = false
			if !errors.Is(err, io.EOF) {
				return err
			}
		}
		if _, err = output.Write(buf[:n]); err != nil {
			return err
		}
	}
	return nil
}
