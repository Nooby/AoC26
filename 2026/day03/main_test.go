package day3_test

import (
	"bytes"
	"os"
	"testing"

	day3 "dipasquale.dev/AoC/2026/day03"
	"dipasquale.dev/AoC/testutil"
)

func TestDay3(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertPart(t, day3.Solve, bytes.NewReader(f), 1, 5)

	f, err = os.ReadFile("testP2.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertPart(t, day3.Solve, bytes.NewReader(f), 2, 6)
}
