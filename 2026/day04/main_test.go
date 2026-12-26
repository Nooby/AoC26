package day4_test

import (
	"bytes"
	"os"
	"testing"

	day4 "dipasquale.dev/AoC/2026/day04"
	"dipasquale.dev/AoC/testutil"
)

func TestDay4(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertPart(t, day4.Solve, bytes.NewReader(f), 1, 16)

	f, err = os.ReadFile("testP2.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertPart(t, day4.Solve, bytes.NewReader(f), 2, 16)
}
