package core

import (
	"fah/core/pack"
	"io"
)

/*
Add inserts given file into archive.

Steps:
 1. Check `entry` existence in the archive (if exists returns an error).
 2. Compress given `entry` into a `blob`.
 3. Update `index` with `entry`.
 4. Append archive with `blob`.
 5. Append archive with updated `index`.
 6. Update the `header` to point to a new `index`.
*/
func (archive *Archive) Add(entryFile io.Reader, entryName string) error {
	// Check existence
	if archive.index.Exist(entryName) {
		return ErrorAlreadyExist
	}

	// Get entry info and compress it
	archiveInfo, err := archive.file.Stat()
	if err != nil {
		return err
	}
	entryPos := archiveInfo.Size()
	entryBlob, err := pack.Compress(entryFile)
	if err != nil {
		return err
	}
	entrySize := int64(len(entryBlob))

	// Update index with new entry
	if err = archive.index.Add(entryName, entryPos, entrySize); err != nil {
		return err
	}

	// Append entry blob
	if _, err = archive.file.WriteAt(entryBlob, entryPos); err != nil {
		return err
	}
	if err = archive.file.Sync(); err != nil {
		return err
	}

	// Update footer and header
	if err = archive.writeFooter(entryPos + entrySize); err != nil {
		return err
	}
	if err = archive.writeHeader(); err != nil {
		return err
	}
	return nil
}
