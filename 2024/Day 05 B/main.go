package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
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

func tidy(input string, ruleMap map[string][]string) string {
	curr := input
	if len(curr) == 0 {
		return curr
	}
	visited := []string{}
	split := strings.Split(curr, ",")
	j := len(split) - 1
	for x, v := range split {
		visited = append(visited, v)
		//  get ruleset for current
		val, ok := ruleMap[v]
		if !ok {
			j--
			continue
		}
		for _, y := range val {
			// not relevant
			if !slices.Contains(split, y) {
				continue
			}
			// has item already been visited?
			// if so -> wrong it should be behind current
			if slices.Contains(visited, y) {
				previdx := slices.Index(split, y)
				split[x], split[previdx] = split[previdx], split[x]
				rmidx := slices.Index(visited, y)
				visited = append(visited[:rmidx], visited[rmidx+1:]...)
			}
		}

	}
	return strings.Join(split[:], ",")
}

func isValid(input string, ruleMap map[string][]string) bool {
	curr := input
	if len(curr) == 0 {
		return true
	}
	visited := []string{}
	split := strings.Split(curr, ",")
	j := len(split) - 1
	is_valid := true
	for j >= 0 && is_valid {
		visited = append(visited, split[j])
		val, ok := ruleMap[split[j]]
		if !ok {
			j--
			continue
		}
		for _, v := range val {
			if !slices.Contains(visited, v) {
				if !slices.Contains(split, v) {
					continue
				}
				is_valid = false
				break
			}
		}
		j--
	}
	return is_valid
}

func solve(input []string) []string {
	sum := 0
	i := 0
	ruleMap := make(map[string][]string)
	// make ruleset
	for i < len(input) {
		if input[i] == "" {
			break
		}
		split := strings.Split(input[i], "|")
		ruleMap[split[0]] = append(ruleMap[split[0]], split[1])
		i++
	}

	for i < len(input) {
		if isValid(input[i], ruleMap) {
			i++
			continue
		}
		n := tidy(input[i], ruleMap)
		for !isValid(n, ruleMap) {
			n = tidy(n, ruleMap)
		}
		b := strings.Split(n, ",")

		val, _ := strconv.Atoi(b[(len(b)-1)/2])
		sum += val
		i++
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
