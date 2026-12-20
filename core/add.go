package core

import (
	"io"

	"github.com/TrueHopolok/fah/core/pack"
)

type EntryOptions struct {
	File io.ReadSeeker
	Name string

	// Accepts both file extension and path
	// since in any way the value is transformed
	// to file extension inside.
	Extension string
}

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
func (a *Archive) Add(entry EntryOptions) error {
	// Check existence
	if a.index.Exist(entry.Name) {
		return ErrorAlreadyExist
	}

	// Get entry info, compress it and append to archive
	entryPos, entrySize, err := pack.Compress(entry.File, a.file, pack.GetFileType(entry.Extension))
	if err != nil {
		return err
	}
	if err = a.file.Sync(); err != nil {
		return err
	}

	// Update index with new entry
	if err = a.index.Add(entry.Name, entryPos, entrySize); err != nil {
		return err
	}

	// Update footer and header
	if err = a.writeFooter(); err != nil {
		return err
	}
	if err = a.writeHeader(); err != nil {
		return err
	}
	return nil
}
