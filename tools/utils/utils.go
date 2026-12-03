package utils

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
	"time"
)

const NotAvailable = "n/a"

var ErrBadInput = errors.New("bad input")
var ErrNotImplemented = errors.New("not implemented")
var ErrIterSafetyLimit = errors.New("reached iterations safety limit")

func Lines(input string) []string {
	var lines []string
	reader := strings.NewReader(strings.Trim(input, "\n\r"))
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func NewGrid[T any](y, x int) [][]T {
	m := make([][]T, y)
	for i := range m {
		m[i] = make([]T, x)
	}
	return m
}

func ResetGrid[T any](grid [][]T, val T) {
	for i := range grid {
		for j := range grid[i] {
			grid[i][j] = val
		}
	}
}

func ParseGrid(input string) [][]rune {
	lines := Lines(input)
	grid := make([][]rune, len(lines))
	for y, line := range lines {
		grid[y] = []rune(line)
	}
	return grid
}

func PrintGrid(grid [][]rune) {
	for y := range grid {
		for x := range grid[y] {
			fmt.Printf("%c", grid[y][x])
		}
		fmt.Println()
	}
}

type Solution struct {
	Day   int
	Year  int
	Name  string
	Input string
	Part1 func(input string) (string, error)
	Part2 func(input string) (string, error)
}

type Result struct {
	Solution  *Solution
	Result1   string
	Error1    error
	Result2   string
	Error2    error
	Duration1 time.Duration
	Duration2 time.Duration
}

func (s Solution) Run() *Result {
	r := Result{Solution: &s}

	start1 := time.Now()
	r.Result1, r.Error1 = runSafe(s.Part1, s.Input)
	r.Duration1 = time.Since(start1)

	start2 := time.Now()
	r.Result2, r.Error2 = runSafe(s.Part2, s.Input)
	r.Duration2 = time.Since(start2)

	return &r
}

func runSafe(part func(input string) (string, error), input string) (res string, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = "", errors.New("panic: "+r.(string))
		}
	}()
	res, err = part(input)
	return
}
