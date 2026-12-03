package main

import (
	"fmt"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	// "github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

func main() {
	start := time.Now()
	input := GetFileContents("2026/03/input.txt", "\n")

	m := MakeChart(input, ".")

	part1 := 0
	part2 := 0
	for upperLeft := range m {
		for upperRight := range m {
			if upperLeft == upperRight {
				continue
			}

			if upperRight.X <= upperLeft.X || upperRight.Y < upperLeft.Y {
				// only check pairs where upperRight is to the right and down from upperLeft, otherwise we'll count 4 times
				continue
			}

			// candidate pair
			p1, p2 := checkIt(upperLeft, upperRight, m)
			part1 += p1
			part2 += p2
		}
	}

	fmt.Println("Part 1:", part1, "in", time.Since(start))
	fmt.Println("Part 2:", part2, "in", time.Since(start))
}

func checkIt(upperLeft Coord, upperRight Coord, m Chart) (int, int) {
	// check if square of size is valid
	dX := upperRight.X - upperLeft.X
	dY := upperRight.Y - upperLeft.Y

	lowerRight := Coord{upperRight.X - dY, upperRight.Y + dX}
	if _, found := m[lowerRight]; !found {
		return 0, 0
	}

	lowerLeft := Coord{upperLeft.X - dY, upperLeft.Y + dX}
	if _, found := m[lowerLeft]; !found {
		return 0, 0
	}

	if dY == 0 {
		return 1, 1
	}

	return 0, 1
}
