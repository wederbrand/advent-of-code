package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	// . "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	// "github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

type Button struct {
	operation string
	a         int
	b         int
}

func main() {
	start := time.Now()
	input := GetFileContents("2026/05/input.txt", "\n")

	buttons := make([]Button, 0)
	lineMatcher := regexp.MustCompile(`\[[^\]]*\]`)
	allButtons := lineMatcher.FindAllString(input[0], -1)

	for _, button := range allButtons {
		button = button[1 : len(button)-1]
		if strings.Contains(button, "*") {
			buttons = append(buttons, Button{"mul", Atoi(button[1:]), 0})
		} else if strings.Contains(button, "/") {
			buttons = append(buttons, Button{"div", Atoi(button[1:]), 0})
		} else if strings.Contains(button, "->") {
			buttons = append(buttons, Button{"mov", Atoi(button[0:1]), Atoi(button[3:])})
		} else if strings.Contains(button, "oct") {
			buttons = append(buttons, Button{"oct", 0, 0})
		} else if strings.Contains(button, "bksp") {
			buttons = append(buttons, Button{"bksp", 0, 0})
		} else {
			buttons = append(buttons, Button{"concat", Atoi(button), 0})
		}
	}

	part1 := doIt(buttons, 3, math.MaxInt)
	fmt.Println("Part 1:", part1, "in", time.Since(start))

	part2 := doIt(buttons, math.MaxInt, 9999)
	fmt.Println("Part 2:", part2, "in", time.Since(start))
}

func doIt(buttons []Button, maxButtons int, maxResult int) int {
	next := map[int]bool{0: true}
	seen := map[int]bool{0: true}

	for range maxButtons {
		newNext := map[int]bool{}
		for value := range next {
			for _, button := range buttons {
				newValue := pressButton(button, value)
				if newValue <= maxResult && !seen[newValue] {
					newNext[newValue] = true
					seen[newValue] = true
				}
			}
		}
		if len(newNext) == 0 {
			break
		}
		next = newNext
	}

	sum := 0
	for value := range seen {
		sum += value
	}
	return sum
}

func pressButton(button Button, value int) int {
	switch button.operation {
	case "concat":
		return value*10 + button.a
	case "mul":
		return value * button.a
	case "div":
		return value / button.a
	case "mov":
		str := strconv.Itoa(value)
		newStr := strings.ReplaceAll(str, strconv.Itoa(button.a), strconv.Itoa(button.b))
		return Atoi(newStr)
	case "oct":
		oct := fmt.Sprintf("%o", value)
		return Atoi(oct)
	case "bksp":
		return value / 10
	}
	panic("Unknown button operation: " + button.operation)
}
