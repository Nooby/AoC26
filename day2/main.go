package day2

import (
	"bufio"
	"io"
	"log"

	"github.com/Nooby/AoC26/cli/types"
)

var positions = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func part1(r io.Reader) int {
	current := 0
	total := 0
	reader := bufio.NewReader(r)
	for {
		inst, _, err := reader.ReadRune()
		if err != nil {
			break
		}
		target, ok := positions[inst]
		if !ok {
			break
		}
		dist := (target - current + 6) % 6
		if dist == 0 {
			dist = 6
		}

		total += dist
		current = target
		log.Printf("Instruction: %c, Current: %d, Target: %d, Distance: %d, Total: %d\n", inst, current, target, dist, total)
	}

	return total
}

func part2(r io.Reader) int {
	var remaining [6]int
	reader := bufio.NewReader(r)
	instCount := 0
	for {
		inst, _, err := reader.ReadRune()
		if err != nil {
			break
		}
		target, ok := positions[inst]
		if !ok {
			break
		}
		remaining[target]++
		instCount++
		// log.Printf("Instruction: %c, Target: %d, Count: %d, Remaining: %v\n", inst, target, instCount, remaining)
	}
	log.Printf("Total Instructions: %d, Remaining: %v\n", instCount, remaining)

	current := 0
	total := 0
	for step := 0; step < instCount; step++ {
		bestIndex := -1
		bestDistance := -1

		for index, count := range remaining {
			if count == 0 {
				continue
			}
			distance := (index - current + 6) % 6
			if distance == 0 {
				distance = 6
			}
			if distance > bestDistance {
				bestDistance = distance
				bestIndex = index
			}
		}
		total += bestDistance
		remaining[bestIndex]--
		current = bestIndex
		log.Printf("Step: %d, Current: %d, BestIndex: %d, BestDistance: %d, Total: %d, Remaining: %v\n", step+1, current, bestIndex, bestDistance, total, remaining)
	}

	return total
}

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {
	p1 := func() any {
		res := part1(r)
		return res
	}
	p2 := func() any {
		_, err := r.Seek(0, io.SeekStart) // Reset the reader to the beginning for part 2
		if err != nil {
			log.Printf("failed to reset reader: %s", err)
			return 0
		}
		res := part2(r)
		return res
	}
	return p1, p2, nil

}
