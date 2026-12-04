package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/Nooby/AoC26/Types"
	"github.com/Nooby/AoC26/day1"
	"github.com/Nooby/AoC26/day2"
	"github.com/Nooby/AoC26/day3"
)

type Runner func(Types.Solver, io.ReadSeeker) error

var solvers = map[int]Types.Solver{
	1: day1.Solve,
	2: day2.Solve,
	3: day3.Solve,
}

func main() {
	run, dayFunc, inputReader, err := parseFlags()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := run(dayFunc, inputReader); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func UntimedRunner(dayFunc Types.Solver, inputReader io.ReadSeeker) error {
	part1, part2, err := dayFunc(inputReader)
	if err != nil {
		return fmt.Errorf("solver error: %w", err)
	}
	if part1 != nil {
		fmt.Println("Part 1:", part1())
	}
	if part2 != nil {
		fmt.Println("Part 2:", part2())
	}

	return nil
}

func TimedRunner(dayFunc Types.Solver, inputReader io.ReadSeeker) error {
	part1, part2, err := dayFunc(inputReader)
	if err != nil {
		return fmt.Errorf("solver error: %w", err)
	}
	if part1 != nil {
		time1 := time.Now()
		fmt.Println("Part 1:", part1())
		fmt.Printf("Time taken: %s\n", time.Since(time1))
	}
	if part2 != nil {
		time2 := time.Now()
		fmt.Println("Part 2:", part2())
		fmt.Printf("Time taken: %s\n", time.Since(time2))
	}

	return nil
}

func parseFlags() (Runner, Types.Solver, io.ReadSeeker, error) {
	verbose := flag.Bool("v", false, "print verbose runner information")
	timed := flag.Bool("t", false, "time each part of the solution")
	inputFile := flag.String("f", "input.txt", "input file (defaults to dayN/input.txt)")
	inputString := flag.String("s", "", "use this string as input instead of a file")
	flag.Parse()

	if flag.NArg() != 1 {
		return nil, nil, nil, fmt.Errorf("usage: go run . [-v] [-f input-file | -s input-string] <day>")
	}

	day, err := strconv.Atoi(flag.Arg(0))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid day %q", flag.Arg(0))
	}

	inputFileSet, inputStringSet := false, false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "f":
			inputFileSet = true
		case "s":
			inputStringSet = true
		}
	})

	if inputFileSet && inputStringSet {
		return nil, nil, nil, fmt.Errorf("use either -f or -s, not both")
	}

	dayFunc, ok := solvers[day]
	if !ok {
		return nil, nil, nil, fmt.Errorf("day %d is not implemented", day)
	}

	if !*verbose {
		log.SetOutput(io.Discard)
	}

	var inputReader io.ReadSeeker

	if *inputString != "" {
		inputReader = bytes.NewReader([]byte(*inputString))
	} else {
		inputPath := fmt.Sprintf("day%d/%s", day, *inputFile)
		input, err := os.ReadFile(inputPath)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("read %s: %w", inputPath, err)
		}
		inputReader = bytes.NewReader(input)
	}

	var run Runner
	if *timed {
		run = TimedRunner
	} else {
		run = UntimedRunner
	}

	return run, dayFunc, inputReader, nil
}
