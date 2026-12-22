package core

type DeleteEntryOptions struct {
	// EntryName is the key which should be deleted
	// alongside the file and entry itself.
	EntryName string

	// See `compact.go` and `CFlag*` constants
	CompactFlag int
}

/*
Delete removes given entry from the archive.

Returns error in case of failure and rate of the dead space divided by used space in the archive.

Steps:
 1. Check `entryName` existence in the archive (if does not exist returns an error).
 2. Remove `entryName` from the `index`.
 3. Append archive with updated `index`.
 4. Update the `header` to point to a new `index`.
*/
func (a *Archive) Delete(opts DeleteEntryOptions) (float64, error) {
	// Check existence
	if !a.index.Exist(opts.EntryName) {
		return 0, ErrorNotFound
	}

	// Remove entry from index
	entrySize, err := a.index.Delete(opts.EntryName)
	if err != nil {
		return 0, err
	}

	// Update footer and header
	a.usedSpace -= entrySize + a.footerSize
	if err := a.writeFooter(); err != nil {
		return 0, err
	}
	a.usedSpace += a.footerSize
	if err := a.writeHeader(); err != nil {
		return 0, err
	}

	// Check compact trigger
	totalSize := a.footerOffset + a.footerSize
	deadRate := 1.0 - float64(a.usedSpace)/float64(totalSize)
	if opts.CompactFlag == CFlagForceFast || (opts.CompactFlag == CFlagAutomaticCompact && deadRate <= 0.5) {
		return deadRate, nil
	}
	return 0, a.Compact()
}
