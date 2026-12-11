package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Modifier func(int, int) int

type PointModifier struct {
	x, y Modifier
	swap bool
}

func (m PointModifier) apply(p *Point, size int) *Point {
	x, y := p.x, p.y
	if m.swap {
		x, y = y, x
	}
	return &Point{m.x(x, size), m.y(y, size)}
}

var noop = func(v int, s int) int {
	return v
}

var inv = func(v int, s int) int {
	return s - v - 1
}

type Point struct {
	x, y int
}

func sameSign(a, b int) bool {
	return ((a > 0) == (b > 0)) && ((a < 0) == (b < 0))
}

func (p *Point) equals(q *Point) bool {
	return sameSign(q.x, p.x) && sameSign(p.y, q.y)
}

type Queue struct {
	order []*Point
	known map[*Point]bool
}

func NewQueue() *Queue {
	return &Queue{
		make([]*Point, 0),
		make(map[*Point]bool),
	}
}

func (q *Queue) Add(v *Point) {
	if _, ok := q.known[v]; !ok {
		q.known[v] = true
		q.order = append(q.order, v)
	}
}

func (q *Queue) Get() *Point {
	v := q.order[0]
	q.order = q.order[1:]
	delete(q.known, v)
	return v
}

func (q *Queue) Size() int {
	return len(q.order)
}

type Grid struct {
	grid  [][]int
	known map[int]*Point
	size  int
}

func (g *Grid) print() {
	for y := range g.size {
		buffer := make([]string, g.size, g.size)
		for x := range g.size {
			buffer[x] = fmt.Sprintf("%d", g.get(x, y))
		}
		fmt.Printf("%s\n", strings.Join(buffer, "-"))
	}
}

func (g *Grid) get(x, y int) int {
	return g.grid[y][x]
}

func (g *Grid) set(x, y, v int) {
	delete(g.known, g.grid[y][x])
	g.grid[y][x] = v
	g.known[v] = &Point{x, y}
}

func (g *Grid) knows(v int) bool {
	_, ok := g.known[v]
	return ok
}

func (g *Grid) getPoint(v int) *Point {
	r, _ := g.known[v]
	return r
}

