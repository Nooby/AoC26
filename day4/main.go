package day4

import (
	"bufio"
	"io"
	"log"
	"strings"

	"github.com/Nooby/AoC26/cli/types"
)

func Steps(barcode string) int {
	for k := 1; k <= len(barcode); k++ {
		instructions := make([]byte, k)
		for i := range instructions {
			instructions[i] = '?'
		}

		matches := true
		for i := range len(barcode) {
			color := barcode[i]
			if color == '?' {
				continue
			}
			slot := i % k
			if instructions[slot] == '?' {
				instructions[slot] = color
			} else if instructions[slot] != color {
				matches = false
				break
			}
		}

		if matches {
			log.Printf("Barcode %s matches with length %d", barcode, k)
			return k
		}
	}
	return 0
}

func Part1(barcodes []string) int {
	total := 0
	for _, barcode := range barcodes {
		total += Steps(barcode)
	}
	return total
}

func Part2(barcodes []string) int {
	barcode := strings.Join(barcodes, "")
	log.Printf("Combined barcode: %s", barcode)
	return Steps(barcode)
}

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {
	barcodes := make([]string, 0)
	s := bufio.NewScanner(r)
	for s.Scan() {
		line := s.Text()
		barcodes = append(barcodes, line)
	}
	p1 := func() int {
		return Part1(barcodes)
	}
	p2 := func() int {
		return Part2(barcodes)
	}
	return p1, p2, nil
}
