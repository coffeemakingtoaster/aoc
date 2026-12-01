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
				score = max(1, score*2)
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
			score = max(1, score*2)
		}
	}
	return score
}

func solve(input []string) []string {
	score := 0
	for i, l := range input {
		score += getLineScore(l)
		fmt.Printf("Line %d Score %d\n", i, score)
	}
	return []string{fmt.Sprintf("%d", score)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
