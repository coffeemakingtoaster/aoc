package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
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
	countMap := map[string]int{}
	a := []int{}
	for _, line := range input {
		parts := strings.Split(line, "  ")
		a_val, _ := strconv.Atoi(parts[0])
		a = append(a, a_val)
		b_short := strings.TrimSpace(parts[1])
		_, ok := countMap[b_short]
		// If the key exists
		if ok {
			countMap[b_short] = countMap[b_short] + 1
		} else {
			countMap[b_short] = 1
		}
	}
	sum := 0
	for _, val := range a {
		str_val := fmt.Sprintf("%d", val)
		_, ok := countMap[str_val]
		if ok {
			sum += (countMap[str_val] * val)
		}
	}
	return []string{fmt.Sprintf("%d", sum)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
