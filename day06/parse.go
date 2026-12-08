package day6

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

func ParseGraph(r io.Reader) (map[int][]int, error) {
	grid := make(map[int][]int)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		nodeString, neighborString, _ := strings.Cut(line, "-")
		neighbors := strings.Split(neighborString, ",")

		node, err := strconv.Atoi(nodeString)
		if err != nil {
			return nil, err
		}
		for _, neighbor := range neighbors {
			neighborNode, _ := strconv.Atoi(neighbor)

			grid[node] = append(grid[node], neighborNode)
			grid[neighborNode] = append(grid[neighborNode], node)
		}
	}

	return grid, nil
}
