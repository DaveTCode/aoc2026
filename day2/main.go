package main

import (
	"fmt"
	"log"
	"os"
	"slices"
)

func scoreProgram(program string) int {
	current := 'r'
	distance := 0
	for _, c := range program {
		if current == c {
			distance += 6
		} else {
			//roygbv
			switch current {
			case 'r':
				switch c {
				case 'o':
					distance += 1
				case 'y':
					distance += 2
				case 'g':
					distance += 3
				case 'b':
					distance += 4
				case 'v':
					distance += 5
				}
			case 'o':
				switch c {
				case 'y':
					distance += 1
				case 'g':
					distance += 2
				case 'b':
					distance += 3
				case 'v':
					distance += 4
				case 'r':
					distance += 5
				}
			case 'y':
				switch c {
				case 'g':
					distance += 1
				case 'b':
					distance += 2
				case 'v':
					distance += 3
				case 'r':
					distance += 4
				case 'o':
					distance += 5
				}
			case 'g':
				switch c {
				case 'b':
					distance += 1
				case 'v':
					distance += 2
				case 'r':
					distance += 3
				case 'o':
					distance += 4
				case 'y':
					distance += 5
				}
			case 'b':
				switch c {
				case 'v':
					distance += 1
				case 'r':
					distance += 2
				case 'o':
					distance += 3
				case 'y':
					distance += 4
				case 'g':
					distance += 5
				}
			case 'v':
				switch c {
				case 'r':
					distance += 1
				case 'o':
					distance += 2
				case 'y':
					distance += 3
				case 'g':
					distance += 4
				case 'b':
					distance += 5
				}
			}
		}

		current = c
	}

	return distance
}

func part2(originalProgram string) string {
	newProgram := []rune(originalProgram)
	slices.SortFunc(newProgram, func(x, y rune) int {
		if x == y {
			return 0
		}

		switch x {
		case 'r':
			return -1
		case 'v':
			if y == 'r' {
				return 1
			}
			return -1
		case 'b':
			if y == 'r' || y == 'v' {
				return 1
			}
			return -1
		case 'g':
			if y == 'r' || y == 'v' || y == 'b' {
				return 1
			}
			return -1
		case 'y':
			if y == 'r' || y == 'v' || y == 'b' || y == 'g' {
				return 1
			}
			return -1
		case 'o':
			return 1
		}

		return -2
	})

	return string(newProgram)
}

func solve(inputFile string) (string, error) {
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return "", err
	}
	program := string(data)

	// Part 1
	part1Distance := scoreProgram(program)

	// Part 2
	part2Program := part2(program)
	part2Distance := scoreProgram(part2(program))

	return fmt.Sprintf("Program %s = part1: %d\nPart2 Program %s = part2: %d", program, part1Distance, part2Program, part2Distance), nil
}

func main() {

	for _, inputFile := range []string{"ex0.txt", "ex1.txt", "ex2.txt", "ex3.txt", "input.txt"} {
		result, err := solve(inputFile)
		if err != nil {
			log.Fatal(err)
			os.Exit(1)
		}
		fmt.Println(result)
	}
}
