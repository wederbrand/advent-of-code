package main

import (
	"fmt"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	"golang.org/x/exp/maps"
)

type Trace struct {
	open map[Dir]bool // still possible directions. Will be exactly 2 for resolved paths, 0 for #
}

func main() {
	start := time.Now()
	input := GetFileContents("2026/09/input.txt", "\n")

	m := MakeChart(input, "")
	minC, maxC := GetChartMaxes(m)

	traces := map[Coord]Trace{}
	expected := len(m)
	for y := minC.Y; y <= maxC.Y; y++ {
		for x := minC.X; x <= maxC.X; x++ {
			c := Coord{X: x, Y: y}
			t := Trace{}
			v := m[c]
			if v == "#" {
				t.open = map[Dir]bool{}
				expected--
			} else if v == "." {
				t.open = map[Dir]bool{UP: true, DOWN: true, LEFT: true, RIGHT: true}
				if _, foundU := m[c.Move(UP)]; !foundU {
					delete(t.open, UP)
				}
				if _, foundD := m[c.Move(DOWN)]; !foundD {
					delete(t.open, DOWN)
				}
				if _, foundL := m[c.Move(LEFT)]; !foundL {
					delete(t.open, LEFT)
				}
				if _, foundR := m[c.Move(RIGHT)]; !foundR {
					delete(t.open, RIGHT)
				}
			} else if v == "|" {
				t.open = map[Dir]bool{UP: true, DOWN: true}
			} else if v == "-" {
				t.open = map[Dir]bool{LEFT: true, RIGHT: true}
			} else if v == "F" {
				t.open = map[Dir]bool{DOWN: true, RIGHT: true}
			} else if v == "7" {
				t.open = map[Dir]bool{DOWN: true, LEFT: true}
			} else if v == "L" {
				t.open = map[Dir]bool{UP: true, RIGHT: true}
			} else if v == "J" {
				t.open = map[Dir]bool{UP: true, LEFT: true}
			}
			traces[c] = t
		}
	}

	_, err := solve(m, traces, expected)
	if err != nil {
		panic("ho ho no")
	}

	part1 := timeToPrint(traces)
	fmt.Printf("Part 1: %v in %v\n", part1, time.Since(start))

	traces = solveExhaustive(m, traces, expected)
	// printTraces(m, traces)
	fmt.Println("Exhaustive solved", complete(m, traces))
	part2 := timeToPrint(traces)
	fmt.Printf("Part 2: %v in %v\n", part2, time.Since(start))
}

func printTracesWithHighlight(m Chart, traces map[Coord]Trace, c Coord) {
	minC, maxC := GetChartMaxes(m)
	for y := minC.Y; y <= maxC.Y; y++ {
		for x := minC.X; x <= maxC.X; x++ {
			t := traces[Coord{X: x, Y: y}]
			if x == c.X && y == c.Y {
				fmt.Print(prettyPrint(getLetter(t), true))
				continue
			}
			fmt.Print(prettyPrint(getLetter(t), false))
		}
		fmt.Println()
	}

	fmt.Println()
	fmt.Println()
}

func prettyPrint(letter string, bold bool) string {
	var character string
	switch letter {
	case ".":
		character = " "
	case "#":
		character = "█"
	case "|":
		character = "│"
	case "-":
		character = "─"
	case "F":
		character = "┌"
	case "7":
		character = "┐"
	case "L":
		character = "└"
	case "J":
		character = "┘"
	default:
		panic("Unknown letter: " + letter)
	}
	if bold {
		return "\x1b[30;43m" + character + "\x1b[0m"
	}
	return character
}

func getLetter(t Trace) string {

	if len(t.open) == 0 {
		return "#"
	}
	if len(t.open) == 2 {
		if t.open[UP] && t.open[DOWN] {
			return "|"
		}
		if t.open[LEFT] && t.open[RIGHT] {
			return "-"
		}
		if t.open[DOWN] && t.open[RIGHT] {
			return "F"
		}
		if t.open[DOWN] && t.open[LEFT] {
			return "7"
		}
		if t.open[UP] && t.open[RIGHT] {
			return "L"
		}
		if t.open[UP] && t.open[LEFT] {
			return "J"
		}
	}
	return "."
}

func solveExhaustive(m Chart, traces map[Coord]Trace, expected int) map[Coord]Trace {
	// From the corner we can always go right
	return tryAll(m, traces, expected)
}

func tryAll(m Chart, traces map[Coord]Trace, expected int) map[Coord]Trace {
	// pick any unresolved (3 open) and try all directions, recursively using the part 1 solver
	minC, maxC := GetChartMaxes(m)
	for y := minC.Y; y <= maxC.Y; y++ {
		for x := minC.X; x <= maxC.X; x++ {
			c := Coord{X: x, Y: y}
			t := traces[c]
			if len(t.open) == 3 {
				// try all directions by closing one of them and calling the part 1 solver
				// printTracesWithHighlight(m, traces, c)
				for d := range t.open {
					// if the neighbor is already resolved, we can't close this direction
					next := c.Move(d)
					if len(traces[next].open) == 2 || len(traces[next].open) == 0 {
						continue
					}

					tracesCopy := copyTraces(traces)
					// fmt.Println("before delete")
					// printTracesWithHighlight(m, tracesCopy, c)

					// close this direction and try to solve
					// fmt.Printf("Trying to close %v from %v\n", d, c)
					delete(tracesCopy[c].open, d)
					// also remove the reverse direction from the neighbor, if there is one
					delete(tracesCopy[next].open, d.Reverse())

					// fmt.Println("after delete")
					// printTracesWithHighlight(m, tracesCopy, c)
					done, err := solve(m, tracesCopy, expected)
					if err != nil {
						continue
					}
					if done {
						return tracesCopy
					}

					goDeep := tryAll(m, tracesCopy, expected)
					if goDeep != nil {
						return goDeep
					}
				}
				// if none of the directions worked, return nil
				return nil
			}
		}
	}

	return nil
}

