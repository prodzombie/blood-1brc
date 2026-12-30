//go:build go1.28 && (simd || neon)

package main

import (
	"bytes"
	"simd"
	"testing"
)

func TestVectorKey(t *testing.T) {
	t.Logf("SIMD width %d bits, emulated %t", simd.VectorBits(), simd.Emulated())
	search := newFinder()
	for size := 1; size <= 100; size++ {
		name := bytes.Repeat([]byte("X"), size)
		if size > 1 {
			copy(name, "ü")
		}
		for start := 0; start < simd.VectorBits()/8; start++ {
			for _, suffix := range []string{";", ";0.0\n", ";-9.9\nA;1.0\nB;2.0\nC;3.0\n"} {
				data := append(bytes.Repeat([]byte(";"), start), name...)
				data = append(data, suffix...)
				end, hash := search.key(data, start)
				wantEnd, wantHash := wordKey(data, start)
				if end != start+size || end != wantEnd || hash != wantHash {
					t.Fatalf("offset %d, name %q, suffix %q: got (%d,%x), want (%d,%x)", start, name, suffix, end, hash, wantEnd, wantHash)
				}
			}
		}
	}
}
