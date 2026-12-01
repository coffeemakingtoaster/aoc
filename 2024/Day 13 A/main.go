package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

type Machine struct {
	PrizePos   Point
	ADirection Point
	BDirection Point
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

func parseToMachines(input []string) []Machine {
	res := []Machine{}

	machineLine := 0
	currMachine := Machine{}

	for _, l := range input {
		if len(l) == 0 {
			machineLine = 0
			currMachine = Machine{}
			continue
		}
		if machineLine == 0 || machineLine == 1 {
			// Find Button values
			rX := regexp.MustCompile(`X[+|-][0-9]*,`)
			matchX := rX.FindString(l)
			matchX = strings.Replace(matchX, "X", "", 1)
			matchX = strings.Replace(matchX, "+", "", 1)
			matchX = strings.Replace(matchX, ",", "", 1)

			rY := regexp.MustCompile(`Y[+|-][0-9]*$`)
			matchY := rY.FindString(l)
			matchY = strings.Replace(matchY, "Y", "", 1)
			matchY = strings.Replace(matchY, "+", "", 1)

			y, _ := strconv.Atoi(matchY)
			x, _ := strconv.Atoi(matchX)

			if machineLine == 0 {
				currMachine.ADirection = Point{x, y}
			} else {
				currMachine.BDirection = Point{x, y}
			}
		} else if machineLine == 2 {
			rX := regexp.MustCompile(`X=[0-9]*,`)
			matchX := rX.FindString(l)
			matchX = strings.Replace(matchX, "X", "", 1)
			matchX = strings.Replace(matchX, "=", "", 1)
			matchX = strings.Replace(matchX, ",", "", 1)
			rY := regexp.MustCompile(`Y=[0-9]*$`)
			matchY := rY.FindString(l)
			matchY = strings.Replace(matchY, "Y", "", 1)
			matchY = strings.Replace(matchY, "=", "", 1)

			y, _ := strconv.Atoi(matchY)
			x, _ := strconv.Atoi(matchX)
			currMachine.PrizePos = Point{x, y}
			res = append(res, currMachine)
		} else {
			fmt.Println("Something went wrong during parsing")
		}
		machineLine++
	}

	return res
}

func solveMachine(machine Machine) int {
	currPos := Point{0, 0}
	viable := []int{}
	// Limit to 100 input
	for i := range 100 {
		diff := Point{machine.PrizePos.X - currPos.X, machine.PrizePos.Y - currPos.Y}
		if diff.X < 0 || diff.Y < 0 {
			continue
		}

		xFactor := diff.X / machine.ADirection.X
		yFactor := diff.Y / machine.ADirection.Y

		// B button is cheaper
		currPos.X += machine.BDirection.X
		currPos.Y += machine.BDirection.Y

		if xFactor != yFactor {
			continue
		}

		if xFactor > 100 {
			continue
		}

		if diff.X%machine.ADirection.X == 0 {
			viable = append(viable, i+xFactor*3)
		}
	}
	if len(viable) == 0 {
		return 0
	}
	return slices.Min(viable)
}

func solve(input []string) []string {
	machines := parseToMachines(input)
	fmt.Printf("Found %d machines\n", len(machines))

	sum := 0
	for _, machine := range machines {
		sum += solveMachine(machine)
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
