package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Seed struct {
	value int
	depth int
}

type Filter struct {
	inRange  [][]int
	outStart []int
}

func (f Filter) Print() {
	for i := range f.inRange {
		r := f.inRange[i]
		low := r[0]
		high := r[1]
		op := f.outStart[i]
		fmt.Printf("%d-%d -> %d\n", low, high, op)
	}
}

func (f Filter) Apply(s *Seed) {
	for i, r := range f.inRange {
		low := r[0]
		high := r[1]
		if s.value < high && s.value > low {
			s.value = s.value - low + f.outStart[i]
			return
		}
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

func getSeeds(line string) []*Seed {
	split := strings.SplitN(line, ":", 2)
	rawNumbers := strings.Split(split[1], " ")
	res := []*Seed{}
	for _, v := range rawNumbers {
		if len(v) == 0 {
			continue
		}
		n, _ := strconv.Atoi(v)
		res = append(res, &Seed{value: n, depth: 0})
	}
	return res
}

func consumeMap(input []string, y int) (Filter, int) {
	res := Filter{
		inRange:  make([][]int, 0),
		outStart: make([]int, 0),
	}
	line := input[y]
	for len(line) > 0 {
		if strings.Contains(line, ":") {
			y++
			line = input[y]
			continue
		}
		parts := strings.Split(line, " ")
		dest, _ := strconv.Atoi(parts[0])
		source, _ := strconv.Atoi(parts[1])
		size, _ := strconv.Atoi(parts[2])
		inRange := []int{source, source + size}
		outStart := dest
		res.inRange = append(res.inRange, inRange)
		res.outStart = append(res.outStart, outStart)
		y++
		if y == len(input) {
			break
		}
		line = input[y]
	}
	y++
	return res, y
}

func solve(input []string) []string {
	seeds := getSeeds(input[0])
	filters := []Filter{}
	y := 2
	for y < len(input) {
		var filter Filter
		filter, y = consumeMap(input, y)
		filters = append(filters, filter)
	}
	fmt.Printf("Found %d filters for %d seeds\n", len(filters), len(seeds))
	/*
		for i, f := range filters {
			fmt.Printf("Filter %d\n", i)
			f.Print()
		}
	*/
	res := -1
	for _, seed := range seeds {
		for _, f := range filters {
			f.Apply(seed)
		}
		if res == -1 {
			res = seed.value
		}
		res = min(seed.value, res)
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
