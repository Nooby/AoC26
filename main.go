// Package main implements the command line interface for AoC26.
package main

import (
	"fmt"
	"os"

	Y2025 "github.com/Nooby/AoC26/2025"
	Y2026 "github.com/Nooby/AoC26/2026"
	cli "github.com/Nooby/AoC26/cli"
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
