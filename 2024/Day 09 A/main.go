package main

import (
	"bufio"
	"fmt"
	"os"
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

func toIntArray(input string) []int {
	res := []int{}
	for _, i := range input {
		v, _ := strconv.Atoi(string(i))
		res = append(res, v)
	}
	return res
}

func calc(id_start, length, val int) int {
	res := 0
	for i := range length {
		//fmt.Printf("%d * %d\n", val, id_start+i)
		res += val * (id_start + i)
	}
	return res
}

func solve(input []string) []string {
	sum := 0
	diskImage := toIntArray(input[0])

	left, right := 0, len(diskImage)-1
	if len(diskImage)%2 == 0 {
		right--
	}

	block_id := 0
	file_id := 0
	rev_file_id := int(len(diskImage) / 2)
	for left <= right {
		sum += calc(block_id, diskImage[left], file_id)
		block_id += diskImage[left]
		diskImage[left] = 0
		file_id++
		left++
		for diskImage[left] > 0 {
			if diskImage[right] == 0 {
				diskImage[right-1] = 0
				right -= 2
				rev_file_id--
			}
			now := min(diskImage[left], diskImage[right])
			sum += calc(block_id, now, rev_file_id)
			diskImage[right] -= now
			diskImage[left] -= now
			block_id += now
		}
		left++
	}
	fmt.Println("")
	return []string{fmt.Sprintf("%d", sum)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
