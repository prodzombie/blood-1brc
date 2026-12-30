package main

import (
	"bytes"
	"testing"
)

func BenchmarkScan(b *testing.B) {
	data := bytes.Repeat([]byte("Roma;2.5\nReykjavík;-9.9\nSan Francisco;23.0\nLake Havasu City;42.0\n"), 16384)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		if len(scan(data, 0, len(data))) != 4 {
			b.Fatal("lost a station")
		}
	}
}
