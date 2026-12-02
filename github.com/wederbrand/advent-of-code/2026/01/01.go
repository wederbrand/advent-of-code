package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	// . "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	// "github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

func main() {
	start := time.Now()
	input := GetFileContents("2026/01/input.txt", "\n")

	all := make(map[int]int)
	for _, s := range input {
		atoi := Atoi(s)
		all[atoi]++
	}

	sortedKeys := slices.SortedFunc(maps.Keys(all), func(a, b int) int {
		return cmp.Compare(all[a], all[b])
	})

	part1 := sortedKeys[len(sortedKeys)-1] * sortedKeys[len(sortedKeys)-2] * sortedKeys[len(sortedKeys)-3]
	fmt.Println("Part 1:", part1, "in", time.Since(start))

	part2 := sortedKeys[0] * sortedKeys[1] * sortedKeys[2]
	fmt.Println("Part 2:", part2, "in", time.Since(start))
}
