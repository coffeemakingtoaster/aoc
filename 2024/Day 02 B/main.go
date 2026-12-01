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

func arrToInt(arr []string) []int {
	res := []int{}
	for _, val := range arr {
		v, _ := strconv.Atoi(strings.TrimSpace(val))
		res = append(res, v)
	}
	return res
}

func isSafe(arr []int) bool {
	is_increasing := arr[1]-arr[0] > 0
	for i := range len(arr) - 1 {
		diff := arr[i+1] - arr[i]
		if !is_increasing {
			diff = diff * -1
		}
		if diff < 1 || diff > 3 {
			return false
		}
	}
	return true
}

func bruteForce(arr []int) bool {
	if isSafe(arr) {
		return true
	}
	for i := range len(arr) {
		// save copy
		og := append([]int{}, arr...)

		b := append(og[:i], og[i+1:]...)
		if isSafe(b) {
			return true
		}
	}
	return false
}

func solve(input []string) []string {
	safe_count := 0
	for _, val := range input {
		arr := arrToInt(strings.Split(val, " "))
		if bruteForce(arr) {
			safe_count++
		}
	}
	return []string{fmt.Sprintf("%d", safe_count)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
