package pack

import (
	"io"
)

/*
Compress takes `input`, follows the steps of the algorithm below to compresses the data
and finally appending at the end of `output` the compressed result.
Returns offset and size of where `output` has written the result.

Used in add command to store new entries in compressed form in the archive.
  - input is new file
  - output is archive

Algorithm for compression works in this way:

	TODO
*/
func Compress(input io.ReadSeeker, output io.WriteSeeker) (offset int64, size int64, err error) {
	offset, err = output.Seek(0, io.SeekEnd)
	if err != nil {
		return
	}
	size, err = input.Seek(0, io.SeekEnd)
	if err != nil {
		return
	}
	_, err = input.Seek(0, io.SeekStart)
	if err != nil {
		return
	}
	buf := make([]byte, MaxMoveChunkSize)
	for leftSize := size; leftSize > 0; {
		chunkSize := min(leftSize, MaxMoveChunkSize) // since currently it acts as Move operation
		leftSize -= chunkSize
		if _, err = input.Read(buf[:chunkSize]); err != nil {
			return
		}
		if _, err = output.Write(buf[:chunkSize]); err != nil {
			return
		}
	}
	return
}
