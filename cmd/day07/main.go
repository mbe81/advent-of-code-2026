package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mbe81/advent-of-code-2026/lib/input"
)

type Location struct {
	X, Y int
}

type Offset struct {
	From, To         string
	OffsetX, OffsetY int
}

type Between struct {
	LocationA string
	LocationB string
	LocationC string
}

func main() {
	locations, offsets, betweens := parseInstructions(input.ReadLines("./cmd/day07/input.txt"))

	part1 := solvePart1(locations, offsets, betweens)

	fmt.Printf("Part 1: %d,%d\n", part1.X, part1.Y)
}

func parseInstructions(lines []string) (map[string]Location, []Offset, []Between) {
	locations := make(map[string]Location)
	offsets := make([]Offset, 0)
	betweens := make([]Between, 0)

	for _, line := range lines {
		parts := strings.Split(line, " ")
		if parts[2] == "between" {
			betweens = append(betweens, Between{
				LocationA: parts[0],
				LocationB: parts[3],
				LocationC: parts[5],
			})
			continue
		}

		if parts[2] == "at" {
			coords := strings.Split(parts[3], ",")
			x, _ := strconv.Atoi(coords[0])
			y, _ := strconv.Atoi(coords[1])
			locations[parts[0]] = Location{X: x, Y: y}
			continue
		}

		if parts[3] == "from" {
			coords := strings.Split(parts[2], ",")
			x, _ := strconv.Atoi(coords[0])
			y, _ := strconv.Atoi(coords[1])
			offsets = append(offsets, Offset{
				From:    parts[0],
				To:      parts[4],
				OffsetX: x,
				OffsetY: y,
			})
			offsets = append(offsets, Offset{
				From:    parts[4],
				To:      parts[0],
				OffsetX: -x,
				OffsetY: -y,
			})
			continue
		}
	}

	return locations, offsets, betweens
}

func solvePart1(locations map[string]Location, offsets []Offset, betweens []Between) Location {
	var changed = true
	for changed {
		changed = false
		for _, v := range offsets {
			if _, ok := locations[v.From]; ok {
				// already known
				continue
			}
			if _, ok := locations[v.To]; ok {
				locations[v.From] = Location{
					X: locations[v.To].X + v.OffsetX,
					Y: locations[v.To].Y + v.OffsetY,
				}
				changed = true
			}
		}
		for _, between := range betweens {
			a, aOK := locations[between.LocationA]
			b, bOK := locations[between.LocationB]
			c, cOK := locations[between.LocationC]

			switch {
			case !aOK && bOK && cOK:
				locations[between.LocationA] = Location{X: (b.X + c.X) / 2, Y: (b.Y + c.Y) / 2}
			case aOK && !bOK && cOK:
				locations[between.LocationB] = Location{X: 2*a.X - c.X, Y: 2*a.Y - c.Y}
			case aOK && bOK && !cOK:
				locations[between.LocationC] = Location{X: 2*a.X - b.X, Y: 2*a.Y - b.Y}
			default:
				continue
			}
			changed = true
		}
	}

	return locations["SHOVEL"]
}
