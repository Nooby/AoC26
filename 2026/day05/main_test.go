package day5_test

import (
	"bytes"
	"os"
	"testing"

	day5 "dipasquale.dev/AoC/2026/day05"
	"dipasquale.dev/AoC/testutil"
)

func TestDay5(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day5.Solve, bytes.NewReader(f), 4268, 35332647)
}
