package day2_test

import (
	"strings"
	"testing"

	day2 "dipasquale.dev/AoC/2026/day02"
	"dipasquale.dev/AoC/testutil"
)

func TestDay2(t *testing.T) {
	testutil.AssertSolver(t, day2.Solve, strings.NewReader("rybryb"), 16, 32)
}