func NewGrid(size int) *Grid {
	g := [][]int{}
	for range size {
		g = append(g, make([]int, size, size))
	}
	return &Grid{
		g,
		make(map[int]*Point),
		size,
	}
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

func solve(input []string) []string {
	m := make(map[int][]int)

	for _, i := range input {
		a, b := parseLine(i)
		if _, ok := m[a]; !ok {
			m[a] = []int{}
		}
		m[a] = append(m[a], b...)

		for _, v := range b {
			if _, ok := m[v]; !ok {
				m[v] = []int{}
			}
			m[v] = append(m[v], a)
		}
	}

	grid := buildGrid(m, int(math.Sqrt(float64(len(m)))))

	// determine rotation
	// determine offset
	p1 := grid.getPoint(1)
	p2 := grid.getPoint(2)
	p3 := grid.getPoint(3)

	q1 := &Point{47, 30}
	q2 := &Point{29, 59}
	q3 := &Point{56, 35}

	mod := detVariableOffset(p1, p2, p3, q1, q2, q3, grid.size)

	xOffset := q1.x - mod.apply(p1, grid.size).x
	yOffset := q1.y - mod.apply(p1, grid.size).y

	target := mod.apply(grid.getPoint(2026), grid.size)

	resultX := target.x + xOffset
	resultY := target.y + yOffset

	return []string{fmt.Sprintf("%d,%d", int(resultX), int(resultY))}
}

func detVariableOffset(p1, p2, p3, q1, q2, q3 *Point, size int) PointModifier {
	possibleModifiers := []PointModifier{
		{x: noop, y: noop},             // identity
		{x: inv, y: noop},              // flip left/right
		{x: noop, y: inv},              // flip top/bottom
		{x: inv, y: inv},               // rotate 180
		{x: noop, y: noop, swap: true}, // transpose (reflect main diagonal)
		{x: inv, y: noop, swap: true},  // rotate 90 clockwise
		{x: noop, y: inv, swap: true},  // rotate 90 counter-clockwise
		{x: inv, y: inv, swap: true},   // reflect anti-diagonal
	}

	for _, m := range possibleModifiers {
		tp1 := m.apply(p1, size)
		tp2 := m.apply(p2, size)
		tp3 := m.apply(p3, size)
		fmt.Printf("trying modifier: p1->(%d,%d) p2->(%d,%d) p3->(%d,%d)\n", tp1.x, tp1.y, tp2.x, tp2.y, tp3.x, tp3.y)
		pass := doesDeltaMatch(tp1, tp2, tp3, q1, q2, q3)
		if pass {
			return m
		}
	}

	panic("No solution found")
}

func doesDeltaMatch(p1, p2, p3, q1, q2, q3 *Point) bool {
	d1 := &Point{q1.x - q2.x, q1.y - q2.y}
	d2 := &Point{q1.x - q3.x, q1.y - q3.y}
	e1 := &Point{p1.x - p2.x, p1.y - p2.y}
	e2 := &Point{p1.x - p3.x, p1.y - p3.y}
	fmt.Printf("delta d1=(%d,%d) d2=(%d,%d) vs e1=(%d,%d) e2=(%d,%d)\n",
		d1.x, d1.y, d2.x, d2.y, e1.x, e1.y, e2.x, e2.y)
	return d1.equals(e1) && d2.equals(e2)
}

func parseLine(input string) (int, []int) {
	parts := strings.Split(input, "-")
	a, _ := strconv.Atoi(parts[0])
	b := []int{}
	for _, v := range strings.Split(parts[1], ",") {
		_b, _ := strconv.Atoi(v)
		b = append(b, _b)
	}
	return a, b
}

func buildGrid(m map[int][]int, size int) *Grid {
	// build grid
	g := NewGrid(size)

	entry := -1

	// pick corner
	for k, v := range m {
		if len(v) == 2 {
			entry = k
			break
		}
	}

	g.set(0, 0, entry)

	q := NewQueue()

	g.set(1, 0, m[entry][0])

	q.Add(&Point{0, 1})
	q.Add(&Point{2, 0})

	for q.Size() > 0 {
		p := q.Get()

		if g.get(p.x, p.y) != 0 {
			continue
		}

		setNeighbors := getNeighbors(g, p)
		if len(setNeighbors) == 0 {
			panic("Huh?")
		}
		candidates := m[setNeighbors[0]]
		if len(setNeighbors) > 1 {
			i := 1
			for i < len(setNeighbors) {
				candidates = intersect(candidates, m[setNeighbors[i]])
				i += 1
			}
		}
		openCandidates := []int{}
		for _, v := range candidates {
			if !g.knows(v) {
				openCandidates = append(openCandidates, v)
			}
		}
		if len(openCandidates) == 0 {
			panic("Duplicate? In MY queue?")
		} else if len(openCandidates) > 1 {
			q.Add(p)
		} else {
			g.set(p.x, p.y, openCandidates[0])
			if p.x < g.size-1 {
				c := &Point{p.x + 1, p.y}
				if g.get(c.x, c.y) == 0 {
					q.Add(c)
				}
			}
			if p.y < g.size-1 {
				c := &Point{p.x, p.y + 1}
				if g.get(c.x, c.y) == 0 {
					q.Add(c)
				}
			}
		}
	}

	return g
}

func getNeighbors(g *Grid, p *Point) []int {
	buffer := []int{}
	if p.x > 0 {
		buffer = append(buffer, g.get(p.x-1, p.y))
	}
	if p.y > 0 {
		buffer = append(buffer, g.get(p.x, p.y-1))
	}

	if p.x < g.size-1 {
		buffer = append(buffer, g.get(p.x+1, p.y))
	}
	if p.y < g.size-1 {
		buffer = append(buffer, g.get(p.x, p.y+1))
	}
	result := []int{}
	for _, v := range buffer {
		if v != 0 {
			result = append(result, v)
		}
	}

	return result
}

func intersect(a, b []int) []int {
	k := make(map[int]bool)
	for _, v := range a {
		k[v] = true
	}
	result := []int{}
	for _, v := range b {
		if _, ok := k[v]; ok {
			result = append(result, v)
		}
	}
	return result
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
