package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

type Point struct {
	X int
	Y int
}

type Robot struct {
	Position  Point
	Direction Point
}

/*
Q0 Q1
Q2 Q3
*/

const GRID_SIZE_X = 101
const GRID_SIZE_Y = 103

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

func parseRobots(input []string) []Robot {
	res := []Robot{}
	for _, l := range input {
		var startPosX, startPosY, directionX, directionY int
		fmt.Sscanf(l, "p=%d,%d v=%d,%d", &startPosX, &startPosY, &directionX, &directionY)
		res = append(res, Robot{Position: Point{startPosX, startPosY}, Direction: Point{directionX, directionY}})

	}
	return res
}

func getQuadrantAfterSteps(robot Robot, steps int) int {

	// Another possible solution would be distance stuff till reaching the end
	// determine both grid end intersections -> distance mod -> just calc the rest
	// but I am too lazy for math :)

	for range steps {
		robot.Position.X += robot.Direction.X
		robot.Position.Y += robot.Direction.Y

		if robot.Position.Y < 0 {
			robot.Position.Y += GRID_SIZE_Y
		}

		if robot.Position.X < 0 {
			robot.Position.X += GRID_SIZE_X
		}

		if robot.Position.Y >= GRID_SIZE_Y {
			robot.Position.Y -= GRID_SIZE_Y
		}

		if robot.Position.X >= GRID_SIZE_X {
			robot.Position.X -= GRID_SIZE_X
		}

	}

	final_x := robot.Position.X
	final_y := robot.Position.Y

	q := 0

	if final_x > (GRID_SIZE_X / 2) {
		q++
	}

	if final_y > (GRID_SIZE_Y / 2) {
		q += 2
	}

	if final_y == int(math.Floor(GRID_SIZE_Y/2)) || final_x == int(math.Floor(GRID_SIZE_X/2)) {
		return 4
	}
	return q

}

func solve(input []string) []string {
	sum := 1
	robots := parseRobots(input)
	quadrants := []int{0, 0, 0, 0, 0}
	for _, r := range robots {
		quadrants[getQuadrantAfterSteps(r, 100)]++
	}
	fmt.Printf("%v\n", quadrants)
	for q := range 4 {
		sum *= quadrants[q]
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
