//go:build go1.28 && neon

package main

import (
	"math/bits"
	"simd/archsimd"
)

type finder struct{ sep archsimd.Uint8x16 }

func newFinder() finder { return finder{archsimd.BroadcastUint8x16(';')} }

func (f finder) key(data []byte, start int) (int, uint64) {
	rest := data[start:]
	if len(rest) < 16 {
		return wordKey(data, start)
	}
	match := archsimd.LoadUint8x16(rest).Equal(f.sep)
	pairs := match.ToInt8x16().ToBits().ReshapeToUint16s()
	nibbles := pairs.ShiftAllRight(4).TruncToUint8().ReshapeToUint64s().Elem(0)
	n := bits.TrailingZeros64(nibbles) / 4
	if n == 16 {
		return wordKey(data, start)
	}
	return shortKey(rest, start, n)
}
