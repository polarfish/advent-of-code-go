package year2026day07

import (
	"testing"

	"github.com/polarfish/advent-of-code-go/tools/test"
)

var sample = `
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestYear2026Day07Part1(t *testing.T) {
	test.Assert(t, "10185,13797", part1, sample)
	test.Assert(t, "19379,10762", part1, input)
}

func TestYear2026Day07Part2(t *testing.T) {
	test.Assert(t, "17818,10125", part2, input)
}
