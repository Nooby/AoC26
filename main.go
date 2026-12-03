package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"

	"github.com/Nooby/AoC26/day1"
	"github.com/Nooby/AoC26/day2"
	"github.com/Nooby/AoC26/day3"
)

type solver func(io.ReadSeeker) error

var solvers = map[int]solver{
	1: day1.Solve,
	2: day2.Solve,
	3: day3.Solve,
}

func main() {
	dayFunc, inputReader, err := parseFlags()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := run(dayFunc, inputReader); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func parseFlags() (solver, io.ReadSeeker, error) {
	verbose := flag.Bool("v", false, "print verbose runner information")
	inputFile := flag.String("f", "input.txt", "input file (defaults to dayN/input.txt)")
	inputString := flag.String("s", "", "use this string as input instead of a file")
	flag.Parse()

	if flag.NArg() != 1 {
		return nil, nil, fmt.Errorf("usage: go run . [-v] [-f input-file | -s input-string] <day>")
	}

	day, err := strconv.Atoi(flag.Arg(0))
	if err != nil {
		return nil, nil, fmt.Errorf("invalid day %q", flag.Arg(0))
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
		return nil, nil, fmt.Errorf("use either -f or -s, not both")
	}

	dayFunc, ok := solvers[day]
	if !ok {
		return nil, nil, fmt.Errorf("day %d is not implemented", day)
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
			return nil, nil, fmt.Errorf("read %s: %w", inputPath, err)
		}
		inputReader = bytes.NewReader(input)
	}

	return dayFunc, inputReader, nil
}

func run(dayFunc solver, inputReader io.ReadSeeker) error {
	err := dayFunc(inputReader)
	if err != nil {
		return fmt.Errorf("solver error: %w", err)
	}

	return nil
}
