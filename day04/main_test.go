package day4

import (
	"bytes"
	"os"
	"testing"

	"github.com/Nooby/AoC26/testutil"
)

func TestDay4(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}
	testutil.AssertPart(t, Solve, bytes.NewReader(f), 1, 16)
	f, err = os.ReadFile("testP2.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}
	testutil.AssertPart(t, Solve, bytes.NewReader(f), 2, 16)
}
