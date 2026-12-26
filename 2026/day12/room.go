package day12

import (
	"fmt"
	"strings"

	"github.com/Nooby/AoC26/grid"
)

type Tile byte

const (
	Path Tile = '.'
	Wall Tile = '#'
)

type Room struct {
	name     byte
	template grid.Grid[byte]
	base     roomSummary
}

func (r Room) String() string {
	return fmt.Sprintf("Room %q:\nTemplate:\n%s\n%s", string(r.name), r.RenderTemplate(), r.base)
}

func (r Room) RenderTemplate() string {
	var out strings.Builder

	for rowindex, row := range r.template {
		if rowindex > 0 {
			out.WriteByte('\n')
		}

		for _, tile := range row {
			out.WriteByte(tile)
		}
	}

	return out.String()
}
