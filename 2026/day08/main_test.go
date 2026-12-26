package day8_test

import (
	"bytes"
	"os"
	"testing"

	day8 "dipasquale.dev/AoC/2026/day08"
	"dipasquale.dev/AoC/testutil"
)

func TestDay8(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day8.Solve, bytes.NewReader(f), "dceacbed", "edebcaac")
}
