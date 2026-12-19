package lzss

import (
	"errors"
	"fah/core/pack/packconst"
	"io"
)

const (
	LZSSWindowSize = 32 * 1024 // 32 KB
	LZSSMaxLength  = 256
	LZSSMaxChain   = 64
)

type LZSSEncoder struct {
	out    io.Writer
	subbuf []byte
	clean  int
	closed bool
}

func hash3(p []byte) uint32 {
	if len(p) != 3 {
		panic(errors.New("invalid hash3 argument"))
	}
	return (uint32(p[0]) << 16) | (uint32(p[1]) << 8) | (uint32(p[2]))
}

func NewLZSSEncoder(out io.Writer) *LZSSEncoder {
	return &LZSSEncoder{
		out:    out,
		subbuf: make([]byte, 1, 25),
		clean:  8,
		closed: false,
	}
}

func (e *LZSSEncoder) Write(p []byte) (int, error) {
	lookup := make(map[uint32][]int)
	buf := make([]byte, 0, packconst.MaxTransformChunkSize)
	i, n := 0, len(p)
	for i < n {
		bestLen, bestOff := 0, 0
		if i+3 <= n {
			h := hash3(p[i : i+3])
			appearances := lookup[h]
			for lookupIdx, chain := len(appearances)-1, LZSSMaxChain; lookupIdx >= 0 && chain > 0; lookupIdx, chain = lookupIdx-1, chain-1 {
				j := appearances[lookupIdx]
				if i-j > LZSSWindowSize {
					break
				}
				l := 0
				for l < LZSSMaxLength && i+l < n-1 && p[i+l] == p[j+l] {
					l++
				}
				if l > bestLen {
					bestLen = l
					bestOff = i - j
					if bestLen == LZSSMaxLength {
						break
					}
				}
			}
		}

		if bestLen >= 3 {
			e.clean--
			e.subbuf[0] |= 1 << e.clean
			bestOff -= 1
			e.subbuf = append(e.subbuf,
				byte(bestOff>>7),
				(byte(bestOff)<<1)|byte(bestLen>>8),
				byte(bestLen),
			)
			if e.clean == 0 {
				buf = append(buf, e.subbuf...)
				e.subbuf = e.subbuf[:1]
				e.subbuf[0] = 0x00
				e.clean = 8
			}

			e.clean--
			// e.subbuf[0] |= 0 << e.clean
			e.subbuf = append(e.subbuf, p[i+bestLen])
			if e.clean == 0 {
				buf = append(buf, e.subbuf...)
				e.subbuf = e.subbuf[:1]
				e.subbuf[0] = 0x00
				e.clean = 8
			}

			for j := i; j < i+bestLen+1 && j+3 <= n; j++ {
				h := hash3(p[j : j+3])
				lookup[h] = append(lookup[h], j)
			}
			i += bestLen + 1
		} else {
			e.clean--
			// e.subbuf[0] |= 0 << e.clean
			e.subbuf = append(e.subbuf, p[i])
			if e.clean == 0 {
				buf = append(buf, e.subbuf...)
				e.subbuf = e.subbuf[:1]
				e.subbuf[0] = 0x00
				e.clean = 8
			}

			if i+3 <= n {
				h := hash3(p[i : i+3])
				lookup[h] = append(lookup[h], i)
			}
			i++
		}
	}

	_, err := e.out.Write(buf)
	return len(p), err
}

func (e *LZSSEncoder) Flush() error {
	if e.closed {
		return io.ErrClosedPipe
	}
	e.closed = true
	if e.clean != 8 {
		_, err := e.out.Write(e.subbuf)
		e.subbuf = e.subbuf[:1]
		e.subbuf[0] = 0x00
		e.clean = 8
		return err
	}
	return nil
}
