package core

import "fah/core/index/mapindex"

func (a *Archive) setIndex() {
	a.index = &mapindex.MapIndex{}
}

func (a *Archive) readFooter() error {
	// the same as footer is empty
	if a.footerOffset == 0 {
		return nil
	}

	buf := make([]byte, a.footerSize)
	_, err := a.file.ReadAt(buf, a.footerOffset)
	if err != nil {
		return err
	}
	return a.index.UnmarshalBinary(buf)
}
