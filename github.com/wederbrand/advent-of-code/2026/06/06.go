package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	// "github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

type Light struct {
	ID          string
	Connections []*Light
	Placed      bool
}

func (l *Light) Connect(other *Light) {
	found := slices.Contains(l.Connections, other)
	if !found {
		l.Connections = append(l.Connections, other)
	}

	found = slices.Contains(other.Connections, l)
	if !found {
		other.Connections = append(other.Connections, l)
	}
}

func (l *Light) UnplacedConnections() []*Light {
	unplaced := []*Light{}
	for _, c := range l.Connections {
		if !c.Placed {
			unplaced = append(unplaced, c)
		}
	}
	return unplaced
}

func main() {
	start := time.Now()
	input := GetFileContents("2026/06/input.txt", "\n")

	lights := make(map[string]*Light)
	for _, line := range input {
		light := strings.Split(line, "-")[0]
		if _, found := lights[light]; !found {
			lights[light] = &Light{ID: light}
		}

		others := strings.Split(strings.Split(line, "-")[1], ",")
		for _, other := range others {
			if _, found := lights[other]; !found {
				lights[other] = &Light{ID: other}
			}
			lights[light].Connect(lights[other])
		}
	}

	airfield := makeAirfield(lights)

	size := int(math.Sqrt(float64(len(airfield))))
	middle := airfield[Coord{size / 2, size / 2}]
	part1 := middle
	fmt.Println("Part 1:", part1, "in", time.Since(start))

	facit1 := Coord{47, 30}
	facit2 := Coord{29, 59}
	facit3 := Coord{56, 35}
	flip, turns, scale := align(airfield, facit1, facit2, facit3)

	our1, _ := airfield.FindLetter("1")
	our2026, _ := airfield.FindLetter("2026")
	dx := our2026.X - our1.X
	dy := our2026.Y - our1.Y

	thisYear := move(facit1, dx, dy, scale, flip, turns)

	part2 := fmt.Sprintf("%d,%d", thisYear.X, thisYear.Y)
	fmt.Println("Part 2:", part2, "in", time.Since(start))
}

func align(airfield Chart, facit1, facit2, facit3 Coord) (bool, int, int) {
	// find correct dx and dy from input
	facitDX := facit2.X - facit1.X
	facitDY := facit2.Y - facit1.Y

	// find the coordinates of the input letters in my airfield
	our1, _ := airfield.FindLetter("1")
	our2, _ := airfield.FindLetter("2")
	our3, _ := airfield.FindLetter("3")

	// manhattan scale factor between the two airfields
	scale := (IntAbs(facitDX) + IntAbs(facitDY)) / (IntAbs(our2.X-our1.X) + IntAbs(our2.Y-our1.Y))

	for _, flip := range []bool{false, true} {
		for turns := range 4 {
			moved2 := move(facit1, our2.X-our1.X, our2.Y-our1.Y, scale, flip, turns)
			moved3 := move(facit1, our3.X-our1.X, our3.Y-our1.Y, scale, flip, turns)
			if moved2 == facit2 && moved3 == facit3 {
				return flip, turns, scale
			}
		}
	}
	panic("Could not align airfield")
}

// move takes a starting coordinate, a delta x and delta y, a flip boolean, and a number of turns (0-3) and returns
// the new coordinate after applying the transformations.
func move(start Coord, dx int, dy int, scale int, flip bool, turns int) Coord {
	dx *= scale
	dy *= scale

	if flip {
		dx = -dx // flip right to left, keep up to down
	}
	for range turns {
		dx, dy = -dy, dx // rotate 90 degrees clockwise
	}

	return Coord{start.X + dx, start.Y + dy}
}

func makeAirfield(lights map[string]*Light) Chart {
	m := make(Chart)

	// find one corner
	current := &Light{}
	c := Coord{0, 0}
	for _, light := range lights {
		if len(light.Connections) == 2 {
			current = light
			light.Placed = true
			m[c] = light.ID
			break
		}
	}

	// fill first row
	d := RIGHT
	q := []*Light{0: current}
	for d == RIGHT {
		// follow connections, pick the next light
		for _, next := range current.UnplacedConnections() {
			// if next has more than two connections we can't handle this yet so we ignore it for now
			if len(next.UnplacedConnections()) > 2 {
				continue
			}

			// one or two connection, place it
			next.Placed = true
			c = c.Move(d)
			m[c] = next.ID
			current = next
			q = append(q, next)

			// one is a corner, turn
			if len(next.UnplacedConnections()) == 1 {
				d = d.Right()
			}
			break
		}
	}

	// fill remaining rows
	for len(q) > 0 {
		l := q[0]
		q = q[1:]

		// there is only one
		if len(l.UnplacedConnections()) == 0 {
			continue
		}
		unplaced := l.UnplacedConnections()[0]
		found, _ := m.FindLetter(l.ID)

		m[found.Move(DOWN)] = unplaced.ID
		unplaced.Placed = true
		q = append(q, unplaced)
	}

	return m
}
