package day01_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/Nooby/AoC26/2025/day01"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay1(t *testing.T) {
	f, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Failed to open reader: %v", err)
	}

	testutil.AssertSolver(t, day01.Solution, bytes.NewReader(f), 3, 6)
}

func TestPart2ZeroClicks(t *testing.T) {
	tests := []struct {
		name  string
		steps []int
		want  int
	}{
		{name: "right wrap", steps: []int{50}, want: 1},
		{name: "left wrap", steps: []int{-50}, want: 1},
		{name: "left from zero", steps: []int{-100}, want: 1},
		{name: "many right wraps", steps: []int{1000}, want: 10},
		{name: "many left wraps", steps: []int{-1000}, want: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day01.Part2(tt.steps); got != tt.want {
				t.Fatalf("Part2() = %d, want %d", got, tt.want)
			}
		})
	}
}
