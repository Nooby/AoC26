package types

import "io"

type Part func() int
type Solver func(io.ReadSeeker) (Part, Part, error)
