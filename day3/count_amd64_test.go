//go:build amd64 && amd64.v3 && !bare

package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestCountMatches(t *testing.T) {
	random := rand.New(rand.NewSource(42))
	implementations := []struct {
		name  string
		count func([]uint64, []uint64, []uint64) int
	}{
		{"scalar", countMatchesScalar},
		{"avx2", countMatches},
	}
	for n := 0; n <= 257; n++ {
		right, down, diagonal := make([]uint64, n), make([]uint64, n), make([]uint64, n)
		for i := range right {
			right[i], down[i], diagonal[i] = random.Uint64(), random.Uint64(), random.Uint64()
		}
		want := countMatchesGo(right, down, diagonal)
		for _, implementation := range implementations {
			if got := implementation.count(right, down, diagonal); got != want {
				t.Fatalf("%s length %d: got %d, want %d", implementation.name, n, got, want)
			}
		}
	}
	for _, n := range []int{1, 7, 8, 9, 15, 16, 17, 127, 128, 129, 257} {
		words := make([]uint64, n)
		for i := range words {
			words[i] = ^uint64(0)
		}
		for _, implementation := range implementations {
			if got := implementation.count(words, words, words); got != n*64 {
				t.Fatalf("%s all bits set, length %d: got %d, want %d", implementation.name, n, got, n*64)
			}
		}
	}
}

func BenchmarkMatches(b *testing.B) {
	random := rand.New(rand.NewSource(42))
	for _, n := range []int{8, 32, 64, 128} {
		right, down, diagonal := make([]uint64, n), make([]uint64, n), make([]uint64, n)
		for i := range right {
			right[i], down[i], diagonal[i] = random.Uint64(), random.Uint64(), random.Uint64()
		}
		for name, count := range map[string]func([]uint64, []uint64, []uint64) int{
			"go":     countMatchesGo,
			"scalar": countMatchesScalar,
			"avx2":   countMatches,
		} {
			b.Run(fmt.Sprintf("%d/%s", n, name), func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					benchmarkResult = count(right, down, diagonal)
				}
			})
		}
	}
}
