package testutil

import (
	"io"
	"reflect"
	"testing"

	"github.com/Nooby/AoC26/types"
)

// AssertSolver runs both parts of a solver and checks their results.
func AssertSolver(t *testing.T, solve types.Solution, input io.ReadSeeker, expectedPart1, expectedPart2 any) {
	t.Helper()

	part1, part2, err := solve(input)
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}

	for _, part := range []struct {
		name     string
		run      types.Part
		expected any
	}{
		{"Part1", part1, expectedPart1},
		{"Part2", part2, expectedPart2},
	} {
		if part.expected == nil {
			t.Skipf("Skipping %s test because expected value is nil", part.name)
		}
		t.Run(part.name, func(t *testing.T) {
			actual := part.run()
			if !reflect.DeepEqual(actual, part.expected) {
				t.Errorf("expected %#v, got %#v", part.expected, actual)
			}
		})
	}
}
