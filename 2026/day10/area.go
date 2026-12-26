package day10

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Nooby/AoC26/grid"
)

type Area struct {
	Map     grid.Grid[Tile] // Map[y][x]
	Robot   []grid.Coord
	Shelter []grid.Coord
}

func NewArea() Area {
	return Area{
		Map:   make(grid.Grid[Tile], 0),
		Robot: make([]grid.Coord, 0),
	}
}

type Direction = grid.Direction

const (
	Up    = grid.North
	Down  = grid.South
	Left  = grid.West
	Right = grid.East
)

var moveDirections = [...]Direction{Up, Down, Left, Right}

func (a Area) CanMove(p grid.Coord, dir Direction) (grid.Coord, bool) {
	next := p.Add(dir.Delta())
	return next, a.isOpen(next)
}

func (a Area) PossibleMoves(p grid.Coord) map[Direction]grid.Coord {
	res := make(map[Direction]grid.Coord)

	for _, dir := range moveDirections {
		result, ok := a.CanMove(p, dir)
		if ok {
			res[dir] = result
		}
	}

	return res
}

func (a Area) String() string {
	out := strings.Builder{}
	out.WriteString(a.Map.String())

	for _, robot := range a.Robot {
		fmt.Fprintf(&out, "\nRobot at (%s)", robot)
	}

	return out.String()
}

func combineArrows(dir1, dir2 rune) rune {
	arrows := [...]rune{
		0, '↑', '↓', '↕', '←', '↖', '↙', '┤',
		'→', '↥', '↧', '├', '↔', '┴', '┬', '✦',
	}
	mask := func(arrow rune) int {
		for i := 1; i < len(arrows); i++ {
			if arrows[i] == arrow {
				return i
			}
		}

		panic(fmt.Sprintf("invalid direction arrow %q", arrow))
	}

	return arrows[mask(dir1)|mask(dir2)]
}

func (a Area) PathToArrows(start grid.Coord, path []Direction) map[grid.Coord]rune {
	arrows := make(map[grid.Coord]rune)

	pos := start
	for _, dir := range path {
		next, ok := a.PossibleMoves(pos)[dir]
		if !ok {
			continue
		}

		arrow := []rune(dir.String())[0]
		if prev, exists := arrows[pos]; exists {
			arrow = combineArrows(prev, arrow)
		}

		arrows[pos] = arrow
		pos = next
	}

	return arrows
}

func (a Area) PrintPath(arrows map[grid.Coord]rune) string {
	var out strings.Builder

	for y, row := range a.Map {
		if y > 0 {
			out.WriteByte('\n')
		}

		for x, tile := range row {
			if dir, ok := arrows[grid.NewCoord(x, y)]; ok && tile != Robot && tile != Shelter {
				out.WriteRune(dir)
				continue
			}

			out.WriteString(tile.String())
		}
	}

	return out.String()
}

func (a Area) Bytes() string {
	return a.Map.Render(func(t Tile) string { return strconv.FormatUint(uint64(byte(t)), 10) })
}

func (a Area) isOpen(position grid.Coord) bool {
	return a.Map.InBoundsCoord(position) && a.Map.GetCoord(position) != Crystals
}
