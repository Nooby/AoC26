package day6

import (
	"fmt"
	"maps"
	"slices"
	"sort"
)

type orientation struct {
	name     string
	mapCoord func(Coord) Coord
}

var orientations = []orientation{
	{"identity", func(c Coord) Coord { return Coord{c[0], c[1]} }},
	{"rotate 90° counterclockwise", func(c Coord) Coord {
		return Coord{-c[1], c[0]}
	}},
	{"rotate 180°", func(c Coord) Coord {
		return Coord{-c[0], -c[1]}
	}},
	{"rotate 90° clockwise", func(c Coord) Coord {
		return Coord{c[1], -c[0]}
	}},
	{"reflect across x-axis", func(c Coord) Coord {
		return Coord{c[0], -c[1]}
	}},
	{"reflect across y-axis", func(c Coord) Coord {
		return Coord{-c[0], c[1]}
	}},
	{"reflect across y=x", func(c Coord) Coord {
		return Coord{c[1], c[0]}
	}},
	{"reflect across y=-x", func(c Coord) Coord {
		return Coord{-c[1], -c[0]}
	}},
}

func OrientGrid(
	coordinates map[int]Coord,
	targets map[int]Coord,
) (map[int]Coord, string, error) {
	if len(targets) == 0 {
		return nil, "", fmt.Errorf("no target coordinates provided")
	}

	anchorIDs := slices.Collect(maps.Keys(targets))
	sort.Ints(anchorIDs)

	anchorID := anchorIDs[0]
	for _, orientation := range orientations {
		rotatedAnchor := orientation.mapCoord(coordinates[anchorID])
		translation := Coord{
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
			actual := Coord{
				rotated[0] + translation[0],
				rotated[1] + translation[1],
			}
			if actual != target {
				matches = false
				break
			}
		}

		if matches {
			result := make(map[int]Coord, len(coordinates))
			for id, source := range coordinates {
				rotated := orientation.mapCoord(source)
				result[id] = Coord{
					rotated[0] + translation[0],
					rotated[1] + translation[1],
				}
			}
			return result, orientation.name, nil
		}
	}

	return nil, "", fmt.Errorf("no rotation/reflection matches all target coordinates")
}
