package main

import (
	"bufio"
	"fmt"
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

func check(target int, values []int, current int) bool {
	if len(values) == 0 || current > target {
		return current == target
	}
	concat, _ := strconv.Atoi(fmt.Sprintf("%d%d", current, values[0]))
	return check(target, values[1:], current*values[0]) || check(target, values[1:], current+values[0]) || check(target, values[1:], concat)
}

func solve(input []string) []string {
	sum := 0

	for _, l := range input {
		split := strings.Split(l, " ")
		t := strings.TrimSpace(strings.Replace(split[0], ":", "", 1))
		target, _ := strconv.Atoi(t)
		values := []int{}
		for i := range split {
			if i == 0 {
				continue
			}
			v, _ := strconv.Atoi(strings.TrimSpace(split[i]))
			values = append(values, v)
		}
		if check(target, values[1:], values[0]) {
			sum += target
		}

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
