package day6

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

func ParseGraph(r io.Reader) (map[int][]int, error) {
	graph := make(map[int][]int)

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

			graph[node] = append(graph[node], neighborNode)
			graph[neighborNode] = append(graph[neighborNode], node)
		}
	}

	return graph, nil
}
