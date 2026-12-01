package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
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

func solve(input []string) []string {
	sum := 0
	re := regexp.MustCompile("[0-9]")

	for _, v := range input {
		first_digit := re.FindString(v)
		second_digit := re.FindString(reverse(v))
		n, _ := strconv.Atoi(first_digit + second_digit)
		sum = sum + n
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
