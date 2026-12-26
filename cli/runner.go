package cli

import (
	"fmt"
	"io"
	"time"
)

// Runner is a function type that defines the signature for running a solution for a specific day and year.
type Runner func(Solution, io.ReadSeeker, int, int) error

// DefaultRunner runs the provided solution function for a specific day and year.
func DefaultRunner(dayFunc Solution, inputReader io.ReadSeeker, day, year int) error {
	fmt.Printf("Running %d Day %02d:\n", year, day)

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

// TimedRunner runs the provided solution for a specific day and year, measuring the time taken for each part.
func TimedRunner(daySol Solution, inputReader io.ReadSeeker, day, year int) error {
	fmt.Printf("Running %d Day %02d:\n", year, day)

	timeInit := time.Now()
	part1, part2, err := daySol(inputReader)

	fmt.Printf("Init time: %s\n", time.Since(timeInit))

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
