package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func countSquares(forest [][]bool, x, y, radius int) int {
	if radius == 0 {
		return countSquares(forest, x, y, radius+1)
	}

	found := 0

	if y+radius < len(forest) && x+radius < len(forest[y]) {
		if forest[y][x] && forest[y][x+radius] && forest[y+radius][x] && forest[y+radius][x+radius] {
			found = 1
		}
	}

	if radius+y < len(forest)-1 && radius+x < len(forest[y])-1 {
		return countSquares(forest, x, y, radius+1) + found
	}
	if y < len(forest) && x < len(forest[y]) {
		return countSquares(forest, x+1, y, 1) + found
	}
	if y < len(forest) {
		return countSquares(forest, 0, y+1, 1) + found
	}

	return found
}

func countSquaresAnyAngle(forest [][]bool, x, y, radius, rotation int) int {
	fmt.Printf("x: %d, y: %d, ra: %d, ro: %d\n", x, y, radius, rotation)
	if radius == 0 {
		return countSquaresAnyAngle(forest, x, y, radius+1, rotation)
	}

	found := 0

	if y+radius < len(forest) && x+radius < len(forest[y]) {
		if y+rotation < len(forest) && x+rotation < len(forest[y]) {
			if forest[y][x+rotation] && forest[y+rotation][x+radius] && forest[y+radius-rotation][x] && forest[y+radius][x+radius-rotation] {
				found = 1
			}
		}
	}

	if rotation < len(forest)/2 && rotation < len(forest[y])/2 {
		return countSquaresAnyAngle(forest, x, y, radius, rotation+1) + found
	}
	if radius+y < len(forest)-1 && radius+x < len(forest[y])-1 {
		return countSquaresAnyAngle(forest, x, y, radius+1, 0) + found
	}
	if y < len(forest) && x < len(forest[y]) {
		return countSquaresAnyAngle(forest, x+1, y, 1, 0) + found
	}
	if y < len(forest)-1 {
		return countSquaresAnyAngle(forest, 0, y+1, 1, 0) + found
	}

	return found
}

func main() {
	file, err := os.Open("./test_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var forest [][]bool

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		var treeLine []bool
		for _, c := range line {
			switch c {
			case '#':
				treeLine = append(treeLine, true)
			case '.':
				treeLine = append(treeLine, false)
			default:
				log.Fatalf("invalid symbol: %c", c)
			}
		}
		forest = append(forest, treeLine)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	squareCount := countSquares(forest, 0, 0, 1)
	fmt.Println("Squares found: ", squareCount)

	squareCountAnyAngle := countSquaresAnyAngle(forest, 0, 0, 0, 1)
	fmt.Println("Squares found (any angle): ", squareCountAnyAngle)
}
