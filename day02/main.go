package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func rotate(input []rune, n int) []rune {
	if n < 0 || len(input) == 0 {
		return input
	}
	n = n % len(input)
	input = append(input[n:], input[:n]...)
	return input
}

type robot struct {
	waypoints []rune
	distance  int
}

func (r robot) move(to rune) robot {
	i := slices.Index(r.waypoints, to)
	switch i {
	case -1:
		log.Fatalf("invalid move: %c", to)
	case 0:
		r.distance += len(r.waypoints)
	default:
		r.distance += i
		r.waypoints = rotate(r.waypoints, i)
	}
	return r
}

func rearrange(program string, waypoints []rune) string {
	var result strings.Builder
	waypoints = rotate(waypoints, 1)
	slices.Reverse(waypoints)

	for _, c := range waypoints {
		var count = strings.Count(program, string(c))
		for i := 0; i < count; i++ {
			result.WriteRune(c)
		}
	}

	return result.String()
}

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var input strings.Builder

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		input.WriteString(line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	robot1 := robot{[]rune{'r', 'o', 'y', 'g', 'b', 'v'}, 0}

	for _, c := range input.String() {
		robot1 = robot1.move(c)
	}

	fmt.Println("Part 1: Distance travelled: ", robot1.distance)

	// Part 2:
	robot2 := robot{[]rune{'r', 'o', 'y', 'g', 'b', 'v'}, 0}

	newProgram := rearrange(input.String(), robot2.waypoints)

	for _, c := range newProgram {
		robot2 = robot2.move(c)
	}

	fmt.Println("Part 2: Distance travelled: ", robot2.distance)
}
