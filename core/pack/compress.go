package pack

import (
	"io"
)

/*
Compress takes `input`, follows the steps of the algorithm below to compresses the data
and finally appending at the end of `output` the compressed result.
Returns offset and size of where `output` has written the result.

Used in add command to store new entries in compressed form in the archive.
  - input is new file
  - output is archive

Algorithm for compression works in this way:

 1. Detect the type of the data by peeking at its first bytes (magic numbers).
 2. Depending on the type:
    - If the data is already compressed (e.g. JPEG, ZIP), store `input` raw
    and skip the remaining steps.
    - If the type is supported, apply its supported transformation that
    makes the data more compressible (e.g. delta transformation for numeric types like WAV, BMP).
    - Else proceed to next steps without any transformations.
    The transformation wraps `input` in a new `io.Reader`, so data is transformed while it is read.
 3. Apply LZ77. The reader is wrapped once more, so all steps run in a single streaming pass.
 4. Read the LZ77 output in chunks of up to `MaxCompressChunkSize` bytes and encode each chunk
    with static (canonical) Huffman coding. Each chunk is prefixed with:
    - the chunk's compressed length;
    - the code length of every byte value (256 values, so 256 bytes).
 5. The result starts with a constant-size header containing:
    - storage mode: raw / compressed / transformed + compressed;
    - transformation parameters (e.g. delta stride for delta transformation).
    The header has a constant size so it can be rewritten in place.
 6. Whilst compression is happening if at some point size of the compressed `input`
    outgrows the original `input` size, then `output` gets overwritten with original `input` contents.
    Header changes accordingly.
*/
func Compress(input io.ReadSeeker, output io.WriteSeeker) (offset int64, size int64, err error) {
	offset, err = output.Seek(0, io.SeekEnd)
	if err != nil {
		return
	}
	size, err = input.Seek(0, io.SeekEnd)
	if err != nil {
		return
	}
	_, err = input.Seek(0, io.SeekStart)
	if err != nil {
		return
	}
	buf := make([]byte, MaxMoveChunkSize)
	for leftSize := size; leftSize > 0; {
		chunkSize := min(leftSize, MaxMoveChunkSize) // since currently it acts as Move operation
		leftSize -= chunkSize
		if _, err = input.Read(buf[:chunkSize]); err != nil {
			return
		}
		if _, err = output.Write(buf[:chunkSize]); err != nil {
			return
		}
	}
	return
}
