package core

import "errors"

const flagFirstValue = 0xA5
const flagSecondValue = 0x5A

var emptyHeader = []byte{
	// header - 33 bytes
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first offset
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first position
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second offset
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second position
	flagFirstValue, // byte for versioning

	// index - 0+ bytes
	// empty				// 0 bytes for the empty index
}

func (a *Archive) readHeader() error {
	output := make([]byte, 33)
	_, err := a.file.ReadAt(output, 0)
	if err != nil {
		return err
	}
	values := make([]int64, 4)
	for i := range 32 {
		values[i/8] = (values[i/8] << 8) | int64(output[i])
	}
	switch output[32] {
	case flagFirstValue:
		a.isFlagSecond = false
	case flagSecondValue:
		a.isFlagSecond = true
	default:
		return errors.New("corrupted header flag value")
	}
	if a.isFlagSecond {
		a.footerOffset = values[0]
		a.footerOffset = values[1]
	} else {
		a.footerOffset = values[2]
		a.footerOffset = values[3]
	}
	return nil
}
