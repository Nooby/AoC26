package main

import (
	"fmt"
	"os"

	Y2026 "github.com/Nooby/AoC26/2026"
	cli "github.com/Nooby/AoC26/cli"
)

func main() {
	if err := cli.NewCommand(Y2026.Solvers).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
