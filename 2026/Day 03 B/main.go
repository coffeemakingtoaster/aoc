package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct {
	x, y int
}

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

func countRect(point_x, point_y, x_size, y_size int) int {
	cnt := 0
	candidates := []Point{}

	search_x := point_x + 1
	for search_x < x_size {
		search_y := point_y
		for search_y < y_size {
			if exists(search_x, search_y) {
				candidates = append(candidates, Point{search_x, search_y})
			}
			search_y += 1
		}
		search_x += 1
	}

	p := Point{point_x, point_y}
	for _, c := range candidates {
		xdist := c.x - p.x
		ydist := c.y - p.y
		if exists(point_x-ydist, point_y+xdist) && exists(c.x-ydist, c.y+xdist) {
			cnt += 1
		}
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
