package day6

import (
	"io"
	"log"

	"github.com/Nooby/AoC26/types"
)

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {
	graph, err := ParseGraph(r)
	if err != nil {
		return nil, nil, err
	}
	log.Printf("Graph: %v\n", graph)
	if err := renderDot(graph, "misc"); err != nil {
		return nil, nil, err
	}
	grid, coordinates := UntangleGrid(graph)

	p1 := func() any {
		middle := len(grid) / 2
		return grid[middle][middle]
	}
	p2 := func() any {
		targets := map[int]types.Coord{
			1: {47, 30},
			2: {29, 59},
			3: {56, 35},
		}
		oriented, rotation, err := OrientGrid(coordinates, targets)
		if err != nil {
			log.Fatalf("Failed to orient grid: %v\n", err)
			return 0
		}
		log.Printf("Grid oriented with %s\n", rotation)

		c := oriented[2026]
		return c
	}
	return p1, p2, nil
}
