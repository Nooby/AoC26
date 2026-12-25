package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"
	"text/tabwriter"
	"time"

	"github.com/Nooby/AoC26/types"
)

type partRuntime struct {
	day   int
	parts [2]string
}

func AllRunner(solvers map[int]types.Solution, output io.Writer, year int) error {
	days := make([]int, 0, len(solvers))
	for day := range solvers {
		days = append(days, day)
	}
	sort.Ints(days)

	runtimes := make([]partRuntime, 0, len(days))
	for _, day := range days {
		inputPath := fmt.Sprintf("%d/day%02d/input.txt", year, day)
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
	tw := tabwriter.NewWriter(output, 1, 4, 1, ' ', 0)
	defer tw.Flush()

	if _, err := fmt.Fprintln(tw, "|\tDay\t|\tPart 1\t|\tPart 2\t|"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(tw, "|\t---\t|\t---\t|\t---\t|"); err != nil {
		return err
	}
	for _, row := range runtimes {
		if _, err := fmt.Fprintf(tw, "|\t%02d\t|\t%s\t|\t%s\t|\n", row.day, row.parts[0], row.parts[1]); err != nil {
			return err
		}
	}
	return nil
}
