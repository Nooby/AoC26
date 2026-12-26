package cli

import "io"

// Part represents a part of the solution for a particular Advent of Code day.
type Part = func() any

// Solution represents the solution of a particular Advent of Code day.
// It takes an io.ReadSeeker as input and returns two parts of the solution along with an error if any.
type Solution func(io.ReadSeeker) (Part, Part, error)

// Solutions is a map that associates each day of Advent of Code with its corresponding Solution.
type Solutions = map[int]Solution
