package day8

import (
	"log"
	"slices"
)

func Part1(seed string, start, length int) string {
	b := []byte(seed)
	minLength := start + length

	n := 1
	for len(b) < minLength {
		ext := []byte(b[n-1 : n-1+n])
		tmp := make([]byte, len(ext))
		copy(tmp, ext)
		slices.Reverse(tmp)
		b = append(b, tmp...)
		n++
		log.Printf("Iteration %d: %s", n, string(b))
	}

	return string(b[start-1 : start-1+length])
}
