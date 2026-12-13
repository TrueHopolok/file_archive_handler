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

func (a *Archive) writeFooter(offset int64) error {
	a.footerOffset = offset

	// the same as footer is empty
	if a.footerOffset == 0 {
		return nil
	}

	buf, err := a.index.MarshalBinary()
	if err != nil {
		return err
	}

	a.footerSize = int64(len(buf))
	_, err = a.file.WriteAt(buf, a.footerOffset)
	if err != nil {
		return err
	}
	return a.file.Sync()
}
