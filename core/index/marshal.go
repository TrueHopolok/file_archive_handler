package index

import (
	"bytes"
	"encoding/gob"
)

func (i *FilesIndex) MarshalBinary() ([]byte, error) {
	raw := make([]byte, 64*1024)
	buf := bytes.NewBuffer(raw)
	enc := gob.NewEncoder(buf)
	err := enc.Encode(i)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
