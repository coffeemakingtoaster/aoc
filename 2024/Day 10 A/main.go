package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Point struct {
	X int
	Y int
}

func (p1 Point) add(p2 Point) Point {
	return Point{
		p1.X + p2.X,
		p1.Y + p2.Y,
	}
}

func (p Point) format() string {
	return fmt.Sprintf("%d;%d", p.X, p.Y)
}

var DIRECTIONS = []Point{
	{0, -1},
	{0, 1},
	{-1, 0},
	{1, 0},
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

func to2DInt(input []string) ([][]int, []Point) {
	res := [][]int{}
	coords := []Point{}
	for y, l := range input {
		r := []int{}
		for x, c := range l {
			v, _ := strconv.Atoi(string(c))
			r = append(r, v)
			// trail starting point
			if v == 0 {
				coords = append(coords, Point{x, y})
			}
		}
		res = append(res, r)
	}
	return res, coords
}

func inBounds(grid [][]int, x, y int) bool {
	// assume rectangular grid
	return x >= 0 && x < len(grid[0]) && y >= 0 && y < len(grid)
}

func findIncreaseCords(grid [][]int, pos Point) []Point {
	res := []Point{}
	initial := grid[pos.Y][pos.X]
	for _, d := range DIRECTIONS {
		p := pos.add(d)
		if !inBounds(grid, p.X, p.Y) {
			continue
		}
		if grid[p.Y][p.X] == (initial + 1) {
			res = append(res, p)
		}
	}
	return res
}

func followTrail(grid [][]int, currentPos Point) []Point {
	// TODO: Why does this produce duplicates?
	if !inBounds(grid, currentPos.X, currentPos.Y) {
		return []Point{}
	}
	if grid[currentPos.Y][currentPos.X] == 9 {
		return []Point{currentPos}
	}
	sum := []Point{}

	for _, p := range findIncreaseCords(grid, currentPos) {
		sum = append(sum, followTrail(grid, p)...)
	}

	return sum
}

func getUniqueCount(res []Point) int {
	m := map[string]bool{}
	for _, p := range res {
		m[p.format()] = true
	}
	return len(m)
}

func solve(input []string) []string {
	grid, trail_starts := to2DInt(input)
	sum := 0
	for _, trail := range trail_starts {
		//fmt.Printf("%v\n", findIncreaseCords(grid, trail))
		// I hate this! However there are duplicated and I dont know why
		score := getUniqueCount(followTrail(grid, trail))
		sum += score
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
