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

func solve(input []string) []string {
	totalDistance := 0
	currItem := 'r'
	for _, vRaw := range input[0] {
		v := rune(vRaw)
		distance := 0
		currIdx := waypointDistanceLookup[currItem]
		nextIdx := waypointDistanceLookup[v]
		if nextIdx == currIdx {
			distance = roundtripTime
		} else if nextIdx < currIdx {
			distance = roundtripTime - (currIdx - nextIdx)
		} else {
			distance = nextIdx - currIdx
		}

		totalDistance += distance

		currItem = v
	}
	return []string{fmt.Sprintf("%d", totalDistance)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
