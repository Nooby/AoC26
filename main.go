// Package main implements the command line interface for AoC26.
package main

import (
	"fmt"
	"os"

	Y2025 "dipasquale.dev/AoC/2025"
	Y2026 "dipasquale.dev/AoC/2026"
	cli "dipasquale.dev/AoC/cli"
)

var solvers = map[int]cli.Solutions{
	2025: Y2025.Solutions,
	2026: Y2026.Solutions,
}

func main() {
	if err := cli.NewCommand(solvers).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
