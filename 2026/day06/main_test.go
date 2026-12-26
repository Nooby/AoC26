package day6_test

import (
	"bytes"
	"os"
	"testing"

	day6 "github.com/Nooby/AoC26/2026/day06"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay6(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertPart(t, day6.Solve, bytes.NewReader(f), 1, 6)
}
