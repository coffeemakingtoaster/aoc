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
		curr := input[i]
		if len(curr) == 0 {
			i++
			continue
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
		if is_valid {
			val, _ := strconv.Atoi(split[(len(split)-1)/2])
			sum += val
		}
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
