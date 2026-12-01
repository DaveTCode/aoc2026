package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func solve(filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	numbers := []int{}
	counts := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return "", err
		}
		numbers = append(numbers, value)
		counts[value]++
	}

	keys := make([]int, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	part1 := keys[0] * keys[1] * keys[2]
	part2 := keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return fmt.Sprintf("PART1: %d, %d, %d = %d\nPART2: %d, %d, %d = %d",
		keys[0], keys[1], keys[2], part1,
		keys[len(keys)-1], keys[len(keys)-2], keys[len(keys)-3], part2), nil
}

func main() {

	for _, inputFile := range []string{"example.txt", "input.txt"} {
		result, err := solve(inputFile)
		if err != nil {
			log.Fatal(err)
			os.Exit(1)
		}
		fmt.Println(result)
	}
}
