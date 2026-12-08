package mapindex

import (
	"bytes"
	"encoding/gob"
)

func (i *MapIndex) MarshalBinary() ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(map[string]MapIndexEntry(*i)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (i *MapIndex) UnmarshalBinary(data []byte) error {
	var m map[string]MapIndexEntry
	dec := gob.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&m); err != nil {
		return err
	}
	*i = MapIndex(m)
	return nil
}
