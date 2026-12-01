package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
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

func (p1 Point) validateArea(field [][]int, p2 Point) bool {
	summedArea := 0
	for y := min(p1.y, p2.y); y <= max(p1.y, p2.y); y++ {
		for x := min(p1.x, p2.x); x <= max(p1.x, p2.x); x++ {
			summedArea += field[y][x]
		}
	}
	return summedArea == p1.area(p2)
}

func createPoint(in string) Point {
	parts := strings.Split(in, ",")
	x, _ := strconv.Atoi(parts[0])
	y, _ := strconv.Atoi(parts[1])

	return Point{x, y}
}

func connect(field [][]int, p1, p2 Point) [][]int {
	// x,y
	mov := []int{0, 0}
	if p1.x < p2.x {
		mov[0] = 1
	} else if p1.x > p2.x {
		mov[0] = -1
	}
	if p1.y < p2.y {
		mov[1] = 1
	} else if p1.y > p2.y {
		mov[1] = -1
	}
	fmt.Printf("Start: %d,%d Target: %d,%d\n", p1.x, p1.y, p2.x, p2.y)
	x := p1.x
	y := p1.y
	for !(x == p2.x && y == p2.y) {
		fmt.Printf("Current: %d,%d\n", x, y)
		field[y][x] = 1
		x += mov[0]
		y += mov[1]
	}
	return field
}

func drawPoints(points []Point, xmax, ymax int) [][]int {
	var res [][]int
	for range ymax {
		buff := []int{}
		for range xmax {
			buff = append(buff, 0)
		}
		res = append(res, buff)
	}
	prev := points[0]
	first := prev
	for i := 1; i < len(points); i++ {
		res = connect(res, prev, points[i])
		prev = points[i]
	}
	return connect(res, first, points[len(points)-1])
}

func defStartPoint(field [][]int) (int, int) {
	xmax := len(field[0]) - 1
	for y := range len(field) - 2 {
		if y == 0 {
			continue
		}
		if field[y-1][xmax]+field[y][xmax]+field[y+1][xmax] == 3 {
			return xmax - 1, y
		}
	}
	fmt.Printf("Passed x")
	return -1, -1
}

func pop(a []int) ([]int, int) {
	v := a[len(a)-1]
	return a[:len(a)-1], v
}

func fillArea(field [][]int) [][]int {
	x, y := defStartPoint(field)
	q := []int{x, y}
	for len(q) > 0 {
		q, y = pop(q)
		q, x = pop(q)
		if field[y][x] == 1 {
			continue
		}
		//printField(field)
		//fmt.Println()

		field[y][x] = 1
		q = append(q, x, y+1)
		q = append(q, x, y-1)

		q = append(q, x+1, y)
		q = append(q, x-1, y)

	}
	return field
}

func solve(input []string) []string {
	points := make([]Point, len(input))
	xmax := 0
	ymax := 0
	ymin := 10000000000
	xmin := 1000000000
	for i, l := range input {
		points[i] = createPoint(l)
		xmax = max(points[i].x, xmax)
		ymax = max(points[i].y, ymax)

		xmin = min(points[i].x, xmin)
		ymin = min(points[i].y, ymin)
	}
	fmt.Printf("%d->%d %d->%d", xmin, xmax, ymin, ymax)
	field := drawPoints(points, xmax+1, ymax+1)
	fmt.Println("Points drawn")
	field = fillArea(field)
	fmt.Println("Area filled")
	res := 0
	for i, p1 := range points {
		for j := i + 1; j < len(points); j++ {
			p2 := points[j]
			fmt.Printf("%d,%d %d,%d -> %d\n", p1.x, p1.y, p2.x, p2.y, p1.area(p2))
			curr := p1.area(p2)
			if curr > res {
				if p1.validateArea(field, p2) {
					res = curr
				}
			}
		}
	}
	return []string{fmt.Sprintf("%d", res)}
}

func printField(field [][]int) {
	for i := range field {
		l := ""
		for j := range field[i] {
			if field[i][j] == 1 {
				l += "O"
			} else {
				l += "."
			}
		}
		fmt.Println(l)
	}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
