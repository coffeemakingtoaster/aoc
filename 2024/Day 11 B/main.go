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

func upsert(m map[string]int, k string, val int) map[string]int {
	v, ok := m[k]
	if ok {
		m[k] = v + val
		return m
	}
	m[k] = val
	return m
}

func getsum(m map[string]int) int {
	sum := 0
	for _, v := range m {
		sum += v
	}
	return sum
}

func solve(input []string) []string {
	tmp := strings.Split(input[0], " ")
	stones := map[string]int{}
	for _, v := range tmp {
		upsert(stones, v, 1)
	}
	for x := range 75 {
		fmt.Printf("Now at iteration %d\n", x)
		newmap := map[string]int{}

		for k, v := range stones {
			if k == "0" {
				upsert(newmap, "1", v)
				continue
			}
			stone := strings.TrimSpace(k)
			if len(stone)%2 == 0 {
				split := len(stone) / 2
				r, _ := strconv.Atoi(stone[split:])
				upsert(newmap, fmt.Sprintf("%d", r), v)
				upsert(newmap, stone[:split], v)
				continue
			}
			stone_val, _ := strconv.Atoi(stone)
			upsert(newmap, fmt.Sprintf("%d", stone_val*2024), v)
		}
		stones = newmap
	}
	//fmt.Printf("%v\n", stones)

	return []string{fmt.Sprintf("%d", getsum(stones))}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
