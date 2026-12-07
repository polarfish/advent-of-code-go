package year2026day06

import (
	_ "embed"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/polarfish/advent-of-code-go/tools/registry"
	"github.com/polarfish/advent-of-code-go/tools/utils"
)

//go:embed year2026day06.txt
var input string

func init() {
	// https://adventofcode.com/2026/day/6
	registry.AddSolution(2026, 6, "Obscured Airfield", input, part1, part2)
}

type point struct{ x, y int }

type anchor struct {
	id int
	at point
}

func part1(input string) (string, error) {
	grid, err := assemble(input)
	if err != nil {
		return "", err
	}
	n := len(grid)
	return strconv.Itoa(grid[n/2][n/2]), nil
}

func part2(input string) (string, error) {
	return locate(input, []anchor{
		{1, point{47, 30}},
		{2, point{29, 59}},
		{3, point{56, 35}},
	}, 2026)
}

// locate assembles the grid, finds the flip/rotation + translation that puts
// all anchors at their required coordinates, and returns the position of query.
func locate(input string, anchors []anchor, query int) (string, error) {
	grid, err := assemble(input)
	if err != nil {
		return "", err
	}

	pos := make(map[int]point, len(grid)*len(grid))
	for y, row := range grid {
		for x, id := range row {
			pos[id] = point{x, y}
		}
	}
	for _, a := range anchors {
		if _, ok := pos[a.id]; !ok {
			return "", utils.ErrBadInput
		}
	}
	q, ok := pos[query]
	if !ok {
		return "", utils.ErrBadInput
	}

	// 4 rotations x optional mirror = 8 orientations, as [a b; c d] matrices:
	// (x, y) -> (a*x + b*y, c*x + d*y)
	orientations := [8][4]int{
		{1, 0, 0, 1}, {0, -1, 1, 0}, {-1, 0, 0, -1}, {0, 1, -1, 0}, // rotations
		{-1, 0, 0, 1}, {1, 0, 0, -1}, {0, 1, 1, 0}, {0, -1, -1, 0}, // mirrored
	}

	for _, m := range orientations {
		apply := func(p point) point {
			return point{m[0]*p.x + m[1]*p.y, m[2]*p.x + m[3]*p.y}
		}

		// translation is fixed by the first anchor
		first := apply(pos[anchors[0].id])
		dx, dy := anchors[0].at.x-first.x, anchors[0].at.y-first.y

		match := true
		for _, a := range anchors[1:] {
			p := apply(pos[a.id])
			if p.x+dx != a.at.x || p.y+dy != a.at.y {
				match = false
				break
			}
		}
		if match {
			r := apply(q)
			return strconv.Itoa(r.x+dx) + "," + strconv.Itoa(r.y+dy), nil
		}
	}

	return "", utils.ErrBadInput // no orientations match the anchor
}

func assemble(input string) ([][]int, error) {
	g, err := parse(input)
	if err != nil {
		return nil, err
	}

	n := int(math.Sqrt(float64(len(g))))
	if n < 2 || n*n != len(g) {
		return nil, utils.ErrBadInput
	}

	// any corner has exactly 2 neighbours
	corner := -1
	for id, connections := range g {
		if len(connections) == 2 && (corner == -1 || id < corner) {
			corner = id
		}
	}
	if corner == -1 {
		return nil, utils.ErrBadInput
	}

	// walk along the border (nodes with <= 3 neighbors) until the next corner
	walk := func(prev, cur int) ([]int, bool) {
		path := []int{prev, cur}
		for len(g[cur]) > 2 {
			next := -1
			for _, c := range g[cur] {
				if c != prev && len(g[c]) <= 3 {
					next = c
					break
				}
			}
			if next == -1 || len(path) >= n {
				return nil, false
			}
			prev, cur = cur, next
			path = append(path, cur)
		}
		return path, len(path) == n
	}

	top, ok1 := walk(corner, g[corner][0])
	left, ok2 := walk(corner, g[corner][1])
	if !ok1 || !ok2 {
		return nil, utils.ErrBadInput
	}

	grid := make([][]int, n)
	for y := range grid {
		grid[y] = make([]int, n)
	}
	for i := range n {
		grid[0][i] = top[i]
		grid[i][0] = left[i]
	}

	// every other cell is the common neighbor of its left and upper cells,
	// other than the upper-left diagonal one
	for y := 1; y < n; y++ {
		for x := 1; x < n; x++ {
			l, u, diag := grid[y][x-1], grid[y-1][x], grid[y-1][x-1]
			found := false
			for _, c := range g[l] {
				if c != diag && slices.Contains(g[u], c) {
					grid[y][x] = c
					found = true
					break
				}
			}
			if !found {
				return nil, utils.ErrBadInput
			}
		}
	}

	return grid, nil
}

func parse(input string) (map[int][]int, error) {
	g := make(map[int][]int)
	addEdge := func(a, b int) {
		if !slices.Contains(g[a], b) {
			g[a] = append(g[a], b)
		}
		if !slices.Contains(g[b], a) {
			g[b] = append(g[b], a)
		}
	}

	for _, line := range utils.Lines(input) {
		fromStr, toStr, ok := strings.Cut(line, "-")
		if !ok {
			return nil, utils.ErrBadInput
		}
		from, err := strconv.Atoi(fromStr)
		if err != nil {
			return nil, utils.ErrBadInput
		}
		for s := range strings.SplitSeq(toStr, ",") {
			to, err := strconv.Atoi(s)
			if err != nil {
				return nil, utils.ErrBadInput
			}
			addEdge(from, to)
		}
	}
	return g, nil
}
