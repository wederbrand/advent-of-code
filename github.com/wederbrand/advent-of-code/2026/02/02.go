package main

import (
	"fmt"
	"strings"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	"golang.org/x/exp/maps"
	// . "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	// "github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

func main() {
	start := time.Now()
	input := GetFileContents("2026/02/input.txt", "\n")

	program := input[0]

	distance := getDist(program)
	fmt.Println("Part 1:", distance, "in", time.Since(start))

	permutations := permute(program)

	maximum := 0
	for _, p := range permutations {
		d := getDist(p)
		if d > maximum {
			maximum = d
		}
	}
	fmt.Println("Part 2:", maximum, "in", time.Since(start))
}

func permute(program string) []string {
	characters := strings.Split(program, "")
	chars := make(map[string]int)
	for _, c := range characters {
		chars[c]++
	}

	var permutations []string
	all := Permutations(maps.Keys(chars))
	for _, p := range all {
		var permutation strings.Builder
		for _, c := range p {
			permutation.WriteString(strings.Repeat(c, chars[c]))
		}
		permutations = append(permutations, permutation.String())
	}
	return permutations
}

func getDist(program string) int {
	pattern := "roygbvroygbv"
	pos := 0
	distance := 0
	for i := 0; i < len(program); i++ {
		char := program[i]
		// always jump one
		pos++
		distance++
		for pattern[pos] != char {
			pos++
			distance++
		}
		if pos >= len(pattern)/2 {
			pos -= len(pattern) / 2
		}
	}
	return distance
}
