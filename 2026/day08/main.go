package day8

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/Nooby/AoC26/types"
)

func Parser(r io.ReadSeeker) (string, int, int) {
	buf := new(strings.Builder)
	_, _ = io.Copy(buf, r)

	var seed string
	var start, length int
	format := "Seed: %s\nPassword start: %d\nPassword length: %d\n"
	_, _ = fmt.Sscanf(buf.String(), format, &seed, &start, &length)
	return seed, start, length
}

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {
	seed, start, length := Parser(r)
	log.Printf("Seed: %s, Start: %d, Length: %d", seed, start, length)
	p1 := func() any {
		return Part1(seed, start, length)
	}
	p2 := func() any {
		return Part2(seed, int64(start), length)
	}
	return p1, p2, nil
}
