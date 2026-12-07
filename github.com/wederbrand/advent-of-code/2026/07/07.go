package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	. "github.com/wederbrand/advent-of-code/github.com/wederbrand/advent-of-code/util"
	// . "github.com/wederbrand/advent-of-code/github.com/wederbrand/chart"
)

// represents a generic expression of the form:
// sum(factor * point) + constant = 0
type Expr struct {
	Factors   map[string]float64
	ConstantX float64
	ConstantY float64
}

func (e *Expr) Eq(other *Expr) bool {
	if e.ConstantX != other.ConstantX || e.ConstantY != other.ConstantY {
		return false
	}
	if len(e.Factors) != len(other.Factors) {
		return false
	}
	for k, v := range e.Factors {
		if other.Factors[k] != v {
			return false
		}
	}
	return true
}

func parse(line string) *Expr {
	var a, b, c string
	var x, y float64
	if strings.Contains(line, "is at") {
		fmt.Sscanf(line, "%s is at %f,%f", &a, &x, &y)
		return &Expr{Factors: map[string]float64{a: 1}, ConstantX: -x, ConstantY: -y} // A - (x,y) = 0
	}
	if strings.Contains(line, "is between") {
		fmt.Sscanf(line, "%s is between %s and %s", &a, &b, &c)
		return &Expr{Factors: map[string]float64{a: 2, b: -1, c: -1}} // 2A - B - C = 0
	}
	if strings.Contains(line, "from") {
		fmt.Sscanf(line, "%s is %f,%f from %s", &a, &x, &y, &b)
		return &Expr{Factors: map[string]float64{a: 1, b: -1}, ConstantX: -x, ConstantY: -y} // A - B - (x,y) = 0
	}

	panic(fmt.Sprintf("ho ho no: %s", line))
}

// substitute replaces id in e with rule (id = rule)
func substitute(e *Expr, id string, rule *Expr) {
	factor, found := e.Factors[id]
	if !found {
		return
	}
	delete(e.Factors, id)
	for other, f := range rule.Factors {
		e.Factors[other] += factor * f
		if math.Abs(e.Factors[other]) < 1e-9 {
			delete(e.Factors, other)
		}
	}
	e.ConstantX += factor * rule.ConstantX
	e.ConstantY += factor * rule.ConstantY
}

func main() {
	start := time.Now()
	input := GetFileContents("2026/07/input.txt", "\n")

	rules := make(map[string]*Expr) // rules[p]: p = sum(factor * point) + constant
	for _, line := range input {
		parsed := parse(line)

		// if any of the newly parsed values are already known, substitute them in
		for id, rule := range rules {
			substitute(parsed, id, rule)
		}

		// pick any point left in the equation and turn the equation into a rule for it
		for id, factor := range parsed.Factors {
			rule := &Expr{Factors: make(map[string]float64), ConstantX: -parsed.ConstantX / factor, ConstantY: -parsed.ConstantY / factor}
			for other, f := range parsed.Factors {
				if other != id {
					rule.Factors[other] = -f / factor
				}
			}
			// earlier rules must not mention id any more
			for _, r := range rules {
				substitute(r, id, rule)
			}
			rules[id] = rule
			break
		}
	}

	shovel := rules["SHOVEL"]
	fmt.Printf("Part 1: %v,%v in %v\n", shovel.ConstantX, shovel.ConstantY, time.Since(start))

	x := rules["X"]
	fmt.Printf("Part 2: %v,%v in %v\n", x.ConstantX, x.ConstantY, time.Since(start))
}
