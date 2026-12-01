package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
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
	counter := make(map[string]int)

	for _, v := range input {
		if _, ok := counter[v]; !ok {
			counter[v] = 0
		}
		counter[v] = counter[v] + 1
	}

	topValues := input[:3]
	topValuesCount := []int{10000000, 10000000, 10000000}

	for k, v := range counter {
		if v > topValuesCount[2] {
			continue
		}
		if v < topValuesCount[0] {
			topValuesCount = slices.Insert(topValuesCount, 0, v)[:3]
			topValues = slices.Insert(topValues, 0, k)[:3]
		} else if v < topValuesCount[1] {
			topValuesCount = slices.Insert(topValuesCount, 1, v)[:3]
			topValues = slices.Insert(topValues, 1, k)[:3]
		} else {
			topValuesCount = slices.Insert(topValuesCount, 2, v)[:3]
			topValues = slices.Insert(topValues, 2, k)[:3]
		}
	}

	//fmt.Printf("%v", topValues)

	res := 0
	for _, i := range topValues {
		v, _ := strconv.Atoi(i)
		if res == 0 {
			res = v
		} else {
			res = res * v
		}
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
