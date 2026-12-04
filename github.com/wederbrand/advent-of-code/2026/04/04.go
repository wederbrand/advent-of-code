package main

import (
	"fmt"
	"strings"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	// . "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	// "github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

func main() {
	start := time.Now()
	input := GetFileContents("2026/04/input.txt", "\n")

	part1 := 0
	for _, line := range input {
		part1 += doIt(line)
	}
	fmt.Println("Part 1:", part1, "in", time.Since(start))

	part2 := doIt(strings.Join(input, ""))
	fmt.Println("Part 2:", part2, "in", time.Since(start))
}

func doIt(target string) int {
	length := 1
	for {
		if works(target, length) {
			return length
		}
		// else increase length and try again
		length++
	}
}

func works(target string, length int) bool {
	found := make([]string, length)
	for i := range target {
		foundChar := string(target[i])
		if foundChar == "?" {
			continue
		}
		if found[i%length] == "" {
			found[i%length] = foundChar
		}
		if found[i%length] != foundChar {
			return false
		}
	}

	return true
}
