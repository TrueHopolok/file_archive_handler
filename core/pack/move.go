package pack

import (
	"errors"
	"io"
)

const MaxMoveChunkSize = 256 * 1024 // 256 KB

/*
Move takes `input`, seeks `offset` from `io.SeekStart`, reads `size` in chunks with size up to `MaxMoveChunkSize`
and appends the chunk at the end of `output`.

Used in compact command to move an entry block from old archive into the new temporary one by appending block at the end of archive.
  - input is old archive
  - output is new temporary archive
*/
func Move(input io.ReadSeeker, output io.WriteSeeker, offset int64, size int64) error {
	if offset < 0 || size < 0 {
		return errors.New("pack.Move(): invalid offset or size arguments")
	}
	if _, err := output.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	if _, err := input.Seek(offset, io.SeekStart); err != nil {
		return err
	}

	buf := make([]byte, MaxMoveChunkSize)
	for running := true; running && size > 0; {
		chunkSize := min(size, MaxMoveChunkSize)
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
