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

func findStartIndex(input []string) (int, int) {
	for y, l := range input {
		x := strings.Index(l, "^")
		if x != -1 {
			return x, y
		}
	}
	return -1, -1
}

func inBounds(input []string, x, y int) bool {
	return x >= 0 && x < len(input[0]) && y >= 0 && y < len(input)
}

func rotateRight(x, y int) (int, int) {
	if x == 0 {
		return int(1 * -y), 0
	}
	return 0, int(1 * x)
}

func printGrid(input []string) {
	for _, l := range input {
		fmt.Println(l)
	}
}

func replaceRuneAtIndex(input string, index int, newValue rune) string {
	out := []rune(input)
	out[index] = newValue
	return string(out)
}

func solve(input []string) []string {
	x, y := findStartIndex(input)
	if x == -1 {
		fmt.Println("no start pos")
		return []string{}
	}
	x_mov := 0
	y_mov := -1
	sum := 0
	for inBounds(input, x, y) {
		if string(input[y][x]) == "." {
			sum++
		}
		if string(input[y][x]) == "#" {
			fmt.Println("This went wrong. Go back?")
		}
		input[y] = replaceRuneAtIndex(input[y], x, 'X')

		x_new := x + x_mov
		y_new := y + y_mov
		if inBounds(input, x_new, y_new) {
			if string(input[y_new][x_new]) == "#" {
				x_mov, y_mov = rotateRight(x_mov, y_mov)
				x_new = x + x_mov
				y_new = y + y_mov
			}
		}
		x = x_new
		y = y_new

	}
	printGrid(input)
	return []string{fmt.Sprintf("%d", sum+1)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
