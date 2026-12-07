package day7

import (
	"log"
	"slices"
)

func Search(m map[string]Instruction, target string) (Coord, bool) {
	if _, ok := m[target]; !ok {
		log.Printf("Target %s not found in instructions", target)
		return Coord{}, false
	}
	deps := []string{target}
	queue := []string{target}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		instruction, ok := m[current]
		if !ok {
			continue
		}

		switch instruction.Kind {
		case OffsetFrom:
			queue = append(queue, instruction.From)
			deps = append(deps, instruction.From)
		case Between:
			queue = append(queue, instruction.Left, instruction.Right)
			deps = append(deps, instruction.Left, instruction.Right)
		}
	}

	slices.Reverse(deps)
	log.Printf("Dependencies for %s: %v", target, deps)

	for len(deps) > 0 {
		current := deps[0]
		deps = deps[1:]

		instruction, ok := m[current]
		if !ok {
			continue
		}

		switch instruction.Kind {
		case OffsetFrom:
			from := m[instruction.From]

			instruction.Point[0] = from.Point[0] + instruction.Delta[0]
			instruction.Point[1] = from.Point[1] + instruction.Delta[1]
			m[current] = instruction
		case Between:
			left := m[instruction.Left]
			right := m[instruction.Right]

			instruction.Point[0] = (left.Point[0] + right.Point[0]) / 2
			instruction.Point[1] = (left.Point[1] + right.Point[1]) / 2
			m[current] = instruction
		}

		log.Printf("Updated %s: %v", current, instruction.Point)
	}

	return m[target].Point, true
}
