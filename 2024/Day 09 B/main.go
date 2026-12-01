package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type Node struct {
	id      int
	size    int
	is_file bool
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	var lines []string

	for {
		// Read a line using ReadLine
		line, isPrefix, err := reader.ReadLine()
		if err != nil {
			// If EOF, break the loop
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}

		// If the line is too long, handle continuation
		var fullLine bytes.Buffer
		fullLine.Write(line)
		for isPrefix {
			line, isPrefix, err = reader.ReadLine()
			if err != nil {
				return nil, err
			}
			fullLine.Write(line)
		}

		// Append the full line to the result
		lines = append(lines, fullLine.String())
	}

	return lines, nil
}

func toNodeArray(input string) []Node {
	res := []Node{}
	fileId := 0
	for i, v := range input {
		n_v, _ := strconv.Atoi(string(v))

		n := Node{
			fileId,
			n_v,
			i%2 == 0,
		}
		if i%2 == 0 {
			fileId++
		}

		res = append(res, n)
	}
	return res
}

func calc(id_start, length, val int) int {
	res := 0
	for i := range length {
		res += val * (id_start + i)
	}
	return res
}

func cleanupDisk(diskImage []Node) []Node {
	for i := range diskImage {
		idx := len(diskImage) - 1 - i
		n := diskImage[idx]
		if !n.is_file || n.size == 0 {
			continue
		}
		for idy := range idx {
			idv := diskImage[idy]
			if idv.is_file {
				continue
			}
			if idv.size >= n.size {
				diskImage[idy].size -= n.size
				diskImage[idx] = Node{
					0,
					n.size,
					false,
				}

				diskImage = slices.Insert(diskImage, idy, n)

				break
			}
		}
	}
	return diskImage
}

func solve(input []string) []string {
	sum := 0
	diskImage := toNodeArray(input[0])
	diskImage = cleanupDisk(diskImage)

	blockId := 0
	for _, n := range diskImage {
		if n.is_file {
			sum += calc(blockId, n.size, n.id)
		}
		blockId += n.size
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
