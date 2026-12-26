package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// NewCommand creates a new cobra.Command for the Advent of Code CLI.
func NewCommand(solvers map[int]Solutions) *cobra.Command {
	var (
		verbose, timed         bool
		inputFile, inputString string
	)

	allCmd := &cobra.Command{
		Use:   "all <year>",
		Short: "Run every available part and report its runtime",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errors.New("usage: aoc <year>")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			log.SetOutput(io.Discard)

			year, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid year %q", args[0])
			}

			return AllRunner(solvers[year], cmd.OutOrStdout(), year)
		},
	}

	cmd := &cobra.Command{
		Use:           "aoc [flags] <day>",
		Short:         "Run an Advent of Code solution",
		SilenceErrors: true,
		SilenceUsage:  false,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errors.New("usage: aoc [-v] [-f input-file | -s input-string] <day>")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var (
				day, year int
				err       error
			)

			before, after, found := strings.Cut(args[0], ".")
			if found {
				year, err = strconv.Atoi(before)
				if err != nil {
					return fmt.Errorf("invalid year %q", args[0])
				}

				day, err = strconv.Atoi(after)
				if err != nil {
					return fmt.Errorf("invalid day %q", args[0])
				}
			} else {
				year = slices.Max(slices.Collect(maps.Keys(solvers)))

				day, err = strconv.Atoi(before)
				if err != nil {
					return fmt.Errorf("invalid day %q", args[0])
				}
			}

			if cmd.Flags().Changed("file") && cmd.Flags().Changed("string") {
				return errors.New("use either -f or -s, not both")
			}

			if !verbose {
				log.SetOutput(io.Discard)
			}

			var inputReader io.ReadSeeker
			if inputString != "" {
				inputReader = bytes.NewReader([]byte(inputString))
			} else {
				inputPath := fmt.Sprintf("%d/day%02d/%s", year, day, inputFile)

				input, err := os.ReadFile(inputPath) //nolint:gosec // input files are trusted
				if err != nil {
					return fmt.Errorf("read %s: %w", inputPath, err)
				}

				inputReader = bytes.NewReader(input)
			}

			solver, ok := solvers[year][day]
			if !ok {
				return fmt.Errorf("no solver for day %d", day)
			}

			if timed {
				return TimedRunner(solver, inputReader, day, year)
			}

			return DefaultRunner(solver, inputReader, day, year)
		},
	}

	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "print verbose runner information")
	cmd.Flags().BoolVarP(&timed, "timed", "t", false, "time each part of the solution")
	cmd.Flags().StringVarP(&inputFile, "file", "f", "input.txt", "input file to use for the solution")
	cmd.Flags().StringVarP(&inputString, "string", "s", "", "use this string as input instead of a file")
	cmd.AddCommand(allCmd)

	return cmd
}
