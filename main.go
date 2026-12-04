package main

import (
	"fmt"
	"os"

	cli "github.com/Nooby/AoC26/cli"
	"github.com/Nooby/AoC26/cli/Types"
	"github.com/Nooby/AoC26/day1"
	"github.com/Nooby/AoC26/day2"
	"github.com/Nooby/AoC26/day3"
)

var solvers = map[int]Types.Solver{
	1: day1.Solve,
	2: day2.Solve,
	3: day3.Solve,
}

func main() {
	run, day, inputReader, err := cli.ParseFlags()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	dayFunc, ok := solvers[day]
	if !ok {
		fmt.Fprintln(os.Stderr, "error: no solver for day", day)
		os.Exit(1)
	}
	if err := run(dayFunc, inputReader); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
