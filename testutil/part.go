package testutil

import (
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/Nooby/AoC26/types"
)

// AssertPart runs a specific part of a solver and checks its result.
func AssertPart(t *testing.T, solve types.Solution, input io.ReadSeeker, part int, expected any) {
	t.Helper()

	var sot types.Part
	part1, part2, err := solve(input)
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}

	if part == 1 {
		sot = part1
	} else {
		sot = part2
	}

	t.Run(fmt.Sprintf("Part%d", part), func(t *testing.T) {
		actual := sot()
		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("expected %#v, got %#v", expected, actual)
		}
	})
}
