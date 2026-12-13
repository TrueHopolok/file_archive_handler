package core

/*
Search finds all entries in archive satisfying the query.
Results are written into output.

Empty query string returns all entries in a list.
*/
func (a *Archive) Search(query string) ([]string, error) {
	if query == "" {
		return a.index.List(), nil
	}
	return a.index.Search(query), ErrorTODO // TODO: implement it in index first
}
