//go:build !amd64 || !amd64.v3

package main

func countMatches(right, down, diagonal []uint64) int {
	return countMatchesGo(right, down, diagonal)
}

func buildRays(lines [][]byte, right, down, diagonal []uint64, starts []int) {
	buildRaysGo(lines, right, down, diagonal, starts)
}
