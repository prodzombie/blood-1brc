package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type station struct {
	name                  string
	mean                  float64
	low, high, sum, count int64
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func decimal(n int64) string {
	if n < 0 {
		return "-" + decimal(-n)
	}
	return fmt.Sprintf("%d.%d", n/10, n%10)
}

func main() {
	rows, err := strconv.Atoi(os.Args[1])
	check(err)
	raw, err := os.ReadFile("data/stations.java")
	check(err)
	pattern := regexp.MustCompile(`new WeatherStation\("([^"]+)", (-?[0-9.]+)\)`)
	var stations []station
	for _, m := range pattern.FindAllSubmatch(raw, -1) {
		mean, err := strconv.ParseFloat(string(m[2]), 64)
		check(err)
		stations = append(stations, station{name: string(m[1]), mean: mean, low: 999, high: -999})
	}
	if len(stations) != 413 {
		panic("expected 413 weather stations")
	}
	var temps [1999]string
	for i := range temps {
		temps[i] = ";" + decimal(int64(i)-999) + "\n"
	}
	rng := rand.New(rand.NewPCG(42, 1))
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	for i := 0; i < rows; i++ {
		s := &stations[rng.IntN(len(stations))]
		t := int64(math.Floor((s.mean+rng.NormFloat64()*10)*10 + 0.5))
		if t < -999 || t > 999 {
			i--
			continue
		}
		_, err = out.WriteString(s.name)
		check(err)
		_, err = out.WriteString(temps[t+999])
		check(err)
		s.low = min(s.low, t)
		s.high = max(s.high, t)
		s.sum += t
		s.count++
	}
	check(out.Flush())
	slices.SortFunc(stations, func(a, b station) int { return strings.Compare(a.name, b.name) })
	var values []string
	for _, s := range stations {
		if s.count == 0 {
			continue
		}
		avg := int64(math.Floor(float64(s.sum)/float64(s.count) + 0.5))
		values = append(values, fmt.Sprintf("%s=%s/%s/%s", s.name, decimal(s.low), decimal(avg), decimal(s.high)))
	}
	check(os.WriteFile(os.Args[2], []byte("{"+strings.Join(values, ", ")+"}\n"), 0644))
}
