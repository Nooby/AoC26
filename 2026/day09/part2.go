package day9

import (
	"errors"
	"fmt"

	"github.com/Nooby/AoC26/grid"
)

var pipeTiles = [...]Tile{NorthSouth, EastWest, NorthEast, NorthWest, SouthEast, SouthWest}

func SolveSingleLoop(board Board) error {
	size := len(board)

	domains := make([]uint8, size*size)
	openCells := 0

	for y, row := range board {
		if len(row) != size {
			return fmt.Errorf("inconsistent row length at row %d", y)
		}

		for x, tile := range row {
			index := y*size + x

			switch tile {
			case Obstruction:
				continue
			case Damaged:
				domains[index] = (1 << len(pipeTiles)) - 1
			case NorthSouth, EastWest, NorthEast, NorthWest, SouthEast, SouthWest:
				for candidate, known := range pipeTiles {
					if known == tile {
						domains[index] = 1 << candidate
						break
					}
				}
			default:
				return fmt.Errorf("invalid tile %q at (%d, %d)", tile, x, y)
			}

			openCells++
		}
	}

	if openCells < 4 {
		return errors.New("board has too few trace tiles for a loop")
	}

	if !solveLoopDomains(domains, size, openCells) {
		return errors.New("no single-loop solution exists")
	}

	for y := range board {
		for x := range board[y] {
			domain := domains[y*size+x]
			if domain == 0 {
				continue
			}

			for candidate, tile := range pipeTiles {
				if domain == 1<<candidate {
					board[y][x] = tile
					break
				}
			}
		}
	}

	return nil
}

func solveLoopDomains(domains []uint8, size, openCells int) bool {
	if !propagateLoopDomains(domains, size, openCells) {
		return false
	}

	index := -1
	fewest := len(pipeTiles) + 1

	for i, domain := range domains {
		count := bitCount(domain)
		if count > 1 && count < fewest {
			index, fewest = i, count
		}
	}

	if index == -1 {
		return true
	}

	for candidate := range pipeTiles {
		option := uint8(1 << candidate)
		if domains[index]&option == 0 {
			continue
		}

		next := append([]uint8(nil), domains...)

		next[index] = option
		if solveLoopDomains(next, size, openCells) {
			copy(domains, next)
			return true
		}
	}

	return false
}

func propagateLoopDomains(domains []uint8, size, openCells int) bool {
	if !removeBlockedCandidates(domains, size) {
		return false
	}

	for {
		changed, valid := propagateNeighbors(domains, size)
		if !valid || hasPrematureLoop(domains, size, openCells) {
			return false
		}

		if !changed {
			return true
		}
	}
}

func removeBlockedCandidates(domains []uint8, size int) bool {
	for index, domain := range domains {
		if domain == 0 {
			continue // Obstruction
		}

		x, y := index%size, index/size

		for candidate, tile := range pipeTiles {
			bit := uint8(1 << candidate)
			if domain&bit == 0 {
				continue
			}

			for _, dir := range grid.CardinalDirections {
				nx, ny := adjacentPosition(x, y, dir)

				blocked := nx < 0 || ny < 0 || nx >= size || ny >= size ||
					domains[ny*size+nx] == 0
				if blocked && connects(tile, dir) {
					domain &^= bit
					break
				}
			}
		}

		if domain == 0 {
			return false
		}

		domains[index] = domain
	}

	return true
}

func propagateNeighbors(domains []uint8, size int) (changed, valid bool) {
	for index, domain := range domains {
		if domain == 0 {
			continue
		}

		x, y := index%size, index/size
		for _, dir := range []grid.Direction{grid.East, grid.South} {
			nx, ny := adjacentPosition(x, y, dir)
			if nx >= size || ny >= size {
				continue
			}

			neighbor := ny*size + nx
			if domains[neighbor] == 0 {
				continue
			}

			before, neighborBefore := domains[index], domains[neighbor]
			domains[index] = supportedDomain(before, neighborBefore, dir)

			domains[neighbor] = supportedDomain(
				neighborBefore, domains[index], dir.Opposite(),
			)
			if domains[index] == 0 || domains[neighbor] == 0 {
				return changed, false
			}

			if domains[index] != before || domains[neighbor] != neighborBefore {
				changed = true
			}
		}
	}

	return changed, true
}

func supportedDomain(domain, neighborDomain uint8, dir grid.Direction) uint8 {
	var supported uint8

	for candidate, tile := range pipeTiles {
		bit := uint8(1 << candidate)
		if domain&bit == 0 {
			continue
		}

		connection := connects(tile, dir)
		for neighborCandidate, neighbor := range pipeTiles {
			if neighborDomain&(1<<neighborCandidate) != 0 &&
				connects(neighbor, dir.Opposite()) == connection {
				supported |= bit
				break
			}
		}
	}

	return supported
}

func hasPrematureLoop(domains []uint8, size, openCells int) bool {
	visited := make([]bool, len(domains))
	for start, domain := range domains {
		if domain == 0 || visited[start] {
			continue
		}

		component := []int{start}
		visited[start] = true
		isLoop := true

		for position := 0; position < len(component); position++ {
			index := component[position]
			x, y := index%size, index/size
			degree := 0

			for _, dir := range grid.CardinalDirections {
				nx, ny := adjacentPosition(x, y, dir)
				if nx < 0 || ny < 0 || nx >= size || ny >= size {
					continue
				}

				neighbor := ny*size + nx
				if domains[neighbor] == 0 ||
					!allCandidatesConnect(domains[index], dir) ||
					!allCandidatesConnect(domains[neighbor], dir.Opposite()) {
					continue
				}

				degree++

				if !visited[neighbor] {
					visited[neighbor] = true

					component = append(component, neighbor)
				}
			}

			if degree != 2 {
				isLoop = false
			}
		}

		if isLoop && len(component) != openCells {
			return true
		}
	}

	return false
}

func allCandidatesConnect(domain uint8, dir grid.Direction) bool {
	for candidate, tile := range pipeTiles {
		if domain&(1<<candidate) != 0 && !connects(tile, dir) {
			return false
		}
	}

	return true
}

func bitCount(domain uint8) int {
	count := 0

	for domain != 0 {
		domain &= domain - 1
		count++
	}

	return count
}
