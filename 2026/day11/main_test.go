package day11_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/Nooby/AoC26/2026/day11"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay11(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day11.Solve, bytes.NewReader(f), int64(3545), int64(40))
}
