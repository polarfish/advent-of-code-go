package year2026day04

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/polarfish/advent-of-code-go/tools/registry"
	"github.com/polarfish/advent-of-code-go/tools/utils"
)

//go:embed year2026day04.txt
var input string

func init() {
	// https://adventofcode.com/2026/day/4
	registry.AddSolution(2026, 4, "Perilous Pier", input, part1, part2)
}

func part1(input string) (string, error) {
	lines := utils.Lines(input)
	result := 0
	for _, line := range lines {
		result += findMinInstructions(line)
	}
	return strconv.Itoa(result), nil
}

func part2(input string) (string, error) {
	line := strings.NewReplacer("\r", "", "\n", "", " ", "").Replace(input)
	result := findMinInstructions(line)
	return strconv.Itoa(result), nil
}

func findMinInstructions(line string) int {
	runes := []rune(line)
	size := 1
main:
	for ; size < len(runes); size++ {
		for i := 0; i < size; i++ {
			r := runes[i]
			j := i + size
			for j < len(runes) {
				r2 := runes[j]

				if r != '?' && r2 != '?' && r != r2 {
					continue main
				}

				if r == '?' {
					r = r2
				}

				j += size
			}
		}
		break main
	}

	return size
}
