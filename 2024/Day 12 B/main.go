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

type Edge struct {
	Direction Point
	Position  Point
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

func findEdges(grid [][]rune, pos Point) []Edge {
	res := []Edge{}
	for _, d := range DIRECTIONS {
		checkPos := pos.add(d)
		e := Edge{d, pos}
		if !inBounds(grid, checkPos) {
			res = append(res, e)
			continue
		}
		if grid[pos.Y][pos.X] != grid[checkPos.Y][checkPos.X] {
			res = append(res, e)
			continue
		}
	}
	return res
}

func partition(arr []int, low int, high int) ([]int, int) {
	pivot := arr[high]
	i := low
	for j := low; j < high; j++ {
		if arr[j] < pivot {
			arr[i], arr[j] = arr[j], arr[i]
			i++
		}
	}
	arr[i], arr[high] = arr[high], arr[i]
	return arr, i
}

func quickSort(arr []int, low, high int) []int {
	if low < high {
		var p int
		arr, p = partition(arr, low, high)
		arr = quickSort(arr, low, p-1)
		arr = quickSort(arr, p+1, high)
	}
	return arr
}

func insertOrAppend(m map[int][]int, k int, v int) map[int][]int {
	val, ok := m[k]
	if !ok {
		m[k] = []int{v}
		return m
	}
	m[k] = append(val, v)
	return m
}

func getNumOfContiniousNumberSections(arr []int) int {
	num := 1
	for i := range arr {
		if i == 0 {
			continue
		}
		if arr[i] == (arr[i-1] + 1) {
			continue
		}
		num++
	}
	fmt.Printf("Found %d cont in %v\n", num, arr)
	return num
}

func calcDirectionalBorderCount(edges []Edge) int {
	sum := 0

	heights := map[int][]int{}
	for _, e := range edges {
		if e.Direction.X == 0 {
			// Y
			insertOrAppend(heights, e.Position.Y, e.Position.X)
		} else {
			//X
			insertOrAppend(heights, e.Position.X, e.Position.Y)
		}
	}

	for _, values := range heights {
		sum += getNumOfContiniousNumberSections(quickSort(values, 0, len(values)-1))
	}

	return sum
}

func calcBorderCount(edges []Edge) int {
	sum := 0
	for _, d := range DIRECTIONS {
		relevant := []Edge{}
		for _, e := range edges {
			if e.Direction == d {
				relevant = append(relevant, e)
			}
		}
		sum += calcDirectionalBorderCount(relevant)
	}
	return sum
}

func getRegionFrom(grid [][]rune, startPos Point) (Region, []string) {
	region := Region{0, 0, grid[startPos.Y][startPos.X]}
	nextup := []Point{startPos}
	visited := []string{}
	edges := []Edge{}

	for len(nextup) > 0 {
		curr := nextup[0]
		nextup = nextup[1:]
		if slices.Contains(visited, curr.format()) {
			continue
		}
		adj := findRelevantAdjacent(grid, curr)
		e := findEdges(grid, curr)
		edges = append(edges, e...)
		nextup = append(nextup, adj...)
		region.Area += 1
		region.Borders += 4 - len(adj)
		visited = append(visited, curr.format())
	}

	fmt.Printf("Region %s has %d edges\n", string(region.Identifier), len(edges))

	region.Borders = calcBorderCount(edges)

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
		fmt.Printf("Found region %v borders: %d\n", string(r.Identifier), r.Borders)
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
