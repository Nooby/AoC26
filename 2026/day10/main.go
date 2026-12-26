package day10

import (
	"bufio"
	"io"

	"github.com/Nooby/AoC26/grid"
)

// ParseAreas stores each Area map in Map[y][x] order.
func ParseAreas(r io.ReadSeeker) []Area {
	res := make([]Area, 0)
	area := NewArea()

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			res = append(res, area)
			area = NewArea()

			continue
		}

		y := len(area.Map)
		row := make([]Tile, len(line))

		for x := range line {
			tile := Tile(line[x])
			switch tile {
			case Robot:
				area.Robot = append(area.Robot, grid.NewCoord(x, y))
			case Shelter:
				area.Shelter = append(area.Shelter, grid.NewCoord(x, y))
			case Path, Crystals:
				// Do nothing
			}

			row[x] = tile
		}

		area.Map = append(area.Map, row)
	}

	if len(area.Map) > 0 {
		res = append(res, area)
	}

	return res
}

func Solve(r io.ReadSeeker) (func() any, func() any, error) {
	areas := ParseAreas(r)
	p1 := func() any {
		return Part1(areas)
	}
	p2 := func() any {
		result, err := Part2(areas)
		if err != nil {
			return err
		}

		return result
	}

	return p1, p2, nil
}
