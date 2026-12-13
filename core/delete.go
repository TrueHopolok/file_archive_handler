package core

/*
Delete removes given entry from the archive.

Steps:
 1. Check `entryName` existence in the archive (if does not exist returns an error).
 2. Remove `entryName` from the `index`.
 3. Append archive with updated `index`.
 4. Update the `header` to point to a new `index`.
*/
func (archive *Archive) Delete(entryName string) error {
	// Check existence
	if !archive.index.Exist(entryName) {
		return ErrorNotFound
	}

	// Remove entry from index
	if err := archive.index.Delete(entryName); err != nil {
		return err
	}

	// Update footer and header
	if err := archive.writeFooter(archive.footerSize + archive.footerOffset); err != nil {
		return err
	}
	if err := archive.writeHeader(); err != nil {
		return err
	}
	return nil
}
