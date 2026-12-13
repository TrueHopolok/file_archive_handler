package core

/*
List outputs all entries in archive.
*/
func (archive *Archive) List() ([]string, error) {
	return archive.index.List(), nil
}
