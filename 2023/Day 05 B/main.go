package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

var stages = []string{"seeds", "soil", "fertilizer", "water", "light", "temperature", "humidity", "location"}

type Seed struct {
	value      int
	valueRange int
	depth      int
}

func (s *Seed) Merge(otherS *Seed) {
	// TODO: Check if merge is possible?
	end := max(otherS.value+otherS.valueRange, s.depth+s.value)
	s.value = min(otherS.value, s.value)
	s.valueRange = end - s.value
}

type Filter struct {
	inRange  [][]int
	outStart []int
}

func sortSeeds(seeds []*Seed) []*Seed {
	if len(seeds) == 0 {
		return []*Seed{}
	}
	sort.Slice(seeds, func(i, j int) bool {
		return seeds[i].value < seeds[j].value
	})
	returnSeeds := []*Seed{seeds[0]}
	for _, s := range seeds {
		comp := returnSeeds[len(returnSeeds)-1]
		if s.value >= comp.value && s.value <= comp.value+comp.valueRange {
			comp.Merge(s)
		} else {
			returnSeeds = append(returnSeeds, s)
		}
	}
	fmt.Printf("Received %d seeds, merged into %d seeds!\n", len(seeds), len(returnSeeds))
	return returnSeeds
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

func (f Filter) spliceSeeds(seeds []*Seed) []*Seed {
	addedSeeds := []*Seed{}
	for _, s := range seeds {
		for j := range f.inRange {
			// TODO: This would likely be faster if filters were sorted...oh well
			low := f.inRange[j][0]
			high := f.inRange[j][1]
			seedUpper := s.value + s.valueRange
			if seedUpper < low || s.value > high {
				continue
			}
			newSeed := Seed{}
			//fmt.Printf("%d->%d\n", low, high)
			if s.value < low {
				fmt.Printf("[%d-%d]  -> ", s.value, seedUpper)
				newSeed.value = s.value
				newSeed.valueRange = low - s.value - 1
				s.value = low
				s.valueRange = seedUpper - s.value
				addedSeeds = append(addedSeeds, &newSeed)
				fmt.Printf("x[%d-%d] & [%d-%d]\n", s.value, s.value+s.valueRange, newSeed.value, newSeed.value+newSeed.valueRange)
			}
			if seedUpper > high {
				fmt.Printf("[%d-%d]  -> ", s.value, seedUpper)
				newSeed.value = high + 1
				newSeed.valueRange = seedUpper - (high + 1)
				s.valueRange = high - s.value
				addedSeeds = append(addedSeeds, &newSeed)
				fmt.Printf("y[%d-%d] & [%d-%d]\n", s.value, s.value+s.valueRange, newSeed.value, newSeed.value+newSeed.valueRange)
			}
			s.value = s.value - low + f.outStart[j]
			break
			// In this case the seed does not leave the filter range in any direction
		}
	}

	if len(addedSeeds) > 0 {
		seeds = append(seeds, f.spliceSeeds(addedSeeds)...)
	}

	return seeds
}

func (f Filter) Apply(seeds []*Seed) []*Seed {
	return f.spliceSeeds(seeds)
	/*
		for _, s := range newSeeds {
			for i, r := range f.inRange {
				low := r[0]
				high := r[1]
				if s.value < high && s.value > low {
					s.value = s.value - low + f.outStart[i]
					break
				}
			}
		}
		return newSeeds
	*/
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
	i := 1
	for i < len(rawNumbers) {
		a, _ := strconv.Atoi(rawNumbers[i])
		i++
		b, _ := strconv.Atoi(rawNumbers[i])
		i++
		res = append(res, &Seed{value: a, valueRange: b, depth: 0})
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
	fmt.Printf("%s: ", stages[0])
	for _, s := range seeds {
		fmt.Printf("%d ", s.value)
	}
	fmt.Println("")

	for i, f := range filters {
		seeds = f.Apply(sortSeeds(seeds))
		fmt.Printf("%s: ", stages[i+1])
		for _, s := range seeds {
			fmt.Printf("%d ", s.value)
		}
		fmt.Println("")
	}
	return []string{fmt.Sprintf("%d", sortSeeds(seeds)[0].value)}
}

func main() {
	// TODO: TOO HIGH :/
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
