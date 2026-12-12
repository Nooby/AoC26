package day11

import "log"

func Part1(init int, program []instruction) int {
	acc := init
	for _, inst := range program {
		log.Println(inst.String())
		switch inst.cond {
		case "<":
			if !(acc < inst.condOperand) {
				continue
			}
		case ">":
			if !(acc > inst.condOperand) {
				continue
			}
		}
		if inst.accFirst {
			if inst.operation == "+" {
				log.Printf("%d + %d = %d", acc, inst.operand, acc+inst.operand)
				acc += inst.operand
			} else {
				log.Printf("%d - %d = %d", acc, inst.operand, acc-inst.operand)
				acc -= inst.operand
			}
		} else {
			if inst.operation == "+" {
				log.Printf("%d + %d = %d", inst.operand, acc, inst.operand+acc)
				acc = inst.operand + acc
			} else {
				log.Printf("%d - %d = %d", inst.operand, acc, inst.operand-acc)
				acc = inst.operand - acc
			}
		}
	}

	return acc
}
