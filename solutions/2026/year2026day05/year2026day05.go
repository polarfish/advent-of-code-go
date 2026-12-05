package year2026day05

import (
	_ "embed"
	"maps"
	"strconv"
	"strings"

	"github.com/polarfish/advent-of-code-go/tools/registry"
	"github.com/polarfish/advent-of-code-go/tools/utils"
)

//go:embed year2026day05.txt
var input string

func init() {
	// https://adventofcode.com/2026/day/5
	registry.AddSolution(2026, 5, "Rhythmic Factory", input, part1, part2)
}

type buttonType int

const (
	Number buttonType = iota
	Mul
	Div
	Replace
	Oct
	Bksp
)

type button struct {
	buttonType buttonType
	a          int
	b          int
}

func part1(input string) (string, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return "", err
	}

	m := map[int]struct{}{0: {}}
	nums := []int{0}
	numsNext := make([]int, 0)
	for range 3 {
		for _, n := range nums {
			for _, b := range buttons {
				next, err := pressButton(b, n)
				if err != nil {
					return "", err
				}
				_, ok := m[next]
				if !ok {
					m[next] = struct{}{}
					numsNext = append(numsNext, next)
				}
			}
		}
		nums = numsNext
		numsNext = nil
	}

	result := 0
	for a := range maps.Keys(m) {
		result += a
	}

	return strconv.Itoa(result), nil
}

func part2(input string) (string, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return "", err
	}

	m := [10000]bool{}
	m[0] = true
	nums := []int{0}

	for i := 0; i < len(nums); i++ {
		n := nums[i]
		for _, b := range buttons {
			next, err := pressButton(b, n)
			if err != nil {
				return "", err
			}

			if next > 9999 {
				continue
			}

			if m[next] {
				continue
			}

			m[next] = true
			nums = append(nums, next)
		}
	}

	result := 0
	for i, b := range m {
		if b {
			result += i
		}
	}

	return strconv.Itoa(result), nil
}

func parseButtons(input string) ([]button, error) {
	var result []button
	for b := range strings.SplitSeq(strings.TrimSpace(input), " ") {
		b = strings.Trim(b, "[]")

		if b[:1] == "*" {
			// multiplication
			factor, err := strconv.Atoi(b[1:])
			if err != nil {
				return nil, utils.ErrBadInput
			}
			result = append(result, button{Mul, factor, 0})
		} else if b[:1] == "/" {
			// division
			divisor, err := strconv.Atoi(b[1:])
			if err != nil {
				return nil, utils.ErrBadInput
			}
			result = append(result, button{Div, divisor, 0})
		} else if b[:1] == "o" {
			// octal
			result = append(result, button{Oct, 0, 0})
		} else if b[:1] == "b" {
			// backspace
			result = append(result, button{Bksp, 0, 0})
		} else if strings.IndexRune(b, '-') > -1 {
			// replace
			s := strings.Split(b, "->")
			n1, err := strconv.Atoi(s[0])
			if err != nil {
				return nil, utils.ErrBadInput
			}
			n2, err := strconv.Atoi(s[1])
			if err != nil {
				return nil, utils.ErrBadInput
			}
			result = append(result, button{Replace, n1, n2})
		} else {
			// number
			n, err := strconv.Atoi(b)
			if err != nil {
				return nil, utils.ErrBadInput
			}
			result = append(result, button{Number, n, 0})
		}
	}
	return result, nil
}

func pressButton(b button, num int) (int, error) {
	switch b.buttonType {
	case Number:
		if num == 0 {
			return b.a, nil
		}
		return num*10 + b.a, nil
	case Mul:
		return num * b.a, nil
	case Div:
		return num / b.a, nil
	case Replace:
		res := strings.ReplaceAll(strconv.Itoa(num), strconv.Itoa(b.a), strconv.Itoa(b.b))
		resNum, err := strconv.Atoi(res)
		if err != nil {
			return 0, utils.ErrBadInput
		}
		return resNum, nil
	case Oct:
		res, mul := 0, 1
		for n := num; n > 0; n /= 8 {
			res += (n % 8) * mul
			mul *= 10
		}
		return res, nil
	case Bksp:
		return num / 10, nil
	}

	return 0, utils.ErrBadInput
}
