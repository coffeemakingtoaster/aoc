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

func isValidCenter(input []string, x, y int) bool {
	chars := []string{
		string(input[y-1][x-1]),
		string(input[y][x]),
		string(input[y+1][x+1]),
	}
	s := strings.Join(chars[:], "")
	if !(s == "SAM" || s == "MAS") {
		return false
	}
	chars = []string{
		string(input[y-1][x+1]),
		string(input[y][x]),
		string(input[y+1][x-1]),
	}
	s = strings.Join(chars[:], "")
	if !(s == "SAM" || s == "MAS") {
		return false
	}
	return true
}

func solve(input []string) []string {
	sum := 0
	cnt := 0
	for x := range len(input[0]) - 1 {
		if x == 0 {
			continue
		}
		for y := range len(input) - 1 {
			if y == 0 {
				continue
			}
			if string(input[y][x]) == "A" {
				cnt++
				if isValidCenter(input, x, y) {
					sum++
				}
			}
		}
	}
	fmt.Printf("%v\n", cnt)
	return []string{fmt.Sprintf("%d", sum)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
