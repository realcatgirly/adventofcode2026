package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var input []int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		input = append(input, num)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	one, two, three := getTopThree(input)

	fmt.Println(one, two, three)
	fmt.Println(one * two * three)
}

func getTopThree(input []int) (int, int, int) {

	counts := make(map[int]int)

	for _, number := range input {
		counts[number]++
	}

	keys := make([]int, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	return keys[0], keys[1], keys[2]
}
