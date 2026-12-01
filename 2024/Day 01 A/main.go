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

func partition(arr []int, low int, high int) ([]int, int) {
	pivot := arr[high]
	i := low
	for j := low; j < high; j++ {
		if arr[j] < pivot {
			arr[i], arr[j] = arr[j], arr[i]
			i++
		}
	}
	arr[i], arr[high] = arr[high], arr[i]
	return arr, i
}

func quickSort(arr []int, low, high int) []int {
	if low < high {
		var p int
		arr, p = partition(arr, low, high)
		arr = quickSort(arr, low, p-1)
		arr = quickSort(arr, p+1, high)
	}
	return arr
}

func sortArray(arr []int) []int {
	return quickSort(arr, 0, len(arr)-1)
}

func solve(input []string) []string {
	a := []int{}
	b := []int{}
	for _, line := range input {
		parts := strings.Split(line, "  ")
		a_val, _ := strconv.Atoi(parts[0])
		b_val, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		a = append(a, a_val)
		b = append(b, b_val)
	}
	a_sorted := sortArray(a)
	b_sorted := sortArray(b)

	sum := 0
	for i := range len(a) {
		sum += max(a_sorted[i]-b_sorted[i], b_sorted[i]-a_sorted[i])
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
