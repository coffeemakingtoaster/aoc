package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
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

func solve(input []string) []string {
	sum := 0
	for _, i := range input {
		r := regexp.MustCompile(`mul\([0-9]{1,3},[0-9]{1,3}\)`)
		matches := r.FindAllString(i, -1)
		for _, val := range matches {
			trimmed := strings.ReplaceAll(val, "mul(", "")
			trimmed = strings.ReplaceAll(trimmed, ")", "")
			c := strings.Split(trimmed, ",")
			a, _ := strconv.Atoi(c[0])
			b, _ := strconv.Atoi(c[1])
			sum += a * b
		}
	}
	return []string{fmt.Sprintf("%v", sum)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
