package core

import (
	"io"
)

/*
Extract returns uncompressed file contents.

Steps:
 1. Check `entryName` existence in the archive (if does not exist returns an error).
 2. Read the `entryBlob`, decompress it and write it into the `output`.
*/
func (a *Archive) Extract(output io.Writer, entryName string) error {
	// Check existence
	if !a.index.Exist(entryName) {
		return ErrorNotFound
	}

	return ErrorTODO
}
