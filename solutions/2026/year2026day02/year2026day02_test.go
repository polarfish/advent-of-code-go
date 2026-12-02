package year2026day02

import (
	"testing"

	"github.com/polarfish/advent-of-code-go/tools/test"
)

func TestYear2026Day02Part1(t *testing.T) {
	test.Assert(t, "16", part1, "obbvb")
	test.Assert(t, "3701", part1, input)
}

func TestYear2026Day02Part2(t *testing.T) {
	test.Assert(t, "32", part2, "rybyrb")
	test.Assert(t, "6091", part2, input)
}
