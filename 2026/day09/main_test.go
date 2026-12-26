package day9_test

import (
	"bytes"
	"os"
	"testing"

	day9 "github.com/Nooby/AoC26/2026/day09"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay9(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day9.Solve, bytes.NewReader(f), int64(1853455), int64(2663193))
}
