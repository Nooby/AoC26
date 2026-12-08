package types

import "fmt"

type Coord [2]int

func (c Coord) String() string {
	return fmt.Sprintf("%d,%d", c[0], c[1])
}
