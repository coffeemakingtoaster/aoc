package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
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

type Point struct {
	x, y int
}

func (p Point) getSortScore() int {
	return p.y*10 + p.x
}

func (p1 Point) area(p2 Point) int {
	x_dist := math.Abs(float64(p1.x-p2.x)) + 1
	y_dist := math.Abs(float64(p1.y-p2.y)) + 1
	return int(x_dist * y_dist)
}

func createPoint(in string) Point {
	parts := strings.Split(in, ",")
	x, _ := strconv.Atoi(parts[0])
	y, _ := strconv.Atoi(parts[1])

	return Point{x, y}
}

func solve(input []string) []string {
	points := make([]Point, len(input))
	for i, l := range input {
		points[i] = createPoint(l)
	}
	slices.SortFunc[[]Point](points, func(p1 Point, p2 Point) int {
		return p1.getSortScore() - p2.getSortScore()
	})
	res := 0
	// dumb implementation
	for i, p1 := range points {
		for j := i + 1; j < len(points); j++ {
			p2 := points[j]
			fmt.Printf("%d,%d %d,%d -> %d\n", p1.x, p1.y, p2.x, p2.y, p1.area(p2))
			res = max(p1.area(p2), res)
		}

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
