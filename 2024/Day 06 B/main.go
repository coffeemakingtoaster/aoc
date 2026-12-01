package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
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

func replaceAll(input []string, old, new string) []string {
	for i := range len(input) {
		input[i] = strings.ReplaceAll(input[i], old, new)
	}
	return input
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
	fmt.Println("-----")
	for _, l := range input {
		fmt.Println(l)
	}
	fmt.Println("-----")
}

func replaceRuneAtIndex(input string, index int, newValue rune) string {
	out := []rune(input)
	out[index] = newValue
	return string(out)
}

func doesLoop(input []string, start_x, start_y, x_mov, y_mov int) bool {
	visited := map[string][]string{}
	block_x, block_y := start_x+x_mov, start_y+y_mov
	if !inBounds(input, block_x, block_y) {
		return false
	}
	x_mov, y_mov = rotateRight(x_mov, y_mov)
	x := start_x
	y := start_y

	for inBounds(input, x, y) {
		ft := fmt.Sprintf("%d;%d", x, y)

		// movement logic
		x_new := x + x_mov
		y_new := y + y_mov

		if !inBounds(input, x_new, y_new) {
			break
		}

		if string(input[y_new][x_new]) == "#" || (x_new == block_x && y_new == block_y) {
			x_mov, y_mov = rotateRight(x_mov, y_mov)
		} else {
			x = x_new
			y = y_new
			val, ok := visited[ft]
			if ok {
				if slices.Contains(val, fmt.Sprintf("%d;%d", x, y)) {
					return true
				}
				visited[ft] = append(val, fmt.Sprintf("%d;%d", x, y))
			} else {
				visited[ft] = []string{fmt.Sprintf("%d;%d", x, y)}
			}
		}
	}
	return false
}

func hasKey(m map[string]bool, key string) bool {
	_, ok := m[key]
	return ok
}

func solve(input []string) []string {
	x, y := findStartIndex(input)
	x_mov := 0
	y_mov := -1
	sum := 0
	points := map[string]bool{}
	visited := map[string]bool{}

	for inBounds(input, x, y) {

		if string(input[y][x]) != "X" {
			input[y] = replaceRuneAtIndex(input[y], x, 'X')
			visited[fmt.Sprintf("%d;%d", x, y)] = true
		}

		x_new := x + x_mov
		y_new := y + y_mov

		if inBounds(input, x_new, y_new) {
			if string(input[y_new][x_new]) == "#" {
				x_mov, y_mov = rotateRight(x_mov, y_mov)
				x_new = x
				y_new = y
			} else {
				if doesLoop(input, x, y, x_mov, y_mov) {
					block_x, block_y := x_new, y_new
					block_pos := fmt.Sprintf("%d;%d", block_x, block_y)
					if !hasKey(points, block_pos) && string(input[block_y][block_x]) != "#" && !hasKey(visited, block_pos) {
						points[block_pos] = true
						sum++
					}
				}
			}
		} else {
			break
		}
		x = x_new
		y = y_new
	}
	return []string{fmt.Sprintf("%d", sum)}
}

func main() {
	// 1176 -> too low
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