func singleLoop(m Chart, traces map[Coord]Trace, curr Coord) int {
	// Start at 0,0 and follow the path until we return to 0,0.
	// return length of the path

	// printTracesWithHighlight(m, traces, curr)

	dir := maps.Keys(traces[curr].open)[0]
	start := curr
	totalLength := 1
	for {
		// move direction
		next := curr.Move(dir)
		if next == start {
			break
		}
		tNext := traces[next]
		if len(tNext.open) != 2 {
			// dead end or not a loop, return 0
			return 0
		}
		// find the next direction to go, which is the one that is not the reverse of the current direction
		for d := range tNext.open {
			if d != dir.Reverse() {
				dir = d
				break
			}
		}
		totalLength++
		curr = next
	}

	return totalLength

}

func copyTraces(traces map[Coord]Trace) map[Coord]Trace {
	newTraces := make(map[Coord]Trace)
	for c, t := range traces {
		newOpen := make(map[Dir]bool)
		maps.Copy(newOpen, t.open)
		newTraces[c] = Trace{open: newOpen}
	}
	return newTraces
}

func complete(m Chart, traces map[Coord]Trace) bool {
	minC, maxC := GetChartMaxes(m)
	for y := minC.Y; y <= maxC.Y; y++ {
		for x := minC.X; x <= maxC.X; x++ {
			c := Coord{X: x, Y: y}
			if len(traces[c].open) == 3 {
				return false
			}
		}
	}

	return true
}

func solve(m Chart, traces map[Coord]Trace, expected int) (bool, error) {
	_, maxC := GetChartMaxes(m)
	changed := 0

	q := make(map[Coord]bool)

	for y := 0; y <= maxC.Y; y++ {
		for x := 0; x <= maxC.X; x++ {
			c := Coord{X: x, Y: y}
			t := traces[c]
			if len(t.open) != 2 && len(t.open) != 0 {
				// we've found an unresolved trace, add it to the queue
				q[c] = true
			}
		}
	}

	for len(q) > 0 {
		var c Coord
		for c = range q {
			break
		}
		delete(q, c)
		t := traces[c]

		// check if any of the open directions are blocked, and remove them from the open list
		for d := range t.open {
			next := c.Move(d)
			if traces[next].open[d.Reverse()] == false {
				// blocked, remove from open list
				done, err := closeLink(m, q, traces, c, d, expected)
				if err != nil {
					return false, err
				}
				if done {
					return true, nil
				}
			}
		}

		// check if all the open directions to see if they point back
		// if exactly two does it mean we must point to them
		pointingBack := make(map[Dir]bool)
		for d := range t.open {
			next := c.Move(d)
			if len(traces[next].open) == 2 {
				// next is completed, check if it hits us
				if traces[next].open[d.Reverse()] == true {
					pointingBack[d] = true
				}
			}
		}
		if len(pointingBack) == 2 {
			// we must point to them, remove all other directions
			for d := range t.open {
				if pointingBack[d] == false {
					done, err := closeLink(m, q, traces, c, d, expected)
					if err != nil {
						return false, err
					}
					if done {
						return true, nil
					}
				}
			}
		}

		if len(t.open) == 0 {
			changed++
		}

		if len(t.open) == 2 {
			changed++
		}
	}

	return false, nil
}

func closeLink(m Chart, q map[Coord]bool, traces map[Coord]Trace, c Coord, d Dir, expected int) (bool, error) {
	t := traces[c]
	delete(t.open, d)
	// also remove the reverse direction from the neighbor, if there is one

	next := traces[c.Move(d)]
	delete(next.open, d.Reverse())

	// if the neighbor now has 1 open direction this is impossible, return an error
	if len(next.open) == 1 {
		return false, fmt.Errorf("impossible board")
	}

	// queue both tiles for re-evaluation
	q[c] = true
	q[c.Move(d)] = true

	// also queue the neighbors of these two tiles, if they now have exactly 2 open directions, queue the tiles those point at as well
	if len(t.open) == 2 {
		loop := singleLoop(m, traces, c)
		if loop == expected {
			// fully covering, we have a winner
			return true, nil
		}

		if loop != 0 {
			// loop but too small, fail fast
			return false, fmt.Errorf("impossible board")
		}

		for d2 := range t.open {
			q[c.Move(d2)] = true
		}
	}

	if len(next.open) == 2 {
		loop := singleLoop(m, traces, c.Move(d))
		if loop == expected {
			// fully covering, we have a winner
			return true, nil
		}

		if loop != 0 {
			// loop but too small, fail fast
			return false, fmt.Errorf("impossible board")
		}

		for d2 := range next.open {
			q[c.Move(d).Move(d2)] = true
		}
	}

	return false, nil
}

func timeToPrint(traces map[Coord]Trace) int {
	prices := map[string]int{
		"|": 2,
		"-": 3,
		"F": 5,
		"7": 7,
		"L": 11,
		"J": 13,
	}

	total := 0
	for c, t := range traces {
		v := getLetter(t)
		if v == "." {
			continue
		}
		total += prices[v] * (1 + c.X*1000 + c.Y*1)
	}

	return total
}
