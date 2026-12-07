package index

import (
	"bytes"
	"encoding/gob"
)

func (i *FilesIndex) UnmarshalBinary(data []byte) error {
	var raw []byte
	buf := bytes.NewBuffer(raw)
	dec := gob.NewDecoder(buf)
	return dec.Decode(i)
}
