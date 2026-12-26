package day12

import (
	"bufio"
	"fmt"
	"io"
	"log"
)

func ParseRooms(r io.Reader) (map[byte]Room, error) {
	rooms := map[byte]Room{}

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}

		room, err := ParseRoom(scanner)
		if err != nil {
			return nil, err
		}

		rooms[room.name] = room
	}

	return rooms, scanner.Err()
}

func ParseRoom(s *bufio.Scanner) (Room, error) {
	room := Room{}
	_, _ = fmt.Sscanf(s.Text(), "Room \"%c\":", &room.name)
	log.Printf("Parsing room %v", string(room.name))
	s.Scan() // skip the empty line

	for s.Scan() {
		log.Printf("Template line: %s", s.Text()) //nolint:gosec // input is trusted

		if s.Text() == "" {
			break
		}

		room.template = append(room.template, append([]byte(nil), s.Bytes()...))
	}

	size := len(room.template)

	graph := make(roomGraph, size*size)
	previous := ""
	y := 0

	for s.Scan() {
		line := s.Text()
		log.Printf("Layout line: %s", line) //nolint:gosec // input is trusted

		if line == "" {
			break
		}

		for x := range len(line) {
			if line[x] != byte(Path) {
				continue
			}

			node := y*size + x
			if x > 0 && line[x-1] == byte(Path) {
				graph.addGraphEdge(node, node-1, 1)
			}

			if y > 0 && previous[x] == byte(Path) {
				graph.addGraphEdge(node, node-size, 1)
			}
		}

		previous = line
		y++
	}

	mid := size / 2

	doors := [sideCount]int{mid * size, mid*size + size - 1, mid, (size-1)*size + mid}
	for from, door := range doors {
		dist := graph.graphDistances(door)
		for to, other := range doors {
			room.base[from][to] = dist[other]
		}
	}

	return room, nil
}
