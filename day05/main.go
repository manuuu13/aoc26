package main

import (
	"aoc26/util"
	"fmt"
	"strings"
)

type buttonType int

const (
	num buttonType = iota
	mul
	div
	rplc
	oct
	bksp
)

type button struct {
	kind buttonType
	a, b int
}

func main() {
	tokens := util.ReadTokens("day05/input.txt")
	buttons := parseTokens(tokens)

	fmt.Println("result part 1:", solvePart1(buttons))
	fmt.Println("result part 2:", solvePart2(buttons))
}

func parseTokens(tokens []string) []button {
	buttons := make([]button, len(tokens))

	for i, token := range tokens {
		switch {
		case token == "oct":
			buttons[i] = button{kind: oct}
		case token == "bksp":
			buttons[i] = button{kind: bksp}
		case strings.HasPrefix(token, "*"):
			buttons[i] = button{kind: mul, a: util.MustAtoi(token[1:])}
		case strings.HasPrefix(token, "/"):
			buttons[i] = button{kind: div, a: util.MustAtoi(token[1:])}
		case strings.Contains(token, "->"):
			lhs, rhs, _ := strings.Cut(token, "->")
			buttons[i] = button{
				kind: rplc,
				a:    util.MustAtoi(lhs),
				b:    util.MustAtoi(rhs),
			}
		default:
			buttons[i] = button{kind: num, a: util.MustAtoi(token)}
		}
	}

	return buttons
}

func mapDigits(x, base int, mapDigit func(int) int) int {
	if x == 0 {
		return mapDigit(0)
	}
	res, place := 0, 1
	for x > 0 {
		res += mapDigit(x%base) * place
		place *= 10
		x /= base
	}
	return res
}

func (btn button) apply(x int) int {
	switch btn.kind {
	case num:
		return x*10 + btn.a
	case mul:
		return x * btn.a
	case div:
		if btn.a == 0 {
			return 0
		}
		return x / btn.a
	case rplc:
		return mapDigits(x, 10, func(d int) int {
			if d == btn.a {
				return btn.b
			}
			return d
		})
	case oct:
		return mapDigits(x, 8, func(d int) int {
			return d
		})
	case bksp:
		return x / 10
	default:
		return x
	}
}

func capButton(btn button, x int) int {
	if next := btn.apply(x); next <= 9999 {
		return next
	}
	return x
}

func bfsSum(buttons []button, maxSteps int, stepFn func(button, int) int) int {
	seen := map[int]bool{0: true}
	queue := []int{0}

	for steps := 0; maxSteps < 0 || steps < maxSteps; steps++ {
		if len(queue) == 0 {
			break
		}

		nextQueue := []int{}
		for _, curr := range queue {
			for _, button := range buttons {
				next := stepFn(button, curr)
				if !seen[next] {
					seen[next] = true
					nextQueue = append(nextQueue, next)
				}
			}
		}
		queue = nextQueue
	}

	sum := 0
	for s := range seen {
		sum += s
	}
	return sum
}

func solvePart1(buttons []button) int {
	return bfsSum(buttons, 3, (button).apply)
}

func solvePart2(buttons []button) int {
	return bfsSum(buttons, -1, capButton)
}
