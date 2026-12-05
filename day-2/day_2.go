package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"unicode"
)

func main() {
	path := "./day-2/input.txt"

	b, err := os.ReadFile(path)

	if err != nil {
		log.Fatalf("no such file '%s'", path)
	}

	program := string(b)

	result := Day2Part2(program)

	fmt.Printf("the result is %v\n", result)
}

func getMaxDistance(dict map[rune]int, char rune) int {
	if !unicode.IsLetter(char) {
		return 0
	}

	v, ok := dict[char]

	if !ok {
		log.Fatalf("%c is not in the map", v)
	}

	if v == 0 {
		return len(dict)
	}

	return v
}

func Day2Part2(program string) int {
	dict := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	programRunes := []rune(program)

	sort.Slice(programRunes, func(i, j int) bool {
		return getMaxDistance(dict, programRunes[i]) > getMaxDistance(dict, programRunes[j])
	})

	sortedProgram := string(programRunes)

	pattern := "roygbv"

	position := 0

	fmt.Printf("Program: '%s'\n", program)

	for _, toLetter := range sortedProgram {
		if !unicode.IsLetter(toLetter) {
			continue
		}

		to, ok := dict[toLetter]

		if !ok {
			fmt.Printf("%c is not in the map", toLetter)
			continue
		}

		from := position % len(dict)
		fromLetter := pattern[from]

		distance := 0

		if from < to {
			distance += to - from
		} else if from > to {
			distance += len(dict) - from + to
		} else {
			distance += len(dict)
		}

		fmt.Printf("From: %c(%d), To: %c(%d), Distance: %d \n", fromLetter, from, toLetter, to, distance)

		position += distance
	}

	fmt.Printf("Final position: %d\n\n", position)

	return position
}
