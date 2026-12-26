package day1_test

import (
	"bytes"
	"os"
	"testing"

	day1 "github.com/Nooby/AoC26/2026/day01"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay1(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day1.Solve, bytes.NewReader(f), 186276, 193050)
}
