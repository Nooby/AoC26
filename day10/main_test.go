package day10

import (
	"bytes"
	"os"
	"testing"

	"github.com/Nooby/AoC26/testutil"
)

func TestDay10(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}
	testutil.AssertSolver(t, Solve, bytes.NewReader(f), 48384, 11424)
}
