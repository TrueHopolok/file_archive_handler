package core

import (
	"io"

	"github.com/TrueHopolok/fah/core/pack"
)

type AddEntryOptions struct {
	FileStream io.ReadSeeker

	// EntryName is key under which file is stored.
	// FileName is ignored in the index searching.
	EntryName string

	// Accepts both file extension and path
	// since in any way the value is transformed
	// to file extension inside.
	FileName string

	// See `compact.go` and `CFlag*` constants
	CompactFlag int
}

/*
Add inserts given file into archive.

Returns error in case of failure and rate of the dead space divided by used space in the archive.

Steps:
 1. Check `entry` existence in the archive (if exists returns an error).
 2. Compress given `entry` into a `blob`.
 3. Update `index` with `entry`.
 4. Append archive with `blob`.
 5. Append archive with updated `index`.
 6. Update the `header` to point to a new `index`.
*/
func (a *Archive) Add(opts AddEntryOptions) (float64, error) {
	// Check existence
	if a.index.Exist(opts.EntryName) {
		return 0, ErrorAlreadyExist
	}

	// Get entry info, compress it and append to archive
	entryPos, entrySize, err := pack.Compress(
		opts.FileStream,
		a.file,
		pack.GetFileType(opts.FileName),
	)
	if err != nil {
		return 0, err
	}
	if err = a.file.Sync(); err != nil {
		return 0, err
	}

	// Update index with new entry
	if err = a.index.Add(opts.EntryName, entryPos, entrySize); err != nil {
		return 0, err
	}

	// Update footer and header
	a.usedSpace += entrySize - a.footerSize
	if err = a.writeFooter(); err != nil {
		return 0, err
	}
	a.usedSpace += a.footerSize
	if err = a.writeHeader(); err != nil {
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
