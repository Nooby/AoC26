package cli

import (
	"fmt"
	"io"
	"time"

	"github.com/Nooby/AoC26/cli/Types"
)

type Runner func(Types.Solver, io.ReadSeeker) error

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
	timeInit := time.Now()
	part1, part2, err := dayFunc(inputReader)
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
