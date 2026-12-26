package day2_test

import (
	"strings"
	"testing"

	day2 "github.com/Nooby/AoC26/2026/day02"
	"github.com/Nooby/AoC26/testutil"
)

func TestDay2(t *testing.T) {
	testutil.AssertSolver(t, day2.Solve, strings.NewReader("rybryb"), 16, 32)
}
