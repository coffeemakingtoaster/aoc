package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Field struct {
	field []string
	gears map[string][]int
	x     int
	y     int
}

func isNum(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func (f *Field) consumeNumber() {
	rawNumber := ""
	val := string(boundSafeGet(f.field, f.x, f.y))
	for isNum(val) {
		rawNumber += val
		f.x += 1
		val = string(boundSafeGet(f.field, f.x, f.y))
	}
	n, err := strconv.Atoi(rawNumber)
	if err != nil {
		panic(err)
	}

	// assign to gears
	for _, y := range []int{f.y - 1, f.y, f.y + 1} {
		x := f.x - len(rawNumber) - 1
		for x <= f.x {
			if boundSafeGet(f.field, x, y) == '*' {
				key := fmt.Sprintf("%d_%d", x, y)
				if _, ok := f.gears[key]; ok {
					f.gears[key] = append(f.gears[key], n)
				} else {
					f.gears[key] = []int{n}
				}
			}
			x++
		}
	}
}

func (f *Field) scanField() {
	f.x = 0
	f.y = 0
	for f.y < len(f.field) {
		for f.x < len(f.field[0]) {
			_, err := strconv.Atoi(string(rune(f.field[f.y][f.x])))
			if err == nil {
				f.consumeNumber()
			}
			f.x++
		}
		f.x = 0
		f.y++
	}
}

func (f *Field) GetResolution() int {
	res := 0
	f.scanField()
	for _, v := range f.gears {
		if len(v) == 2 {
			res += v[0] * v[1]
		}
	}
	return res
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

func boundSafeGet(field []string, x, y int) rune {
	if x < 0 || y < 0 {
		return '.'
	}
	if y >= len(field) || x >= len(field[0]) {
		return '.'
	}
	return rune(field[y][x])
}

func solve(input []string) []string {
	field := Field{
		field: input,
		gears: make(map[string][]int),
		x:     0,
		y:     0,
	}
	sum := field.GetResolution()
	return []string{fmt.Sprintf("%d", sum)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
