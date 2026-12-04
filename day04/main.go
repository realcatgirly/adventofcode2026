package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"unicode/utf8"
)

func tryInstructionCount(barcode string, count int) (bool, string) {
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
			return false, ""
		}
	}
	return true, string(instruction)
}

func getMinimumInstruction(barcode string) string {
	for i := range utf8.RuneCountInString(barcode) {
		valid, instruction := tryInstructionCount(barcode, i+1)
		if valid {
			return instruction
		}
	}
	return barcode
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
		instruction := getMinimumInstruction(barcode)
		count := utf8.RuneCountInString(instruction)
		fmt.Printf("Barcode: %s, Instruction: %s, Length: %d\n", barcode, instruction, count)
		allInstructionCount += count
	}
	fmt.Println("All instructions (Part 1): ", allInstructionCount)

	instruction := getMinimumInstruction(megacode)
	fmt.Printf("Instruction (Part 2): %s Length: %d\n", instruction, utf8.RuneCountInString(instruction))
}
