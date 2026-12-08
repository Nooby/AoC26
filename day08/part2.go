package day8

const part2Offset = 100000000000000

func Part2(seed string, start int64, length int) string {
	seedLen := int64(len(seed))
	password := make([]byte, length)

	charAt := func(position int64) byte {
		for position > seedLen {
			lo, hi := int64(1), int64(1)
			for seedLen+hi*(hi+1)/2 < position {
				hi *= 2
			}

			for lo < hi {
				mid := lo + (hi-lo)/2
				if seedLen+mid*(mid+1)/2 >= position {
					hi = mid
				} else {
					lo = mid + 1
				}
			}

			step := lo
			previousLength := seedLen + (step-1)*step/2
			offsetInBlock := position - previousLength

			// Map the position in the reversed appended block back
			// to its position in the previous string.
			position = 2*step - offsetInBlock
		}
		return seed[position-1]
	}

	for i := range password {
		password[i] = charAt(start + part2Offset + int64(i))
	}

	return string(password)
}
