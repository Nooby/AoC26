package day5

import (
	"io"
	"log"

	"github.com/Nooby/AoC26/cli/types"
)

type Button func(int) int

func Part1(buttons []Button) int {
	reachable := map[int]bool{0: true}
	frontier := []int{0}

	for presses := 0; presses < 3; presses++ {
		nextSet := make(map[int]bool)
		nextFrontier := make([]int, 0)

		for _, value := range frontier {
			for _, button := range buttons {
				result := button(value)
				reachable[result] = true

				if !nextSet[result] {
					nextSet[result] = true
					nextFrontier = append(nextFrontier, result)
				}
			}
		}

		frontier = nextFrontier
	}

	sum := 0
	for value := range reachable {
		sum += value
	}
	return sum
}

func Part2(buttons []Button) int {
	const maxValue = 9999
	reachable := map[int]bool{0: true}
	frontier := []int{0}

	for head := 0; head < len(frontier); head++ {
		value := frontier[head]
		for _, button := range buttons {
			result := button(value)
			if result > maxValue {
				continue
			}
			if !reachable[result] {
				reachable[result] = true
				frontier = append(frontier, result)
			}
		}
	}

	sum := 0
	for value := range reachable {
		sum += value
	}
	return sum
}

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {
	buttons, err := parseButtons(r)
	if err != nil {
		return nil, nil, err
	}
	log.Printf("Parsed %d buttons", len(buttons))
	p1 := func() any {
		return Part1(buttons)
	}
	p2 := func() any {
		return Part2(buttons)
	}

	return p1, p2, nil
}
