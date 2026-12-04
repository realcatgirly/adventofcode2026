package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"unicode/utf8"
)

func tryInstructionCount(barcode string, count int) bool {
	instruction := make([]rune, count)
	for i, c := range barcode {
		if c == '?' {
			continue
		}
		index := i % count
		if instruction[index] == 0 {
			instruction[index] = c
		}
		if c != instruction[index] {
			return false
		}
	}
	return true
}

func getMinimumInstruction(barcode string) int {
	for i := range utf8.RuneCountInString(barcode) {
		count := i + 1
		if tryInstructionCount(barcode, count) {
			return count
		}
	}
	return 0
}

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var barcodes []string
	var megacode string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		barcodes = append(barcodes, line)
		megacode += line
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var allInstructionCount int
	for _, barcode := range barcodes {
		allInstructionCount += getMinimumInstruction(barcode)
	}
	fmt.Println("All instructions (Part 1): ", allInstructionCount)

	instructionCount := getMinimumInstruction(megacode)
	fmt.Println("Instruction count (Part 2): ", instructionCount)
}
