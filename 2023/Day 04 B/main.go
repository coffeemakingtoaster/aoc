package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func isNum(r rune) bool {
	_, err := strconv.Atoi(string(r))
	return err == nil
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

func getLineScore(line string) int {
	score := 0
	buffer := ""
	known := make(map[int]bool)
	x := 0
	for true {
		if line[x] == ':' {
			break
		}
		x++
	}
	x++
	for true {
		if line[x] == '|' {
			break
		}
		if line[x] == ' ' && len(buffer) > 0 {
			n, _ := strconv.Atoi(buffer)
			known[n] = true
			buffer = ""
		}
		if isNum(rune(line[x])) {
			buffer += string(rune(line[x]))
		}
		x++
	}
	x++
	buffer = ""
	for x < len(line) {
		if line[x] == ' ' && len(buffer) > 0 {
			n, _ := strconv.Atoi(buffer)
			if _, ok := known[n]; ok {
				score++
			}
			buffer = ""
		}
		if isNum(rune(line[x])) {
			buffer += string(rune(line[x]))
		}
		x++
	}
	if len(buffer) > 0 {
		n, _ := strconv.Atoi(buffer)
		if _, ok := known[n]; ok {
			score++
		}
	}
	return score
}

func solve(input []string) []string {
	scores := []int{}
	for _, l := range input {
		scores = append(scores, getLineScore(l))
	}
	scratchCards := make([]int, len(scores), len(scores))
	for i := range scratchCards {
		scratchCards[i] = 1
	}
	res := 0
	for i := range scores {
		score := scores[i]
		cnt := scratchCards[i]
		j := 1
		for j <= score && j < len(scores) {
			scratchCards[i+j] = scratchCards[i+j] + cnt
			j++
		}
		res = res + cnt
	}
	return []string{fmt.Sprintf("%d", res)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
