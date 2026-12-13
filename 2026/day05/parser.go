package day5

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
)

func parseButtons(r io.ReadSeeker) ([]Button, error) {
	b, _ := io.ReadAll(r)

	b = bytes.ReplaceAll(b, []byte("["), []byte(""))
	b = bytes.ReplaceAll(b, []byte("]"), []byte(""))
	parts := bytes.Fields(b)

	buttons := make([]Button, len(parts))
	for p := range parts {
		s := string(parts[p])
		log.Printf("Parsing button %d: %s", p, s)
		switch {
		case s == "oct":
			buttons[p] = func(value int) int {
				octalDigits := strconv.FormatInt(int64(value), 8)
				result, err := strconv.Atoi(octalDigits)
				if err != nil {
					panic(fmt.Sprintf("octal result does not fit in int: %q", octalDigits))
				}
				return result
			}
		case s == "bksp":
			buttons[p] = func(value int) int { return value / 10 }
		case strings.Contains(s, "->"):
			parts := strings.Split(s, "->")
			from, to := parts[0], parts[1]
			buttons[p] = func(value int) int {
				replaced := strings.ReplaceAll(strconv.Itoa(value), from, to)
				result, err := strconv.Atoi(replaced)
				if err != nil {
					panic(fmt.Sprintf("replacement result does not fit in int: %q", replaced))
				}
				return result
			}
		case strings.Contains(s, "/"):
			divisor, _ := strconv.Atoi(strings.TrimPrefix(s, "/"))
			buttons[p] = func(value int) int {
				return value / divisor
			}

		case strings.Contains(s, "*"):
			mult, _ := strconv.Atoi(strings.TrimPrefix(s, "*"))
			buttons[p] = func(value int) int {
				return value * mult
			}

		default:
			// A plain number means append its digits.
			appendedValue, err := strconv.Atoi(s)
			if err != nil {
				return nil, fmt.Errorf("append value does not fit in int: %q", s)
			}

			buttons[p] = func(value int) int {
				if value == 0 {
					return appendedValue
				}
				result, _ := strconv.Atoi(strconv.Itoa(value) + s)
				return result
			}
		}
	}

	return buttons, nil
}
