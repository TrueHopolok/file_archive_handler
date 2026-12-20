package core

import (
	"bytes"

	"github.com/TrueHopolok/fah/core/byteslice"
	"github.com/TrueHopolok/fah/core/index/mapindex"
	"github.com/TrueHopolok/fah/core/pack"
)

func (a *Archive) setIndex() {
	a.index = &mapindex.MapIndex{}
}

func (a *Archive) readFooter() error {
	// the same as footer is empty
	if a.footerOffset == 0 {
		return nil
	}

	buf := byteslice.WriteSeeker{}
	err := pack.Decompress(a.file, &buf, a.footerOffset, a.footerSize)
	if err != nil {
		return err
	}
	return a.index.UnmarshalBinary(buf.Bytes())
}

func (a *Archive) writeFooter() error {
	buf, err := a.index.MarshalBinary()
	if err != nil {
		return err
	}
	a.footerOffset, a.footerSize, err = pack.Compress(bytes.NewReader(buf), a.file, pack.FileTypeIndex)
	if err != nil {
		return err
	}
	return a.file.Sync()
}
