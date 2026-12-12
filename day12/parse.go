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
	if _, err := fmt.Sscanf(s.Text(), "Room \"%c\":", &room.name); err != nil {
		return room, fmt.Errorf("invalid room header %q: %w", s.Text(), err)
	}
	log.Printf("Parsing room %v", string(room.name))
	s.Scan() // skip the empty line

	for s.Scan() {
		log.Printf("Template line: %s", s.Text())
		if s.Text() == "" {
			break
		}
		room.template = append(room.template, append([]byte(nil), s.Bytes()...))
	}

	size := len(room.template)
	graph := make(roomGraph, size*size)
	var portals []boundary
	previous := ""
	y := 0
	for s.Scan() {
		line := s.Text()
		log.Printf("Layout line: %s", line)
		if line == "" {
			break
		}

		for x := 0; x < len(line); x++ {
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
			if x == 0 {
				portals = append(portals, boundary{portal{left, int64(y)}, node})
			}
			if x == size-1 {
				portals = append(portals, boundary{portal{right, int64(y)}, node})
			}
			if y == 0 {
				portals = append(portals, boundary{portal{top, int64(x)}, node})
			}
			if y == size-1 {
				portals = append(portals, boundary{portal{bottom, int64(x)}, node})
			}
		}
		previous = line
		y++
	}

	room.base = summarizeGraph(graph, portals)
	return room, nil
}
