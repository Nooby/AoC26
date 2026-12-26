package day12_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/Nooby/AoC26/2026/day12"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay12(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertPart(t, day12.Solve, bytes.NewReader(f), 1, int64(19472200))
}
