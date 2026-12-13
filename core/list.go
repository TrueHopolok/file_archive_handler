package core

/*
List outputs all entries in archive.
*/
func (a *Archive) List() ([]string, error) {
	return a.index.List(), nil
}
