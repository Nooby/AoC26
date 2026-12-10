package day10

type Tile byte

const (
	Path     Tile = '.'
	Crystals Tile = '#'
	Shelter  Tile = 'S'
	Robot    Tile = '@'
)

func (t Tile) String() string {
	switch t {
	case Path:
		return " "
	case Crystals:
		return "█"
	case Shelter:
		return "⌂"
	case Robot:
		return "♜"
	default:
		return "�"
	}
}
