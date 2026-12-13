package day2

import (
	"strings"
	"testing"

	"github.com/Nooby/AoC26/testutil"
)

func TestDay2(t *testing.T) {
	testutil.AssertSolver(t, Solve, strings.NewReader("rybryb"), 16, 32)
}
