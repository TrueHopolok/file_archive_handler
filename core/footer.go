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

	head := make([]byte, 8)
	_, err := a.file.ReadAt(head, a.footerOffset)
	if err != nil {
		return err
	}
	for i := range 8 {
		a.footerSize = (a.footerSize << 8) | int64(head[i])
	}

	buf := make([]byte, a.footerSize)
	_, err = a.file.ReadAt(buf, a.footerOffset+8)
	if err != nil {
		return err
	}
	return a.index.UnmarshalBinary(buf)
}
