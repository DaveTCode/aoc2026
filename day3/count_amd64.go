//go:build amd64 && amd64.v3

package main

// countMatches intersects equal-length streams, reading down in reverse.
//
//go:noescape
func countMatches(right, down, diagonal []uint64) int

//go:noescape
func countMatchesScalar(right, down, diagonal []uint64) int

// buildRays requires a nonempty rectangular grid and zeroed, padded tables.
//
//go:noescape
func buildRays(lines [][]byte, right, down, diagonal []uint64, starts []int)
