package main

import (
	"fmt"
	"strings"

	"github.com/mbe81/advent-of-code-2026/lib/input"
)

func main() {
	program := input.ReadLine("./cmd/day02/input.txt")

	part1 := solvePart1(program)
	part2 := solvePart2(program)

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}

func solvePart1(program string) int {
	waypoints := "roygbvroygbv"
	var distance int
	for _, instr := range program {
		for d, w := range waypoints[distance%6+0 : distance%6+7] {
			if instr == w && d > 0 {
				distance += d
				break
			}
		}
	}
	return distance
}

func solvePart1v2(program string) int {
	const colors = "roygbv"
	n := len(colors)
	distance := 0
	for _, instr := range program {
		target := strings.IndexRune(colors, instr)
		distance += (target-distance%n+n-1)%n + 1 // 1..n steps forward
	}
	return distance
}

func solvePart2(program string) int {
	var counts = make(map[rune]int)
	for _, c := range program {
		counts[c]++
	}

	// preferred order for maximum distance is 'rvbgyo'
	newProgram := strings.Repeat("r", counts['r']) +
		strings.Repeat("v", counts['v']) +
		strings.Repeat("b", counts['b']) +
		strings.Repeat("g", counts['g']) +
		strings.Repeat("y", counts['y']) +
		strings.Repeat("o", counts['o'])

	return solvePart1(newProgram)
}
