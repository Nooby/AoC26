package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"
	"time"

	"github.com/Nooby/AoC26/types"
)

type partRuntime struct {
	day   int
	parts [2]string
}

func AllRunner(solvers map[int]types.Solver, output io.Writer) error {
	days := make([]int, 0, len(solvers))
	for day := range solvers {
		days = append(days, day)
	}
	sort.Ints(days)

	runtimes := make([]partRuntime, 0, len(days))
	for _, day := range days {
		inputPath := fmt.Sprintf("2026/day%02d/input.txt", day)
		input, err := os.ReadFile(inputPath)
		if err != nil {
			return fmt.Errorf("read %s: %w", inputPath, err)
		}

		part1, part2, err := solvers[day](bytes.NewReader(input))
		if err != nil {
			return fmt.Errorf("day %d solver error: %w", day, err)
		}
		runtime := partRuntime{day: day}
		for i, part := range []types.Part{part1, part2} {
			if part == nil {
				continue
			}
			start := time.Now()
			part()
			runtime.parts[i] = time.Since(start).String()
		}
		runtimes = append(runtimes, runtime)
	}

	if _, err := fmt.Fprintln(output, "| Day | Part 1 | Part 2 |"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(output, "| --- | --- | --- |"); err != nil {
		return err
	}
	for _, row := range runtimes {
		if _, err := fmt.Fprintf(output, "| %02d | %s | %s |\n", row.day, row.parts[0], row.parts[1]); err != nil {
			return err
		}
	}
	return nil
}
