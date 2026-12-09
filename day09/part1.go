package day9

import (
	"log"
)

const (
	north uint8 = iota
	east
	south
	west
)

var directions = []uint8{north, east, south, west}

func connects(tile Tile, dir uint8) bool {
	switch tile {
	case NorthSouth:
		return dir == north || dir == south
	case EastWest:
		return dir == east || dir == west
	case NorthEast:
		return dir == north || dir == east
	case NorthWest:
		return dir == north || dir == west
	case SouthEast:
		return dir == south || dir == east
	case SouthWest:
		return dir == south || dir == west
	default: // Damaged or obstruction
		return false
	}
}

func opposite(dir uint8) uint8 {
	switch dir {
	case north:
		return south
	case east:
		return west
	case south:
		return north
	default: // west
		return east
	}
}

func adjacentPosition(x, y int, dir uint8) (int, int) {
	switch dir {
	case north:
		y--
	case east:
		x++
	case south:
		y++
	case west:
		x--
	}
	return x, y
}

func inferTile(board Board, x, y int) Tile {
	size := len(board)

	var required, forbidden [4]bool
	for _, dir := range directions {
		nx, ny := adjacentPosition(x, y, dir)

		if nx < 0 || ny < 0 || nx >= size || ny >= size {
			forbidden[dir] = true
			continue
		}

		adjacentTile := board[ny][nx]
		switch adjacentTile {
		case Damaged:
			// Do nothing, we can't infer anything from a damaged tile
		case Obstruction:
			forbidden[dir] = true
		default:
			if connects(adjacentTile, opposite(dir)) {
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
		for _, dir := range directions {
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
		for row := range board {
			for col := range board[row] {
				if board[row][col] != Damaged {
					continue
				}

				board[row][col] = inferTile(board, col, row)
				if board[row][col] != Damaged {
					repairCount++
					log.Printf("Updated tile at (%d, %d) to %s", col, row, board[row][col])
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
			default:
				continue
			}
			positionFactor := int64(1 + row + 1000*col)
			totalCost += baseCost * positionFactor
		}
	}

	return totalCost
}
