package day11

import (
	"log"
	"sort"
)

type interval struct {
	lo int64
	hi int64
}

func inverse(r interval, ins instruction) interval {
	x := ins.operand

	if ins.accFirst {
		// acc = acc + X  =>  old acc = new acc - X
		return interval{r.lo - x, r.hi - x}
	}

	// acc = X - acc  =>  old acc = X - new acc
	return interval{x - r.hi, x - r.lo}
}

func clip(r interval, cond string, y int64, wantTrue bool) (interval, bool) {
	switch cond {
	case "<":
		if wantTrue {
			r.hi = min(r.hi, y-1)
		} else {
			r.lo = max(r.lo, y)
		}
	case ">":
		if wantTrue {
			r.lo = max(r.lo, y+1)
		} else {
			r.hi = min(r.hi, y)
		}
	default:
		panic("unexpected condition: " + cond)
	}

	return r, r.lo <= r.hi
}

func normalize(rs []interval) []interval {
	if len(rs) == 0 {
		return nil
	}

	sort.Slice(rs, func(i, j int) bool {
		return rs[i].lo < rs[j].lo
	})

	out := []interval{rs[0]}
	for _, r := range rs[1:] {
		last := &out[len(out)-1]
		if r.lo <= last.hi+1 {
			last.hi = max(last.hi, r.hi)
		} else {
			out = append(out, r)
		}
	}

	return out
}

func countLocationIDs(target int64, program []instruction) int64 {
	// These are the values that can reach target after the instructions
	// processed so far.
	values := []interval{{lo: target, hi: target}}
	log.Printf("Start: %d", values)

	for i := len(program) - 1; i >= 0; i-- {
		ins := program[i]

		var previous []interval

		for _, r := range values {
			if ins.cond == "" {
				previous = append(previous, inverse(r, ins))
				continue
			}

			// Branch 1: condition was true, so the instruction ran.
			executed := inverse(r, ins)
			if clipped, ok := clip(
				executed, ins.cond, ins.condOperand, true,
			); ok {
				previous = append(previous, clipped)
			}

			// Branch 2: condition was false, so the accumulator stayed put.
			if clipped, ok := clip(
				r, ins.cond, ins.condOperand, false,
			); ok {
				previous = append(previous, clipped)
			}
		}

		values = normalize(previous)
		if i >= len(program)-11 { // log the last 10 instructions
			log.Printf("%s: %d", ins, values)
		}
	}

	// log.Printf("len(values): %d values: %v", len(values), values)
	var total int64
	for _, r := range values {
		total += r.hi - r.lo + 1
	}

	return total
}
