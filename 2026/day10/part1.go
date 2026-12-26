package day10

import (
	"log"
	"maps"

	"github.com/Nooby/AoC26/grid"
)

type BFSNode struct {
	Coord grid.Coord
	Path  []Direction
}

func (a Area) BFS(start grid.Coord, goal Tile) (path []Direction, found bool) {
	path = make([]Direction, 0)
	seen := make(map[grid.Coord]bool)
	seen[start] = true

	queue := []BFSNode{{start, path}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if a.Map[current.Coord.Y()][current.Coord.X()] == goal {
			return current.Path, true
		}

		for dir, coord := range a.PossibleMoves(current.Coord) {
			if seen[coord] {
				continue
			}

			seen[coord] = true

			newPath := append([]Direction{}, current.Path...)
			newPath = append(newPath, dir)
			queue = append(queue, BFSNode{coord, newPath})
		}
	}

	return nil, false
}

func Part1(areas []Area) int {
	res := 1

	for i, area := range areas {
		steps := 0
		arrows := map[grid.Coord]rune{}

		for _, robot := range area.Robot {
			path, found := area.BFS(robot, Shelter)
			if found {
				arr := area.PathToArrows(robot, path)
				maps.Copy(arrows, arr)
				// for k, v := range area.PathToArrows(robot, path) {
				// 	arrows[k] = v
				// }

				steps += len(path)
			}
		}

		log.Printf("Area %d path to Shelter:\n%s\n", i, area.PrintPath(arrows))
		log.Printf("Area has %d combined steps to Shelter\n", steps)
		res *= steps
	}

	return res
}
