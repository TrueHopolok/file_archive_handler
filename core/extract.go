package core

import (
	"fah/core/archive"
	"io"
)

/*
Extract returns uncompressed file contents.

Steps:
 1. Read the `header` to get `index` position.
 2. Read the `footer` to load `index`.
 3. Check `entryName` existance in the archive (if does not exist returns an error).
 4. Read the `entryBlob`, uncomporess it and write it into the `output`.
*/
func Extract(archive *archive.Archive, output io.Writer, entryName string) error {
	return nil
}
