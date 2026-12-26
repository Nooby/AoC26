package day1

import (
	"bufio"
	"io"
	"log"
	"strconv"
)

type entry struct {
	key   string
	value int
}

func Solve(r io.ReadSeeker) (func() any, func() any, error) {
	d := make(map[string]int)

	s := bufio.NewScanner(r)
	for s.Scan() {
		line := s.Text()
		d[line] += 1
	}

	log.Printf("Total IDs: %d", len(d))
	list := make([]entry, 0, len(d))

	for key, value := range d {
		list = append(list, entry{key, value})

		// Keep the slice sorted from largest to smallest.
		for i := len(list) - 1; i > 0 && list[i].value > list[i-1].value; i-- {
			list[i], list[i-1] = list[i-1], list[i]
		}
	}

	part1 := func() any {
		res := 1
		top := make([]entry, 0, 3)

		if len(list) > 3 {
			top = list[:3]
		}

		log.Printf("Top 3 IDs:")

		for _, e := range top {
			log.Printf("%s: %d", e.key, e.value)
			i, _ := strconv.Atoi(e.key)
			res *= i
		}

		return res
	}

	part2 := func() any {
		res := 1
		start := len(list) - 3
		bot := list[start:]

		log.Printf("Least 3 IDs:")

		for _, e := range bot {
			log.Printf("%s: %d", e.key, e.value)
			i, _ := strconv.Atoi(e.key)
			res *= i
		}

		return res
	}

	return part1, part2, nil
}
