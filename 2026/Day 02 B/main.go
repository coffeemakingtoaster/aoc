package main

import (
	"bufio"
	"fmt"
	"os"
)

const roundtripTime = 6

var waypointDistanceLookup = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func getDist(curr, nxt rune) int {
	currIdx := waypointDistanceLookup[curr]
	nextIdx := waypointDistanceLookup[nxt]
	if nextIdx < currIdx {
		return roundtripTime - (currIdx - nextIdx)
	} else {
		return nextIdx - currIdx
	}
	return 0
}

func solve(input []string) []string {
	counter := count(input[0])

	maxDist := 0
	order := "oygbvr"
	r := len(order) - 1
	counter['r'] += 1
	prev := r
	for r >= 0 {
		if v := counter[rune(order[r])]; v == 0 {
			r -= 1
			continue
		}
		maxDist += getDist(rune(order[prev]), rune(order[r]))
		maxDist += (counter[rune(order[r])] - 1) * roundtripTime
		prev = r
		r -= 1
	}

	return []string{fmt.Sprintf("%d", maxDist)}
}

func count(input string) map[rune]int {
	counter := make(map[rune]int)
	for k := range waypointDistanceLookup {
		counter[k] = 0
	}
	for _, v := range input {
		counter[v] += 1
	}
	return counter
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
