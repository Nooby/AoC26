package day10

import (
	"fmt"
	"strings"

	"github.com/Nooby/AoC26/types"
)

type Area struct {
	Map     [][]Tile // Map[y][x]
	Robot   []types.Coord
	Shelter []types.Coord
}

func NewArea() Area {
	return Area{
		Map:   make([][]Tile, 0),
		Robot: make([]types.Coord, 0),
	}
}

type Direction uint8

const (
	Up Direction = iota
	Down
	Left
	Right
)

func (d Direction) String() string {
	m := map[Direction]string{
		Up:    "↑",
		Down:  "↓",
		Left:  "←",
		Right: "→",
	}
	return m[d]
}

func (a Area) isOpen(position types.Coord) bool {
	x, y := position[0], position[1]
	return y >= 0 && y < len(a.Map) &&
		x >= 0 && x < len(a.Map[y]) &&
		a.Map[y][x] != Crystals
}

func (a Area) CanMove(p types.Coord, dir Direction) (types.Coord, bool) {
	x, y := p[0], p[1]
	switch dir {
	case Up:
		c := types.Coord{x, y - 1}
		if a.isOpen(c) {
			return c, true
		}
	case Down:
		c := types.Coord{x, y + 1}
		if a.isOpen(c) {
			return c, true
		}
	case Left:
		c := types.Coord{x - 1, y}
		if a.isOpen(c) {
			return c, true
		}
	case Right:
		c := types.Coord{x + 1, y}
		if a.isOpen(c) {
			return c, true
		}
	}

	return p, false
}

func (a Area) PossibleMoves(p types.Coord) map[Direction]types.Coord {
	res := make(map[Direction]types.Coord)
	for _, dir := range []Direction{Up, Down, Left, Right} {
		result, ok := a.CanMove(p, dir)
		if ok {
			res[dir] = result
		}
	}
	return res
}

func (a Area) render(write func(*strings.Builder, Tile)) string {
	var out strings.Builder
	for y, row := range a.Map {
		if y > 0 {
			out.WriteByte('\n')
		}
		for _, tile := range row {
			write(&out, tile)
		}
	}
	return out.String()
}

func (a Area) String() string {
	out := a.render(func(b *strings.Builder, t Tile) { b.WriteString(t.String()) })
	for _, robot := range a.Robot {
		out += fmt.Sprintf("\nRobot at (%d, %d)", robot[0], robot[1])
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
			if dir, ok := arrows[types.Coord{x, y}]; ok && tile != Robot && tile != Shelter {
				out.WriteRune(dir)
				continue
			}
			out.WriteString(tile.String())
		}
	}
	return out.String()
}

func (a Area) Bytes() string {
	return a.render(func(b *strings.Builder, t Tile) { b.WriteByte(byte(t)) })
}
