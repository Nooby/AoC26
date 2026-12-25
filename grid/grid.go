// Package grid contains small, puzzle-independent helpers for rectangular grids.
package grid

import (
	"fmt"
	"strings"

	"github.com/Nooby/AoC26/types"
)

// Grid stores cells in row-major order: grid[y][x]. Rows may have different
// lengths; use InBounds before indexing when that is not otherwise guaranteed.
type Grid[T any] [][]T

// InBounds reports whether c refers to an existing cell. It supports ragged grids.
func (g Grid[T]) InBounds(x, y int) bool {
	return y >= 0 && y < len(g) && x >= 0 && x < len(g[y])
}

// InBoundsCoord reports whether c refers to an existing cell. It supports ragged grids.
func (g Grid[T]) InBoundsCoord(c types.Coord) bool {
	return c.Y() >= 0 && c.Y() < len(g) && c.X() >= 0 && c.X() < len(g[c.Y()])
}

// Get returns the cell at c.
func (g Grid[T]) Get(x, y int) T {
	return g[y][x]
}

// GetCoord returns the cell at c.
func (g Grid[T]) GetCoord(c types.Coord) T {
	return g[c.Y()][c.X()]
}

// Set sets the cell at c to value.
func (g Grid[T]) Set(x, y int, value T) {
	g[y][x] = value
}

// SetCoord sets the cell at c to value.
func (g Grid[T]) SetCoord(c types.Coord, value T) {
	g[c.Y()][c.X()] = value
}

// String renders each cell using Go's standard formatting rules. Types that
// implement fmt.Stringer use their String method automatically.
func (g Grid[T]) String() string {
	return g.Render(func(cell T) string { return fmt.Sprint(cell) })
}

// Render formats a grid with a caller-provided cell formatter. Use it when a
// cell's default Go representation is not the desired display form (for
// example, a byte grid that should render bytes as characters).
func (g Grid[T]) Render(format func(T) string) string {
	var out strings.Builder
	for rowIndex, row := range g {
		if rowIndex > 0 {
			out.WriteByte('\n')
		}
		for _, cell := range row {
			out.WriteString(format(cell))
		}
	}

	return out.String()
}
