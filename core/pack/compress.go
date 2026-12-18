package pack

import (
	"errors"
	"fah/core/pack/huffman"
	"fah/core/pack/lzss"
	"fah/core/pack/packconst"
	"io"
)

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

type CompressOption struct {
	FileType int
}

/*
Compress takes `input`, follows the steps of the algorithm below to compresses the data
and finally appending at the end of `output` the compressed result.
Returns offset and size of where `output` has written the result.

Used in add command to store new entries in compressed form in the archive.
  - input is new file
  - output is archive

Algorithm for compression works in this way:

 1. Detect type of `input` by file extension and/or peeking first bytes (magic bytes check).
 2. Determine the required transformation of data, to make it more compressible.
 3. Write determined transformation or lack of it as header bytes into `output`.
 4. If its better to store as raw (e.g. for JPEG files), then `Move` function is called and then execution is stopped.
 5. Apply Static Huffman writer wrapper to `output`.
 6. Apply LZ77 writer wrapper to `output` (stacking previous wrapping).
 7. Apply selected transformation or none writer wrapper to `output` (stacking previous wrappings together).
 8. Continuously read from `input` in chunks of `packconst.MaxTransformChunkSize`, then calling wrapped `output` to apply
    all transformations sequentially. If expected written size outgrows raw storage, then compression is abandoned and `input` stored as raw.
*/
func Compress(input io.ReadSeeker, output io.WriteSeeker, opts CompressOption) (offset int64, size int64, err error) {
	offset, err = output.Seek(0, io.SeekEnd)
	if err != nil {
		return
	}
	originalInputSize, err := input.Seek(0, io.SeekEnd)
	if err != nil {
		return
	}
	_, err = input.Seek(0, io.SeekStart)
	if err != nil {
		return
	}

	// 1. and 2. Detect type and select transformation
	var selectedTransformType byte
	switch opts.FileType {
	case FileTypeRaw:
		selectedTransformType = TransformTypeRaw
	case FileTypeRegular, FileTypeIndex:
		selectedTransformType = TransformTypeCompress
	case FileTypeUnspecified:
		selectedTransformType = TransformTypeCompress // NOTE: stub
		// TODO: add type detection
	default:
		return 0, 0, errors.New("unrecognized compression option")
	}

	// 3. Write header
	header := make([]byte, HeaderSize)
	header[0] = selectedTransformType
	if _, err = output.Write(header); err != nil {
		return
	}
	size = 1

	// 4. Store raw if its better and stop
	if selectedTransformType == TransformTypeRaw {
		err = Move(input, output, 0, originalInputSize)
		size += originalInputSize
		return
	}

	//? `output` now will be able to be wrapped in Writers
	var wrapped io.Writer
	wrapped = output

	// 5. Wrap writer in Static Huffman
	huffmanWriter := huffman.NewHuffmanEncoder(wrapped) //! limit by originalSize - headerSize
	wrapped = huffmanWriter

	// 6. Wrap writer in LZSS
	wrapped = lzss.NewLZSSEncoder(wrapped)

	// 7. Wrap writer in transformation if needed
	// TODO: add transformation wrapper

	// 8. Read in chunks and write, check error for too big from Huffman writer
	_, err = input.Seek(0, io.SeekStart)
	if err != nil {
		return
	}
	buf := make([]byte, packconst.MaxTransformChunkSize)
	for leftSize := originalInputSize; leftSize > 0; {
		chunkSize := min(leftSize, packconst.MaxTransformChunkSize)
		leftSize -= chunkSize
		if _, err = input.Read(buf[:chunkSize]); err != nil {
			return
		}
		if _, err = wrapped.Write(buf[:chunkSize]); err != nil {
			if err == nil {
				err = storeRaw(input, output, offset, originalInputSize)
				size = 1 + originalInputSize
				return
			}
			return
		}
	}
	if _, err = huffmanWriter.Flush(); err != nil {
		return
	}
	outputSize, err := output.Seek(0, io.SeekEnd)
	if err != nil {
		return
	}
	size = outputSize - offset
	return
}

func storeRaw(input io.ReadSeeker, output io.WriteSeeker, offset int64, size int64) error {
	if _, err := output.Seek(offset, io.SeekStart); err != nil {
		return err
	}
	if _, err := output.Write([]byte{TransformTypeRaw}); err != nil {
		return err
	}
	return Move(input, output, 0, size)
}
