package day7

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/Nooby/AoC26/grid"
)

func Parse(r io.Reader) (map[string][]Instruction, error) {
	instructions := make(map[string][]Instruction)
	scanner := bufio.NewScanner(r)

	for lineNo := 1; scanner.Scan(); lineNo++ {
		fields := strings.Fields(scanner.Text())
		name := fields[0]

		var inst Instruction

		switch fields[2] {
		case "at":
			// Example: "A is at 1,2"
			point := parseCoord(fields[3])
			inst = Instruction{
				Kind:  At,
				Name:  name,
				Point: point,
			}
		case "between":
			// Example: "A is between B and C"
			inst = Instruction{
				Kind:  Between,
				Name:  name,
				Left:  fields[3],
				Right: fields[5],
			}
		default:
			// Example: "A is 1,2 from B"
			inst = Instruction{
				Kind:  OffsetFrom,
				Name:  name,
				Delta: parseCoord(fields[2]),
				From:  fields[4],
			}
		}

		if _, ok := instructions[name]; !ok {
			instructions[name] = []Instruction{}
		}

		instructions[name] = append(instructions[name], inst)
	}

	return instructions, nil
}

func parseCoord(s string) grid.Coord {
	var c grid.Coord

	_, _ = fmt.Sscanf(s, "%d,%d", &c[0], &c[1])

	return c
}
