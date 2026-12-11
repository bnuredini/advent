package main

import (
	"fmt"
	"strconv"
	"slices"
	"maps"
	"os"
	"log"
	"bufio"
)

func main() {
	f, err := os.Open("inputs/01.in")	
	if err != nil {
		log.Fatalf("failed to open input file: %v", err)
	}
	defer f.Close()

	m := make(map[int]int, 0)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}

		number, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("could not parse %v as a number: %v", line, err)
		}

		m[number]++
	}

	if err = scanner.Err(); err != nil {
		log.Fatalf("scanner error: %v", err)
	}

	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, func(a, b int) int {
		return m[a] - m[b]
	})

	n := len(keys)
	fmt.Println(keys[n-1] * keys[n-2] * keys[n-3])
	fmt.Println(keys[0] * keys[1] * keys[2])
}
