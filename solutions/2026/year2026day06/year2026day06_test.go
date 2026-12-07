package year2026day06

import (
	"testing"

	"github.com/polarfish/advent-of-code-go/tools/test"
)

var sample = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestYear2026Day06Part1(t *testing.T) {
	test.Assert(t, "6", part1, sample)
	test.Assert(t, "1327", part1, input)
}

func TestYear2026Day06Part2(t *testing.T) {
	test.Assert(t, "33,54", part2, input)
}
