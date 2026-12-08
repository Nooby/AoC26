package types

import "io"

type Part func() any
type Solver func(io.ReadSeeker) (Part, Part, error)
