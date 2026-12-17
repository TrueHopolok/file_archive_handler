package pack

import (
	"errors"
	"fah/core/pack/packconst"
	"io"
)

/*
Move takes `input`, seeks `offset` from `io.SeekStart`, reads `size` in chunks with size up to `packconst.MaxMoveChunkSize`
and appends the chunks at the end of `output`.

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

	buf := make([]byte, packconst.MaxMoveChunkSize)
	for running := true; running && size > 0; {
		chunkSize := min(size, packconst.MaxMoveChunkSize)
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
