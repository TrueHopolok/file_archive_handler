package core

/*
Search finds all entries in archive satisfying the query.
Results are written into output.

Empty query string returns all entries in a list.
*/
func (archive *Archive) Search(query string) ([]string, error) {
	if query == "" {
		return archive.index.List(), nil
	}
	return archive.index.Search(query), ErrorTODO // TODO: implement it in index first
}
