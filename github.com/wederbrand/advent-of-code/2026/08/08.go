package main

import (
	"fmt"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	// . "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	// "github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

func main() {
	start := time.Now()
	input := GetFileContents("2026/08/input.txt", "\n")

	var seed string
	fmt.Sscanf(input[0], "Seed: %s", &seed)
	var passwordStart int
	fmt.Sscanf(input[1], "Password start: %d", &passwordStart)
	var passwordLength int
	fmt.Sscanf(input[2], "Password length: %d", &passwordLength)

	fmt.Sscanf(input[0], "Seed: %s", &seed)
	part1 := ""
	for i := passwordStart - 1; i < passwordStart+passwordLength-1; i++ {
		part1 += findAtPos(seed, i)
	}
	fmt.Printf("Part 1: %v in %v\n", part1, time.Since(start))

	part2 := ""
	passwordStart += 100_000_000_000_000
	for i := passwordStart - 1; i < passwordStart+passwordLength-1; i++ {
		part2 += findAtPos(seed, i)
	}
	fmt.Printf("Part 2: %v in %v\n", part2, time.Since(start))
}

func findAtPos(seed string, i int) string {
	if i < 0 {
		panic("index out of bounds")
	}
	if i < len(seed) {
		return string(seed[i])
	}
	// find previous position that this was copied from
	totalLen, step := getStepsAndTotalLen(seed, i)

	positionInLastAdd := i - (totalLen - step)

	sourceStart := step - 1                        // step N copies from the Nth letter (0-based: N-1)
	sourceEnd := sourceStart + step - 1            // and takes N letters
	copiedFromPos := sourceEnd - positionInLastAdd // reversed: count back from the end

	return findAtPos(seed, copiedFromPos)
}

func getStepsAndTotalLen(seed string, i int) (int, int) {
	step := 0
	totalLen := len(seed)
	for totalLen < i+1 {
		step++
		totalLen += step
	}
	return totalLen, step
}
