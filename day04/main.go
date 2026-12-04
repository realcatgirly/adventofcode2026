package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"unicode/utf8"
)

type node struct {
	data     rune
	adjacent []*node
}

type tree struct {
	root []*node
}

func makeNodes(chars []rune) []*node {
	nodes := make([]*node, len(chars))
	for i, c := range chars {
		nodes[i] = &node{data: c}
	}
	return nodes
}

func insertInto(level []*node, chars []rune) {
	for _, n := range level {
		if len(n.adjacent) > 0 {
			insertInto(n.adjacent, chars)
		} else {
			n.adjacent = makeNodes(chars)
		}
	}
}

func buildTree(barcode string) *tree {
	result := tree{}

	var availableCharacters []rune
	for _, c := range barcode {
		if c == '?' || slices.Contains(availableCharacters, c) {
			continue
		}
		availableCharacters = append(availableCharacters, c)
	}

	for _, c := range barcode {
		chars := []rune{c}
		if c == '?' {
			chars = availableCharacters
		}

		if result.root == nil {
			result.root = makeNodes(chars)
		} else {
			insertInto(result.root, chars)
		}
	}
	return &result
}

func getAllCombinations(t *tree) (results []string) {
	var dfs func(nodes []*node, current []rune)
	dfs = func(nodes []*node, current []rune) {
		for _, n := range nodes {
			next := append(current, n.data)
			if len(n.adjacent) == 0 {
				results = append(results, string(next))
			} else {
				dfs(n.adjacent, next)
			}
		}
	}
	dfs(t.root, nil)
	return results
}

func validateInstructions(barcode, instructions string) bool {
	for i, c := range barcode {
		if c != '?' && utf8.RuneCountInString(instructions) > 0 && c != rune(instructions[i%utf8.RuneCountInString(instructions)]) {
			return false
		}
	}
	return true
}

func optimize(barcode string) (string, int) {
	t := buildTree(barcode)
	combinations := getAllCombinations(t)
	var validInstructions []string
	for _, combination := range combinations {
		for i := 1; i <= utf8.RuneCountInString(barcode); i++ {
			substring := combination[0:i]
			if validateInstructions(barcode, substring) {
				validInstructions = append(validInstructions, substring)
			}
		}
	}
	slices.SortFunc(validInstructions, func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	})

	if len(validInstructions) == 0 {
		fmt.Printf("barcode: %s, instruction: any, length: 1\n", barcode)
		return "", 1
	} else {
		fmt.Printf("barcode: %s, instruction: %s, length: %d\n", barcode, validInstructions[0], len(validInstructions[0]))
		return validInstructions[0], len(validInstructions[0])
	}
}

func main() {
	file, err := os.Open("./test_input.txt")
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
		_, count := optimize(barcode)
		allInstructionCount += count
	}
	fmt.Println("All instructions (Part 1): ", allInstructionCount)

	_, instructionCount := optimize(megacode)
	fmt.Println("Instruction count (Part 2): ", instructionCount)
}
