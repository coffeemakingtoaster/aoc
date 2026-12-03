package main

import (
	"bufio"
	"fmt"
	"os"
)

var treeMap = make(map[string]int)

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
	for y := range input {
		for x := range input[y] {
			if input[y][x] == '.' {
				continue
			}
			treeMap[buildId(x, y)] = 1
		}
	}

	rectCount := 0

	for y := range input {
		for x := range input[y] {
			if input[y][x] == '.' {
				continue
			}
			rectCount += countRect(x, y, len(input[y]), len(input))
		}
	}

	return []string{fmt.Sprintf("%d", rectCount)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}

func countRect(start_x, start_y, x_size, y_size int) int {
	cnt := 0
	offset := 1
	for start_x+offset < x_size && start_y+offset < y_size {
		x := start_x + offset
		y := start_y + offset
		if exists(x, start_y) && exists(x, y) && exists(start_x, y) {
			cnt += 1
		}
		offset += 1
	}
	return cnt
}

func buildId(x, y int) string {
	return fmt.Sprintf("%d|%d", x, y)
}

func exists(x, y int) bool {
	_, ok := treeMap[buildId(x, y)]
	return ok
}
