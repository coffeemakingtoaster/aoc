package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	x, y int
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
	known map[int]bool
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
	g.known[v] = true
}

func (g *Grid) knows(v int) bool {
	_, ok := g.known[v]
	return ok
}

func NewGrid(size int) *Grid {
	g := [][]int{}
	for range size {
		g = append(g, make([]int, size, size))
	}
	return &Grid{
		g,
		make(map[int]bool),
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

	result := getGridMid(m, int(math.Sqrt(float64(len(m)))))

	return []string{fmt.Sprintf("%d", result)}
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

func getGridMid(m map[int][]int, size int) int {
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

		if g.get(int(size/2), int(size/2)) != 0 {
			break
		}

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

	return g.get(int(size/2), int(size/2))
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
