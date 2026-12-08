package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func generatePassword(seed string, start, length int) string {
	buffer := make([]rune, start+length)
	buffer = []rune(seed)
	for i := 0; len(buffer) < start+length; i++ {
		part := make([]rune, i+1)
		copy(part, buffer[i:i+i+1])
		slices.Reverse(part)
		buffer = append(buffer, part...)
	}
	return string(buffer[start-1 : start+length-1])
}

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var seed string
	var start, length int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.Contains(line, "Seed: "):
			seed, _ = strings.CutPrefix(line, "Seed: ")
		case strings.Contains(line, "Password start: "):
			startString, _ := strings.CutPrefix(line, "Password start: ")
			start, _ = strconv.Atoi(startString)
		case strings.Contains(line, "Password length:"):
			lengthString, _ := strings.CutPrefix(line, "Password length: ")
			length, _ = strconv.Atoi(lengthString)
		default:
			log.Fatalf("unexpected input: %s\n", line)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	password := generatePassword(seed, start, length)
	fmt.Println("Password: ", password)
}
