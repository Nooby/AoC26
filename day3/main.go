package day3

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/Nooby/AoC26/cli/types"
)

func ParseInput(r io.Reader) ([][]bool, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("failed to read input: %w", err)
	}

	input := string(data)
	var grid [][]bool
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
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("grid is empty")
	}

	log.Printf("Parsed grid: %dx%d", width, len(grid))
	return grid, nil
}

func CountGridAlignedSquares(grid [][]bool) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		log.Printf("Grid is empty, returning 0")
		return 0
	}
	count := 0
	width := len(grid[0])
	for row := range grid {
		for cell := range grid[row] {
			if grid[row][cell] {
				m := min(width-row, width-cell)
				for i := 1; i < m; i++ {
					if grid[row+i][cell+i] && grid[row][cell+i] && grid[row+i][cell] {
						log.Printf("Found tree at %d:%d to %d:%d", row, cell, row+i, cell+i)
						count++
					}
				}
			}
		}
	}

	return count
}

type point [2]int

func CountRotatedSquares(grid [][]bool) int {
	gridSize := len(grid)
	if len(grid) == 0 || len(grid[0]) == 0 {
		log.Printf("Grid is empty, returning 0")
		return 0
	}

	inBounds := func(row, col int) bool {
		return row >= 0 && row < gridSize && col >= 0 && col < gridSize
	}

	var trees []point
	for row := range grid {
		for coll := range grid[row] {
			if grid[row][coll] {
				trees = append(trees, point{row, coll})
			}
		}
	}

	count := 0
	for i, tA := range trees {
		for j := i + 1; j < len(trees); j++ {
			tB := trees[j]

			dr := tB[0] - tA[0]
			dc := tB[1] - tA[1]

			if (dr-dc)%2 != 0 {
				continue
			}

			// Calculate the other two corners of the square
			bRow := (tA[0] + tB[0] - dc) / 2
			bCol := (tA[1] + tB[1] + dr) / 2
			cRow := (tA[0] + tB[0] + dc) / 2
			cCol := (tA[1] + tB[1] - dr) / 2

			if inBounds(bRow, bCol) && inBounds(cRow, cCol) {
				if grid[bRow][bCol] && grid[cRow][cCol] {
					log.Printf("Found tree at %d:%d to %d:%d", tA[0], tA[1], tB[0], tB[1])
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
	return func() int {
			return CountGridAlignedSquares(grid)
		},
		func() int {
			return CountRotatedSquares(grid)
		}, nil
}
