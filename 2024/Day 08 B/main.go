package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct {
	X int
	Y int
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

func findStations(input []string) map[string][]Point {
	res := map[string][]Point{}
	for y := range len(input) {
		for x := range len(input[0]) {
			c := string(input[y][x])
			if c == "." {
				continue
			}
			p := Point{x, y}
			val, ok := res[c]
			if !ok {
				res[c] = []Point{p}
			} else {
				res[c] = append(val, p)
			}

		}
	}
	return res
}

func formatCords(x, y int) string {
	return fmt.Sprintf("%d;%d", x, y)
}

func inBounds(input []string, x, y int) bool {
	return x >= 0 && x < len(input[0]) && y >= 0 && y < len(input)
}

//func drawGridWithPos(){}

func solve(input []string) []string {
	visited := map[string]bool{}
	stations := findStations(input)

	// This is probably slow as shit
	for _, v := range stations {
		for i := range len(v) {
			for j := range len(v) {
				if i == j {
					continue
				}
				x_diff := v[i].X - v[j].X
				y_diff := v[i].Y - v[j].Y

				new_x, new_y := v[i].X, v[i].Y
				for inBounds(input, new_x, new_y) {
					visited[formatCords(new_x, new_y)] = true
					new_x, new_y = new_x+x_diff, new_y+y_diff
				}
			}
		}
	}
	return []string{fmt.Sprintf("%d", len(visited))}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
