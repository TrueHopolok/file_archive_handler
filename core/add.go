package core

import (
	"fah/core/archive"
	"io"
)

/*
Add inserts given file into archive.

Steps:
 1. Read the `header` to get `index` position.
 2. Read the `footer` to load `index`.
 3. Check `entry` existance in the archive (if exists returns an error).
 4. Compress given `entry` into a `blob`.
 5. Append archive with `blob`.
 6. Update `index` with `entry`.
 7. Append archive with updated `index`.
 8. Update the `header` to point to a new `index`.
*/
func Add(archive *archive.Archive, entryFile io.Reader, entryName string) error {
	return nil
}
