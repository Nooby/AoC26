package day11

import (
	"bufio"
	"io"
	"strconv"
	"strings"

	"github.com/Nooby/AoC26/types"
)

type instruction struct {
	operation   string
	operand     int64
	accFirst    bool
	cond        string
	condOperand int64
}

func (i instruction) String() string {
	sb := strings.Builder{}
	if i.accFirst {
		sb.WriteString("acc = acc ")
		sb.WriteString(i.operation)
		sb.WriteString(" ")
		sb.WriteString(strconv.Itoa(int(i.operand)))
	} else {
		sb.WriteString("acc = ")
		sb.WriteString(strconv.Itoa(int(i.operand)))
		sb.WriteString(" ")
		sb.WriteString(i.operation)
		sb.WriteString(" acc")
	}
	if i.cond != "" {
		sb.WriteString(" if acc ")
		sb.WriteString(i.cond)
		sb.WriteString(" ")
		sb.WriteString(strconv.Itoa(int(i.condOperand)))
	}
	return sb.String()
}

func Atoi(s string) int64 {
	i, _ := strconv.Atoi(s)
	return int64(i)
}

func swap(s string) string {
	switch s {
	case "<":
		return ">"
	case ">":
		return "<"
	case "-":
		return "+"
	case "+":
		return "-"
	default:
		return s
	}
}

func Parse(r io.ReadSeeker) ([]instruction, error) {
	scanner := bufio.NewScanner(r)
	program := []instruction{}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		// acc = acc + 48 if acc < 460
		// 0   1  2  3  4 5   6  7  8
		parts := strings.Split(line, " ")
		inst := instruction{
			operation: parts[3],
			accFirst:  parts[2] == "acc",
		}
		if inst.accFirst {
			inst.operand = Atoi(parts[4])
		} else {
			inst.operand = Atoi(parts[2])
		}

		if len(parts) > 5 {
			inst.cond = parts[7]
			if parts[6] == "acc" {
				inst.condOperand = Atoi(parts[8])
			} else {
				inst.cond = swap(inst.cond)
				inst.condOperand = Atoi(parts[6])
			}
		}
		program = append(program, inst)
	}
	return program, nil
}

func Solve(r io.ReadSeeker) (types.Part, types.Part, error) {
	program, _ := Parse(r)
	p1 := func() any {
		return Part1(2026, program)
	}
	p2 := func() any {
		return countLocationIDs(2026, program)
	}

	return p1, p2, nil
}
