package core

import "fah/core/archive"

/*
Search finds all entries in archive satisfying the query.

Steps:
 1. Read the `header` to get `index` position.
 2. Read the `footer` to load `index`.
 3. Perform query expression on `index` to get all satisfying entries.
*/
func Search(archive *archive.Archive, query string) ([]string, error) {
	return nil, nil
}
