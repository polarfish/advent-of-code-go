package year2026day03

import (
	"testing"

	"github.com/polarfish/advent-of-code-go/tools/test"
)

var sample = `
#.###
.##.#
##.##
.#.#.
.##.#
`

func TestYear2026Day03Part1(t *testing.T) {
	test.Assert(t, "1", part1, sample)
	test.Assert(t, "320", part1, input)
}

func TestYear2026Day03Part2(t *testing.T) {
	test.Assert(t, "5", part2, sample)
	test.Assert(t, "1263", part2, input)
}
