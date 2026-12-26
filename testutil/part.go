// Package testutil provides utilities for testing AoC solutions based on the test input.
package testutil

import (
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/Nooby/AoC26/cli"
)

// AssertPart runs a specific part of a solver and checks its result.
func AssertPart(t *testing.T, solve cli.Solution, input io.ReadSeeker, part int, expected any) {
	t.Helper()

	var partF cli.Part

	part1, part2, err := solve(input)
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}

	if part == 1 {
		partF = part1
	} else {
		partF = part2
	}

	t.Run(fmt.Sprintf("Part%d", part), func(t *testing.T) {
		actual := partF()
		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("expected %#v, got %#v", expected, actual)
		}
	})
}
