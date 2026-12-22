package core

const flagFirstValue = byte(0xA5)
const flagSecondValue = byte(0x5A)

var emptyHeader = []byte{
	// header - 49 bytes
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first size
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first offset
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first occupied space
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second size
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second offset
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second occupied space
	flagFirstValue, // byte for versioning

	// index - 0+ bytes
	// empty				// 0 bytes for the empty index
}

func (a *Archive) readHeader() error {
	buf := make([]byte, 49)
	if _, err := a.file.ReadAt(buf, 0); err != nil {
		return err
	}
	values := make([]int64, 6)
	for i := range 48 {
		values[i/8] = (values[i/8] << 8) | int64(buf[i])
	}
	switch buf[48] {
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
		a.usedSpace = values[2]
	} else {
		a.footerSize = values[3]
		a.footerOffset = values[4]
		a.usedSpace = values[5]
	}
	return nil
}

func (a *Archive) writeHeader() error {
	buf := make([]byte, 24)
	values := []int64{
		a.footerSize,
		a.footerOffset,
		a.usedSpace,
	}

	for i := range 24 {
		shift := ((7-i)%8 + 8) % 8
		buf[i] = byte(values[i/8] >> (8 * (shift)))
	}
	offset := int64(0)
	if a.isFlagSecond {
		offset = int64(24)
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
	if _, err := a.file.WriteAt([]byte{flag}, 48); err != nil {
		return err
	}
	return a.file.Sync()
}
