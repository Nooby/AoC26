package day7

import (
	"bytes"
	"os"
	"testing"

	"github.com/Nooby/AoC26/testutil"
	"github.com/Nooby/AoC26/types"
)

func TestDay7(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}
	testutil.AssertPart(t, Solve, bytes.NewReader(f), 1, types.Coord{10185, 13797})
}
