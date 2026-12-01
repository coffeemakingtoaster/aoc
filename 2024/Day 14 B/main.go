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

func getQuadrantAfterSteps(robot Robot) int {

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

func drawGrid(robots []Robot) {
	grid := [][]rune{}
	for range GRID_SIZE_Y {
		x := []rune{}
		for range GRID_SIZE_X {
			x = append(x, '.')
		}
		grid = append(grid, x)
	}

	for _, r := range robots {
		grid[r.Position.Y][r.Position.X] = '#'
	}

	for _, l := range grid {
		for x := range l {
			fmt.Printf("%v", string(l[x]))
		}
		fmt.Println("")
	}
}

func solve(input []string) []string {
	sum := 1
	robots := parseRobots(input)
	currMinS := 1
	currMinV := 99999999999999
	for range 1000 {
		quadrants := []int{0, 0, 0, 0, 0}
		for i, _ := range robots {
			robots[i].Position = Point{
				robots[i].Position.X + robots[i].Direction.X,
				robots[i].Position.Y + robots[i].Direction.Y,
			}

			if robots[i].Position.Y < 0 {
				robots[i].Position.Y += GRID_SIZE_Y
			}

			if robots[i].Position.X < 0 {
				robots[i].Position.X += GRID_SIZE_X
			}

			if robots[i].Position.Y >= GRID_SIZE_Y {
				robots[i].Position.Y -= GRID_SIZE_Y
			}

			if robots[i].Position.X >= GRID_SIZE_X {
				robots[i].Position.X -= GRID_SIZE_X
			}

			quadrants[getQuadrantAfterSteps(robots[i])]++
		}
		if quadrants[4] < currMinV {
			currMinS = sum
			currMinV = quadrants[4]
			drawGrid(robots)
		}
		sum++
	}

	return []string{fmt.Sprintf("%d", currMinS)}
}

func main() {
	content, _ := readLines("./in.txt")
	solution := solve(content)
	for _, line := range solution {
		fmt.Println(line)
	}
}
