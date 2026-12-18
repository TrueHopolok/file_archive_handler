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
	out io.Writer
}

func hash3(p []byte) uint32 {
	if len(p) != 3 {
		panic(errors.New("invalid hash3 argument"))
	}
	return (uint32(p[0]) << 16) | (uint32(p[1]) << 8) | (uint32(p[2]))
}

func NewLZSSEncoder(out io.Writer) *LZSSEncoder {
	return &LZSSEncoder{
		out: out,
	}
}

func (e *LZSSEncoder) Write(p []byte) (int, error) {
	lookup := make(map[uint32][]int)
	buf := make([]byte, 0, packconst.MaxTransformChunkSize)
	subbuf := make([]byte, 1, 25)
	clean := 8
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
			clean--
			subbuf[0] |= 1 << clean
			bestOff -= 1
			subbuf = append(subbuf,
				byte(bestOff>>7),
				(byte(bestOff)<<1)|byte(bestLen>>8),
				byte(bestLen),
			)
			if clean == 0 {
				buf = append(buf, subbuf...)
				subbuf = subbuf[:1]
				subbuf[0] = 0x00
				clean = 8
			}

			clean--
			// subbuf[0] |= 0 << clean
			subbuf = append(subbuf, p[i+bestLen])
			if clean == 0 {
				buf = append(buf, subbuf...)
				subbuf = subbuf[:1]
				subbuf[0] = 0x00
				clean = 8
			}

			for j := i; j < i+bestLen+1 && j+3 <= n; j++ {
				h := hash3(p[j : j+3])
				lookup[h] = append(lookup[h], j)
			}
			i += bestLen + 1
		} else {
			clean--
			// subbuf[0] |= 0 << clean
			subbuf = append(subbuf, p[i])
			if clean == 0 {
				buf = append(buf, subbuf...)
				subbuf = subbuf[:1]
				subbuf[0] = 0x00
				clean = 8
			}

			if i+3 <= n {
				h := hash3(p[i : i+3])
				lookup[h] = append(lookup[h], i)
			}
			i++
		}
	}

	if clean != 8 {
		buf = append(buf, subbuf...)
	}

	_, err := e.out.Write(buf)
	return len(p), err
}
