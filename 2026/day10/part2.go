package day10

import (
	"container/heap"
	"fmt"
	"log"

	"github.com/Nooby/AoC26/grid"
)

const maxRobots = 12

type stateKey [maxRobots]grid.Coord

type searchRecord struct {
	parent    stateKey
	direction Direction
	steps     int
}

type searchItem struct {
	state    stateKey
	steps    int
	estimate int
}

type searchQueue []searchItem

func (q searchQueue) Len() int { return len(q) }
func (q searchQueue) Less(i, j int) bool {
	if q[i].estimate == q[j].estimate {
		return q[i].steps > q[j].steps
	}

	return q[i].estimate < q[j].estimate
}
func (q searchQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *searchQueue) Push(x any)   { *q = append(*q, x.(searchItem)) }
func (q *searchQueue) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]

	return item
}

func Part2(areas []Area) (int, error) {
	result := 1

	for i, area := range areas {
		arrows := map[grid.Coord]rune{}
		path, _ := area.MinimumBroadcastInstructions()
		log.Printf("Area %d: %v\n", i+1, path)

		for _, robot := range area.Robot {
			for k, v := range area.PathToArrows(robot, path) {
				arrows[k] = v
			}
		}

		log.Printf("Area %d:\n%s\n", i+1, area.PrintPath(arrows))

		result *= len(path)
	}

	return result, nil
}

func (a Area) MinimumBroadcastInstructions() ([]Direction, error) {
	distances := a.shelterDistances()

	start := stateKey{}
	copy(start[:], a.Robot)
	records := map[stateKey]searchRecord{start: {}}
	queue := searchQueue{{state: start, estimate: heuristic(start, len(a.Robot), distances)}}
	heap.Init(&queue)

	for queue.Len() > 0 {
		current := heap.Pop(&queue).(searchItem)
		if records[current.state].steps != current.steps {
			continue
		}

		if current.estimate == current.steps {
			path := make([]Direction, current.steps)

			for i := len(path) - 1; i >= 0; i-- {
				record := records[current.state]
				path[i] = record.direction
				current.state = record.parent
			}

			return path, nil
		}

		for _, direction := range moveDirections {
			next := current.state

			for i := range a.Robot {
				if position, ok := a.CanMove(current.state[i], direction); ok {
					next[i] = position
				}
			}

			steps := current.steps + 1
			if record, ok := records[next]; ok && record.steps <= steps {
				continue
			}

			records[next] = searchRecord{parent: current.state, direction: direction, steps: steps}
			heap.Push(&queue, searchItem{state: next, steps: steps, estimate: steps + heuristic(next, len(a.Robot), distances)})
		}
	}

	return nil, fmt.Errorf("no valid broadcast solution")
}

func (a Area) shelterDistances() map[grid.Coord]int {
	distances := make(map[grid.Coord]int)
	queue := []grid.Coord{}
	queue = append(queue, a.Shelter...)

	for _, shelter := range a.Shelter {
		distances[shelter] = 0
	}

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, next := range a.PossibleMoves(current) {
			if _, seen := distances[next]; !seen {
				distances[next] = distances[current] + 1

				queue = append(queue, next)
			}
		}
	}

	return distances
}

func heuristic(positions stateKey, robots int, distances map[grid.Coord]int) int {
	maximum := 0
	for _, position := range positions[:robots] {
		if distance := distances[position]; distance > maximum {
			maximum = distance
		}
	}

	return maximum
}
