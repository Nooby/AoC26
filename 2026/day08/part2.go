package day8

import (
	"math"
)

const part2Offset = 100000000000000

func charAt(seed string, position int64) byte {
	seedLen := int64(len(seed))

	pos := position - 1 // Convert to 0-based index
	if pos < seedLen {
		// Base case: if the position is within the seed, return the character directly
		return seed[pos]
	}

	step := int64(math.Sqrt(float64(pos-seedLen) * 2))

	// Find the correct step where char comes from
	for seedLen+step*(step+1)/2 < pos+1 {
		step++
	}

	step--
	// Calculate the starting position of the current step and the offset within that step
	step_start := seedLen + step*(step+1)/2
	step_offset := step - (pos - step_start)
	// Recursively call charAt to find the character at the calculated position
	return charAt(seed, step+1+step_offset)
}

func Part2(seed string, start int64, length int) string {
	password := make([]byte, length)

	for i := range password {
		password[i] = charAt(seed, start+part2Offset+int64(i))
	}

	return string(password)
}
