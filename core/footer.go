package core

import (
	"fah/core/index/mapindex"
	"io"
)

func (a *Archive) setIndex() {
	a.index = &mapindex.MapIndex{}
}

func (a *Archive) readFooter() error {
	// the same as footer is empty
	if a.footerOffset == 0 {
		return nil
	}

	buf := make([]byte, a.footerSize)
	if _, err := a.file.ReadAt(buf, a.footerOffset); err != nil {
		return err
	}
	return a.index.UnmarshalBinary(buf)
}

func (a *Archive) writeFooter() error {
	var err error
	a.footerOffset, err = a.file.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}

	// the same as footer is empty
	if a.footerOffset == 0 {
		return nil
	}

	buf, err := a.index.MarshalBinary()
	if err != nil {
		return err
	}

	a.footerSize = int64(len(buf))
	if _, err = a.file.WriteAt(buf, a.footerOffset); err != nil {
		return err
	}
	return a.file.Sync()
}
