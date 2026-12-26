package day6_test

import (
	"bytes"
	"os"
	"testing"

	day6 "dipasquale.dev/AoC/2026/day06"
	"dipasquale.dev/AoC/testutil"
)

func TestDay6(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertPart(t, day6.Solve, bytes.NewReader(f), 1, 6)
}
