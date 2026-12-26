package day7

import (
	"io"
	"log"

	"github.com/Nooby/AoC26/grid"
)

type Kind int

const (
	At Kind = iota
	OffsetFrom
	Between
)

func (k Kind) String() string {
	switch k {
	case At:
		return "At"
	case OffsetFrom:
		return "OffsetFrom"
	case Between:
		return "Between"
	default:
		return "Unknown"
	}
}

type Instruction struct {
	Kind Kind
	Name string

	Point grid.Coord

	From  string
	Delta grid.Coord

	Left  string
	Right string
}

func Solve(r io.ReadSeeker) (func() any, func() any, error) {
	m, err := Parse(r)
	if err != nil {
		return nil, nil, err
	}

	log.Printf("Parsed instructions: %v", len(m))

	p1 := func() any {
		coord, _ := Search(m, "SHOVEL")
		return coord
	}
	p2 := func() any {
		coord, err := GaussianEliminationSolver(m)
		if err != nil {
			return err
		}

		return coord
	}

	return p1, p2, nil
}
