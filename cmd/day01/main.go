package main

import (
	"fmt"
	"math"

	"github.com/mbe81/advent-of-code-2026/lib/input"
)

type Ranking struct {
	id    int
	count int
}

func main() {
	var containers = input.ReadNumbers("./cmd/day01/input.txt")

	part1 := solvePart1(containers)
	part2 := solvePart2(containers)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}

func solvePart1(containers []int) int {
	var counts = make(map[int]int)
	for _, c := range containers {
		counts[c]++
	}

	var top [3]Ranking
	for id, count := range counts {
		cur := Ranking{id, count}
		for i := range top {
			if cur.count > top[i].count {
				top[i], cur = cur, top[i]
			}
		}
	}

	var result = 1
	for _, ranking := range top {
		result *= ranking.id
	}

	return result
}

func solvePart2(containers []int) int {
	var counts = make(map[int]int)
	for _, c := range containers {
		counts[c]++
	}

	var bottom [3]Ranking
	for i := range bottom {
		bottom[i].count = math.MaxInt
	}
	for id, count := range counts {
		cur := Ranking{id, count}
		for i := range bottom {
			if cur.count < bottom[i].count {
				bottom[i], cur = cur, bottom[i]
			}
		}
	}

	var result = 1
	for _, ranking := range bottom {
		result *= ranking.id
	}

	return result
}
