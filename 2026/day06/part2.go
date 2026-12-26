package day6

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"

	"github.com/Nooby/AoC26/grid"
)

type orientation struct {
	name     string
	mapCoord func(grid.Coord) grid.Coord
}

var orientations = []orientation{
	{"identity", func(c grid.Coord) grid.Coord { return grid.Coord{c[0], c[1]} }},
	{"rotate 90° counterclockwise", func(c grid.Coord) grid.Coord {
		return grid.Coord{-c[1], c[0]}
	}},
	{"rotate 180°", func(c grid.Coord) grid.Coord {
		return grid.Coord{-c[0], -c[1]}
	}},
	{"rotate 90° clockwise", func(c grid.Coord) grid.Coord {
		return grid.Coord{c[1], -c[0]}
	}},
	{"reflect across x-axis", func(c grid.Coord) grid.Coord {
		return grid.Coord{c[0], -c[1]}
	}},
	{"reflect across y-axis", func(c grid.Coord) grid.Coord {
		return grid.Coord{-c[0], c[1]}
	}},
	{"reflect across y=x", func(c grid.Coord) grid.Coord {
		return grid.Coord{c[1], c[0]}
	}},
	{"reflect across y=-x", func(c grid.Coord) grid.Coord {
		return grid.Coord{-c[1], -c[0]}
	}},
}

func OrientGrid(
	coordinates map[int]grid.Coord,
	targets map[int]grid.Coord,
) (map[int]grid.Coord, string, error) {
	if len(targets) == 0 {
		return nil, "", errors.New("no target coordinates provided")
	}

	anchorIDs := slices.Collect(maps.Keys(targets))
	sort.Ints(anchorIDs)

	anchorID := anchorIDs[0]
	for _, orientation := range orientations {
		rotatedAnchor := orientation.mapCoord(coordinates[anchorID])
		translation := targets[anchorID].Sub(rotatedAnchor)

		matches := true

		for id, target := range targets {
			source, exists := coordinates[id]
			if !exists {
				return nil, "", fmt.Errorf("node %d has no source coordinate", id)
			}

			rotated := orientation.mapCoord(source)

			actual := rotated.Add(translation)
			if actual != target {
				matches = false
				break
			}
		}

		if matches {
			result := make(map[int]grid.Coord, len(coordinates))

			for id, source := range coordinates {
				rotated := orientation.mapCoord(source)
				result[id] = rotated.Add(translation)
			}

			return result, orientation.name, nil
		}
	}

	return nil, "", errors.New("no rotation/reflection matches all target coordinates")
}
