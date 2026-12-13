package cli

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"

	"github.com/Nooby/AoC26/types"
	"github.com/spf13/cobra"
)

func NewCommand(solvers map[int]types.Solver) *cobra.Command {
	var verbose, timed bool
	var inputFile, inputString string

	allCmd := &cobra.Command{
		Use:   "all",
		Short: "Run every available part and report its runtime",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			log.SetOutput(io.Discard)
			return AllRunner(solvers, cmd.OutOrStdout())
		},
	}

	cmd := &cobra.Command{
		Use:           "aoc [flags] <day>",
		Short:         "Run an Advent of Code solution",
		SilenceErrors: true,
		SilenceUsage:  false,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("usage: go run . [-v] [-f input-file | -s input-string] <day>")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			day, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid day %q", args[0])
			}
			if cmd.Flags().Changed("file") && cmd.Flags().Changed("string") {
				return fmt.Errorf("use either -f or -s, not both")
			}
			if !verbose {
				log.SetOutput(io.Discard)
			}

			var inputReader io.ReadSeeker
			if inputString != "" {
				inputReader = bytes.NewReader([]byte(inputString))
			} else {
				inputPath := fmt.Sprintf("2026/day%02d/%s", day, inputFile)
				input, err := os.ReadFile(inputPath)
				if err != nil {
					return fmt.Errorf("read %s: %w", inputPath, err)
				}
				inputReader = bytes.NewReader(input)
			}

			solver, ok := solvers[day]
			if !ok {
				return fmt.Errorf("no solver for day %d", day)
			}
			if timed {
				return TimedRunner(solver, inputReader)
			}
			return UntimedRunner(solver, inputReader)
		},
	}

	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "print verbose runner information")
	cmd.Flags().BoolVarP(&timed, "timed", "t", false, "time each part of the solution")
	cmd.Flags().StringVarP(&inputFile, "file", "f", "input.txt", "input file to use for the solution")
	cmd.Flags().StringVarP(&inputString, "string", "s", "", "use this string as input instead of a file")
	cmd.AddCommand(allCmd)
	return cmd
}
