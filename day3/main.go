//go:build !bare

package main

import (
	"bytes"
	"fmt"
	"log"
	"math/bits"
	"os"
)

func countSquares(lines [][]byte) (axisAligned, all int) {
	height := len(lines)
	if height < 2 || len(lines[0]) < 2 {
		return 0, 0
	}

	width := len(lines[0])
	rowStride, columnStride := width+1, height+1
	area := columnStride * rowStride
	rays := make([]uint64, 3*area)
	right, down, diagonal := rays[:area], rays[area:2*area], rays[2*area:]
	diagonalStarts := make([]int, height+width+1)
	next := 0
	// Cell (r,c) is at diagonalStarts[r+c]+r in the diagonal table.
	for sum := range diagonalStarts {
		first := max(0, sum-width)
		last := min(height, sum)
		diagonalStarts[sum] = next - first
		next += last - first + 1
	}

	// Each bit records a tree that many steps along a ray. The extra row and
	// column terminate rays at the grid's edges without wrapping. Column-major
	// right rays and anti-diagonal-major diagonal rays make all three streams
	// contiguous as dy advances.
	buildRays(lines, right, down, diagonal, diagonalStarts)

	for r, row := range lines {
		for c, tree := range row {
			if tree != '#' {
				continue
			}
			maxDx := min(width-c-1, height-r-1)
			for dxBase := 1; dxBase <= maxDx; dxBase += 64 {
				maxDy := min(c, height-r-dxBase-1)
				rightIx := (c+dxBase)*columnStride + r
				downIx := (r+dxBase)*rowStride + c
				diagonalIx := diagonalStarts[r+c+2*dxBase] + r + dxBase
				// dy == 0 is part 1; each subsequent element checks four
				// corners for another dy and 64 consecutive values of dx.
				axis := bits.OnesCount64(right[rightIx] & down[downIx] & diagonal[diagonalIx])
				axisAligned += axis
				all += countMatches(right[rightIx:rightIx+maxDy+1],
					down[downIx-maxDy:downIx+1], diagonal[diagonalIx:diagonalIx+maxDy+1])
			}
		}
	}

	return axisAligned, all
}

func buildRaysGo(lines [][]byte, right, down, diagonal []uint64, starts []int) {
	height, width := len(lines), len(lines[0])
	rowStride, columnStride := width+1, height+1
	for r := height - 1; r >= 0; r-- {
		for c := width - 1; c >= 0; c-- {
			var tree uint64
			if lines[r][c] == '#' {
				tree = 1
			}
			right[c*columnStride+r] = right[(c+1)*columnStride+r]<<1 | tree
			down[r*rowStride+c] = down[(r+1)*rowStride+c]<<1 | tree
			diagonal[starts[r+c]+r] = diagonal[starts[r+c+2]+r+1]<<1 | tree
		}
	}
}

func countMatchesGo(right, down, diagonal []uint64) int {
	total := 0
	n := len(right)
	if n == 0 {
		return 0
	}
	_ = down[n-1]
	_ = diagonal[n-1]
	for i, word := range right {
		total += bits.OnesCount64(word & down[n-1-i] & diagonal[i])
	}
	return total
}

func parseGrid(data []byte) ([][]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	if data[len(data)-1] == '\n' {
		data = data[:len(data)-1]
	}
	lines := bytes.Split(data, []byte{'\n'})
	width := 0
	for r, row := range lines {
		if len(row) > 0 && row[len(row)-1] == '\r' {
			row = row[:len(row)-1]
			lines[r] = row
		}
		if r == 0 {
			width = len(row)
		} else if len(row) != width {
			return nil, fmt.Errorf("row %d has width %d, want %d", r+1, len(row), width)
		}
	}
	return lines, nil
}

func solve(mapFile string) (string, error) {
	data, err := os.ReadFile(mapFile)
	if err != nil {
		return "", err
	}
	lines, err := parseGrid(data)
	if err != nil {
		return "", fmt.Errorf("%s: %w", mapFile, err)
	}

	part1, part2 := countSquares(lines)
	return fmt.Sprintf("Part 1: %d, Part 2: %d", part1, part2), nil
}

func main() {
	for _, inputFile := range []string{"ex1.txt", "input.txt"} {
		result, err := solve(inputFile)
		if err != nil {
			log.Fatal(err)
			os.Exit(1)
		}
		fmt.Println(result)
	}
}
