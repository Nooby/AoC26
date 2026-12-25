package day6

import (
	"log"
	"math"

	"github.com/Nooby/AoC26/grid"
	"github.com/Nooby/AoC26/types"
)

func UntangleGrid(graph map[int][]int) (grid.Grid[int], map[int]types.Coord) {
	count := len(graph)
	size := int(math.Sqrt(float64(count)))
	if size*size != count {
		log.Fatalf("Grid is not a square: %d nodes\n", count)
		return nil, nil
	}
	log.Printf("Grid size: %d x %d\n", size, size)

	var corners []int
	for node, neighbors := range graph {
		if len(neighbors) == 2 {
			corners = append(corners, node)
		}
	}
	if len(corners) != 4 {
		log.Fatalf("Expected 4 corners, got %d\n", len(corners))
		return nil, nil
	}
	log.Printf("Corners: %v\n", corners)
	nA := corners[0]
	distA := BFSDistance(graph, nA)
	var nB, nC int
	foundB := false
	for _, corner := range corners {
		if distA[corner] != size-1 {
			continue
		}
		if !foundB {
			nB = corner
			foundB = true
			continue
		}
		nC = corner
	}
	log.Printf("Corner A: %d, Corner B: %d, Corner C: %d\n", nA, nB, nC)
	distB := BFSDistance(graph, nB)
	distC := BFSDistance(graph, nC)

	coordinates := make(map[int]types.Coord)
	grid := make(grid.Grid[int], size)
	for i := range grid {
		grid[i] = make([]int, size)
	}
	for node := range graph {
		dA := distA[node]
		dB := distB[node]
		dC := distC[node]
		xNum := dA - dB + size - 1
		yNum := dA - dC + size - 1

		coord := types.NewCoord(xNum/2, yNum/2)
		coordinates[node] = coord
		grid.SetCoord(coord, node)
		log.Printf("Node %d: (%d, %d)\n", node, coord.X(), coord.Y())
	}
	return grid, coordinates
}
