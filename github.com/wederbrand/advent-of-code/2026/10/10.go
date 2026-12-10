package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	"github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

func main() {
	start := time.Now()
	input := GetFileContents("2026/10/input.txt", "\n\n")

	charts := []Chart{}
	for _, chartInput := range input {
		m := MakeChart(strings.Split(chartInput, "\n"), "")
		charts = append(charts, m)
	}

	part1 := 1
	for _, m := range charts {
		part1 *= getPart1(m)
	}
	fmt.Printf("Part 1: %v in %v\n", part1, time.Since(start))

	// reset the robots and shelters for part 2
	charts = []Chart{}
	for _, chartInput := range input {
		m := MakeChart(strings.Split(chartInput, "\n"), "")
		charts = append(charts, m)
	}
	part2 := 1
	for i, m := range charts {
		p2 := getPart2(m)
		fmt.Printf("Part 2 for chart %v of %v: %v in %v\n", i+1, len(charts), p2, time.Since(start))
		part2 *= p2
	}

	// 10381662720 too high
	//   809184768 too high
	//   805711872
	fmt.Printf("Part 2: %v in %v\n", part2, time.Since(start))
}

type Robot struct {
	position Coord
	shelter  Coord
}

type robotState struct {
	robots []Robot
	steps  int
}

func (rs robotState) key() []byte {
	b := make([]byte, 0, 2*len(rs.robots))
	for _, r := range rs.robots {
		b = append(b, byte(r.position.X), byte(r.position.Y))
	}
	return b
}

func getPart2(m Chart) int {
	// find all robots
	// find all shelters
	// try each robot to each shelter and find the shortest path, -1 means no path
	robots := []Robot{}
	shelters := []Coord{}
	for c, v := range m {
		if v == "@" {
			robots = append(robots, Robot{position: c})
		} else if v == "S" {
			shelters = append(shelters, c)
		}
	}

	for i, r := range robots {
		for _, s := range shelters {
			length := m.GetPathLength(r.position, s)
			if length != -1 {
				robots[i].shelter = s
				break
			}
		}
	}

	// queue the starting position
	q := priorityqueue.NewQueue()
	q.Add(&priorityqueue.State{Data: robotState{robots: robots, steps: 0}, Priority: math.MaxInt})
	seen := make(map[string]int)
	seen[string(robotState{robots: robots}.key())] = 0
	for q.HasNext() {
		// pop each position, if all are in the shelter, return the priority (total steps)
		s := q.Next()
		rs := s.Data.(robotState)
		robots = rs.robots
		allInShelter := allInShelters(robots)
		if allInShelter {
			return rs.steps
		}

		// if not, queue all the possible next steps (all 4 directions)
		for _, d := range ALL {
			nextRobots := []Robot{}
			for _, robot := range robots {
				next := robot.position.Move(d)
				if m[next] != "#" {
					nextRobots = append(nextRobots, Robot{position: next, shelter: robot.shelter})
				} else {
					nextRobots = append(nextRobots, robot)
				}
			}

			nextState := robotState{robots: nextRobots, steps: rs.steps + 1}
			val, found := seen[string(nextState.key())]
			if !found || val > rs.steps+1 {
				seen[string(nextState.key())] = nextState.steps
				maxTotalPathDistance := 0
				for _, robot := range nextRobots {
					pathLength := m.GetPathLength(robot.position, robot.shelter)
					if pathLength > maxTotalPathDistance {
						maxTotalPathDistance = pathLength
					}
				}
				// use max min path distance as priority, so we prioritize states that are closer to the shelters
				q.Add(&priorityqueue.State{Data: nextState, Priority: maxTotalPathDistance + nextState.steps})
			}
		}
	}

	return 0
}

func allInShelters(robots []Robot) bool {
	for _, r := range robots {
		if r.position != r.shelter {
			return false
		}
	}
	return true
}

func getPart1(m Chart) int {
	// find all robots
	// find all shelters
	// try each robot to each shelter and find the shortest path, -1 means no path
	robots := []Robot{}
	shelters := []Coord{}
	for c, v := range m {
		if v == "@" {
			robots = append(robots, Robot{position: c})
		} else if v == "S" {
			shelters = append(shelters, c)
		}
	}

	for i, r := range robots {
		for _, s := range shelters {
			length := m.GetPathLength(r.position, s)
			if length != -1 {
				robots[i].shelter = s
				break
			}
		}
	}

	total := 0
	for _, r := range robots {
		total += m.GetPathLength(r.position, r.shelter)
	}

	return total
}
