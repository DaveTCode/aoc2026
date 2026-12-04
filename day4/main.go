package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type barcode []rune

func parseBarcodes(filename string) ([]barcode, barcode, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	barcodes := make([]barcode, 0)
	part2Barcode := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := scanner.Text()
		barcodes = append(barcodes, []rune(scanner.Text()))
		part2Barcode += text
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, err
	}

	return barcodes, []rune(part2Barcode), nil
}

func checkBarcode(barcode barcode) int {
	checks := make(map[int]rune, len(barcode))

	for n := 1; n <= len(barcode); n++ {
		for k := range checks {
			delete(checks, k)
		}

		possible := true
		for ix, c := range barcode {
			if checks[ix%n] == '?' || checks[ix%n] == 0 {
				checks[ix%n] = c
			} else if checks[ix%n] != c && c != '?' {
				possible = false
				break
			}
		}

		if possible {
			return n
		}
	}

	return len(barcode) // Think this should be an error
}

func part1(barcodes []barcode) int {
	total := 0
	for _, barcode := range barcodes {
		total += checkBarcode(barcode)
	}

	return total
}

func main() {
	for _, inputFile := range []string{"example.txt", "example2.txt", "input.txt"} {
		barcodes, part2Barcode, err := parseBarcodes(inputFile)
		if err != nil {
			log.Fatal(err)
			os.Exit(1)
		}

		part1Score := part1(barcodes)
		part2Score := checkBarcode(part2Barcode)
		fmt.Println(part1Score, part2Score)
	}
}
