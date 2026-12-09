package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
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

func generatePassword2(seed string, start, length int) string {
	result := make([]rune, length)
	runes := []rune(seed)
	seedLength := len(runes)
	for i := range length {
		index := start - 1 + i
		for index >= seedLength {
			j := int((-1.0 + math.Sqrt(1.0+8.0*float64(index-seedLength))) / 2.0)
			for seedLength+(j+1)*(j+2)/2 <= index {
				j++
			}
			for seedLength+j*(j+1)/2 > index {
				j--
			}
			offset := index - (seedLength + j*(j+1)/2)
			index = 2*j - offset
		}
		result = append(result, runes[index])
	}
	return string(result)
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

	password := generatePassword2(seed, start, length)
	fmt.Println("Password: ", password)

	password2 := generatePassword2(seed, start+100000000000000, length)
	fmt.Println("Password (part 2): ", password2)
}
