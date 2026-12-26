package day11

import "log"

func conditionMatches(acc int64, inst instruction) bool {
	switch inst.cond {
	case "":
		return true
	case "<":
		return acc < inst.condOperand
	case ">":
		return acc > inst.condOperand
	default:
		panic("unknown condition: " + inst.cond)
	}
}

func Part1(init int64, program []instruction) int64 {
	acc := init
	for _, inst := range program {
		if !conditionMatches(acc, inst) {
			continue
		}

		log.Println(inst.String())

		left, right := inst.operand, acc
		if inst.accFirst {
			left, right = right, left
		}

		switch inst.operation {
		case "+":
			log.Printf("%d + %d = %d", left, right, left+right)
			acc = left + right
		case "-":
			log.Printf("%d - %d = %d", left, right, left-right)
			acc = left - right
		}
	}

	return acc
}
