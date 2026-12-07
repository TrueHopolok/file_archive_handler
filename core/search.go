package core

import (
	"fah/core/archive"
	"io"
)

/*
Search finds all entries in archive satisfying the query.
Results are written into output.

Empty query string returns all entries in a list.

Steps:
 1. Read the `header` to get `index` position.
 2. Read the `footer` to load `index`.
 3. Perform query expression on `index` to get all satisfying entries.
 4. Write results into the `output`.
*/
func Search(archive *archive.Archive, output io.Writer, query string) error {
	return nil
}
