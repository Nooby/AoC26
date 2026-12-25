// Package types contains common types used in Advent of Code.
package types

import "fmt"

// Coord represents a coordinate in a 2D grid.
// X and Y return the horizontal and vertical components of c.
// Coordinates throughout the project use the convention Coord{x, y}.
type Coord [2]int

// NewCoord creates a new Coord with the given x and y values.
func NewCoord(x, y int) Coord { return Coord{x, y} }

// X returns the horizontal component of c.
func (c Coord) X() int { return c[0] }

// Y returns the vertical component of c.
func (c Coord) Y() int { return c[1] }

// Add returns the sum of c and other.
func (c Coord) Add(other Coord) Coord { return Coord{c[0] + other[0], c[1] + other[1]} }

// Sub returns the difference of c and other.
func (c Coord) Sub(other Coord) Coord { return Coord{c[0] - other[0], c[1] - other[1]} }

// Neg returns the negation of c.
func (c Coord) Neg() Coord { return Coord{-c[0], -c[1]} }

// String returns a string representation of c in the format "x,y".
func (c Coord) String() string {
	return fmt.Sprintf("%d,%d", c[0], c[1])
}
