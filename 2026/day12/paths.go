package day12

import (
	"fmt"
	"log"

	"github.com/Nooby/AoC26/grid"
)

const sideCount = 4

func summarizeTemplate(template grid.Grid[byte], children map[byte]roomSummary, size int) (roomSummary, error) {
	var result roomSummary

	graph := make(roomGraph, sideCount*size*size)

	for y, row := range template {
		for x, name := range row {
			child := children[name]
			start := sideCount * (y*size + x)

			for from := 0; from < sideCount; from++ {
				for to := from + 1; to < sideCount; to++ {
					if child[from][to] < searchInf {
						graph.addGraphEdge(start+from, start+to, child[from][to])
					}
				}
			}

			if x > 0 {
				graph.addGraphEdge(start+int(left), start-sideCount+int(right), 1)
			}

			if y > 0 {
				graph.addGraphEdge(start+int(top), start-sideCount*size+int(bottom), 1)
			}
		}
	}

	mid := size / 2

	doors := [sideCount]int{
		sideCount*(mid*size) + int(left),            // left: mid row, left column
		sideCount*(mid*size+size-1) + int(right),    // right: mid row, right column
		sideCount*mid + int(top),                    // top: top row, mid column
		sideCount*((size-1)*size+mid) + int(bottom), // bottom: bottom row, mid column
	}
	for from, start := range doors {
		dist := graph.graphDistances(start)
		for to, end := range doors {
			result[from][to] = dist[end]
		}
	}

	return result, nil
}

func shortestCrossing(rooms map[byte]Room, root byte, expansions int) (int64, error) {
	rootRoom := rooms[root]
	size := len(rootRoom.template)

	children := make(map[byte]roomSummary, len(rooms))
	for name, room := range rooms {
		children[name] = room.base
	}

	for level := 0; level <= expansions; level++ {
		next := make(map[byte]roomSummary, len(rooms))

		for name, room := range rooms {
			result, err := summarizeTemplate(room.template, children, size)
			if err != nil {
				return 0, fmt.Errorf("room %q: %w", name, err)
			}

			next[name] = result
		}

		children = next
	}

	answer := children[root][left][right]
	log.Printf("Final: %s", children[root])

	if answer == searchInf {
		return 0, fmt.Errorf("no path from the left edge to the right edge")
	}

	return answer, nil
}
