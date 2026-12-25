package day3

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/Nooby/AoC26/grid"
	"github.com/Nooby/AoC26/types"
)

type area = grid.Grid[bool]

func ParseInput(r io.Reader) (area, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("failed to read input: %w", err)
	}

	input := string(data)
	var a area
	width := -1
	for l, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if width == -1 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("grid is not rectangular: expected width %d, got %d", width, len(line))
		}

		row := make([]bool, width)
		for col, cell := range line {
			switch cell {
			case '#':
				row[col] = true
			case '.':
				row[col] = false
			default:
				return nil, fmt.Errorf("invalid character at %d:%d: %c", l, col, cell)
			}
		}
		a = append(a, row)
	}

	if len(a) == 0 {
		return nil, fmt.Errorf("grid is empty")
	}

	log.Printf("Parsed grid: %dx%d", width, len(a))
	return a, nil
}

func CountGridAlignedSquares(grid area) int {
	if len(grid) == 0 {
		log.Printf("Grid is empty, returning 0")
		return 0
	}
	count := 0
	for y, row := range grid {
		for x := range row {
			if grid.Get(x, y) {
				m := min(len(row)-x, len(grid)-y)
				for i := 1; i < m; i++ {
					right := x + i
					bottom := y + i

					if grid.Get(right, y) && grid.Get(x, bottom) && grid.Get(right, bottom) {
						log.Printf("Found tree at %d:%d to %d:%d", x, y, right, bottom)
						count++
					}
				}
			}
		}
	}

	return count
}

func CountRotatedSquares(grid area) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		log.Printf("Grid is empty, returning 0")
		return 0
	}

	var trees []types.Coord
	for y, row := range grid {
		for x := range row {
			if grid.Get(x, y) {
				trees = append(trees, types.NewCoord(x, y))
			}
		}
	}

	count := 0
	for i, tA := range trees {
		for j := i + 1; j < len(trees); j++ {
			tB := trees[j]

			dx := tB.X() - tA.X()
			dy := tB.Y() - tA.Y()

			if (dx-dy)%2 != 0 {
				continue
			}

			// Calculate the other two corners of the square
			bX := (tA.X() + tB.X() - dy) / 2
			bY := (tA.Y() + tB.Y() + dx) / 2
			cX := (tA.X() + tB.X() + dy) / 2
			cY := (tA.Y() + tB.Y() - dx) / 2
			b := types.NewCoord(bX, bY)
			c := types.NewCoord(cX, cY)

			if grid.InBoundsCoord(b) && grid.InBoundsCoord(c) {
				if grid.GetCoord(b) && grid.GetCoord(c) {
					log.Printf("Found tree at %d:%d to %d:%d", tA.X(), tA.Y(), tB.X(), tB.Y())
					count++
				}
			}
		}
	}

	return count / 2 // Each square is counted twice
}

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {
	grid, err := ParseInput(r)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse input: %w", err)
	}
	return func() any {
			return CountGridAlignedSquares(grid)
		},
		func() any {
			return CountRotatedSquares(grid)
		}, nil
}
