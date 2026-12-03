package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func checkSquares(lines [][]rune, rowIx int, colIx int) int {
	squares := 0

	// First check the current row
	for x, check := range lines[rowIx] {
		if check == '#' && x > colIx {
			distance := x - colIx
			checkRow := rowIx + distance
			if checkRow < len(lines) {
				if lines[checkRow][colIx] == '#' && lines[checkRow][colIx+distance] == '#' {
					squares++
				}
			}
		}
	}

	return squares
}

func checkRotatedSquares(lines [][]rune, rowIx int, colIx int) int {
	squares := 0

	// Check all trees down and right from the current
	for x := colIx + 1; x < len(lines[rowIx]); x++ {
		for y := rowIx; y < len(lines); y++ {
			if lines[y][x] == '#' {
				xDistance := x - colIx
				yDistance := y - rowIx

				// fmt.Printf("(%d, %d), (%d, %d), (%d, %d), (%d, %d)\n",
				// 	colIx, rowIx,
				// 	colIx+xDistance, rowIx+yDistance,
				// 	colIx-yDistance, rowIx+xDistance,
				// 	colIx+xDistance-yDistance, rowIx+xDistance+yDistance)
				if rowIx+xDistance < len(lines) && colIx-yDistance >= 0 && rowIx+xDistance+yDistance < len(lines) && colIx+xDistance-yDistance >= 0 && colIx+xDistance-yDistance < len(lines[0]) {
					if lines[rowIx+xDistance][colIx-yDistance] == '#' &&
						lines[rowIx+xDistance+yDistance][colIx+xDistance-yDistance] == '#' {
						squares++
					}
				}
			}
		}
	}

	return squares
}

func solve(mapFile string) (string, error) {
	file, err := os.Open(mapFile)
	if err != nil {
		return "", err
	}
	defer file.Close()

	lines := make([][]rune, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, []rune(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	squares := 0
	rotatedSquares := 0
	for rowIx, row := range lines {
		for colIx, c := range row {
			if c == '#' {
				// Check the number of possible squares for this position is a possible square
				squares += checkSquares(lines, rowIx, colIx)
				rotatedSquares += checkRotatedSquares(lines, rowIx, colIx)
			}
		}
	}

	return fmt.Sprintf("Part 1: %d, Part 2: %d", squares, rotatedSquares), nil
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
