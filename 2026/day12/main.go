package day12

import (
	"io"
	"log"
)

func Solve(r io.ReadSeeker) (func() any, func() any, error) {
	rooms, err := ParseRooms(r)
	for _, room := range rooms {
		log.Printf("%s", room)
	}

	if err != nil {
		return nil, nil, err
	}

	p1 := func() any {
		steps, err := shortestCrossing(rooms, 'T', 8)
		if err != nil {
			panic(err)
		}

		return steps
	}

	return p1, nil, nil
}
