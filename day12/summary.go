package day12

import (
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"
)

type side uint8

const (
	left side = iota
	right
	top
	bottom
)

const searchInf int64 = 1 << 62

func addSearchDistances(a, b int64) int64 {
	if a >= searchInf || b >= searchInf || a > searchInf-b {
		return searchInf
	}
	return a + b
}

type portal struct {
	side   side
	offset int64
}

func (p portal) String() string {
	var name string
	switch p.side {
	case left:
		name = "left"
	case right:
		name = "right"
	case top:
		name = "top"
	case bottom:
		name = "bottom"
	default:
		name = fmt.Sprintf("side(%d)", p.side)
	}
	return fmt.Sprintf("%s[%d]", name, p.offset)
}

type boundary struct {
	portal
	node int
}

// A summary keeps only boundary cells that can reach another boundary cell.
type roomSummary struct {
	portals   []portal
	distances [][]int64
}

func (s roomSummary) String() string {
	const heading = "Doorway distances (steps; - = unreachable):"
	if len(s.portals) == 0 {
		return heading + "\n(none)"
	}

	var out strings.Builder
	out.WriteString(heading + "\n")
	table := tabwriter.NewWriter(&out, 0, 0, 2, ' ', 0)
	for _, p := range s.portals {
		fmt.Fprintf(table, "\t%s", p)
	}
	fmt.Fprintln(table)
	for i, p := range s.portals {
		fmt.Fprint(table, p)
		for _, distance := range s.distances[i] {
			if distance >= searchInf {
				fmt.Fprint(table, "\t-")
			} else {
				fmt.Fprintf(table, "\t%d", distance)
			}
		}
		fmt.Fprintln(table)
	}
	table.Flush()
	return strings.TrimSuffix(out.String(), "\n")
}

type graphEdge struct {
	to       int
	distance int64
}

type roomGraph [][]graphEdge

func (g roomGraph) String() string {
	var out strings.Builder
	out.WriteString("digraph {\n")
	for node, edges := range g {
		fmt.Fprintf(&out, "  %d;\n", node)
		sorted := append([]graphEdge(nil), edges...)
		sort.Slice(sorted, func(i, j int) bool {
			if sorted[i].to != sorted[j].to {
				return sorted[i].to < sorted[j].to
			}
			return sorted[i].distance < sorted[j].distance
		})
		for _, edge := range sorted {
			fmt.Fprintf(&out, "  %d -> %d [label=\"%d\"];\n", node, edge.to, edge.distance)
		}
	}
	out.WriteString("}")
	return out.String()
}

func (graph roomGraph) graphDistances(start int) []int64 {
	dist := make([]int64, len(graph))
	visited := make([]bool, len(graph))
	for i := range dist {
		dist[i] = searchInf
	}
	dist[start] = 0
	for {
		current := -1
		for node, distance := range dist {
			if !visited[node] && distance < searchInf &&
				(current == -1 || distance < dist[current]) {
				current = node
			}
		}
		if current == -1 {
			return dist
		}
		visited[current] = true
		for _, edge := range graph[current] {
			next := addSearchDistances(dist[current], edge.distance)
			if next < dist[edge.to] {
				dist[edge.to] = next
			}
		}
	}
}

func (graph roomGraph) addGraphEdge(a, b int, distance int64) {
	graph[a] = append(graph[a], graphEdge{to: b, distance: distance})
	graph[b] = append(graph[b], graphEdge{to: a, distance: distance})
}

// summarizeGraph eliminates interior nodes and boundary dead ends while
// retaining exact distances between all connected boundary cells.
func summarizeGraph(graph roomGraph, portals []boundary) roomSummary {
	var result roomSummary
	var keep []int
	for i, p := range portals {
		dist := graph.graphDistances(p.node)
		row := make([]int64, len(portals))
		connected := false
		for j, other := range portals {
			row[j] = dist[other.node]
			if i != j && row[j] < searchInf {
				connected = true
			}
		}
		if connected {
			keep = append(keep, i)
			result.portals = append(result.portals, p.portal)
			result.distances = append(result.distances, row)
		}
	}
	for i, row := range result.distances {
		for j, oldJ := range keep {
			row[j] = row[oldJ]
		}
		result.distances[i] = row[:len(keep)]
	}
	return result
}

type childPortal struct {
	x, y int
	portal
}

func summarizeTemplate(template [][]byte, size int, childWidth int64, children map[byte]roomSummary) (roomSummary, error) {
	if len(template) != size {
		return roomSummary{}, fmt.Errorf("template has %d rows, expected %d", len(template), size)
	}
	var graph roomGraph
	indices := make(map[childPortal]int)
	var portals []boundary
	for y, row := range template {
		if len(row) != size {
			return roomSummary{}, fmt.Errorf("template row %d has %d cells, expected %d", y, len(row), size)
		}
		for x, name := range row {
			child, ok := children[name]
			if !ok {
				return roomSummary{}, fmt.Errorf("unknown room %q", name)
			}
			start := len(graph)
			graph = append(graph, make([][]graphEdge, len(child.portals))...)
			for i, p := range child.portals {
				node := start + i
				indices[childPortal{x, y, p}] = node
				switch {
				case p.side == left && x == 0:
					portals = append(portals, boundary{portal{left, int64(y)*childWidth + p.offset}, node})
				case p.side == right && x == size-1:
					portals = append(portals, boundary{portal{right, int64(y)*childWidth + p.offset}, node})
				case p.side == top && y == 0:
					portals = append(portals, boundary{portal{top, int64(x)*childWidth + p.offset}, node})
				case p.side == bottom && y == size-1:
					portals = append(portals, boundary{portal{bottom, int64(x)*childWidth + p.offset}, node})
				}
				for j := 0; j < i; j++ {
					if distance := child.distances[i][j]; distance < searchInf {
						graph.addGraphEdge(node, start+j, distance)
					}
				}
			}
		}
	}
	for p, node := range indices {
		var neighbor childPortal
		switch p.side {
		case right:
			neighbor = childPortal{p.x + 1, p.y, portal{left, p.offset}}
		case bottom:
			neighbor = childPortal{p.x, p.y + 1, portal{top, p.offset}}
		default:
			continue
		}
		if other, ok := indices[neighbor]; ok {
			graph.addGraphEdge(node, other, 1)
		}
	}
	return summarizeGraph(graph, portals), nil
}

func shortestCrossing(rooms map[byte]Room, root byte, expansions int) (int64, error) {
	size := len(rooms[root].template)
	summaries := make(map[byte]roomSummary, len(rooms))
	for name, room := range rooms {
		summaries[name] = room.base
	}
	childWidth := int64(size)
	for level := 0; level <= expansions; level++ {
		next := make(map[byte]roomSummary, len(rooms))
		for name, room := range rooms {
			summary, err := summarizeTemplate(room.template, size, childWidth, summaries)
			if err != nil {
				return 0, fmt.Errorf("room %q: %w", name, err)
			}
			next[name] = summary
		}
		summaries = next
		childWidth *= int64(size)
	}
	rootRoom, ok := summaries[root]
	if !ok {
		return 0, fmt.Errorf("unknown root room %q", root)
	}
	best := searchInf
	for i, from := range rootRoom.portals {
		if from.side != left {
			continue
		}
		for j, to := range rootRoom.portals {
			if to.side == right && rootRoom.distances[i][j] < best {
				best = rootRoom.distances[i][j]
			}
		}
	}
	if best == searchInf {
		return 0, fmt.Errorf("no path from the left edge to the right edge")
	}
	return best, nil
}
