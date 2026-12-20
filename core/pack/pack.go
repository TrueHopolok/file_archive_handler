package pack

import (
	"errors"
	"io"
	"strings"

	"github.com/TrueHopolok/fah/core/pack/transformation/deltatransform"
)

const (
	headerSize         = 1
	transformChunkSize = 64 * 1024  // 64 KB
	moveChunkSize      = 256 * 1024 // 256 KB
)

const (
	// Store compressed without transformations
	FileTypeRegular = iota

	// Store index in compressed format
	// Essentially identical to Regular type
	FileTypeIndex

	// Store uncompressed e.g. JPEG files
	FileTypeRaw

	// Numeric files that require delta transform e.g. BMP images
	FileTypeNumeric
)

const (
	transformTypeCompress byte = (iota << 1) | 1
	transformTypeDelta
	transformTypeRaw = 0
)

var extensionToType = map[string]int{
	"zip":  FileTypeRaw,
	"jpeg": FileTypeRaw,
	"bmp":  FileTypeNumeric,
}

var typeToTransform = map[int]byte{
	FileTypeRaw:     transformTypeRaw,
	FileTypeRegular: transformTypeCompress,
	FileTypeIndex:   transformTypeCompress,
	FileTypeNumeric: transformTypeDelta,
}

var ErrUnknownFileType = errors.New("unknown file type in get transform")

func GetFileType(fileName string) int {
	if fileName == "" {
		return FileTypeRegular
	}
	fileName = strings.ToLower(fileName)
	fileParts := strings.Split(fileName, ".")
	fileExtension := fileParts[len(fileParts)-1]
	fileType, knownExtension := extensionToType[fileExtension]
	if knownExtension {
		return fileType
	}
	return FileTypeRegular
}

func getTransform(fileType int) (byte, error) {
	transform, knownType := typeToTransform[fileType]
	if !knownType {
		return 0, ErrUnknownFileType
	}
	return transform, nil
}

func writerTransformWrap(wrapped io.Writer, selectedTransformType byte) (io.Writer, error) {
	transform := wrapped
	var err error = nil
	switch selectedTransformType {
	case transformTypeDelta:
		transform, err = deltatransform.NewDeltaTransform(nil, wrapped)
	}
	if err != nil {
		return nil, err
	}
	return transform, nil
}

func readerTransformWrap(wrapped io.Reader, selectedTransformType byte) (io.Reader, error) {
	transform := wrapped
	var err error = nil
	switch selectedTransformType {
	case transformTypeDelta:
		transform, err = deltatransform.NewDeltaTransform(wrapped, nil)
	}
	if err != nil {
		return nil, err
	}
	return transform, nil
}
