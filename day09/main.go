package day9

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/Nooby/AoC26/types"
)

type Tile byte

const (
	Damaged     Tile = '.'
	Obstruction Tile = '#'
	NorthSouth  Tile = '|'
	EastWest    Tile = '-'
	SouthEast   Tile = 'F'
	SouthWest   Tile = '7'
	NorthEast   Tile = 'L'
	NorthWest   Tile = 'J'
)

func (t Tile) String() string {
	switch t {
	case Damaged:
		return "·"
	case Obstruction:
		return "█"
	case NorthSouth:
		return "│"
	case EastWest:
		return "─"
	case SouthEast:
		return "┌" // F: connects right and down
	case SouthWest:
		return "┐" // 7: connects left and down
	case NorthEast:
		return "└" // L: connects right and up
	case NorthWest:
		return "┘" // J: connects left and up
	default:
		return "�"
	}
}

type Board [][]Tile

func (b Board) String() string {
	var out strings.Builder
	for rowIndex, row := range b {
		if rowIndex > 0 {
			out.WriteByte('\n')
		}
		for _, tile := range row {
			out.WriteString(tile.String())
		}
	}

	return out.String()
}

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {

	p1 := func() any {
		board, err := Parse(r)
		if err != nil {
			log.Printf("parsing input: %v", err)
			return nil
		}
		fmt.Println(board.String())
		fmt.Println("----------------------------------------")
		RepairBoard(board)
		fmt.Println(board.String())
		fmt.Println("----------------------------------------")
		return TotalCosts(board)
	}

	p2 := func() any {
		_, err := r.Seek(0, io.SeekStart)
		if err != nil {
			log.Printf("seeking input: %v", err)
			return nil
		}
		board, err := Parse(r)
		if err != nil {
			log.Printf("parsing input: %v", err)
			return nil
		}
		RepairBoard(board)
		log.Println("----------------------------------------")
		if err := SolveSingleLoop(board); err != nil {
			log.Printf("solving part 2: %v", err)
			return 0
		}
		fmt.Println("----------------------------------------")
		fmt.Println(board.String())
		fmt.Println("----------------------------------------")
		return TotalCosts(board)
	}
	return p1, p2, nil
}
