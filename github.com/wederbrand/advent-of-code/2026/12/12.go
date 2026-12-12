package main

import (
	"fmt"
	"maps"
	"strings"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
	"github.com/wederbrand/advent-of-code/github.com/wederbrand/priorityqueue"
)

type Room struct {
	name       string
	doorPaths  [10]map[Coord]map[Coord]int // in local coordinates, per level. level is the number of zoom-ins down to mundane cells, 0 is the mundane map
	mundaneMap Chart
	letterMap  Chart
}

// letterAt returns the letter whose sub map contains pos
func (r *Room) letterAt(pos Coord, letterWidth int) string {
	return r.letterMap[Coord{X: pos.X / letterWidth, Y: pos.Y / letterWidth}]
}

func (r *Room) liveBorderDoors(level int, rooms map[string]*Room, width int) []Coord {
	// zoom in on each letter along the border and keep its doors that sit on my border
	letterWidth := IntPow(width, level)
	var doors []Coord
	for i := range width {
		topLetter := r.letterMap[Coord{X: i, Y: 0}]
		for subDoor := range maps.Keys(rooms[topLetter].doorPaths[level-1]) {
			// → keep keys with Y == 0
			if subDoor.Y == 0 {
				doors = append(doors, zoomOut(subDoor, Coord{X: i * letterWidth, Y: 0}, letterWidth))
			}
		}

		bottomLetter := r.letterMap[Coord{X: i, Y: width - 1}]
		for subDoor := range maps.Keys(rooms[bottomLetter].doorPaths[level-1]) {
			// → keep keys with Y == letterWidth-1
			if subDoor.Y == letterWidth-1 {
				doors = append(doors, zoomOut(subDoor, Coord{X: i * letterWidth, Y: (width - 1) * letterWidth}, letterWidth))
			}
		}

		leftLetter := r.letterMap[Coord{X: 0, Y: i}]
		for subDoor := range maps.Keys(rooms[leftLetter].doorPaths[level-1]) {
			// → keep keys with X == 0
			if subDoor.X == 0 {
				doors = append(doors, zoomOut(subDoor, Coord{X: 0, Y: i * letterWidth}, letterWidth))
			}
		}

		rightLetter := r.letterMap[Coord{X: width - 1, Y: i}]
		for subDoor := range maps.Keys(rooms[rightLetter].doorPaths[level-1]) {
			// → keep keys with X == letterWidth-1
			if subDoor.X == letterWidth-1 {
				doors = append(doors, zoomOut(subDoor, Coord{X: (width - 1) * letterWidth, Y: i * letterWidth}, letterWidth))
			}
		}
	}
	return doors
}

// addPath adds a path from from to to at the given level, if it is shorter than any previous path
func (r *Room) addPath(from Coord, to Coord, level int, length int) {
	if prev, found := r.doorPaths[level][from][to]; found && prev <= length {
		return
	}
	if r.doorPaths[level] == nil {
		r.doorPaths[level] = make(map[Coord]map[Coord]int)
	}
	if r.doorPaths[level][from] == nil {
		r.doorPaths[level][from] = make(map[Coord]int)
	}
	r.doorPaths[level][from][to] = length
}

// zoomIn returns pos's position inside the sub map that contains it
func zoomIn(pos Coord, letterWidth int) Coord {
	return Coord{X: pos.X % letterWidth, Y: pos.Y % letterWidth}
}

// zoomOut returns the sub map position subPos in my coordinates, for the sub map that contains inSubMap
func zoomOut(subPos Coord, inSubMap Coord, letterWidth int) Coord {
	return Coord{X: subPos.X + inSubMap.X - inSubMap.X%letterWidth, Y: subPos.Y + inSubMap.Y - inSubMap.Y%letterWidth}
}

// crossToNextSubMap returns the cell on the other side of the sub map door pos sits on
func crossToNextSubMap(pos Coord, letterWidth int) Coord {
	subPos := zoomIn(pos, letterWidth)
	switch {
	case subPos.X == 0:
		return Coord{X: pos.X - 1, Y: pos.Y}
	case subPos.X == letterWidth-1:
		return Coord{X: pos.X + 1, Y: pos.Y}
	case subPos.Y == 0:
		return Coord{X: pos.X, Y: pos.Y - 1}
	default:
		return Coord{X: pos.X, Y: pos.Y + 1}
	}
}

