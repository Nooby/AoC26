package main

import (
	"fmt"
	"os"

	Y2026 "github.com/Nooby/AoC26/2026"
	cli "github.com/Nooby/AoC26/cli"
	"github.com/Nooby/AoC26/types"
)

var solvers = map[int]map[int]types.Solution{
	2026: Y2026.Solutions,
}

func main() {
	if err := cli.NewCommand(solvers).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
