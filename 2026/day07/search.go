package day7

import (
	"log"
	"slices"

	"github.com/Nooby/AoC26/grid"
)

// Search computes the coordinates of the target based on the provided instructions.
// Can only handle Part 1.
func Search(m map[string][]Instruction, target string) (grid.Coord, bool) {
	if _, ok := m[target]; !ok {
		log.Printf("Target %s not found in instructions", target)
		return grid.Coord{}, false
	}

	deps := []string{target}
	queue := []string{target}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		instructions, ok := m[current]
		if !ok {
			continue
		}

		if len(instructions) > 1 {
			log.Printf("Warning: Multiple instructions for %s, using the first one", current)
			return grid.Coord{}, false
		}

		instruction := instructions[0]
		switch instruction.Kind {
		case At:
			// No dependencies to add for At kind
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

		instructions, ok := m[current]
		if !ok {
			continue
		}

		if len(instructions) > 1 {
			log.Printf("Warning: Multiple instructions for %s, using the first one", current)
			return grid.Coord{}, false
		}

		instruction := instructions[0]
		switch instruction.Kind {
		case At:
			// No action needed for At kind
		case OffsetFrom:
			from := m[instruction.From][0]

			instruction.Point[0] = from.Point[0] + instruction.Delta[0]
			instruction.Point[1] = from.Point[1] + instruction.Delta[1]
			m[current] = []Instruction{instruction}
		case Between:
			left := m[instruction.Left][0]
			right := m[instruction.Right][0]

			instruction.Point[0] = (left.Point[0] + right.Point[0]) / 2
			instruction.Point[1] = (left.Point[1] + right.Point[1]) / 2
			m[current] = []Instruction{instruction}
		}

		log.Printf("Updated %s: %v", current, instruction.Point)
	}

	return m[target][0].Point, true
}
