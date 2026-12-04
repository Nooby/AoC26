package cli

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

func ParseFlags() (Runner, int, io.ReadSeeker, error) {
	verbose := flag.Bool("v", false, "print verbose runner information")
	timed := flag.Bool("t", false, "time each part of the solution")
	inputFile := flag.String("f", "input.txt", "input file (defaults to dayN/input.txt)")
	inputString := flag.String("s", "", "use this string as input instead of a file")
	flag.Parse()

	if flag.NArg() != 1 {
		return nil, 0, nil, fmt.Errorf("usage: go run . [-v] [-f input-file | -s input-string] <day>")
	}

	day, err := strconv.Atoi(flag.Arg(0))
	if err != nil {
		return nil, 0, nil, fmt.Errorf("invalid day %q", flag.Arg(0))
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
		return nil, 0, nil, fmt.Errorf("use either -f or -s, not both")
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
			return nil, 0, nil, fmt.Errorf("read %s: %w", inputPath, err)
		}
		inputReader = bytes.NewReader(input)
	}

	var run Runner
	if *timed {
		run = TimedRunner
	} else {
		run = UntimedRunner
	}

	return run, day, inputReader, nil
}
