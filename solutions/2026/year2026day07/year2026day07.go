package year2026day07

import (
	_ "embed"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/polarfish/advent-of-code-go/tools/registry"
	"github.com/polarfish/advent-of-code-go/tools/utils"
)

//go:embed year2026day07.txt
var input string

func init() {
	// https://adventofcode.com/2026/day/7
	registry.AddSolution(2026, 7, "Lava Flows", input, part1, part2)
}

type point struct {
	x, y int
}

func (p point) String() string {
	return fmt.Sprintf("%d,%d", p.x, p.y)
}

type instruction interface {
	locate(map[string]instruction) point
}

type at struct {
	x int
	y int
}

func (a at) locate(m map[string]instruction) point {
	return point{a.x, a.y}
}

type from struct {
	id     string
	deltaX int
	deltaY int
}

func (f from) locate(m map[string]instruction) point {
	p := m[f.id].locate(m)
	return point{p.x + f.deltaX, p.y + f.deltaY}
}

type between struct {
	id1 string
	id2 string
}

func (b between) locate(m map[string]instruction) point {
	p1 := m[b.id1].locate(m)
	p2 := m[b.id2].locate(m)
	return point{(p1.x + p2.x) / 2, (p1.y + p2.y) / 2}
}

func part1(input string) (string, error) {
	m, err := parseInstructions(input)
	if err != nil {
		return "", err
	}

	result := m["SHOVEL"].locate(m)

	return result.String(), nil
}

func parseInstructions(input string) (map[string]instruction, error) {
	lines := utils.Lines(input)
	m := make(map[string]instruction, len(lines))
	for _, line := range lines {
		s := strings.Split(line, " ")
		id := s[0]

		if s[2] == "at" {
			s2 := strings.Split(s[3], ",")
			x, err := strconv.Atoi(s2[0])
			if err != nil {
				return nil, utils.ErrBadInput
			}
			y, err := strconv.Atoi(s2[1])
			if err != nil {
				return nil, utils.ErrBadInput
			}
			m[id] = at{x, y}
		} else if s[3] == "from" {
			s2 := strings.Split(s[2], ",")
			deltaX, err := strconv.Atoi(s2[0])
			if err != nil {
				return nil, utils.ErrBadInput
			}
			deltaY, err := strconv.Atoi(s2[1])
			if err != nil {
				return nil, utils.ErrBadInput
			}
			m[id] = from{s[4], deltaX, deltaY}
		} else if s[2] == "between" {
			m[id] = between{s[3], s[5]}
		} else {
			return nil, utils.ErrBadInput
		}
	}
	return m, nil
}

func part2(input string) (string, error) {
	eqs, err := parseEquations(input)
	if err != nil {
		return "", err
	}

	// Gauss-Jordan elimination; every pivot row only keeps its own variable
	// plus free (undetermined) variables.
	pivots := map[string]*equation{}
	for _, row := range eqs {
		keys := make([]string, 0, len(row.coef))
		for k := range row.coef {
			keys = append(keys, k)
		}
		for _, k := range keys {
			if p, ok := pivots[k]; ok {
				if c, ok := row.coef[k]; ok {
					row.sub(new(big.Rat).Set(c), p)
				}
			}
		}
		if len(row.coef) == 0 {
			if row.rx.Sign() != 0 || row.ry.Sign() != 0 {
				return "", utils.ErrBadInput // contradictory instructions
			}
			continue // redundant duplicate
		}

		pv := ""
		for k := range row.coef {
			if pv == "" || k < pv {
				pv = k
			}
		}
		inv := new(big.Rat).Inv(row.coef[pv])
		for k, v := range row.coef {
			row.coef[k] = new(big.Rat).Mul(v, inv)
		}
		row.rx = new(big.Rat).Mul(row.rx, inv)
		row.ry = new(big.Rat).Mul(row.ry, inv)

		for _, other := range pivots {
			if c, ok := other.coef[pv]; ok {
				other.sub(new(big.Rat).Set(c), row)
			}
		}
		pivots[pv] = row
	}

	x, ok := pivots["X"]
	if !ok || len(x.coef) != 1 || !x.rx.IsInt() || !x.ry.IsInt() {
		return "", utils.ErrBadInput // X is not uniquely determined
	}
	return x.rx.RatString() + "," + x.ry.RatString(), nil
}

type equation struct {
	coef   map[string]*big.Rat
	rx, ry *big.Rat
}

func (e *equation) add(id string, c int64) {
	cur, ok := e.coef[id]
	if !ok {
		cur = new(big.Rat)
	}
	nv := new(big.Rat).Add(cur, big.NewRat(c, 1))
	if nv.Sign() == 0 {
		delete(e.coef, id)
	} else {
		e.coef[id] = nv
	}
}

// e -= c * o
func (e *equation) sub(c *big.Rat, o *equation) {
	for k, v := range o.coef {
		t := new(big.Rat).Mul(c, v)
		cur, ok := e.coef[k]
		if !ok {
			cur = new(big.Rat)
		}
		nv := new(big.Rat).Sub(cur, t)
		if nv.Sign() == 0 {
			delete(e.coef, k)
		} else {
			e.coef[k] = nv
		}
	}
	e.rx = new(big.Rat).Sub(e.rx, new(big.Rat).Mul(c, o.rx))
	e.ry = new(big.Rat).Sub(e.ry, new(big.Rat).Mul(c, o.ry))
}

func parseEquations(input string) ([]*equation, error) {
	var eqs []*equation
	for _, line := range utils.Lines(input) {
		s := strings.Split(line, " ")
		if len(s) < 4 {
			return nil, utils.ErrBadInput
		}
		e := &equation{coef: map[string]*big.Rat{}, rx: new(big.Rat), ry: new(big.Rat)}
		id := s[0]
		switch {
		case s[2] == "at":
			xy := strings.Split(s[3], ",")
			x, err1 := strconv.Atoi(xy[0])
			y, err2 := strconv.Atoi(xy[1])
			if err1 != nil || err2 != nil {
				return nil, utils.ErrBadInput
			}
			e.add(id, 1)
			e.rx, e.ry = big.NewRat(int64(x), 1), big.NewRat(int64(y), 1)
		case s[3] == "from":
			xy := strings.Split(s[2], ",")
			dx, err1 := strconv.Atoi(xy[0])
			dy, err2 := strconv.Atoi(xy[1])
			if err1 != nil || err2 != nil {
				return nil, utils.ErrBadInput
			}
			e.add(id, 1)
			e.add(s[4], -1)
			e.rx, e.ry = big.NewRat(int64(dx), 1), big.NewRat(int64(dy), 1)
		case s[2] == "between" && len(s) == 6:
			e.add(id, 2)
			e.add(s[3], -1)
			e.add(s[5], -1)
		default:
			return nil, utils.ErrBadInput
		}
		eqs = append(eqs, e)
	}
	return eqs, nil
}
