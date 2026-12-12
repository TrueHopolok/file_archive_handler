package core

import (
	"errors"
	"io"
)

/*
List outputs all entries in archive.

Steps:
 1. Read the `header` to get `index` position.
 2. Read the `footer` to load `index`.
 3. Write results into the `output`.
*/
func List(archive *Archive, output io.Writer) error {
	return errors.New("TODO")
}
