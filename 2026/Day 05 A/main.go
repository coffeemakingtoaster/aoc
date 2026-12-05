package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type transform func(string) string

type TransformType int

const (
	APPEND TransformType = iota
	MULTIPLY
	DIVIDE
	REPLACE
	OCT
	BKSP
)

const max_depth = 3

var operations = []transform{}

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
	buildOperations(input[0])
	numbers := deduplicate(getPermutations(0, "0"))

	res := 0
	for _, v := range numbers {
		a, _ := strconv.Atoi(v)
		res += a
	}

	return []string{fmt.Sprintf("%d", res)}
}

func tidy(v string) string {
	if len(v) == 0 {
		return "0"
	}
	if len(v) > 1 && strings.HasPrefix(v, "0") {
		return strings.TrimPrefix(v, "0")
	}
	return v
}

func buildOperations(input string) {
	ops := strings.Split(input, " ")
	for _, rawOp := range ops {
		if !strings.HasPrefix(rawOp, "[") || !strings.HasSuffix(rawOp, "]") {
			fmt.Printf("Invalid op: %s\n", rawOp)
			continue
		}
		var opFunc transform
		op := strings.TrimSuffix(strings.TrimPrefix(rawOp, "["), "]")
		switch determineTransformType(op) {
		case APPEND:
			opFunc = func(s string) string {
				return tidy(s + op)
			}
		case MULTIPLY:
			a, _ := strconv.Atoi(op[1:])
			opFunc = func(s string) string {
				v, _ := strconv.Atoi(s)
				return tidy(strconv.Itoa(v * a))
			}
		case DIVIDE:
			a, _ := strconv.Atoi(op[1:])
			opFunc = func(s string) string {
				v, _ := strconv.Atoi(s)
				return tidy(strconv.Itoa(v / a))
			}
		case REPLACE:
			parts := strings.Split(op, "->")
			from := parts[0]
			to := parts[1]
			opFunc = func(s string) string {
				if s == "0" {
					return to
				}
				return tidy(strings.ReplaceAll(s, from, to))
			}
		case OCT:
			// TODO: implement this myself :)
			opFunc = func(s string) string {
				v, _ := strconv.Atoi(s)
				return tidy(strconv.FormatInt(int64(v), 8))
			}

		case BKSP:
			opFunc = func(s string) string {
				return tidy(s[:len(s)-1])
			}
		}

		operations = append(operations, opFunc)
	}
}

func determineTransformType(input string) TransformType {
	if len(input) == 1 {
		return APPEND
	}

	if input == "oct" {
		return OCT
	}

	if input == "bksp" {
		return BKSP
	}

	if strings.HasPrefix(input, "*") {
		return MULTIPLY
	}
	if strings.HasPrefix(input, "/") {
		return DIVIDE
	}
	if strings.Contains(input, "->") {
		return REPLACE
	}
	fmt.Printf("Input %s did not match instruction\n", input)
	return APPEND
}

func getPermutations(depth int, val string) []string {
	if depth == max_depth {
		return []string{val}
	}
	res := []string{}

	for _, o := range operations {
		res = append(res, getPermutations(depth+1, o(val))...)
	}

	return res
}

func deduplicate(input []string) []string {
	v := make(map[string]bool)
	result := []string{}
	for _, r := range input {
		if _, ok := v[r]; !ok {
			result = append(result, r)
		}
		v[r] = true
	}
	return result
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
