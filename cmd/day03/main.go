package main

import (
	"fmt"

	"github.com/mbe81/advent-of-code-2026/lib/input"
)

const Tree = '#'

func main() {
	forest := input.ReadMatrix("./cmd/day03/input.txt")

	part1 := solvePart1(forest)
	part2 := solvePart2(forest)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}

func solvePart1(forest [][]rune) int {
	squares := 0
	maxY, maxX := len(forest), len(forest[0])

	// walk through forest to spot each tree
	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
			if forest[y][x] != Tree {
				continue
			}
			// tree found, walk all positions on the same line to spot other trees
			for x2 := x + 1; x2 < maxX; x2++ {
				if forest[y][x2] != Tree {
					continue
				}
				// second tree found, check if it is part of a square
				d := x2 - x
				if y+d >= maxY {
					continue
				}
				x3, y3 := x, y+d
				x4, y4 := x2, y3
				if forest[y3][x3] == Tree && forest[y4][x4] == Tree {
					squares++
				}
			}
		}
	}

	return squares
}

func solvePart2(forest [][]rune) int {
	squares := 0
	maxY, maxX := len(forest), len(forest[0])

	// walk through forest to spot each tree
	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
			if forest[y][x] != Tree {
				continue
			}
			// tree found, walk all positions in the whole grid to spot other trees
			for x2 := x + 1; x2 < maxX; x2++ {
				for y2 := y; y2 < maxY; y2++ {
					if forest[y2][x2] != Tree {
						continue
					}
					// second tree found, check if it is part of a square
					dx := x2 - x
					dy := y2 - y
					x3, y3 := x-dy, y+dx
					x4, y4 := x2-dy, y2+dx
					if x3 < 0 || y3 >= maxY || x4 < 0 || y4 >= maxY {
						continue
					}
					if forest[y3][x3] == Tree && forest[y4][x4] == Tree {
						squares++
					}
				}
			}
		}
	}

	return squares
}
