package core

var emptyHeader = []byte{
	// header - 64 bytes
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first version
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the first position
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second version
	0, 0, 0, 0, 0, 0, 0, 0, // 8 bytes for the second position

	// index - 0+ bytes
	// empty				// 0 bytes for the empty index
}

func (a *Archive) readHeader() error {
	output := make([]byte, 64)
	_, err := a.file.ReadAt(output, 0)
	if err != nil {
		return err
	}
	values := make([]int64, 4)
	for i := range 64 {
		values[i/8] = (values[i/8] << 8) | int64(output[i])
	}
	a.isSecondVersionLoaded = values[0] < values[2]
	if a.isSecondVersionLoaded {
		a.currentVersion = values[2]
		a.footerOffset = values[3]
	} else {
		a.currentVersion = values[0]
		a.footerOffset = values[1]
	}
	return nil
}
