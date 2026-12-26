package main

import (
	"aoc26/util"
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type mathOp int

const (
	add mathOp = iota
	sub
)

type condOp int

const (
	nop condOp = iota
	gt
	lt
)

type operation struct {
	op   mathOp
	cond condOp
	x    int
	y    int
}

type interval struct {
	lo, hi int
}

func main() {
	lines := util.ReadLines("day11/input.txt")
	operations := parseLines(lines)

	fmt.Println("result part 1:", solvePart1(operations, 2026))
	fmt.Println("result part 2:", solvePart2(operations, 2026))
}

func parseLines(lines []string) []operation {
	operations := make([]operation, len(lines))

	for i, line := range lines {
		tokens := strings.Fields(line)
		if (len(tokens) != 5 && len(tokens) != 9) || tokens[0] != "acc" || tokens[1] != "=" {
			panic(fmt.Errorf("invalid line: %q", line))
		}

		op := operation{cond: nop}
		switch tokens[3] {
		case "+":
			op.op = add
			op.x = util.MustAtoi(tokens[4])
		case "-":
			op.op = sub
			op.x = util.MustAtoi(tokens[2])
		default:
			panic(fmt.Errorf("invalid math op in %q", line))
		}

		if len(tokens) == 9 {
			switch tokens[7] {
			case ">":
				op.cond = gt
			case "<":
				op.cond = lt
			default:
				panic(fmt.Errorf("invalid cond op in %q", line))
			}
			op.y = util.MustAtoi(tokens[8])
		}

		operations[i] = op
	}

	return operations
}

func (op operation) matches(acc int) bool {
	switch op.cond {
	case nop:
		return true
	case gt:
		return acc > op.y
	case lt:
		return acc < op.y
	default:
		panic("unreachable")
	}
}

func (op operation) apply(acc *int) {
	if !op.matches(*acc) {
		return
	}
	switch op.op {
	case add:
		*acc += op.x
	case sub:
		*acc = op.x - *acc
	default:
		panic("unreachable")
	}
}

func (op operation) invert(iv interval) []interval {
	var res []interval

	switch op.cond {
	case gt:
		if hi := min(iv.hi, op.y); iv.lo <= hi {
			res = append(res, interval{lo: iv.lo, hi: hi})
		}
	case lt:
		if lo := max(iv.lo, op.y); lo <= iv.hi {
			res = append(res, interval{lo: lo, hi: iv.hi})
		}
	}

	var cand interval
	switch op.op {
	case add:
		cand = interval{lo: iv.lo - op.x, hi: iv.hi - op.x}
	case sub:
		cand = interval{lo: op.x - iv.hi, hi: op.x - iv.lo}
	}

	switch op.cond {
	case gt:
		cand.lo = max(cand.lo, op.y+1)
	case lt:
		cand.hi = min(cand.hi, op.y-1)
	}

	if cand.lo <= cand.hi {
		res = append(res, cand)
	}

	return res
}

func merge(ivs []interval) []interval {
	if len(ivs) == 0 {
		return nil
	}

	slices.SortFunc(ivs, func(a, b interval) int {
		return cmp.Compare(a.lo, b.lo)
	})

	merged := []interval{ivs[0]}
	for _, iv := range ivs[1:] {
		last := &merged[len(merged)-1]
		if iv.lo <= last.hi+1 {
			last.hi = max(last.hi, iv.hi)
		} else {
			merged = append(merged, iv)
		}
	}

	return merged
}

func solvePart1(operations []operation, acc int) int {
	for _, op := range operations {
		op.apply(&acc)
	}
	return acc
}

func solvePart2(operations []operation, target int) int {
	curr := []interval{{lo: target, hi: target}}

	for _, op := range slices.Backward(operations) {
		var next []interval
		for _, iv := range curr {
			next = append(next, op.invert(iv)...)
		}
		curr = merge(next)
	}

	total := 0
	for _, iv := range curr {
		total += iv.hi - iv.lo + 1
	}
	return total
}
