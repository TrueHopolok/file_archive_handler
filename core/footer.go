package core

import (
	"bytes"
	"fah/core/byteslice"
	"fah/core/index/mapindex"
	"fah/core/pack"
)

func (a *Archive) setIndex() {
	a.index = &mapindex.MapIndex{}
}

func (a *Archive) readFooter() error {
	// the same as footer is empty
	if a.footerOffset == 0 {
		return nil
	}

	buf := byteslice.Writer{}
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
	a.footerOffset, a.footerSize, err = pack.Compress(bytes.NewReader(buf), a.file, pack.CompressOption{
		FileType: pack.FileTypeIndex,
	})
	if err != nil {
		return err
	}
	return a.file.Sync()
}
