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
	part2 := solvePart2(seed, start, length)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)

}

func solvePart1(seed string, start, length int) string {
	i := 0
	for len(seed) < start+length {
		seed += reverse(seed[i : i+i+1])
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

func solvePart2(seed string, start, length int) string {
	start += 100000000000000
	var result string
	for i := 0; i < length; i++ {
		pos := start - 1 + i
		result += getCharacter(seed, pos)
	}
	return result
}

func getCharacter(seed string, pos int) string {
	for pos >= len(seed) {
		step, blockStart := 1, len(seed)
		for blockStart+step <= pos {
			blockStart += step
			step++
		}
		offset := pos - blockStart
		sourceEnd := 2*step - 2
		pos = sourceEnd - offset
	}
	return seed[pos : pos+1]
}
