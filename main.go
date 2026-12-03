package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/dstuden/aoc26/d1"
	"github.com/dstuden/aoc26/d2"
	"github.com/dstuden/aoc26/d3"
	"github.com/dstuden/aoc26/util"
)

type solver func(lines []string) any

type day struct {
	input        string
	part1, part2 solver
}

var days = []day{
	{d1.Input, d1.Part1, d1.Part2},
	{d2.Input, d2.Part1, d2.Part2},
	{d3.Input, d3.Part1, d3.Part2},
}

func run(s solver, input string) string {
	start := time.Now()
	res := s(util.Lines(input))
	if res == nil {
		return "-"
	}
	return fmt.Sprintf("%v  (%v)", res, time.Since(start).Round(time.Microsecond))
}

func main() {
	only := 0
	if len(os.Args) > 1 {
		n, err := strconv.Atoi(os.Args[1])
		if err != nil || n < 1 || n > len(days) {
			fmt.Fprintf(os.Stderr, "day must be 1..%d\n", len(days))
			os.Exit(1)
		}
		only = n
	}

	for i, d := range days {
		n := i + 1
		if only != 0 && n != only {
			continue
		}
		fmt.Printf("Day %2d\n", n)
		fmt.Printf("  part 1: %s\n", run(d.part1, d.input))
		fmt.Printf("  part 2: %s\n", run(d.part2, d.input))
	}
}
