package year2026day02

import (
	"cmp"
	_ "embed"
	"slices"
	"strconv"
	"strings"

	"github.com/polarfish/advent-of-code-go/tools/registry"
	"github.com/polarfish/advent-of-code-go/tools/utils"
)

//go:embed year2026day02.txt
var input string

func init() {
	// https://adventofcode.com/2026/day/2
	registry.AddSolution(2026, 2, "Fulminating Farmland", input, part1, part2)
}

var colorMap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func part1(input string) (string, error) {
	colorCodes, err := parseColorCodes(input)
	if err != nil {
		return "", err
	}

	steps := calculateDistance(colorCodes)

	return strconv.Itoa(steps), nil
}

func part2(input string) (string, error) {
	colorCodes, err := parseColorCodes(input)
	if err != nil {
		return "", err
	}

	slices.SortFunc(colorCodes, func(a, b int) int {
		if a == b {
			return 0
		}
		if a == 0 {
			return -1
		}
		if b == 0 {
			return 1
		}
		return cmp.Compare(b, a)
	})

	steps := calculateDistance(colorCodes)

	return strconv.Itoa(steps), nil
}

func parseColorCodes(input string) ([]int, error) {
	colors := strings.TrimSpace(input)
	colorCodes := make([]int, 0, len(colors))
	for _, r := range colors {
		nextColorCode, ok := colorMap[r]
		if !ok {
			return nil, utils.ErrBadInput
		}
		colorCodes = append(colorCodes, nextColorCode)
	}
	return colorCodes, nil
}

func calculateDistance(colorCodes []int) int {
	var currentCode, steps int
	for _, nextCode := range colorCodes {
		steps += nextCode - currentCode
		if nextCode <= currentCode {
			steps += 6
		}
		currentCode = nextCode
	}
	return steps
}
