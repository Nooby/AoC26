package day10_test

import (
	"bytes"
	"os"
	"testing"

	"dipasquale.dev/AoC/2026/day10"
	"dipasquale.dev/AoC/testutil"
)

func TestDay10(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day10.Solve, bytes.NewReader(f), 48384, 11424)
}
