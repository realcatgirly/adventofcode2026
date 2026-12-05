package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type button interface {
	Press(display int) (int, error)
}

type appendButton struct {
	number int
}

func (b appendButton) Press(display int) (int, error) {
	if display == 0 {
		return b.number, nil
	}
	return strconv.Atoi(fmt.Sprintf("%d%d", display, b.number))
}

type multiplyButton struct {
	number int
}

func (b multiplyButton) Press(display int) (int, error) {
	return display * b.number, nil
}

type divideButton struct {
	number int
}

func (b divideButton) Press(display int) (int, error) {
	return display / b.number, nil
}

type replaceButton struct {
	number1, number2 int
}

func (b replaceButton) Press(display int) (int, error) {
	displayString := strconv.Itoa(display)
	displayString = strings.ReplaceAll(displayString, strconv.Itoa(b.number1), strconv.Itoa(b.number2))
	return strconv.Atoi(displayString)
}

type octalizeButton struct {
}

func (b octalizeButton) Press(display int) (int, error) {
	octalString := strconv.FormatInt(int64(display), 8)
	return strconv.Atoi(octalString)
}

type backspaceButton struct {
}

func (b backspaceButton) Press(display int) (int, error) {
	displayString := strconv.Itoa(display)
	displayString = displayString[:utf8.RuneCountInString(displayString)-1]
	if utf8.RuneCountInString(displayString) == 0 {
		return 0, nil
	}
	return strconv.Atoi(displayString)
}

func decodeButtons(input string) (buttons []button) {
	buttonReqex := regexp.MustCompile(`\[(.+?)\]`)
	buttonStringsMatches := buttonReqex.FindAllStringSubmatch(input, -1)
	for _, buttonStringMatches := range buttonStringsMatches {
		buttonString := buttonStringMatches[1]

		switch {
		case buttonString == "oct":
			buttons = append(buttons, octalizeButton{})

		case buttonString == "bksp":
			buttons = append(buttons, backspaceButton{})

		case strings.Contains(buttonString, "*"):
			number, err := strconv.Atoi(buttonString[1:])
			if err != nil {
				log.Fatalf("could not parse multiply button: %s", buttonString)
			}
			buttons = append(buttons, multiplyButton{number: number})

		case strings.Contains(buttonString, "/"):
			number, err := strconv.Atoi(buttonString[1:])
			if err != nil {
				log.Fatalf("could not parse divide button: %s", buttonString)
			}
			buttons = append(buttons, divideButton{number: number})

		case strings.Contains(buttonString, "->"):
			number1, err := strconv.Atoi(buttonString[0:1])
			if err != nil {
				log.Fatalf("could not parse replace button number1: %s", buttonString)
			}
			number2, err := strconv.Atoi(buttonString[3:4])
			if err != nil {
				log.Fatalf("could not parse replace button number2: %s", buttonString)
			}
			buttons = append(buttons, replaceButton{number1: number1, number2: number2})

		case utf8.RuneCountInString(buttonString) == 1:
			number, err := strconv.Atoi(buttonString)
			if err != nil {
				log.Fatalf("could not parse single button: %s", buttonString)
			}
			buttons = append(buttons, appendButton{number: number})

		default:
			log.Fatalf("could not decode button: %s\n", buttonString)
		}
	}
	return buttons
}

func try3ButtonCombinations(buttons []button) (sum int, err error) {
	possibleNumbers := []int{0}
	for _, b1 := range buttons {
		for _, b2 := range buttons {
			for _, b3 := range buttons {
				display := 0
				display, err = b1.Press(display)
				display, err = b2.Press(display)
				display, err = b3.Press(display)
				if err != nil {
					return 0, err
				}
				if !slices.Contains(possibleNumbers, display) {
					possibleNumbers = append(possibleNumbers, display)
				}
			}
		}
	}
	for _, possibleNumber := range possibleNumbers {
		sum += possibleNumber
	}
	return sum, nil
}

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var buttons []button

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		buttons = append(buttons, decodeButtons(line)...)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	buttonSum3, err := try3ButtonCombinations(buttons)
	if err != nil {
		log.Fatalf("error trying 3 button combinations: %e\n", err)
	}
	fmt.Println("Sum of all possible combinations (3 buttons): ", buttonSum3)
}
