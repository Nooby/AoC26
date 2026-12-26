package day9

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func Parse(r io.ReadSeeker) (Board, error) {
	scanner := bufio.NewScanner(r)

	var board Board

	width := -1

	for lineNum := 1; scanner.Scan(); lineNum++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			return nil, fmt.Errorf("empty line at line %d", lineNum)
		}

		if width == -1 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("inconsistent line length at line %d", lineNum)
		}

		row := make([]Tile, width)

		for col := range line {
			tile := Tile(line[col])
			switch tile {
			case Damaged, Obstruction, NorthSouth, EastWest, SouthEast, SouthWest, NorthEast, NorthWest:
				row[col] = tile
			default:
				return nil, fmt.Errorf("invalid tile '%c' at line %d, column %d", tile, lineNum, col+1)
			}
		}

		board = append(board, row)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading input: %w", err)
	}

	return board, nil
}
