package day8_test

import (
	"bytes"
	"os"
	"testing"

	day8 "github.com/Nooby/AoC26/2026/day08"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay8(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day8.Solve, bytes.NewReader(f), "dceacbed", "edebcaac")
}
