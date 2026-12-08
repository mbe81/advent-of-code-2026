package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mbe81/advent-of-code-2026/lib/input"
)

func main() {
	lines := input.ReadLines("./cmd/day08/input.txt")

	seed := strings.Replace(lines[0], "Seed: ", "", -1)
	start, _ := strconv.Atoi(strings.Replace(lines[1], "Password start: ", "", -1))
	length, _ := strconv.Atoi(strings.Replace(lines[2], "Password length: ", "", -1))

	part1 := solvePart1(seed, start, length)

	fmt.Println("Part 1:", part1)
}

func solvePart1(seed string, start, length int) string {
	i := 0
	for len(seed) < start+length {
		seed = seed + reverse(seed[i:i+i+1])
		i++
	}
	return seed[start-1 : start+length-1]
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	result := string(r)
	return result
}
