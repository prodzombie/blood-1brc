//go:build go1.28 && simd && !neon

package main

import "simd"

type finder struct{ sep simd.Uint8s }

func newFinder() finder { return finder{simd.BroadcastUint8s(';')} }

func (f finder) key(data []byte, start int) (int, uint64) {
	rest := data[start:]
	sep := f.sep
	if len(rest) < sep.Len() {
		return wordKey(data, start)
	}
	n := simd.LoadUint8s(rest).Equal(sep).TrailingZeros()
	if n >= 16 {
		return wordKey(data, start)
	}
	return shortKey(rest, start, n)
}
