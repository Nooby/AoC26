package day7

import (
	"fmt"
	"maps"
	"sort"

	"github.com/Nooby/AoC26/types"
)

type equation struct {
	coefficients map[int]int
	result       types.Coord
}

func (e *equation) addCoefficient(index, value int) {
	e.coefficients[index] += value
	if e.coefficients[index] == 0 {
		delete(e.coefficients, index)
	}
}

func (e *equation) reduce() {
	divisor := 0
	for _, coefficient := range e.coefficients {
		divisor = GCD(divisor, coefficient)
	}
	for _, value := range e.result {
		divisor = GCD(divisor, value)
	}
	if divisor > 1 {
		for index, coefficient := range e.coefficients {
			e.coefficients[index] = coefficient / divisor
		}
		for axis, value := range e.result {
			e.result[axis] = value / divisor
		}
	}
	first := -1
	for index := range e.coefficients {
		if first < 0 || index < first {
			first = index
		}
	}
	if first >= 0 && e.coefficients[first] < 0 {
		for index, coefficient := range e.coefficients {
			e.coefficients[index] = -coefficient
		}
		for axis, value := range e.result {
			e.result[axis] = -value
		}
	}
}

func GCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func firstCoefficient(coefficients map[int]int) int {
	first := -1
	for index := range coefficients {
		if first < 0 || index < first {
			first = index
		}
	}
	return first
}

func GaussianEliminationSolver(m map[string][]Instruction) (types.Coord, error) {
	names := make(map[string]bool)
	instructions := make([]Instruction, 0)
	for instrustions := range maps.Values(m) {
		instructions = append(instructions, instrustions...)
	}

	for _, instruction := range instructions {
		var referenced []string
		switch instruction.Kind {
		case At:
			referenced = []string{instruction.Name}
		case OffsetFrom:
			referenced = []string{instruction.Name, instruction.From}
		case Between:
			referenced = []string{instruction.Name, instruction.Left, instruction.Right}
		}
		for _, ref := range referenced {
			names[ref] = true
		}
	}
	if !names["X"] {
		return types.Coord{}, fmt.Errorf("no instruction references X")
	}

	orderedNames := []string{}
	for name := range maps.Keys(names) {
		if name == "X" { // Skip "X" for now, we'll add it at the end to ensure it's the last name.
			continue
		}
		orderedNames = append(orderedNames, name)
	}
	sort.Strings(orderedNames)
	orderedNames = append(orderedNames, "X")

	indices := make(map[string]int, len(orderedNames))
	for index, name := range orderedNames {
		indices[name] = index
	}

	pivots := make(map[int]equation)
	for _, instruction := range instructions {
		row := equation{coefficients: make(map[int]int)}
		switch instruction.Kind {
		case At:
			// At: "A is at 2,4" becomes "A = (2,4)". The coefficient of "A" is "1".
			row.addCoefficient(indices[instruction.Name], 1)
			row.result = instruction.Point
		case OffsetFrom:
			// OffsetFrom: "A is 3,5 from B" becomes "A − B = (3,5)".
			// The coefficients are "1" for "A" and "−1" for "B".
			row.addCoefficient(indices[instruction.Name], 1)
			row.addCoefficient(indices[instruction.From], -1)
			row.result = instruction.Delta
		case Between:
			// Between: "A is between B and C" means "A = (B + C) / 2",
			// rearranged to "2A − B − C = (0,0)". Multiplying by two avoids fractions.
			row.addCoefficient(indices[instruction.Name], 2)
			row.addCoefficient(indices[instruction.Left], -1)
			row.addCoefficient(indices[instruction.Right], -1)
		}
		row.reduce()

		for len(row.coefficients) > 0 {
			pivotIndex := firstCoefficient(row.coefficients)
			pivot, exists := pivots[pivotIndex]
			if !exists {
				pivots[pivotIndex] = row
				break
			}

			pivotCoefficient := pivot.coefficients[pivotIndex]
			rowCoefficient := row.coefficients[pivotIndex]
			for index, coefficient := range row.coefficients {
				row.coefficients[index] = coefficient * pivotCoefficient
			}
			for index, coefficient := range pivot.coefficients {
				row.addCoefficient(index, -rowCoefficient*coefficient)
			}
			for axis := range row.result {
				row.result[axis] = row.result[axis]*pivotCoefficient - rowCoefficient*pivot.result[axis]
			}
			row.reduce()
		}

		if len(row.coefficients) == 0 && (row.result[0] != 0 || row.result[1] != 0) {
			return types.Coord{}, fmt.Errorf("inconsistent position constraints")
		}
	}

	row, ok := pivots[indices["X"]]
	if !ok {
		return types.Coord{}, fmt.Errorf("position of X is not uniquely determined")
	}
	coefficient := row.coefficients[indices["X"]]
	if coefficient != 1 {
		return types.Coord{}, fmt.Errorf("position of X is not uniquely determined")
	}

	return row.result, nil
}
