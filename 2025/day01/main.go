package day01

import (
	"bufio"
	"fmt"
	"io"
	"log"
)

func Parse(reader io.Reader) ([]int, error) {
	res := []int{}
	scanner := bufio.NewScanner(reader)

	var (
		n int
		c byte
	)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		_, err := fmt.Sscanf(line, "%c%d", &c, &n)
		if err != nil {
			return nil, err
		}

		if c == 'L' {
			n = -n
		}

		log.Printf("Parsed line: '%s' to value: %d", line, n)

		res = append(res, n)
	}

	return res, nil
}

func Part1(steps []int) int {
	zeroCounter := 0
	value := 50

	log.Printf("--- Part1 ---")

	for _, step := range steps {
		value += step
		value = ((value % 100) + 100) % 100

		if value == 0 {
			zeroCounter++
		}

		log.Printf("Step: %d, New Value: %d", step, value)
	}

	return zeroCounter
}

func Part2(steps []int) int {
	zeroCounter := 0
	value := 50

	log.Printf("--- Part2 ---")

	for _, step := range steps {
		if step >= 0 {
			zeroCounter += (value+step)/100 - value/100
		} else {
			distance := -step
			if value == 0 {
				zeroCounter += distance / 100
			} else if distance >= value {
				zeroCounter += 1 + (distance-value)/100
			}
		}

		value = ((value+step)%100 + 100) % 100

		log.Printf("Step: %d, New Value: %d", step, value)
	}

	return zeroCounter
}

func Solution(reader io.ReadSeeker) (func() any, func() any, error) {
	steps, err := Parse(reader)
	if err != nil {
		return nil, nil, err
	}

	return func() any {
			return Part1(steps)
		}, func() any {
			return Part2(steps)
		}, nil
}
