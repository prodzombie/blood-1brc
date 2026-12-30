package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"slices"
	"sync"
	"syscall"
)

type station struct {
	name                  []byte
	sum, count, low, high int64
}

func wordKey(data []byte, start int) (int, uint64) {
	var hash uint64
	at := start
	for at+8 <= len(data) {
		word := binary.LittleEndian.Uint64(data[at:])
		diff := word ^ 0x3b3b3b3b3b3b3b3b
		hits := (diff - 0x0101010101010101) &^ diff & 0x8080808080808080
		if hits != 0 {
			shift := bits.TrailingZeros64(hits) & 56
			return at + shift/8, hash*31 ^ (word & (1<<shift - 1))
		}
		hash = hash*31 ^ word
		at += 8
	}
	var tail uint64
	end := at
	for data[end] != ';' {
		tail |= uint64(data[end]) << ((end - at) * 8)
		end++
	}
	return end, hash*31 ^ tail
}

func shortKey(rest []byte, start, n int) (int, uint64) {
	first := binary.LittleEndian.Uint64(rest)
	second := binary.LittleEndian.Uint64(rest[8:])
	prefix, last := uint64(0), first
	if n >= 8 {
		prefix, last = first, second
	}
	mask := uint64(1)<<(8*(n&7)) - 1
	return start + n, prefix*31 ^ (last & mask)
}

func scan(data []byte, lo, hi int) []station {
	finder := newFinder()
	table := make([]station, 16384)
	for i := lo; i < hi; {
		start := i
		end, hash := finder.key(data, i)
		name := data[start:end]
		i = end + 1
		neg := data[i] == '-'
		if neg {
			i++
		}
		var v int64
		if data[i+1] != '.' {
			v = int64(data[i]-'0') * 100
			i++
		}
		v += int64(data[i]-'0')*10 + int64(data[i+2]-'0')
		if neg {
			v = -v
		}
		i += 4
		slot := hash * 0x9e3779b97f4a7c15 >> 50
		for table[slot].count != 0 && !bytes.Equal(table[slot].name, name) {
			slot = (slot + 1) & 16383
		}
		s := &table[slot]
		if s.count == 0 {
			s.name = name
			s.low = v
			s.high = v
		}
		s.count++
		s.sum += v
		s.low = min(s.low, v)
		s.high = max(s.high, v)
	}
	partial := make([]station, 0, 512)
	for i := range table {
		if table[i].count > 0 {
			partial = append(partial, table[i])
		}
	}
	return partial
}

func decimal(n int64) string {
	if n < 0 {
		return "-" + decimal(-n)
	}
	return fmt.Sprintf("%d.%d", n/10, n%10)
}

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		panic(err)
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, int(info.Size()), syscall.PROT_READ, syscall.MAP_PRIVATE)
	if err != nil {
		panic(err)
	}
	defer syscall.Munmap(data)
	chunks := min(128, len(data)/1000000)
	if chunks < 8 {
		chunks = 1
	}
	boundary := func(i int) int {
		at := len(data) * i / chunks
		for at > 0 && at < len(data) && data[at-1] != '\n' {
			at++
		}
		return at
	}
	partials := make([][]station, chunks)
	jobs := make(chan int, chunks)
	for i := range chunks {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	for range min(chunks, runtime.GOMAXPROCS(0)) {
		wg.Go(func() {
			for i := range jobs {
				partials[i] = scan(data, boundary(i), boundary(i+1))
			}
		})
	}
	wg.Wait()
	totals := make(map[string]*station)
	for _, part := range partials {
		for _, s := range part {
			if current := totals[string(s.name)]; current != nil {
				current.sum += s.sum
				current.count += s.count
				current.low = min(current.low, s.low)
				current.high = max(current.high, s.high)
			} else {
				totals[string(s.name)] = &s
			}
		}
	}
	names := make([]string, 0, len(totals))
	for name := range totals {
		names = append(names, name)
	}
	slices.Sort(names)
	fmt.Print("{")
	for i, name := range names {
		if i > 0 {
			fmt.Print(", ")
		}
		s := totals[name]
		mean := (s.sum+1000*s.count+s.count/2)/s.count - 1000
		fmt.Printf("%s=%s/%s/%s", name, decimal(s.low), decimal(mean), decimal(s.high))
	}
	fmt.Println("}")
}
