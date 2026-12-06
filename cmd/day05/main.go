package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mbe81/advent-of-code-2026/lib/input"
)

var buttons []string

func main() {
	buttons = strings.Split(input.ReadLine("./cmd/day05/input.txt"), " ")

	part1 := solvePart1()
	part2 := solvePart2()

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}

func solvePart1() int {
	var reachable = make(map[string]struct{})
	var display = "0"

	recursionPart1(display, reachable, 1)

	return sum(reachable)
}

func recursionPart1(display string, reachable map[string]struct{}, depth int) {
	for _, button := range buttons {
		next := pressButton(display, button)
		if depth == 3 {
			reachable[next] = struct{}{}
			continue
		}
		recursionPart1(next, reachable, depth+1)
	}
}

func solvePart2() int {
	var reachable = make(map[string]struct{})
	var display = "0"

	recursionPart2(display, reachable)

	return sum(reachable)
}

func recursionPart2(display string, reachable map[string]struct{}) {
	for _, button := range buttons {
		next := pressButton(display, button)
		if len(next) > 4 {
			continue // doesn't fit on the screen
		}
		if _, seen := reachable[next]; seen {
			continue // already explored from here
		}
		reachable[next] = struct{}{}
		recursionPart2(next, reachable)
	}
}

func pressButton(display string, button string) string {
	switch {
	// [bksp]
	case button == "[bksp]":
		display = display[0 : len(display)-1]
		if display == "" {
			display = "0"
		}

	// [oct]
	case button == "[oct]":
		val, _ := strconv.Atoi(display)
		display = strconv.FormatInt(int64(val), 8)

	// [n->o]
	case strings.Contains(button, "->"):
		display = strings.Replace(display, button[1:2], button[4:5], -1)

	// [*n]
	case button[1] == '*':
		val, _ := strconv.Atoi(display)
		mul, _ := strconv.Atoi(button[2:3])
		display = strconv.Itoa(val * mul)

	// [/n]
	case button[1] == '/':
		val, _ := strconv.Atoi(display)
		div, _ := strconv.Atoi(button[2:3])
		display = strconv.Itoa(val / div)

	// [n]
	default:
		val, _ := strconv.Atoi(button[1:2])
		if display == "0" {
			display = strconv.Itoa(val)
		} else {
			display = display + strconv.Itoa(val)
		}
	}

	return display
}

func sum(reachable map[string]struct{}) int {
	var s = 0
	for i := range reachable {
		val, _ := strconv.Atoi(i)
		s += val
	}
	return s
}
