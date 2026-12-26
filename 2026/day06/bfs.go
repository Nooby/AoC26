package day6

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
