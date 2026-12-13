package core

const flagFirstValue = byte(0xA5)
const flagSecondValue = byte(0x5A)

var emptyHeader = []byte{
	// header - 33 bytes
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first size
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first offset
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second size
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second offset
	flagFirstValue, // byte for versioning

	// index - 0+ bytes
	// empty				// 0 bytes for the empty index
}

func (a *Archive) readHeader() error {
	buf := make([]byte, 33)
	if _, err := a.file.ReadAt(buf, 0); err != nil {
		return err
	}
	values := make([]int64, 4)
	for i := range 32 {
		values[i/8] = (values[i/8] << 8) | int64(buf[i])
	}
	switch buf[32] {
	case flagFirstValue:
		a.isFlagSecond = false
	case flagSecondValue:
		a.isFlagSecond = true
	default:
		return ErrorCorruptedHeader
	}
	if a.isFlagSecond {
		a.footerSize = values[0]
		a.footerOffset = values[1]
	} else {
		a.footerSize = values[2]
		a.footerOffset = values[3]
	}
	return nil
}

func (a *Archive) writeHeader() error {
	buf := make([]byte, 16)
	values := []int64{
		a.footerSize,
		a.footerOffset,
	}

	for i := range 16 {
		shift := ((7-i)%8 + 8) % 8
		buf[i] = byte(values[i/8] >> (8 * (shift)))
	}
	offset := int64(0)
	if a.isFlagSecond {
		offset = int64(16)
	}
	if _, err := a.file.WriteAt(buf, offset); err != nil {
		return err
	}
	if err := a.file.Sync(); err != nil {
		return err
	}
	a.isFlagSecond = !a.isFlagSecond
	flag := flagFirstValue
	if a.isFlagSecond {
		flag = flagSecondValue
	}
	if _, err := a.file.WriteAt([]byte{flag}, 32); err != nil {
		return err
	}
	return a.file.Sync()
}
