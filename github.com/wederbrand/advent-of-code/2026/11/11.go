package main

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	// "github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

func main() {
	start := time.Now()
	input := GetFileContents("2026/11/input.txt", "\n")

	part1 := p1(input, 2026)
	fmt.Printf("Part 1: %v in %v\n", part1, time.Since(start))

	part2 := p2(input)
	fmt.Printf("Part 2: %v in %v\n", part2, time.Since(start))
}

type Range struct {
	Min int
	Max int
}

func p2(input []string) int {
	inputs := []Range{{Min: 2026, Max: 2026}}

	// read backwards
	slices.Reverse(input)
	for _, line := range input {
		op, op_val, con, con_val := parsInput(line)
		new_inputs := []Range{}
		for _, in := range inputs {
			var newIn Range

			// add and sub are just applied (in reverse) to all currently possible inputs
			if op == "+" {
				// in = newIn + op_val
				newIn = Range{Min: in.Min - op_val, Max: in.Max - op_val}
			}
			if op == "-" {
				// in = op_val - newIn
				newIn = Range{Min: op_val - in.Max, Max: op_val - in.Min}
			}

			if con == "" {
				// just add the new input to the list of possible inputs
				new_inputs = append(new_inputs, newIn)
			} else {
				// clip both the old and new input to the condition
				if con == "<" {
					newIn.Max = IntMin(newIn.Max, con_val-1)
					in.Min = IntMax(in.Min, con_val)
				}
				if con == ">" {
					newIn.Min = IntMax(newIn.Min, con_val+1)
					in.Max = IntMin(in.Max, con_val)
				}

				if newIn.Min <= newIn.Max {
					new_inputs = append(new_inputs, newIn)
				}
				if in.Min <= in.Max {
					new_inputs = append(new_inputs, in)
				}
			}
		}
		inputs = merge(new_inputs)
	}

	total := 0
	for _, in := range inputs {
		total += in.Max - in.Min + 1
	}
	return total
}

func merge(inputs []Range) []Range {
	slices.SortFunc(inputs, func(a, b Range) int {
		return cmp.Compare(a.Min, b.Min)
	})
	newInputs := []Range{}
	for _, a := range inputs {
		last := len(newInputs) - 1
		if last >= 0 && a.Min <= newInputs[last].Max+1 {
			newInputs[last].Max = IntMax(newInputs[last].Max, a.Max)
		} else {
			newInputs = append(newInputs, a)
		}
	}
	return newInputs
}

func p1(input []string, i int) int {
	acc := i
	for _, line := range input {
		op, op_val, con, con_val := parsInput(line)
		if con != "" {
			switch con {
			case "<":
				if acc >= con_val {
					continue
				}
			case ">":
				if acc <= con_val {
					continue
				}
			default:
				panic(fmt.Sprintf("Unknown condition: %v", con))
			}
		}
		// do the math
		old_acc := acc
		switch op {
		case "+":
			acc = acc + op_val
		case "-":
			acc = op_val - old_acc
		default:
			panic(fmt.Sprintf("Unknown operation: %v", op))
		}
	}

	return acc
}

func parsInput(line string) (string, int, string, int) {
	var operation_value int
	var condition rune
	var condition_value int

	n, err := fmt.Sscanf(line, "acc = acc + %d if acc %c %d", &operation_value, &condition, &condition_value)
	if err == nil && n == 3 {
		return "+", operation_value, string(condition), condition_value
	}

	n, err = fmt.Sscanf(line, "acc = %d - acc if acc %c %d", &operation_value, &condition, &condition_value)
	if err == nil && n == 3 {
		return "-", operation_value, string(condition), condition_value
	}

	n, err = fmt.Sscanf(line, "acc = %d - acc", &operation_value)
	if err == nil && n == 1 {
		return "-", operation_value, "", 0
	}

	n, err = fmt.Sscanf(line, "acc = acc + %d", &operation_value)
	if err == nil && n == 1 {
		return "+", operation_value, "", 0
	}

	panic(fmt.Sprintf("Failed to parse line: %v, error: %v", line, err))
}
