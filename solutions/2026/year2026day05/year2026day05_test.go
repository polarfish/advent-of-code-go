package year2026day05

import (
	"testing"

	"github.com/polarfish/advent-of-code-go/tools/test"
)

var sample = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestYear2026Day05Part1(t *testing.T) {
	test.Assert(t, "4268", part1, sample)
	test.Assert(t, "24710", part1, input)
}

func TestYear2026Day05Part2(t *testing.T) {
	test.Assert(t, "35332647", part2, sample)
	test.Assert(t, "41211994", part2, input)
}
