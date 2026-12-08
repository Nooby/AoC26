package day6

import (
	"bytes"
	"os"
	"testing"

	"github.com/Nooby/AoC26/testutil"
)

func TestDay6(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}
	testutil.AssertPart(t, Solve, bytes.NewReader(f), 1, 6)
}
