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
	file, error := os.Open("input.txt")

	if error != nil {
		log.Fatal(error)
	}

	defer func() {
		if error = file.Close(); error != nil {
			log.Fatal("could not read input file", error)
		}
	}()

	counter := make(map[int]int)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())

		if err != nil {
			log.Fatal("could not convert a string line to an integer", err)
		}

		counter[id]++
	}

	keys := make([]int, 0, len(counter))

	for key := range counter {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counter[keys[i]] < counter[keys[j]]
	})

	result := 1

	for _, num := range keys[:3] {
		result = result * num
	}

	fmt.Println(result)
}
