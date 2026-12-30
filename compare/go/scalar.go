//go:build !simd && !neon

package main

type finder struct{}

func newFinder() finder { return finder{} }

func (f finder) key(data []byte, start int) (int, uint64) {
	return wordKey(data, start)
}
