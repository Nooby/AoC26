package day10

import (
	"log"

	"github.com/Nooby/AoC26/types"
)

type BFSNode struct {
	Coord types.Coord
	Path  []Direction
}

func (a Area) BFS(start types.Coord, goal Tile) (path []Direction, found bool) {
	path = make([]Direction, 0)
	seen := make(map[types.Coord]bool)
	seen[start] = true

	queue := []BFSNode{
		{start, path},
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if a.Map[current.Coord[1]][current.Coord[0]] == goal {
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
		arrows := map[types.Coord]rune{}
		for _, robot := range area.Robot {
			path, found := area.BFS(robot, Shelter)
			if found {
				for k, v := range area.PathToArrows(robot, path) {
					arrows[k] = v
				}
				steps += len(path)
			}
		}
		log.Printf("Area %d path to Shelter:\n%s\n", i, area.PrintPath(arrows))
		log.Printf("Area has %d combined steps to Shelter\n", steps)
		res *= steps
	}

	return res
}
