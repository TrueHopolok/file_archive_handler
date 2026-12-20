package core

import (
	"io"

	"github.com/TrueHopolok/fah/core/pack"
)

/*
Extract returns uncompressed file contents.

Steps:
 1. Check `entryName` existence in the archive (if does not exist returns an error).
 2. Read the `entryBlob`, decompress it and write it into the `output`.
*/
func (a *Archive) Extract(output io.WriteSeeker, entryName string) error {
	pos, size, found := a.index.Extract(entryName)
	if !found {
		return ErrorNotFound
	}
	return pack.Decompress(a.file, output, pos, size)
}
