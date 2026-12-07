package main

import (
	"fmt"
	"strings"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"

	// This requires the Z3 solver
	// CGO_CFLAGS=-I/opt/homebrew/include
	// CGO_LDFLAGS=-L/opt/homebrew/lib
	"github.com/aclements/go-z3/z3"
)

type Link struct {
	SourceId string
	Offset   Coord
}

type Pair struct {
	One string
	Two string
}

type Point struct {
	ID       string
	C        Coord
	Froms    []Link
	Betweens []Pair
}

func main() {
	start := time.Now()
	input := GetFileContents("2026/07/input.txt", "\n")

	points := make(map[string]*Point)
	for _, line := range input {
		ID, _, _ := strings.Cut(line, " ")
		p, found := points[ID]
		if !found {
			p = &Point{ID: ID, C: Coord{0, 0}}
			points[ID] = p
		}
		if strings.Contains(line, "is at") {
			fmt.Sscanf(line, "%s is at %d,%d", &p.ID, &p.C.X, &p.C.Y)
		}
		if strings.Contains(line, "is between") {
			var one, two string
			fmt.Sscanf(line, "%s is between %s and %s", &p.ID, &one, &two)
			p.Betweens = append(p.Betweens, Pair{One: one, Two: two})
		}
		if strings.Contains(line, "from") {
			var link Link
			fmt.Sscanf(line, "%s is %d,%d from %s", &p.ID, &link.Offset.X, &link.Offset.Y, &link.SourceId)
			p.Froms = append(p.Froms, link)
		}
	}

	shovel := ashamed(points, "SHOVEL")
	fmt.Printf("Part 1: %d,%d in %v\n", shovel.X, shovel.Y, time.Since(start))

	x := ashamed(points, "X")
	fmt.Printf("Part 2: %d,%d in %v\n", x.X, x.Y, time.Since(start))
}

func ashamed(points map[string]*Point, target string) Coord {
	ctx := z3.NewContext(nil)
	solver := z3.NewSolver(ctx)

	realSort := ctx.RealSort()
	I := func(i int) z3.Real {
		return ctx.FromInt(int64(i), realSort).(z3.Real)
	}

	xs := make(map[string]z3.Real)
	ys := make(map[string]z3.Real)
	for id, p := range points {
		xs[p.ID] = ctx.RealConst(p.ID + "_x")
		ys[p.ID] = ctx.RealConst(p.ID + "_y")

		if p.C != (Coord{0, 0}) {
			solver.Assert(xs[id].Eq(I(p.C.X)))
			solver.Assert(ys[id].Eq(I(p.C.Y)))
		}
		for _, link := range p.Froms {
			xs[link.SourceId] = ctx.RealConst(link.SourceId + "_x")
			ys[link.SourceId] = ctx.RealConst(link.SourceId + "_y")

			solver.Assert(xs[id].Eq(xs[link.SourceId].Add(I(link.Offset.X))))
			solver.Assert(ys[id].Eq(ys[link.SourceId].Add(I(link.Offset.Y))))
		}
		for _, pair := range p.Betweens {
			xs[pair.One] = ctx.RealConst(pair.One + "_x")
			ys[pair.One] = ctx.RealConst(pair.One + "_y")
			xs[pair.Two] = ctx.RealConst(pair.Two + "_x")
			ys[pair.Two] = ctx.RealConst(pair.Two + "_y")

			solver.Assert(xs[id].Mul(I(2)).Eq(xs[pair.One].Add(xs[pair.Two])))
			solver.Assert(ys[id].Mul(I(2)).Eq(ys[pair.One].Add(ys[pair.Two])))
		}
	}

	if sat, _ := solver.Check(); !sat {
		panic("unsat")
	}
	model := solver.Model()
	x, _ := model.Eval(xs[target], true).(z3.Real).AsBigRat()
	y, _ := model.Eval(ys[target], true).(z3.Real).AsBigRat()
	return Coord{X: int(x.Num().Int64()), Y: int(y.Num().Int64())}
}
