package day9

import (
	"log"

	"github.com/Nooby/AoC26/grid"
)

func connects(tile Tile, dir grid.Direction) bool {
	switch tile {
	case NorthSouth:
		return dir == grid.North || dir == grid.South
	case EastWest:
		return dir == grid.East || dir == grid.West
	case NorthEast:
		return dir == grid.North || dir == grid.East
	case NorthWest:
		return dir == grid.North || dir == grid.West
	case SouthEast:
		return dir == grid.South || dir == grid.East
	case SouthWest:
		return dir == grid.South || dir == grid.West
	case Damaged, Obstruction:
		return false
	default:
		return false
	}
}

func adjacentPosition(x, y int, dir grid.Direction) (int, int) {
	next := grid.Coord{x, y}.Add(dir.Delta())
	return next.X(), next.Y()
}

func inferTile(board Board, x, y int) Tile {
	var required, forbidden [4]bool

	for _, dir := range grid.CardinalDirections {
		nx, ny := adjacentPosition(x, y, dir)

		if !board.InBounds(nx, ny) {
			forbidden[dir] = true
			continue
		}

		adjacentTile := board.Get(nx, ny)
		switch adjacentTile {
		case Damaged:
			// Do nothing, we can't infer anything from a damaged tile
		case Obstruction:
			forbidden[dir] = true
		case NorthSouth, EastWest, NorthEast, NorthWest, SouthEast, SouthWest:
			if connects(adjacentTile, dir.Opposite()) {
				required[dir] = true
			} else {
				forbidden[dir] = true
			}
		}
	}

	candidates := []Tile{NorthSouth, EastWest, NorthEast, NorthWest, SouthEast, SouthWest}

	var matchingCandidates []Tile

	for _, candidate := range candidates {
		valid := true

		for _, dir := range grid.CardinalDirections {
			if required[dir] && !connects(candidate, dir) {
				valid = false
				break
			}

			if forbidden[dir] && connects(candidate, dir) {
				valid = false
				break
			}
		}

		if valid {
			matchingCandidates = append(matchingCandidates, candidate)
		}
	}

	if len(matchingCandidates) == 1 {
		return matchingCandidates[0]
	}

	return Damaged
}

func RepairBoard(board Board) {
	iterations := 0

	repairCount := 1
	for repairCount > 0 {
		repairCount = 0

		for y, row := range board {
			for x := range row {
				if board.Get(x, y) != Damaged {
					continue
				}

				board.Set(x, y, inferTile(board, x, y))

				if board.Get(x, y) != Damaged {
					repairCount++
				}
			}
		}

		iterations++
		log.Printf("Iteration %d: Repaired %d tiles", iterations, repairCount)
	}
}

func TotalCosts(board Board) int64 {
	var totalCost int64

	for row := range board {
		for col := range board[row] {
			var baseCost int64

			switch board[row][col] {
			case NorthSouth:
				baseCost = 2
			case EastWest:
				baseCost = 3
			case SouthEast:
				baseCost = 5
			case SouthWest:
				baseCost = 7
			case NorthEast:
				baseCost = 11
			case NorthWest:
				baseCost = 13
			case Damaged, Obstruction:
				continue
			}

			positionFactor := int64(1 + row + 1000*col)
			totalCost += baseCost * positionFactor
		}
	}

	return totalCost
}
