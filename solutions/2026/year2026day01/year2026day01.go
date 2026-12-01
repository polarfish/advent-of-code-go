package year2026day01

import (
	"cmp"
	_ "embed"
	"slices"
	"strconv"

	"github.com/polarfish/advent-of-code-go/tools/registry"
	"github.com/polarfish/advent-of-code-go/tools/utils"
)

//go:embed year2026day01.txt
var input string

func init() {
	// https://adventofcode.com/2026/day/1
	registry.AddSolution(2026, 1, "Dusty Shed", input, part1, part2)
}

var ascComparator = func(a, b [2]int) int {
	return cmp.Compare(a[1], b[1])
}

var descComparator = func(a, b [2]int) int {
	return cmp.Compare(b[1], a[1])
}

func part1(input string) (string, error) {
	list, err := createIdWithCountList(input)
	if err != nil {
		return "", err
	}

	slices.SortFunc(list, descComparator)

	return strconv.Itoa(list[0][0] * list[1][0] * list[2][0]), nil
}

func part2(input string) (string, error) {
	list, err := createIdWithCountList(input)
	if err != nil {
		return "", err
	}

	slices.SortFunc(list, ascComparator)

	return strconv.Itoa(list[0][0] * list[1][0] * list[2][0]), nil
}

func createIdWithCountList(input string) ([][2]int, error) {
	idToCountMap := make(map[int]int)
	for _, idStr := range utils.Lines(input) {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			return nil, utils.ErrBadInput
		}
		idToCountMap[id]++
	}

	idWithCountList := make([][2]int, 0, len(idToCountMap))
	for k, v := range idToCountMap {
		idWithCountList = append(idWithCountList, [2]int{k, v})
	}

	return idWithCountList, nil
}
