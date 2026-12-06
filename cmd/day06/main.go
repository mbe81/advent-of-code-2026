package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/mbe81/advent-of-code-2026/lib/input"
)

type XY struct {
	x, y int
}

func main() {
	lightbulbs := parseConnections(input.ReadLines("./cmd/day06/input.txt"))
	grid := buildGrid(lightbulbs)

	part1 := solvePart1(grid)
	part2 := solvePart2(grid)

	fmt.Println("Part 1:", part1)
	fmt.Printf("Part 2: %d,%d\n", part2.x, part2.y)
}

func solvePart1(grid [][]int) int {
	return grid[len(grid)/2][len(grid)/2]
}

func solvePart2(grid [][]int) XY {
	coords := make(map[int]XY)

	for y := range grid {
		for x := range grid[y] {
			if slices.Contains([]int{1, 2, 3, 2026}, grid[y][x]) {
				coords[grid[y][x]] = XY{x, y}
			}
		}
	}

	size := len(grid)
	for range 4 {
		match, c2026 := checkPosition(coords)
		if match {
			return c2026
		}

		flipped := flipHorizontal(coords, size)
		match, c2026 = checkPosition(flipped)
		if match {
			return c2026
		}

		coords = rotate(coords, size)
	}

	panic("no matching grid found")
}

func rotate(coords map[int]XY, size int) map[int]XY {
	rotated := maps.Clone(coords)
	for k := range rotated {
		rotated[k] = XY{x: size - rotated[k].y, y: rotated[k].x}
	}
	return rotated
}

func flipHorizontal(coords map[int]XY, size int) map[int]XY {
	flipped := maps.Clone(coords)
	for k := range flipped {
		flipped[k] = XY{x: size - flipped[k].x, y: flipped[k].y}
	}
	return flipped
}

func checkPosition(coords map[int]XY) (bool, XY) {
	offsetX, offsetY := 47-coords[1].x, 30-coords[1].y
	if coords[2].x+offsetX == 29 && coords[2].y+offsetY == 59 &&
		coords[3].x+offsetX == 56 && coords[3].y+offsetY == 35 {
		return true, XY{coords[2026].x + offsetX, coords[2026].y + offsetY}
	}
	return false, XY{}
}

func parseConnections(connections []string) map[int][]int {
	lightbulbs := make(map[int][]int)
	for _, connection := range connections {
		parts := strings.Split(connection, "-")
		from, _ := strconv.Atoi(parts[0])
		toConnections := strings.Split(parts[1], ",")

		for _, toConnection := range toConnections {
			to, _ := strconv.Atoi(toConnection)
			lightbulbs[from] = append(lightbulbs[from], to)
			lightbulbs[to] = append(lightbulbs[to], from)
		}
	}
	return lightbulbs
}

func buildGrid(lightbulbs map[int][]int) [][]int {
	size := int(math.Sqrt(float64(len(lightbulbs))))
	if size*size != len(lightbulbs) {
		panic("not a square")
	}

	grid := make([][]int, size)
	for i := 0; i < size; i++ {
		grid[i] = make([]int, size)
	}

	remaining := maps.Clone(lightbulbs)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			switch {
			case y == 0 && x == 0:
				grid[y][x] = takeBulb(remaining, 2)
			case y == 0:
				grid[y][x] = takeBulb(remaining, 3, grid[y][x-1])
			case x == 0:
				grid[y][x] = takeBulb(remaining, 3, grid[y-1][x])
			default:
				grid[y][x] = takeBulb(remaining, 4, grid[y-1][x], grid[y][x-1])
			}
		}
	}
	return grid
}

func takeBulb(remaining map[int][]int, maxConn int, neighbours ...int) int {
	for k, conns := range remaining {
		if len(conns) <= maxConn && containsAll(conns, neighbours) {
			delete(remaining, k)
			return k
		}
	}

	panic("no matching bulb")
}

func containsAll(big, small []int) bool {
	for _, v := range small {
		if !slices.Contains(big, v) {
			return false
		}
	}
	return true
}
