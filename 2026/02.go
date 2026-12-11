package main

import (
	"fmt"
	"os"
	"bufio"
	"slices"
	"log"
)

var m = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var line = []rune{}

func main() {
	p1()
	p2()
}

func p1() {
	f, err := os.Open("inputs/02.in")
	if err != nil {
		log.Fatalf("failed to read puzzle input: %v", err)
	}
	defer f.Close()

	p1 := 0

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanRunes)
	prevRune := 'r'

	for scanner.Scan() {
		currRune := []rune(scanner.Text())[0]
		if _, ok := m[currRune]; !ok {
			break
		}

		currRuneNumber := m[currRune]
		line = append(line, currRune)

		prevRuneNumber := m[prevRune] 
		if currRuneNumber > prevRuneNumber {
			p1 += (currRuneNumber - prevRuneNumber)
		} else if currRuneNumber < prevRuneNumber {
			p1 += ((currRuneNumber+len(m)) - prevRuneNumber)
		} else {
			p1 += len(m)
		}

		prevRune = currRune
	}

	if err = scanner.Err(); err != nil {
		log.Fatalf("scanner error: %v", err)
	}

	fmt.Println(p1)
}

func p2() {
	p2 := 0
	currRune := 'r'

	for len(line) != 0 {
		maxDist := -1
		maxRuneIndex := -1

		for i, candidateRune := range line {
			dist := 0

			if m[candidateRune] > m[currRune] {
				dist = m[candidateRune] - m[currRune]
			} else if m[candidateRune] < m[currRune] {
				dist = (m[candidateRune]+len(m)) - m[currRune]
			} else {
				dist = len(m)
			}

			if dist > maxDist {
				maxDist = dist
				maxRuneIndex = i
			}
		}

		if maxRuneIndex == -1 {
			log.Fatal("something went wrong when finding the max distance")
		}

		currRune = line[maxRuneIndex]
		line = slices.Delete(line, maxRuneIndex, maxRuneIndex+1)
		p2 += maxDist
	}

	fmt.Println(p2)
}
