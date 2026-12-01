package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

/*
sample input:
Hor: 5
Vert:
*/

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

func findInString(input string) int {
	sum := 0

	for _, t := range []string{"XMAS", "SAMX"} {
		ind := 0
		for _, v := range input {
			if v == rune(t[ind]) {
				ind++
				if ind == len(t) {
					sum++
					ind = 0
				}
			} else {
				ind = 0
				if v == rune(t[0]) {
					ind++
				}
			}
		}
	}
	return sum
}

func findHorizontally(input []string) int {
	sum := 0
	for _, i := range input {
		sum += findInString(i)
	}
	return sum
}

func findVertically(input []string) int {
	sum := 0
	for i := range len(input[0]) {
		var sb strings.Builder
		for j := range len(input) {
			sb.WriteString(string(input[j][i]))
		}
		//fmt.Println(sb.String())
		sum += findInString(sb.String())
	}
	return sum
}

func getDiag(input []string, x, y int) string {
	var sb strings.Builder
	for x < len(input[0]) && y < len(input) {
		sb.WriteString(string(input[y][x]))
		x++
		y++
	}
	return sb.String()
}

func getDiagRev(input []string, x, y int) string {
	var sb strings.Builder
	for x < len(input[0]) && y >= 0 {
		sb.WriteString(string(input[y][x]))
		x++
		y--
	}
	return sb.String()
}

func findDiagonally(input []string) int {
	sum := 0
	for i := range len(input) {
		v := getDiag(input, i, 0)
		sum += findInString(v)

		if i != 0 {
			v = getDiagRev(input, i, len(input)-1)
			sum += findInString(v)
		}

		if i != 0 {
			v = getDiag(input, 0, i)
			sum += findInString(v)
		}

		v = getDiagRev(input, 0, i)
		sum += findInString(v)
	}
	return sum
}

func solve(input []string) []string {
	sum := 0
	sum += findHorizontally(input)
	sum += findVertically(input)
	sum += findDiagonally(input)
	return []string{fmt.Sprintf("%v", sum)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
