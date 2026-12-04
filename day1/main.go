package day1

import (
	"bufio"
	"io"
	"log"
	"strconv"

	"github.com/Nooby/AoC26/cli/Types"
)

type entry struct {
	key   string
	value int
}

func Solve(r io.ReadSeeker) (Types.Part, Types.Part, error) {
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

	part1 := func() int {
		top := make([]entry, 0, 3)
		if len(list) > 3 {
			top = list[:3]
		}
		res := 1
		log.Printf("Top 3 IDs:")
		for _, e := range top {
			log.Printf("%s: %d", e.key, e.value)
			i, _ := strconv.Atoi(e.key)
			res *= i
		}
		return res
	}

	part2 := func() int {
		start := len(list) - 3
		if start < 0 {
			start = 0
		}
		bot := list[start:]

		res := 1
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
