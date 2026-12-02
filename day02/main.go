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

	robot := robot{[]rune{'r', 'o', 'y', 'g', 'b', 'v'}, 0}

	for _, c := range input.String() {
		robot = robot.move(c)
	}

	fmt.Println("Distance travelled: ", robot.distance)
}
