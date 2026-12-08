package day6

import (
	"fmt"
	"maps"
	"slices"
	"sort"

	"github.com/Nooby/AoC26/types"
)

type orientation struct {
	name     string
	mapCoord func(types.Coord) types.Coord
}

var orientations = []orientation{
	{"identity", func(c types.Coord) types.Coord { return types.Coord{c[0], c[1]} }},
	{"rotate 90° counterclockwise", func(c types.Coord) types.Coord {
		return types.Coord{-c[1], c[0]}
	}},
	{"rotate 180°", func(c types.Coord) types.Coord {
		return types.Coord{-c[0], -c[1]}
	}},
	{"rotate 90° clockwise", func(c types.Coord) types.Coord {
		return types.Coord{c[1], -c[0]}
	}},
	{"reflect across x-axis", func(c types.Coord) types.Coord {
		return types.Coord{c[0], -c[1]}
	}},
	{"reflect across y-axis", func(c types.Coord) types.Coord {
		return types.Coord{-c[0], c[1]}
	}},
	{"reflect across y=x", func(c types.Coord) types.Coord {
		return types.Coord{c[1], c[0]}
	}},
	{"reflect across y=-x", func(c types.Coord) types.Coord {
		return types.Coord{-c[1], -c[0]}
	}},
}

func OrientGrid(
	coordinates map[int]types.Coord,
	targets map[int]types.Coord,
) (map[int]types.Coord, string, error) {
	if len(targets) == 0 {
		return nil, "", fmt.Errorf("no target coordinates provided")
	}

	anchorIDs := slices.Collect(maps.Keys(targets))
	sort.Ints(anchorIDs)

	anchorID := anchorIDs[0]
	for _, orientation := range orientations {
		rotatedAnchor := orientation.mapCoord(coordinates[anchorID])
		translation := types.Coord{
			targets[anchorID][0] - rotatedAnchor[0],
			targets[anchorID][1] - rotatedAnchor[1],
		}

		matches := true
		for id, target := range targets {
			source, exists := coordinates[id]
			if !exists {
				return nil, "", fmt.Errorf("node %d has no source coordinate", id)
			}

			rotated := orientation.mapCoord(source)
			actual := types.Coord{
				rotated[0] + translation[0],
				rotated[1] + translation[1],
			}
			if actual != target {
				matches = false
				break
			}
		}

		if matches {
			result := make(map[int]types.Coord, len(coordinates))
			for id, source := range coordinates {
				rotated := orientation.mapCoord(source)
				result[id] = types.Coord{
					rotated[0] + translation[0],
					rotated[1] + translation[1],
				}
			}
			return result, orientation.name, nil
		}
	}

	return nil, "", fmt.Errorf("no rotation/reflection matches all target coordinates")
}
