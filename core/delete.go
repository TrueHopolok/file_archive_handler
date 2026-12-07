package core

import "fah/core/archive"

/*
Delete removes given entry from the archive.

Steps:
 1. Read the `header` to get `index` position.
 2. Read the `footer` to load `index`.
 3. Check `entryName` existance in the archive (if does not exist returns an error).
 4. Remove `entryName` from the `index`.
 5. Append archive with updated `index`.
 6. Update the `header` to point to a new `index`.
*/
func Delete(archive *archive.Archive, entryName string) error {
	return nil
}