func (r *Room) buildLevel(level int, rooms map[string]*Room) {
	// for each door on my border, find the path to each other door on my border
	// if there is such a path, add it to the door paths for this level
	minC, maxC := GetChartMaxes(r.letterMap)
	width := maxC.X - minC.X + 1        // letters per side, at any level
	myWidth := IntPow(width, level+1)   // cells per side of my map at this level, for the example this is 25, 125, etc. for level 1, 2, etc.
	letterWidth := IntPow(width, level) // cells per side of one letter at this level, for the example this is 5, 25, etc. for level 1, 2, etc.
	doors := r.liveBorderDoors(level, rooms, width)
	for _, startDoor := range doors {
		// run a prio queue search from this door to all other doors
		q := priorityqueue.NewQueue()
		q.Add(&priorityqueue.State{Data: startDoor, Priority: 0})
		seen := map[Coord]bool{}
		for q.HasNext() {
			state := q.Next()
			pos := state.Data.(Coord)
			seen[pos] = true
			// if pos is a door on my border, add it to the door paths
			if pos != startDoor && (pos.X == 0 || pos.X == myWidth-1 || pos.Y == 0 || pos.Y == myWidth-1) {
				// addPath only adds shorter paths
				r.addPath(startDoor, pos, level, state.Priority)
			} else {
				steps := state.Priority
				if pos != startDoor {
					pos = crossToNextSubMap(pos, letterWidth) // cross to the next sub map
					steps++                                   // add one step for stepping out
				}
				// follow each path from pos to the other doors of its sub map, if we haven't seen them yet, add them to the queue
				letter := r.letterAt(pos, letterWidth) // the letter whose sub map contains pos
				// that letter's room
				// all its door paths one level in
				// that start where pos sits in the sub map
				subRoom := rooms[letter]
				subPaths := subRoom.doorPaths[level-1]
				subExits := subPaths[zoomIn(pos, letterWidth)]
				for subExit, length := range subExits {
					nextPos := zoomOut(subExit, pos, letterWidth)
					if !seen[nextPos] {
						q.Add(&priorityqueue.State{Data: nextPos, Priority: steps + length})
					}
				}
			}
		}
	}
}

func main() {
	start := time.Now()
	input := GetFileContents("2026/12/input.txt", "\n\n\n")

	rooms := make(map[string]*Room)
	for _, line := range input {
		r := parseRoom(line)
		rooms[r.name] = r
	}

	// build the door paths for each room, level by level
	expansions := 8
	minC, maxC := GetChartMaxes(rooms["T"].letterMap) // the target room is always T
	width := maxC.X - minC.X + 1                      // letters per side, at any level

	for level := 1; level <= expansions; level++ {
		totalPaths := 0
		for _, r := range rooms {
			r.buildLevel(level, rooms)
			totalPaths += len(r.doorPaths[level])
		}
	}

	// build "T" one extra level
	finalLevel := expansions + 1
	rooms["T"].buildLevel(finalLevel, rooms)

	best := -1
	targetX := IntPow(width, finalLevel+1) - 1
	for from, exits := range rooms["T"].doorPaths[finalLevel] {
		for to, length := range exits {
			if from.X == 0 && to.X == targetX && (best == -1 || length < best) {
				best = length
			}
		}
	}

	part1 := best
	fmt.Printf("Part 1: %v in %v\n", part1, time.Since(start))
}

func parseRoom(input string) *Room {
	room := &Room{
		letterMap: make(Chart),
	}
	lines := strings.Split(input, "\n\n")
	room.name = lines[0][6 : len(lines[0])-2] // "Room " and ":"

	room.mundaneMap = MakeChart(strings.Split(lines[2], "\n"), "")

	letterInput := strings.Split(lines[1], "\n")
	minC, maxC := GetChartMaxes(room.mundaneMap)
	for y := minC.Y; y <= maxC.Y; y++ {
		for x := minC.X; x <= maxC.X; x++ {
			room.letterMap[Coord{X: x, Y: y}] = letterInput[y][x : x+1]
		}
	}

	// make all mundane paths
	// entry and exit is always in the middle
	middle := (minC.X + maxC.X) / 2
	u := Coord{X: middle, Y: minC.Y}
	l := Coord{X: minC.X, Y: middle}
	r := Coord{X: maxC.X, Y: middle}
	d := Coord{X: middle, Y: maxC.Y}

	doors := []Coord{u, l, r, d}
	for i, a := range doors {
		for _, b := range doors[i+1:] {
			length := room.mundaneMap.GetPathLength(a, b)
			if length != -1 {
				room.addPath(a, b, 0, length)
				room.addPath(b, a, 0, length)
			}
		}
	}

	return room
}
