package year2026day01

import (
	"testing"

	"github.com/polarfish/advent-of-code-go/tools/test"
)

var sample = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestYear2026Day01Part1(t *testing.T) {
	test.Assert(t, "186276", part1, sample)
	test.Assert(t, "99912526", part1, input)
}

func TestYear2026Day01Part2(t *testing.T) {
	test.Assert(t, "193050", part2, sample)
	test.Assert(t, "544753692", part2, input)
}
