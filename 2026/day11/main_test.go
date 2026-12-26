package day11_test

import (
	"bytes"
	"os"
	"testing"

	"dipasquale.dev/AoC/2026/day11"
	"dipasquale.dev/AoC/testutil"
)

func TestDay11(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day11.Solve, bytes.NewReader(f), int64(3545), int64(40))
}
