package main

import (
	"fmt"
	"os"

	cli "github.com/Nooby/AoC26/cli"
	day1 "github.com/Nooby/AoC26/day01"
	day2 "github.com/Nooby/AoC26/day02"
	day3 "github.com/Nooby/AoC26/day03"
	day4 "github.com/Nooby/AoC26/day04"
	day5 "github.com/Nooby/AoC26/day05"
	day6 "github.com/Nooby/AoC26/day06"
	day7 "github.com/Nooby/AoC26/day07"
	day8 "github.com/Nooby/AoC26/day08"
	day9 "github.com/Nooby/AoC26/day09"
	day10 "github.com/Nooby/AoC26/day10"
	day11 "github.com/Nooby/AoC26/day11"
	day12 "github.com/Nooby/AoC26/day12"
	"github.com/Nooby/AoC26/types"
)

var solvers = map[int]types.Solver{
	1:  day1.Solve,
	2:  day2.Solve,
	3:  day3.Solve,
	4:  day4.Solve,
	5:  day5.Solve,
	6:  day6.Solve,
	7:  day7.Solve,
	8:  day8.Solve,
	9:  day9.Solve,
	10: day10.Solve,
	11: day11.Solve,
	12: day12.Solve,
}

func main() {
	if err := cli.NewCommand(solvers).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
