package day10

import (
	"fmt"
	"strings"

	"github.com/Nooby/AoC26/grid"
	"github.com/Nooby/AoC26/types"
)

type Area struct {
	Map     grid.Grid[Tile] // Map[y][x]
	Robot   []types.Coord
	Shelter []types.Coord
}

func NewArea() Area {
	return Area{
		Map:   make(grid.Grid[Tile], 0),
		Robot: make([]types.Coord, 0),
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

func (a Area) isOpen(position types.Coord) bool {
	return a.Map.InBoundsCoord(position) && a.Map.GetCoord(position) != Crystals
}

func (a Area) CanMove(p types.Coord, dir Direction) (types.Coord, bool) {
	next := p.Add(dir.Delta())
	return next, a.isOpen(next)
}

func (a Area) PossibleMoves(p types.Coord) map[Direction]types.Coord {
	res := make(map[Direction]types.Coord)
	for _, dir := range moveDirections {
		result, ok := a.CanMove(p, dir)
		if ok {
			res[dir] = result
		}
	}
	return res
}
func (a Area) String() string {
	out := a.Map.String()
	for _, robot := range a.Robot {
		out += fmt.Sprintf("\nRobot at (%s)", robot)
	}

	return out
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

func (a Area) PathToArrows(start types.Coord, path []Direction) map[types.Coord]rune {
	arrows := make(map[types.Coord]rune)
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

func (a Area) PrintPath(arrows map[types.Coord]rune) string {
	var out strings.Builder
	for y, row := range a.Map {
		if y > 0 {
			out.WriteByte('\n')
		}
		for x, tile := range row {
			if dir, ok := arrows[types.NewCoord(x, y)]; ok && tile != Robot && tile != Shelter {
				out.WriteRune(dir)
				continue
			}
			out.WriteString(tile.String())
		}
	}
	return out.String()
}

func (a Area) Bytes() string {
	return a.Map.Render(func(t Tile) string { return fmt.Sprint(byte(t)) })
}
