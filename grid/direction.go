package grid

// Direction represents a cardinal direction on a grid.
type Direction int

const (
	North Direction = iota
	East
	South
	West
)

// CardinalDirections is a slice of all four cardinal directions.
var CardinalDirections = [...]Direction{North, East, South, West}

// Delta returns the change in coordinates for a given direction.
func (d Direction) Delta() Coord {
	switch d {
	case North:
		return Coord{0, -1}
	case East:
		return Coord{1, 0}
	case South:
		return Coord{0, 1}
	case West:
		return Coord{-1, 0}
	default:
		return Coord{}
	}
}

// Opposite returns the opposite direction of a given direction.
func (d Direction) Opposite() Direction { return (d + 2) % 4 }

// String returns a string representation of the direction.
func (d Direction) String() string {
	return [...]string{"↑", "→", "↓", "←"}[d]
}
