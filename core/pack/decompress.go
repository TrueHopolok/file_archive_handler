package pack

import (
	"errors"
	"fah/core/pack/huffman"
	"fah/core/pack/lzss"
	"fah/core/pack/packconst"
	"io"
)

/*
Decompress takes `input` as given `offset` from `io.SeekStart` and up until `size`,
then follows the steps of the algorithm below to decompress the data
and finally appending at the end of `output` the decompressed result.

Used by extract command to read entries from archive.
  - input is archive
  - output is new file

Algorithm for decompression works in this way:

 1. Read header byte to determine what type of transformation was used.
 2. If `input` was stored as raw, then call `Move` function and stop execution.
 3. Apply Static Huffman reader wrapper on the `input`.
 4. Apply LZ77 reader wrapper on the `input` (stacking previous wrapping).
 5. Apply selected transformation or none reader wrapper on the `input` (stacking previous wrappings together).
 6. Continuously read from wrapped `input` in `packconst.MaxTransformChunkSize`, then writing into `output`.
*/
func Decompress(input io.ReadSeeker, output io.WriteSeeker, offset int64, size int64) error {
	if offset < 0 || size < 0 {
		return errors.New("pack.Decompress(): invalid offset or size arguments")
	}
	if _, err := output.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	if _, err := input.Seek(offset, io.SeekStart); err != nil {
		return err
	}

	// 1. Read header
	header := make([]byte, packconst.HeaderSize)
	if _, err := input.Read(header); err != nil {
		return err
	}
	selectedTransform := header[0]
	size -= packconst.HeaderSize

	// 2. Read it raw, since no compression was done
	if selectedTransform == packconst.TransformRaw {
		return Move(input, output, offset+packconst.HeaderSize, size)
	}

	//? `input` now will be able to be wrapped in Readers
	var wrapped io.Reader
	wrapped = io.LimitReader(input, size)

	// 3. Wrap reader in Static Huffman
	wrapped = huffman.NewHuffmanDecoder(wrapped)

	// 4. Wrap reader in LZ77
	wrapped = lzss.NewLZSSDecoder(wrapped)

	// 5. Wrap reader in transform if needed
	// TODO

	// 6. Read wrapped reader and write in output
	buf := make([]byte, packconst.MaxTransformChunkSize)
	for running := true; running; {
		n, err := wrapped.Read(buf)
		if err != nil {
			running = false
			if !errors.Is(err, io.EOF) {
				return err
			}
		}
		if _, err = output.Write(buf[:n]); err != nil {
			return err
		}
	}
	return nil
}
