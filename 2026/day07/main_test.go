package day7_test

import (
	"bytes"
	"os"
	"testing"

	day7 "github.com/Nooby/AoC26/2026/day07"
	"github.com/Nooby/AoC26/grid"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay7(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertPart(t, day7.Solve, bytes.NewReader(f), 1, grid.Coord{10185, 13797})
}
