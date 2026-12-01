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

func findAllIndized(input, target string) []int {
	a := input[:]
	res := []int{}
	offset := 0
	for strings.Index(a, target) != -1 {
		fmt.Println(a)
		idx := strings.Index(a, target)
		res = append(res, idx+offset)
		offset += idx + len(target)
		a = a[idx+len(target):]
	}
	return res
}

func replaceAtIndex(in string, r rune, i int) string {
	out := []rune(in)
	out[i] = r
	return string(out)
}

func cleanString(raw string) string {
	no := findAllIndized(raw, "don't()")
	if len(no) < 0 {
		return raw
	}

	if !(no[len(no)-1] < len(raw)) {
		panic("no too high")
	}

	yes := append([]int{0}, findAllIndized(raw, "do()")...)

	if !(yes[len(yes)-1] < len(raw)) {
		panic("yes too high")
	}

	is_relevant := true
	for i := range len(raw) {
		// Have we hit a dont?
		if len(no) > 0 {
			if i == no[0] {
				fmt.Println("now irrelevant")
				is_relevant = false
				no = no[1:]
			}
		}
		if len(yes) > 0 {
			if i == yes[0] {
				is_relevant = true
				yes = yes[1:]
			}
		}
		if !is_relevant {
			raw = replaceAtIndex(raw, '_', i)
		}
	}
	return raw
}

func solve(input []string) []string {
	sum := 0
	joined := strings.Join(input[:], " ")
	cleaned := cleanString(joined)
	r := regexp.MustCompile(`mul\([0-9]{1,3},[0-9]{1,3}\)`)
	matches := r.FindAllString(cleaned, -1)
	for _, v := range matches {
		fmt.Println(v)
		trimmed := strings.ReplaceAll(v, "mul(", "")
		trimmed = strings.ReplaceAll(trimmed, ")", "")
		c := strings.Split(trimmed, ",")
		a, _ := strconv.Atoi(c[0])
		b, _ := strconv.Atoi(c[1])
		sum += a * b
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
