package day6

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/Nooby/AoC26/cli/types"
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

func BFSDistance(graph map[int][]int, start int) map[int]int {
	distances := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		for _, neighbor := range graph[node] {
			if _, visited := distances[neighbor]; visited {
				continue
			}

			distances[neighbor] = distances[node] + 1
			queue = append(queue, neighbor)
		}
	}

	return distances
}

type Coord [2]int

func UntangleGrid(graph map[int][]int) ([][]int, map[int]Coord) {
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

	coordinates := make(map[int]Coord)
	grid := make([][]int, size)
	for i := range grid {
		grid[i] = make([]int, size)
	}
	for node := range graph {
		dA := distA[node]
		dB := distB[node]
		dC := distC[node]
		xNum := dA - dB + size - 1
		yNum := dA - dC + size - 1

		coord := Coord{xNum / 2, yNum / 2}
		coordinates[node] = coord
		grid[coord[0]][coord[1]] = node
		log.Printf("Node %d: (%d, %d)\n", node, coord[0], coord[1])
	}
	return grid, coordinates
}

type orientation struct {
	name     string
	mapCoord func(Coord) Coord
}

func OrientGrid(
	coordinates map[int]Coord,
	targets map[int]Coord,
) (map[int]Coord, string, error) {
	if len(targets) == 0 {
		return nil, "", fmt.Errorf("no target coordinates provided")
	}

	orientations := []orientation{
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

	// Pick a stable anchor so the result doesn't depend on map iteration order.
	anchorIDs := make([]int, 0, len(targets))
	for id := range targets {
		anchorIDs = append(anchorIDs, id)
	}
	sort.Ints(anchorIDs)

	anchorID := anchorIDs[0]
	anchorCoord, ok := coordinates[anchorID]
	if !ok {
		return nil, "", fmt.Errorf("node %d has no source coordinate", anchorID)
	}

	for _, orientation := range orientations {
		rotatedAnchor := orientation.mapCoord(anchorCoord)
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

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {
	graph, err := ParseGraph(r)
	if err != nil {
		return nil, nil, err
	}
	log.Printf("Graph: %v\n", graph)
	grid, coordinates := UntangleGrid(graph)

	p1 := func() int {
		middle := len(grid) / 2
		return grid[middle][middle]
	}
	p2 := func() int {
		targets := map[int]Coord{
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
		log.Printf("Oriented coordinates: %v\n", oriented[1])
		log.Printf("Oriented coordinates: %v\n", oriented[2])
		log.Printf("Oriented coordinates: %v\n", oriented[3])

		c := oriented[2026]
		fmt.Printf("Node 2026 is at (%d,%d)\n", c[0], c[1])
		return 0
	}
	return p1, p2, nil
}
