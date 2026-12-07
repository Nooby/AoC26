package day7

import (
	"fmt"
	"math/big"
	"sort"
)

type equation struct {
	coefficients map[int]*big.Rat
	result       [2]*big.Rat
}

func (e *equation) addCoefficient(index int, value int64) {
	if e.coefficients[index] == nil {
		e.coefficients[index] = new(big.Rat)
	}
	e.coefficients[index].Add(e.coefficients[index], big.NewRat(value, 1))
	if e.coefficients[index].Sign() == 0 {
		delete(e.coefficients, index)
	}
}

func Part2(m map[string][]Instruction) (Coord, error) {
	var instructions []Instruction
	names := make(map[string]bool)

	for name, list := range m {
		for _, instruction := range list {
			if instruction.Name == "" {
				instruction.Name = name
			}
			var referenced []string
			switch instruction.Kind {
			case At:
				referenced = []string{instruction.Name}
			case OffsetFrom:
				referenced = []string{instruction.Name, instruction.From}
			case Between:
				referenced = []string{instruction.Name, instruction.Left, instruction.Right}
			default:
				return Coord{}, fmt.Errorf("unknown instruction kind for %q", instruction.Name)
			}
			for _, ref := range referenced {
				if ref == "" {
					return Coord{}, fmt.Errorf("missing name in instruction for %q", instruction.Name)
				}
				names[ref] = true
			}
			instructions = append(instructions, instruction)
		}
	}

	if !names["X"] {
		return Coord{}, fmt.Errorf("no instruction references X")
	}

	// Eliminate X last, so a pivot for X determines it even if other names are free.
	orderedNames := make([]string, 0, len(names))
	for name := range names {
		if name != "X" {
			orderedNames = append(orderedNames, name)
		}
	}
	sort.Strings(orderedNames)
	orderedNames = append(orderedNames, "X")
	indices := make(map[string]int, len(orderedNames))
	for index, name := range orderedNames {
		indices[name] = index
	}

	pivots := make(map[int]equation)
	for _, instruction := range instructions {
		row := equation{
			coefficients: make(map[int]*big.Rat),
			result:       [2]*big.Rat{new(big.Rat), new(big.Rat)},
		}
		switch instruction.Kind {
		case At:
			row.addCoefficient(indices[instruction.Name], 1)
			for axis := range row.result {
				row.result[axis].SetInt64(int64(instruction.Point[axis]))
			}
		case OffsetFrom:
			row.addCoefficient(indices[instruction.Name], 1)
			row.addCoefficient(indices[instruction.From], -1)
			for axis := range row.result {
				row.result[axis].SetInt64(int64(instruction.Delta[axis]))
			}
		case Between:
			row.addCoefficient(indices[instruction.Name], 2)
			row.addCoefficient(indices[instruction.Left], -1)
			row.addCoefficient(indices[instruction.Right], -1)
		}

		for len(row.coefficients) > 0 {
			pivotIndex := len(orderedNames)
			for index := range row.coefficients {
				if index < pivotIndex {
					pivotIndex = index
				}
			}
			pivot, exists := pivots[pivotIndex]
			if !exists {
				pivots[pivotIndex] = row
				break
			}

			factor := new(big.Rat).Quo(row.coefficients[pivotIndex], pivot.coefficients[pivotIndex])
			for index, coefficient := range pivot.coefficients {
				product := new(big.Rat).Mul(factor, coefficient)
				if row.coefficients[index] == nil {
					row.coefficients[index] = new(big.Rat)
				}
				row.coefficients[index].Sub(row.coefficients[index], product)
				if row.coefficients[index].Sign() == 0 {
					delete(row.coefficients, index)
				}
			}
			for axis := range row.result {
				product := new(big.Rat).Mul(factor, pivot.result[axis])
				row.result[axis].Sub(row.result[axis], product)
			}
		}
		if len(row.coefficients) == 0 && (row.result[0].Sign() != 0 || row.result[1].Sign() != 0) {
			return Coord{}, fmt.Errorf("inconsistent position constraints")
		}
	}

	xIndex := indices["X"]
	row, ok := pivots[xIndex]
	if !ok {
		return Coord{}, fmt.Errorf("position of X is not uniquely determined")
	}

	var point Coord
	for axis := range point {
		value := new(big.Rat).Quo(row.result[axis], row.coefficients[xIndex])
		if !value.IsInt() || !value.Num().IsInt64() {
			return Coord{}, fmt.Errorf("coordinate of X is not a representable integer: %s", value.RatString())
		}
		n := value.Num().Int64()
		point[axis] = int(n)
		if int64(point[axis]) != n {
			return Coord{}, fmt.Errorf("coordinate of X is outside the int range: %s", value.RatString())
		}
	}
	return point, nil
}
