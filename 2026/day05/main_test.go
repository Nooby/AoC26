package day5_test

import (
	"bytes"
	"os"
	"testing"

	day5 "github.com/Nooby/AoC26/2026/day05"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay5(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day5.Solve, bytes.NewReader(f), 4268, 35332647)
}
