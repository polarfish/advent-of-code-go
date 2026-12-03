package year2026day03

import (
	_ "embed"
	"strconv"

	"github.com/polarfish/advent-of-code-go/tools/registry"
	"github.com/polarfish/advent-of-code-go/tools/utils"
)

//go:embed year2026day03.txt
var input string

func init() {
	// https://adventofcode.com/2026/day/3
	registry.AddSolution(2026, 3, "Foggy Forest", input, part1, part2)
}

func part1(input string) (string, error) {
	grid := utils.ParseGrid(input)

	result := 0
	for y := range grid {
		for x := range grid[y] {
			result += countSquares(grid, x, y)
		}
	}

	return strconv.Itoa(result), nil
}

func part2(input string) (string, error) {
	grid := utils.ParseGrid(input)

	result := 0
	for y := range grid {
		for x := range grid[y] {
			result += countSquares2(grid, x, y)
		}
	}

	return strconv.Itoa(result), nil
}

func countSquares(grid [][]rune, x int, y int) int {
	if grid[y][x] != '#' {
		return 0
	}

	result := 0
	for i := x + 1; i < len(grid); i++ {
		s := i - x
		if safeGet(grid, x+s, y) == '#' && safeGet(grid, x, y+s) == '#' && safeGet(grid, x+s, y+s) == '#' {
			result++
		}
	}

	return result
}

func countSquares2(g [][]rune, x int, y int) int {
	if g[y][x] != '#' {
		return 0
	}

	result := 0
	for i := x + 1; i < len(g); i++ {
		for j := y; j < len(g[i]); j++ {
			c1, c2 := i-x, j-y
			if safeGet(g, x+c1, y+c2) == '#' && safeGet(g, x+c1-c2, y+c2+c1) == '#' && safeGet(g, x-c2, y+c1) == '#' {
				result++
			}
		}
	}

	return result
}

func safeGet(grid [][]rune, x int, y int) rune {
	if y < 0 || x < 0 || y >= len(grid) || x >= len(grid[y]) {
		return 0
	}
	return grid[y][x]
}
