package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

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
	buffer := ""
	for _, v := range input {
		buffer += strings.TrimSuffix(v, "\n")
	}
	res := getLowestInstructionCount(buffer)
	return []string{fmt.Sprintf("%d", res)}
}

func getLowestInstructionCount(input string) int {
	prefixSize := 1
	for prefixSize < len(input) {
		current := getPrefixNeededCharacters(prefixSize, input)
		failed := false
		for _, v := range current {
			if len(v) > 1 {
				failed = true
				break
			}
		}
		if !failed {
			break
		}
		prefixSize += 1
	}
	return prefixSize
}

func getPrefixNeededCharacters(prefixSize int, input string) [][]rune {
	buffer := make([][]rune, prefixSize)
	resultIdx := 0
	inputIdx := 0
	for inputIdx < len(input) {
		current := input[inputIdx]
		if len(buffer) < resultIdx+1 {
			buffer = append(buffer, []rune{})
		}
		if current != '?' {
			buffer[resultIdx] = append(buffer[resultIdx], rune(current))
		}
		resultIdx = (resultIdx + 1) % prefixSize
		inputIdx += 1
	}
	result := [][]rune{}
	for _, v := range buffer {
		result = append(result, deduplicate(v))
	}
	return result
}

func deduplicate(input []rune) []rune {
	v := make(map[rune]bool)
	result := []rune{}
	for _, r := range input {
		if _, ok := v[r]; !ok {
			result = append(result, r)
		}
		v[r] = true
	}
	return result
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
