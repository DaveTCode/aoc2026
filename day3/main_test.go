//go:build !bare

package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"
)

func referenceSquares(lines [][]byte) (axisAligned, all int) {
	for r, row := range lines {
		for c, tree := range row {
			if tree != '#' {
				continue
			}
			for dy := 0; dy <= c && r+dy+1 < len(lines); dy++ {
				maxDx := min(len(row)-c-1, len(lines)-r-dy-1)
				for dx := 1; dx <= maxDx; dx++ {
					if lines[r+dy][c+dx] == '#' &&
						lines[r+dx][c-dy] == '#' &&
						lines[r+dx+dy][c+dx-dy] == '#' {
						all++
						if dy == 0 {
							axisAligned++
						}
					}
				}
			}
		}
	}
	return axisAligned, all
}

func testInput(tb testing.TB, path string) [][]byte {
	tb.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	grid := make([][]byte, len(rows))
	for r, row := range rows {
		grid[r] = []byte(strings.TrimSuffix(row, "\r"))
	}
	return grid
}

func TestSolve(t *testing.T) {
	for _, test := range []struct {
		path string
		want string
	}{
		{"ex1.txt", "Part 1: 91, Part 2: 196"},
		{"input.txt", "Part 1: 352, Part 2: 1794"},
	} {
		t.Run(test.path, func(t *testing.T) {
			got, err := solve(test.path)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestParseGrid(t *testing.T) {
	for _, test := range []struct {
		name string
		data string
		rows []string
	}{
		{"empty", "", nil},
		{"single", "#", []string{"#"}},
		{"lf", "##\n.#\n", []string{"##", ".#"}},
		{"crlf", "##\r\n.#\r\n", []string{"##", ".#"}},
		{"no final newline", "##\r\n.#", []string{"##", ".#"}},
		{"mixed newlines", "##\r\n.#\n", []string{"##", ".#"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			rows, err := parseGrid([]byte(test.data))
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != len(test.rows) {
				t.Fatalf("got %d rows, want %d", len(rows), len(test.rows))
			}
			for i, row := range rows {
				if string(row) != test.rows[i] {
					t.Fatalf("row %d: got %q, want %q", i, row, test.rows[i])
				}
			}
		})
	}
	for _, data := range []string{"##\n#", "#\r\n##\r\n", "##\n\n"} {
		if _, err := parseGrid([]byte(data)); err == nil {
			t.Fatalf("expected a ragged-grid error for %q", data)
		}
	}
}

func TestCountSquaresEmpty(t *testing.T) {
	for _, grid := range [][][]byte{nil, {{}}, {{}, {}}, {[]byte("###")}, {{'#'}, {'#'}, {'#'}}} {
		if axis, all := countSquares(grid); axis != 0 || all != 0 {
			t.Fatalf("grid %q: got (%d, %d), want (0, 0)", grid, axis, all)
		}
	}
}

func TestCountSquaresExhaustive(t *testing.T) {
	for _, size := range [][2]int{{3, 4}, {4, 3}} {
		height, width := size[0], size[1]
		grid := make([][]byte, height)
		for r := range grid {
			grid[r] = make([]byte, width)
		}
		for mask := 0; mask < 1<<(height*width); mask++ {
			for r, row := range grid {
				for c := range row {
					row[c] = '.'
					if mask&(1<<(r*width+c)) != 0 {
						row[c] = '#'
					}
				}
			}
			axis, all := countSquares(grid)
			wantAxis, wantAll := referenceSquares(grid)
			if axis != wantAxis || all != wantAll {
				t.Fatalf("size %v mask %x: got (%d, %d), want (%d, %d)", size, mask, axis, all, wantAxis, wantAll)
			}
		}
	}
}

func TestCountSquaresWordBoundaries(t *testing.T) {
	random := rand.New(rand.NewSource(1))
	for _, size := range [][2]int{
		{3, 5}, {5, 3}, {63, 65}, {64, 64}, {65, 63},
		{65, 67}, {127, 3}, {3, 129}, {130, 131}, {131, 130},
	} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			for trial := 0; trial < 5; trial++ {
				grid := make([][]byte, size[0])
				for r := range grid {
					grid[r] = make([]byte, size[1])
					for c := range grid[r] {
						grid[r][c] = '.'
						if random.Intn(3) == 0 {
							grid[r][c] = '#'
						}
					}
				}
				axis, all := countSquares(grid)
				wantAxis, wantAll := referenceSquares(grid)
				if axis != wantAxis || all != wantAll {
					t.Fatalf("trial %d: got (%d, %d), want (%d, %d)", trial, axis, all, wantAxis, wantAll)
				}
			}
		})
	}
}

func TestCountSquaresDense(t *testing.T) {
	for _, size := range []int{2, 7, 63, 64, 65, 128, 129, 130} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			grid := make([][]byte, size)
			for r := range grid {
				grid[r] = []byte(strings.Repeat("#", size))
			}
			want := size * size * (size*size - 1) / 12
			wantAxis := size * (size - 1) * (2*size - 1) / 6
			if axis, all := countSquares(grid); axis != wantAxis || all != want {
				t.Fatalf("got (%d, %d), want (%d, %d)", axis, all, wantAxis, want)
			}
		})
	}
}

var benchmarkResult int
var benchmarkOutput string

func BenchmarkSolve(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		for _, path := range []string{"ex1.txt", "input.txt"} {
			result, err := solve(path)
			if err != nil {
				b.Fatal(err)
			}
			benchmarkOutput = result
		}
	}
}

func BenchmarkCountSquares(b *testing.B) {
	grid := testInput(b, "input.txt")
	for _, candidate := range []struct {
		name  string
		count func([][]byte) (int, int)
	}{
		{"baseline", referenceSquares},
		{"optimized", countSquares},
	} {
		b.Run(candidate.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_, benchmarkResult = candidate.count(grid)
			}
		})
	}
}
