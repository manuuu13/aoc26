package main

import (
	"aoc26/util"
	"fmt"
	"strings"
)

func main() {
	lines := util.ReadLines("day04/input.txt")

	fmt.Println("result part 1:", solvePart1(lines))
	fmt.Println("result part 2:", solvePart2(lines))
}

func hasConflict(runes []rune, period int) bool {
	for i := range period {
		var expected rune
		for j := i; j < len(runes); j += period {
			if runes[j] == '?' {
				continue
			}

			if expected == 0 {
				expected = runes[j]
			} else if expected != runes[j] {
				return true
			}
		}
	}

	return false
}

func shortestPeriod(line string) int {
	runes := []rune(line)

	for period := 1; period <= len(runes); period++ {
		if !hasConflict(runes, period) {
			return period
		}
	}

	return len(runes)
}

func solvePart1(lines []string) int {
	res := 0

	for _, line := range lines {
		res += shortestPeriod(line)
	}

	return res
}

func solvePart2(lines []string) int {
	return shortestPeriod(strings.Join(lines, ""))
}
