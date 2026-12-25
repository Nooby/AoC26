package types

import "io"

// Part represents a part of the solution for a particular Advent of Code day.
type Part = func() any

// Solution represents the solution of a particular Advent of Code day.
// It takes an io.ReadSeeker as input and returns two parts of the solution along with an error if any.
type Solution func(io.ReadSeeker) (Part, Part, error)
