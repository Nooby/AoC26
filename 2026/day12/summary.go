package day12

import (
	"container/heap"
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

func (s side) String() string {
	switch s {
	case left:
		return "left"
	case right:
		return "right"
	case top:
		return "top"
	case bottom:
		return "bottom"
	default:
		return fmt.Sprintf("side(%d)", s)
	}
}

// A summary stores distances between the four central doorways.
type roomSummary [sideCount][sideCount]int64

func (s roomSummary) String() string {
	var out strings.Builder

	const heading = "Doorway distances (steps; - = unreachable):"

	out.WriteString(heading + "\n")
	table := tabwriter.NewWriter(&out, 0, 0, 2, ' ', 0)

	for direction := left; direction <= bottom; direction++ {
		if _, err := fmt.Fprintf(table, "\t%s", direction); err != nil {
			panic(err)
		}
	}

	if _, err := fmt.Fprintln(table); err != nil {
		panic(err)
	}

	for direction, distances := range s {
		if _, err := fmt.Fprint(table, side(direction)); err != nil {
			panic(err)
		}

		for _, distance := range distances {
			if distance >= searchInf {
				if _, err := fmt.Fprint(table, "\t-"); err != nil {
					panic(err)
				}
			} else {
				if _, err := fmt.Fprintf(table, "\t%d", distance); err != nil {
					panic(err)
				}
			}
		}

		if _, err := fmt.Fprintln(table); err != nil {
			panic(err)
		}
	}

	if err := table.Flush(); err != nil {
		panic(err)
	}

	return strings.TrimSuffix(out.String(), "\n")
}

type graphEdge struct {
	to       int
	distance int64
}

type roomGraph [][]graphEdge

type distanceQueue []graphEdge

func (q distanceQueue) Len() int           { return len(q) }
func (q distanceQueue) Less(i, j int) bool { return q[i].distance < q[j].distance }
func (q distanceQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *distanceQueue) Push(v any)        { *q = append(*q, v.(graphEdge)) }
func (q *distanceQueue) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]

	return item
}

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
	for i := range dist {
		dist[i] = searchInf
	}

	dist[start] = 0
	queue := &distanceQueue{{to: start}}
	heap.Init(queue)

	for queue.Len() > 0 {
		current := heap.Pop(queue).(graphEdge)
		if current.distance != dist[current.to] {
			continue
		}

		for _, edge := range graph[current.to] {
			next := addSearchDistances(current.distance, edge.distance)
			if next < dist[edge.to] {
				dist[edge.to] = next
				heap.Push(queue, graphEdge{to: edge.to, distance: next})
			}
		}
	}

	return dist
}

func (graph roomGraph) addGraphEdge(a, b int, distance int64) {
	graph[a] = append(graph[a], graphEdge{to: b, distance: distance})
	graph[b] = append(graph[b], graphEdge{to: a, distance: distance})
}
