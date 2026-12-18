package pack

const (
	// Determine file type
	FileTypeUnspecified = iota

	// Store compressed without transformations
	FileTypeRegular

	// Store index in compressed format
	// Essentially identical to Regular type
	FileTypeIndex

	// Store uncompressed e.g. JPEG files
	FileTypeRaw

	HeaderSize = 1

	TransformTypeRaw      byte = 0x00
	TransformTypeCompress byte = 0x01
)

var extensionToType = map[string]int{}

func GetFileType(fileExtension string) int {
	fileType, knownExtension := extensionToType[fileExtension]
	if knownExtension {
		return fileType
	}
	return FileTypeUnspecified
}
