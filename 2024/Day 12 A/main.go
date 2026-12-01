package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

type Point struct {
	X int
	Y int
}

type Region struct {
	Borders    int
	Area       int
	Identifier rune
}

func (p Point) add(p2 Point) Point {
	return Point{
		p.X + p2.X,
		p.Y + p2.Y,
	}
}

func (p Point) format() string {
	return fmt.Sprintf("%d;%d", p.X, p.Y)
}

var DIRECTIONS = []Point{
	{0, 1},
	{0, -1},
	{1, 0},
	{-1, 0},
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

func inBounds(grid [][]rune, pos Point) bool {
	return pos.X >= 0 && pos.Y >= 0 && pos.X < len(grid[0]) && pos.Y < len(grid)
}

func toRuneArray(grid []string) [][]rune {
	res := [][]rune{}
	for _, i := range grid {
		r := []rune{}
		for _, c := range i {
			r = append(r, c)
		}
		res = append(res, r)
	}
	return res
}

func findRelevantAdjacent(grid [][]rune, pos Point) []Point {
	res := []Point{}
	for _, d := range DIRECTIONS {
		checkPos := pos.add(d)
		if !inBounds(grid, checkPos) {
			continue
		}
		if grid[pos.Y][pos.X] != grid[checkPos.Y][checkPos.X] {
			continue
		}
		res = append(res, checkPos)
	}
	return res
}

func getRegionFrom(grid [][]rune, startPos Point) (Region, []string) {
	region := Region{0, 0, grid[startPos.Y][startPos.X]}
	nextup := []Point{startPos}
	visited := []string{}

	for len(nextup) > 0 {
		curr := nextup[0]
		nextup = nextup[1:]
		if slices.Contains(visited, curr.format()) {
			continue
		}
		adj := findRelevantAdjacent(grid, curr)
		nextup = append(nextup, adj...)
		region.Area += 1
		region.Borders += 4 - len(adj)
		visited = append(visited, curr.format())
	}

	return region, visited
}

func solve(input []string) []string {
	grid := toRuneArray(input)
	regions := []Region{}
	visited := []string{}
	for y, row := range grid {
		for x := range row {
			if !slices.Contains(visited, Point{x, y}.format()) {
				region, v := getRegionFrom(grid, Point{x, y})
				regions = append(regions, region)
				visited = append(visited, v...)
			}
		}
	}
	fmt.Printf("Found %d regions.\n", len(regions))
	a := 0
	for _, r := range regions {
		a += r.Area * r.Borders
	}
	return []string{fmt.Sprintf("%d", a)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
